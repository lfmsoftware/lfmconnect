[English](../../manual/technical-manual.md) | **Suomi**

# LFMconnect: tekninen käsikirja

Versio 0.36 · 1.1.2027 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai (valintasi mukaan) mikä tahansa uudempi versio (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.36. Englanninkielinen asiakirja on ensisijainen.*

LFMconnect koostuu kahdesta Go-ohjelmasta, verkkosivusta ja Android-sovelluksesta. Ohjaussolmu (`lfm-control`) kirjaa ihmiset sisään, päättää, kuka saa puhua, ja lähettää äänen eteenpäin. Radiosolmu (`lfm-node`) on yhden tai useamman radion vieressä, ja vain se voi kytkeä niiden lähettimet päälle. Tämä käsikirja selittää, miten ne toimivat sisältä.

**Mitä käsikirja kuvaa.** Ohjaussolmua, radiosolmua ja Android-sovellusta sellaisina kuin ne ovat julkaisussa 0.15.2. Julkaisu 0.13.0 on ensimmäinen, jossa ovat kaiken lähetysajan [20 minuutin raja](#mikä-päättää-lähetyksen) ja [suomen kieli](#kielet). Julkaisu 0.13.1 tuo [Android-sovellukseen](#android-sovellus) mykistyspainikkeet ja vaakanäytön. Julkaisu 0.14.0 tuo [useat ohjaussolmut](#useita-ohjaussolmuja) ja [pääsyavaimet](#pääsyavaimet). Julkaisu 0.15.0 tuo puheryhmien nimeämisen uudelleen, niiden poistamisen ja [käyttäjän poistamisen yhdestä niistä](#oikeudet). Julkaisu 0.15.2 on ensimmäinen, jossa verkkosivu kertoo, miksi mikrofonia ei ole. [Kanavan vaihtaminen RIM-Maxtrac-kortilla](#kanavan-vaihtaminen-rim-maxtrac-kortilla) on uudempaa kuin se. Lisäksi on prototyyppi [radiosolmusta ESP32-S3:lla](#radiosolmu-esp32-s3lla). Kaikki tässä kuvattu on sitä, mitä koodi tekee tänään. Tärkeimmät erot vanhempiin julkaisuihin mainitaan tekstissä. Vasta suunnitellut asiat ovat vain luvussa [Rajoitukset ja suunnitelmat](#rajoitukset-ja-suunnitelmat).

**Kenelle se on.** Niille, jotka kehittävät tai asentavat LFMconnectia tai selvittävät sen vikoja. Arkikäyttöön lue oman roolisi ohje kansiosta `docs/fi/guides`. Suunnittelun perustelut ovat yleissuunnitelmassa kansiossa `docs/fi/design`.

## Järjestelmä yhdellä silmäyksellä

![LFMconnectin osat ja niiden yhteydet](images/overview.png)

*Ohjaussolmu on keskellä. Selaimet, puhelimet ja radiosolmut ottavat yhteyden siihen, eivät koskaan toisiinsa. Klusterissa voi olla [useita ohjaussolmuja](#useita-ohjaussolmuja).*

| Osa | Missä toimii | Lähdekoodi |
| --- | --- | --- |
| Ohjaussolmu, `lfm-control` | Palvelimella, konttina | `cmd/lfm-control`, `internal/control`, `internal/core`, `internal/store`, `internal/auth` |
| Radiosolmu, `lfm-node` | Pienessä tietokoneessa yhden tai useamman radion vieressä, Debian-palveluna | `cmd/lfm-node`, `internal/node`, `internal/radio` |
| Radiosolmu ESP32-S3:lla, prototyyppi | Pienellä piirilevyllä yhden radion vieressä | `firmware/esp32-s3` |
| Verkkosivu päivystäjälle | Käyttäjän selaimessa. Tiedostot ovat `lfm-control`-ohjelman sisällä | `internal/control/web` |
| Android-sovellus | Puhelimessa, jossa on Android 8 tai uudempi | `phone` (yhteinen ydin, Go), `android` (näyttö ja ääni, Java) |
| Ohjaussolmun ja radiosolmun väliset viestit | Molemmissa ohjelmissa | `internal/link` |

`lfm-control` ja `lfm-node` ovat yksittäisiä tiedostoja, jotka eivät tarvitse muita kirjastoja. Ne on käännetty x86-64- ja arm64-suorittimille. Erillistä tietokantaa, verkkopalvelinta tai viestinvälittäjää ei ole.

### Verkon portit

| Portti | Ohjelman oletus | Cloud-initillä asennetulla palvelimella | Käyttö |
| --- | --- | --- | --- |
| Verkko-osoite | TCP 8443 | TCP 443 | Sivut, kirjautuminen, jatkuva yhteys, Let's Encrypt |
| Radiosolmut | TCP 8444 | TCP 8444 | Radiosolmujen liittäminen ja ohjaus sekä niiden ääni, jos UDP ei pääse läpi. Myös kaikki ohjaussolmujen välinen liikenne |
| Ääni | UDP 8443 | UDP 8443 | Kaikkien käyttäjien WebRTC-ääni sekä radiosolmujen ääni ja elonmerkit |
| Käyttöönotto-ohjelma | TCP 8445, vain palvelimen sisäisesti (loopback) | Sama | Klusterin perustaminen tai siihen liittyminen, kerran |
| SSH | Ei kuulu LFMconnectiin | TCP 22 | Ylläpito ja tunneli käyttöönotto-ohjelmaan |

Radiosolmu ei tarvitse avoimia portteja. Se ottaa yhteyksiä vain ulospäin, joten se toimii [osoitteenmuunnoksen (NAT) takana](#natin-takana). TCP-porttia 80 ei kuuntele mikään.

### Koodissa käytettyjä sanoja

| Sana | Merkitys |
| --- | --- |
| Floor (puhevuoro) | Oikeus puhua puheryhmässä. Se on yhdellä jäsenellä kerrallaan |
| Spurt (lähetysjakso) | Yksi puheenvuoro. Jokaisella on numero, ja 0 tarkoittaa, ettei kukaan puhu |
| Tick (merkki) | Numero, jonka elonmerkin vastaanottava pää keksii nähdäkseen, miten vanha vastaus on |
| Beat (vastaus) | Vastaus, joka toistaa uusimman merkin |
| Hub (jakaja) | Ohjaussolmun osa, joka pitää puhevuorot ja lähettää äänen eteenpäin |
| Parrot (papukaija) | TEST-puheryhmän jäsen, joka toistaa viimeisimmän puheenvuoron |
| Keyer (avainnin) | Radiosolmun osa, joka kytkee PTT:n päälle ja pois |
| COS | Kantoaallon ohjaama kohinasalpa (carrier-operated squelch): radion merkki siitä, että se vastaanottaa |

## Ohjaussolmun sisällä

### Käynnistyminen

1. Ohjelma lukee asetuksensa. Ilman nimeä se ei käynnisty.
2. Se tarkistaa, että käyttöönoton osoite on sisäinen loopback-osoite, kuten `127.0.0.1`.
3. Se lataa avaimensa ja varmenteen myöntäjän (CA) datakansiosta tai luo ne ensimmäisellä käynnistyksellä.
4. Se avaa tietokannan, tarkistaa koko muutoslokin ja kokoaa asetukset siitä. Jos jokin tarkistus epäonnistuu, ohjelma pysähtyy.
5. Se lataa tallennetut kirjautumiset ja avaa äänen UDP-portin jokaisessa verkko-osoitteessa, joka tietokoneella on sillä hetkellä.
6. Jos klusteria ei ole perustettu eikä siihen ole liitytty, se ajaa vain käyttöönotto-ohjelmaa ja odottaa. Verkko-osoite ja radiosolmujen portti avataan sen jälkeen.
7. Jos klusterissa on useita ohjaussolmuja, se ottaa yhteyden pääohjaussolmuun.

Vaiheen 5 vuoksi ohjaussolmu on käynnistettävä uudelleen, jos tietokone saa uuden IP-osoitteen.

### Toiminta

- **Asetukset** pidetään muistissa, eikä niitä koskaan muuteta paikallaan. Jokainen muutos tekee uuden kopion, joten lukijat eivät tarvitse lukitusta ja näkevät aina eheän tilan.
- **Jakajalla** on yksi lukko kaikille puheryhmille. Kaiken, mitä se kutsuu, on palattava heti, joten hidas pääte ei voi viivyttää muiden ääntä.
- **Huoltosilmukka** tarkistaa 50 ms:n välein, onko puheenvuoroja, joiden pitäisi päättyä.
- **Jokaisella päätteellä** on oma lukija ja kirjoittaja. Kun jokin muuttuu, pääte saa koko uuden tilan. Useat peräkkäiset muutokset yhdistetään yhdeksi viestiksi.
- **Pysäytys.** SIGTERM-signaalista ohjelma sulkee kaikki yhteydet, kirjoittaa odottavat tapahtumat lokiin ja sulkee tietokannan. Radiosolmut vapauttavat PTT:n, kun niiden yhteys sulkeutuu.

### Mikä säilyy uudelleenkäynnistyksessä

| Säilyy | Katoaa |
| --- | --- |
| Asetukset, tapahtumaloki, kirjautumiset, avaimet, verkkovarmenteet | Tieto siitä, kuka puhuu, kunkin päätteen sijainti tai tehtävä (päätteet lähettävät sen uudelleen), epäonnistuneiden kirjautumisten laskurit, luettelo jo käytetyistä kertakoodeista, vahvistamattomat todennussovelluksen salaisuudet, ohjaussolmun liittymiskoodi |

## Avaimet ja varmenteet

| Avain tai varmenne | Säilytyspaikka | Kesto | Käyttö |
| --- | --- | --- | --- |
| Ohjaussolmun avain (Ed25519) | `control.key` | Ei pääty | Allekirjoittaa muutoslokin ja [jatkoluvat](#miten-sivut-ja-puhelimet-siirtyvät) ja on varmenteen myöntäjän avain |
| Klusterin varmenteen myöntäjä (CA) | `ca.pem` | 20 vuotta | Allekirjoittaa radiosolmujen varmenteet ja radiosolmuportin varmenteen |
| Radiosolmuportin varmenne (Ed25519) | Vain muistissa | 90 päivää. Vaihdetaan 45 päivän jälkeen ja jokaisella käynnistyksellä | Osoittaa radiosolmuille, että tämä on niiden klusteri |
| Radiosolmun avain ja varmenne (Ed25519) | `node.json` solmussa | 2 vuotta, uusimista ei vielä ole | Osoittaa ohjaussolmulle, mikä radio on kyseessä |
| Verkkovarmenne | `certificates/` | Let's Encryptin määräämä | HTTPS selaimille ja puhelimille |
| Pääpalautusavain (Ed25519) | Paperilla, 3 osassa | Ei pääty | Siirtää pääohjaussolmun roolin. Ohjaussolmulla on vain julkinen puolisko |
| Pääsyavaimet (tavallisesti ECDSA P-256) | Käyttäjän puhelimessa, tietokoneessa tai fyysisessä suojausavaimessa | Kunnes poistetaan | Kirjaavat sisään ja hyväksyvät ohjaussolmuja. Ohjaussolmulla on vain julkinen puolisko |

- **Kaksi erillistä luottamuksen maailmaa.** Verkko-osoite käyttää julkista varmennetta. Radiosolmuportti käyttää vain klusterin omaa CA:ta, ja sen varmenteessa on aina nimi `control.lfmconnect.internal`. Siksi radiosolmu ei välitä ohjaussolmun DNS-nimestä tai osoitteesta, eikä mikään julkinen varmenne voi esiintyä klusterina.
- **Jokaisella ohjaussolmulla on oma CA** ja avain. Ne kaikki ovat asetuksissa, joten radiosolmu ja ohjaussolmu voivat tarkistaa minkä tahansa klusterin jäsenen. Varmenteen on oltava sen ohjaussolmun myöntäjältä, jonka se nimeää, joten mikään ohjaussolmu ei voi esiintyä toisena.
- **Verkkovarmenne.** Kun `LFM_DOMAINS` on asetettu, ohjelma hakee varmenteet itse Let's Encryptiltä. Todistus tehdään TLS:n sisällä portissa 443 (TLS-ALPN-01), joten palvelimen edessä oleva välityspalvelin, joka päättää TLS-yhteyden, rikkoo sen. Kun `LFM_TLS_CERT` on asetettu, käytetään sen sijaan omia tiedostojasi, ja ne luetaan vain käynnistyksessä. Ilman kumpaakaan ohjelma tekee varmenteen nimelle `localhost`, ja selaimet varoittavat siitä.
- **TLS-versiot.** Verkko-osoite vaatii vähintään TLS 1.2:n ja radiosolmuportti TLS 1.3:n.
- **Avainta ei ole salattu levyllä.** Tiedostot voi lukea vain tili, jolla ohjelma toimii. Tiedoston `control.key` kopioija voi esiintyä klusterina.

## Klusterin perustaminen

Kunnes klusteri on olemassa, ohjaussolmu kirjoittaa lokiinsa kertakäyttöisen linkin, kuten `http://localhost:8445/#TOKEN`. Tunniste on 24 satunnaista tavua ja vaihtuu jokaisella käynnistyksellä. Merkin `#` jälkeistä osaa ei koskaan lähetetä, kun sivu ladataan. Sivu laittaa sen jokaisen pyynnön `X-Setup-Token`-otsakkeeseen.

Käyttöönotto-ohjelma käyttää salaamatonta HTTP:tä. Se on turvallista vain siksi, että siihen pääsee vain palvelimelta itseltään. Siksi `LFM_SETUP_ADDR` on oltava loopback-osoite, eikä ohjelma hyväksy muuta. Toiselta tietokoneelta siihen pääsee SSH-tunnelilla, joka huolehtii salauksesta. Perustamisen jälkeen käyttöönotto-ohjelma sulkeutuu lopullisesti, eikä `LFM_SETUP_ADDR` enää vaikuta. Ensimmäinen sivu kysyy, perustetaanko klusteri vai [liitytäänkö sellaiseen](#ohjaussolmun-lisääminen). Perustaminen etenee näin:

1. **Ensimmäinen klusterin pääkäyttäjä.** Perustaja täyttää tiedot. Ohjaussolmu laskee salasanasta tiivisteen ja luo todennussovelluksen salaisuuden. Pääkäyttäjä saa viisi koko klusterin laajuista oikeutta: klusterin pääkäyttäjä, radiosolmujen ylläpitäjä, kuuntelu, puhe ja kanavan vaihto.
2. **Palautusavain.** Selain luo Ed25519-avaimen 32 satunnaisesta tavusta ja lähettää vain julkisen puoliskon. Se jakaa yksityisen puoliskon Shamirin salaisuudenjaolla tavu kerrallaan 3 osaan, joista mitkä tahansa 2 riittävät. Jokainen osa kirjoitetaan neljän kirjaimen ja numeron ryhmiin, ja siinä on tarkistussumma, joka paljastaa kirjoitusvirheet.
3. **Koe.** Perustaja kirjoittaa kaksi osaa. Selain yhdistää ne ja allekirjoittaa satunnaisen haasteen. Ohjaussolmu tarkistaa allekirjoituksen ja kertakoodin.

Mitään ei tallenneta ennen kuin vaihe 3 on onnistunut. Sitten klusteri ja sen pääkäyttäjä kirjoitetaan muutoslokin ensimmäiseksi merkinnäksi.

## Asetukset ja tallennus

### Datakansion tiedostot

| Tiedosto | Sisältö |
| --- | --- |
| `control.key` | Ohjaussolmun yksityinen avain |
| `ca.pem` | Klusterin CA:n varmenne |
| `lfmconnect.db` | Tietokanta, yksi bbolt-tiedosto |
| `certificates/` | Let's Encrypt -tili ja varmenteet, jos `LFM_DOMAINS` on asetettu |
| `download-token.json` | Milloin palvelimen GitHub-tunniste vanhenee; tämän kirjoittaa `lfm-token-check`. Ei koskaan itse tunnistetta |

Kansion oikeudet ovat 0700 ja tiedostojen 0600. Cloud-initillä asennetulla palvelimella kansio on `/var/lib/lfmconnect`, jonka kontti näkee nimellä `/data`. Vain yksi prosessi voi pitää tietokantaa auki.

Tietokannassa on kuusi osaa: `events` (muutosloki), `audit` (tapahtumaloki), `sessions` (kirjautumiset), `cluster` (ensimmäisen muutoksen allekirjoittanut avain), `blocked` (vain tässä ohjaussolmussa käytöstä poistetut käyttäjät) ja `ended` (päättyneet kirjautumiset, jotka muidenkin ohjaussolmujen on lopetettava).

### Muutosloki

Asetuksia ei tallenneta sellaisinaan. Tietokannassa on jokainen muutos, ja ohjelma toistaa ne kaikki käynnistyessään. Jokaisessa merkinnässä on numero, aika, ohjaussolmun nimi, tekijä, muutos ja edellisen merkinnän SHA-256-tiiviste. Pääohjaussolmu allekirjoittaa jokaisen merkinnän avaimellaan, ja muut kopioivat merkinnät sellaisinaan.

Jokaisella käynnistyksellä ohjelma tarkistaa kaikki allekirjoitukset, numerot ja tiivisteet. Merkinnän muuttaminen, poistaminen tai siirtäminen keskeltä huomataan, ja ohjelma kieltäytyy käynnistymästä viestillä *the change log cannot be trusted*. **Lopusta** katkaistuja merkintöjä ei huomata, koska mikään niiden jälkeinen ei viittaa niihin. Vanha varmuuskopio näyttää siksi kelvolliselta.

| Muutos | Mitä se tekee |
| --- | --- |
| `founded` | Luo klusterin ja sen ensimmäisen pääkäyttäjän |
| `addUser` | Lisää käyttäjän, oikeudet ja kutsulinkin |
| `acceptInvite` | Tallentaa käyttäjän valitseman salasanan |
| `setDisabled` | Poistaa käyttäjän käytöstä tai ottaa hänet takaisin käyttöön |
| `setAccess` | Korvaa käyttäjän verkkotyypit, RHA68-tunnuksen, radioamatöörikutsun sekä oikeudet kuunnella, puhua ja vaihtaa kanavaa. Voi myös asettaa, onko käyttäjän käytettävä todennussovellusta. Säilyttää hallintaoikeudet ennallaan ja hylätään, jos se yrittää antaa sellaisen |
| `setAuthenticator` | Tallentaa käyttäjän todennussovelluksen salaisuuden. Hylätään, jos sellainen on jo |
| `reinvite` | Poistaa salasanan ja todennussovelluksen salaisuuden ja tekee uuden kutsulinkin |
| `addTalkgroup` | Lisää puheryhmän |
| `renameTalkgroup` | Antaa puheryhmälle uuden nimen. Sen ID, käyttäjät, radiot ja asetukset säilyvät |
| `removeTalkgroup` | Poistaa puheryhmän lopullisesti, samoin kaikki vain siihen annetut oikeudet. Hylätään, kun ryhmässä on radio |
| `setMembership` | Poistaa käyttäjän yhdestä puheryhmästä tai palauttaa poistetun käyttäjän, katso [Oikeudet](#oikeudet) |
| `setParrot` | Lisää puheryhmään papukaijan tai poistaa sen. Hylätään muissa verkkotyypeissä kuin TEST |
| `setTalkgroupLimit` | Asettaa puheryhmän puheaikarajan, 10–180 sekuntia |
| `setRadioLimit` | Asettaa radion oman puheaikarajan tai poistaa sen |
| `addNode` | Lisää radiosolmun, jolla voi olla mikä tahansa määrä radioita |
| `removeNode` | Poistaa radiosolmun, jolla ei ole enää radioita |
| `addRadio` | Lisää solmussa olevan radion puheryhmään, liitäntäkortti ja asetukset mukaan lukien |
| `setInterface` | Vaihtaa radion liitäntäkortin ja sen asetukset. Hylätään, jos toinen radio käyttää korttia |
| `setDetails` | Korvaa radiosta ja sen kanavista kirjatut tiedot |
| `removeRadio` | Poistaa radion ja kaikki vain sille annetut oikeudet |
| `offerEnrolment` | Tekee liittämiskoodin ja lopettaa nykyisen tietokoneen pääsyn |
| `enrolRadio` | Sitoo solmun sen tietokoneen avaimeen. Nimi on ajalta, jolloin jokaisella solmulla oli yksi radio |
| `addPasskey` | Tallentaa käyttäjän uuden pääsyavaimen. Käyttäjällä voi olla niitä 10 |
| `removePasskey` | Poistaa pääsyavaimen |
| `startControlNodes` | Aloittaa ohjaussolmujen luettelon, jossa tämä on pääohjaussolmu. Tehdään ensimmäisen liittymiskoodin yhteydessä |
| `addControlNode` | Lisää ohjaussolmun, sen nimen, osoitteet ja CA:n. Siinä on klusterin pääkäyttäjän pääsyavaimen allekirjoitus |
| `removeControlNode` | Poistaa ohjaussolmun lopullisesti. Se vaatii samanlaisen allekirjoituksen |
| `takeOver` | Tekee toisesta ohjaussolmusta pääohjaussolmun. Siinä on palautusavaimen allekirjoitus |

Käyttäjiä ei voi poistaa, vain poistaa käytöstä. Vain puheryhmän voi nimetä uudelleen, eikä radiota voi siirtää toiseen puheryhmään. Poistetun puheryhmän, solmun tai radion numeroa (ID) ei koskaan käytetä uudelleen.

**Vanhempien julkaisujen radiot.** Julkaisuun 0.2.0 asti solmulla oli täsmälleen yksi radio. Kun ohjelma toistaa tällaisen `addRadio`-muutoksen, se tekee radiolle solmun, jolla on sama ID ja nimi. Radiolla ei ole vielä liitäntäkorttia, joten se ei voi lähettää, ennen kuin ylläpitäjä valitsee kortin.

Julkaisut 0.1.0 ja 0.1.1 eivät tunne muutoksia `setAccess` ja `setParrot` eivätkä verkkotyyppiä TEST. Kun jokin niistä on lokissa, nämä julkaisut eivät voi käynnistyä tietokannalla, joten niihin ei voi palata. Samoin julkaisut versioon 0.2.0 asti eivät tunne muutoksia `addNode`, `removeNode`, `setInterface` ja `removeRadio`, julkaisut versioon 0.3.0 asti muutoksia `setTalkgroupLimit` ja `setRadioLimit`, julkaisut versioon 0.5.0 asti muutosta `setDetails`, julkaisut versioon 0.9.0 asti muutosta `setAuthenticator`, julkaisut versioon 0.13.1 asti pääsyavaimia ja ohjaussolmuja eivätkä julkaisut versioon 0.14.0 asti muutoksia `renameTalkgroup`, `removeTalkgroup` ja `setMembership`. Julkaisut versioon 0.9.0 asti myös ohittavat säännön, että käyttäjän on käytettävä todennussovellusta. **Varmuuskopioi datakansio ennen päivitystä, joka tuo ne.**

Jokainen muutos tarkistetaan uudelleen tallennushetkellä lukon sisällä. Pääkäyttäjä, joka on juuri menettänyt oikeutensa, ei voi saada muutosta livahtamaan läpi.

**Lokissa on salaisuuksia.** Siinä ovat salasanojen tiivisteet, kaikkien käyttäjien todennussovellusten salaisuudet ja kaikkien yhteystiedot. Vanhat salasanojen tiivisteet jäävät siihen pysyvästi. Suojaa tietokanta ja sen varmuuskopiot kuten avain.

### Tapahtumaloki

Tapahtumaloki kertoo, kuka teki mitä. Siinä säilyvät uusimmat 100 000 merkintää, ja **Hallinta**-sivu näyttää niistä uusimmat 100. Sen merkintöjä ei allekirjoiteta. Siihen kirjataan:

- kirjautumiset, puuttuvan todennussovelluksen vuoksi pysäytetyt kirjautumiset, käyttöön otetut todennussovellukset, epäonnistuneet kirjautumiset ja niissä kirjoitetusta nimestä enintään 254 merkkiä sekä pääkäyttäjän lopettamat kirjautumiset
- puhumisen aloitus ja lopetus sekä hylätyt yritykset puhua ilman oikeutta
- kanavan vaihdot, radiosolmun lähetysaikarajan katkaisemat lähetykset ja radiot, jotka mykistettiin liian pitkän vastaanoton vuoksi
- hallinnan muutokset ja hylätyt hallintapyynnöt
- lisätyt, poistetut ja hylätyt pääsyavaimet sekä ohjaussolmut, jotka liittyivät, poistuivat tai ottivat pääroolin
- kirjautumiset, jotka siirtyivät tänne toisesta ohjaussolmusta

Siihen ei kirjata uloskirjautumisia, käytettyjä kutsulinkkejä, liittämisiä eikä radioista tulevia puheenvuoroja. Käytetyt kutsulinkit ja liittämiset ovat muutoslokissa. Radioiden puheenvuorot ovat ohjelman omassa lokissa.

Jokaisella ohjaussolmulla on oma tapahtumaloki siitä, mitä siinä tapahtui. Lokeja ei yhdistetä.

## Kirjautuminen ja oikeudet

### Salasanat ja kertakoodit

- **Salasanassa** on vähintään 12 merkkiä, ja se tallennetaan Argon2id-tiivisteenä, joka käyttää 64 Mt muistia ja 3 kierrosta. Salasanat tarkistetaan yksi kerrallaan, jotta kirjautumiset eivät vie suoritinta ääneltä. Enintään 8 kirjautumista odottaa vuoroaan, ja lisäksi 8 sellaisista verkoista, joista joku on kirjautunut aiemmin. Tuntemattomalla nimellä kirjautuminen kestää yhtä kauan kuin väärällä salasanalla, joten ajoitus ei paljasta, kenellä on tili.
- **Kertakoodit** ovat tavallista TOTP:tä: 6 numeroa, 30 sekuntia. Myös nykyistä edeltävä ja seuraava koodi kelpaavat, koska kellot voivat poiketa toisistaan. Jokainen koodi toimii kerran.
- **Kuka tarvitsee kertakoodin.** Käyttäjät, joilla on hallintaoikeuksia, tarvitsevat sen aina. Kaikkien muiden osalta, roolista riippumatta, klusterin pääkäyttäjä päättää kohdalla **Sisäänkirjautuminen vaatii todennussovelluksen**, kun hän lisää käyttäjän tai muuttaa tämän käyttöoikeuksia. Ohjaussolmu tarkistaa säännön jokaisella kirjautumisella ja jokaisessa pyynnössä, ei vain sivulla. Myös muut voivat ottaa sovelluksen käyttöön, ja sivu suosittelee sitä heille jokaisella kirjautumisella.
- **Sovelluksen käyttöönotto** tehdään verkkosivulla: kutsulinkin jälkeen, seuraavalla kirjautumisella, jos sääntö koskee käyttäjää, tai suosituksesta. Sivu lähettää nimen ja salasanan pyynnöllä `POST /api/authenticator`, saa uuden 20 tavun salaisuuden QR-koodina ja tekstinä ja lähettää sovelluksen ensimmäisen koodin. Vasta sitten salaisuus tallennetaan. Vahvistamatonta salaisuutta pidetään muistissa 30 minuuttia, ja uusi korvaa sen. Salasana tarvitaan aina, joten vartioimatta jäänyt sivu ei riitä.
- **Kun sääntö asetetaan käyttäjälle, jolla ei ole sovellusta**, hänen kirjautumisensa poistetaan ja yhteydet suljetaan heti. Kunnes sovellus on käytössä, pelkällä salasanalla pääsee vain ottamaan sen käyttöön. Android-sovelluksessa sitä ei voi tehdä, ja sovellus ohjaa käyttäjän verkkosivulle.
- **Todennussovelluksen vaihtaminen** vaatii uuden kutsulinkin, joka poistaa sekä salasanan että salaisuuden. Sääntö säilyy.
- **Arvaamista** hidastetaan verkon ja nimen yhdistelmän mukaan sekä pelkän verkon mukaan. Verkko on yksi IPv4-osoite tai ne 2^64 IPv6-osoitetta, joiden ensimmäiset 64 bittiä ovat samat. Viides peräkkäinen epäonnistuminen lukitsee 1 sekunniksi, ja jokainen seuraava kaksinkertaistaa ajan 15 minuuttiin asti. Yritys lasketaan epäonnistuneeksi, kunnes se on onnistunut, joten yhtäaikaisetkin yritykset lasketaan. Onnistunut kirjautuminen nollaa molemmat laskurit. Saman osoitteen takana olevat ihmiset jakavat jälkimmäisen.
- **Väärät kertakoodit oikean salasanan jälkeen** lasketaan myös käyttäjittäin, kaikista verkoista yhteensä, samoin odotusajoin. Tämä laskuri ei koske verkkoa, jossa käyttäjällä on kirjautuminen, jota ei ole lopetettu, joten kukaan ei voi lukita käyttäjää ulos siellä. Sivu vastaa samoin kuin väärään salasanaan. Tapahtumaloki kertoo todellisen syyn. Ohjaussolmun uudelleenkäynnistys nollaa kaikki nämä laskurit.
- Muista verkoista tulevat väärät salasanat eivät koskaan lukitse käyttäjää ulos.

### Pääsyavaimet

Pääsyavain on avainpari puhelimessa, tietokoneessa tai fyysisessä suojausavaimessa (WebAuthn). Selain käyttää sitä vain oikeassa verkko-osoitteessa, joten väärä sivu ei voi saada siltä käyttökelpoista vastausta.

- **Kenellä se voi olla.** Käyttäjät, joilla on hallintaoikeuksia, lisäävät pääsyavaimia **Hallinta**-sivun kohdassa **Pääsyavaimesi**. Ensimmäinen vaatii myös kertakoodin ja seuraavat kirjautumisen pääsyavaimella.
- **Mitä se muuttaa.** `POST /api/passkey/login` kirjaa sisään pelkällä pääsyavaimella, koska avain kysyy PIN-koodin, sormenjäljen tai vastaavan. Kun käyttäjällä on pääsyavain, hänen hallintapyyntönsä hyväksytään vain kirjautumisesta, jossa sitä käytettiin. Salasanalla ja kertakoodilla hän pääsee edelleen sisään päivystäjänä.
- **Milloin se vaaditaan.** Klusterin pääkäyttäjä tarvitsee pääsyavaimen ohjaussolmujen lisäämiseen ja poistamiseen. Kun ohjaussolmuja on useita, klusterin pääkäyttäjä ei voi poistaa viimeistä pääsyavaintaan.
- **Verkkotunnus.** Pääsyavaimet kuuluvat siihen nimeen, joka on ensimmäisenä asetuksessa `LFM_DOMAINS` siinä ohjaussolmussa, jossa ensimmäinen pääsyavain tehtiin. Ne toimivat sillä nimellä ja sen alla olevilla nimillä. Jos ensimmäinen ohjaussolmu on `lfmconnect.example.com`, anna toiselle nimeksi `cn2.lfmconnect.example.com`. Jos ohjaussolmun nimi ei liity siihen, pääsyavaimet eivät toimi siinä.
- **Tarkistukset.** Ohjaussolmu tarkistaa haasteen, sivun osoitteen, sen, että käyttäjä on varmennettu, ja allekirjoituksen. Haaste toimii 5 minuuttia. Laitteelta ei pyydetä todistusta sen alkuperästä, joten sen merkkiä ei tiedetä.
- **Kaikki pääsyavaimet kadonneet.** Pysäytä pääohjaussolmu ja aja kerran `lfm-control -reset-passkeys HANDLE` samalla datakansiolla ja nimellä. Käyttäjä pääsee sitten hallintaan salasanalla ja kertakoodilla ja voi lisätä uusia.

### Kirjautumiset

Kirjautuminen antaa selaimelle evästeen `__Host-lfmconnect`, jossa on 32 satunnaista tavua. Sivun skriptit eivät voi lukea sitä, ja se lähetetään vain HTTPS:llä täsmälleen tälle palvelimelle. Tietokannassa on vain sen SHA-256-tiiviste, joten tietokannan kopiossa ei ole käyttökelpoisia evästeitä.

| Kuka | Missä | Kuinka kauan |
| --- | --- | --- |
| Kuka tahansa | Selain | 12 tuntia |
| Käyttäjä ilman hallintaoikeuksia | Android-sovellus | 30 päivää |
| Käyttäjä, jolla on hallintaoikeuksia | Android-sovellus | 12 tuntia |

Aika lasketaan kirjautumisesta, eikä käyttö pidennä sitä. Jatkuva yhteys sulkeutuu, kun aika on täynnä.

| Tapahtuma | Vaikutus kirjautumisiin |
| --- | --- |
| Uloskirjautuminen, tai pääkäyttäjä lopettaa kirjautumisen | Poistetaan. Sen jatkuva yhteys sulkeutuu heti, mikä päättää puheenvuoron |
| Pääkäyttäjä vaatii todennussovellusta, eikä käyttäjällä ole sitä | Kaikki käyttäjän kirjautumiset poistetaan ja yhteydet sulkeutuvat heti |
| Käyttäjä ottaa todennussovelluksen käyttöön | Säilyvät |
| Uusi kutsulinkki | Kaikki käyttäjän kirjautumiset poistetaan ja yhteydet sulkeutuvat |
| Käyttäjä poistetaan käytöstä | Kaikki käyttäjän kirjautumiset poistetaan ja yhteydet sulkeutuvat heti. Käyttäjän ottaminen takaisin käyttöön ei palauta niitä. Julkaisussa 0.1.0 kirjautuminen, jonka aika ei ollut täynnä, toimi jälleen |
| Ohjaussolmu käynnistyy uudelleen | Säilyvät |
| Käytössä oleva ohjaussolmu menetetään | Toinen ohjaussolmu [jatkaa kirjautumista](#miten-sivut-ja-puhelimet-siirtyvät) |

### Kutsulinkit

Kutsulinkissä on 32 satunnaista tavua tekstin `#invite=` jälkeen. Ohjaussolmu säilyttää vain tiivisteen. Linkki toimii kerran, 7 päivän ajan.

### Oikeudet

Oikeus annetaan aina yhteen puun kohtaan:

| Kohta | Tallennettu muodossa | Kattaa |
| --- | --- | --- |
| Koko klusteri | `cluster` | Kaiken |
| Yksi verkkotyyppi | `network:RHA68` | Sen puheryhmät ja radiot |
| Yksi puheryhmä | `talkgroup:ID` | Kyseisen puheryhmän |
| Yksi radio | `radio:ID` | Kyseisen radion |

| Oikeus | Mitä se sallii | Mistä tarkistetaan |
| --- | --- | --- |
| `listen` | Puheryhmän kuuleminen ja sen paneelin näkeminen | Puheryhmästä |
| `talk` | Puheryhmässä puhuminen | Puheryhmästä |
| `channel` | Radion kanavan vaihto | Radiosta tai puheryhmästä, jossa se on |
| `cluster_manager` | Puheryhmät, käyttäjät, kirjautumiset ja tapahtumaloki | Vain klusterista |
| `radio_node_manager` | Radiosolmut, liittämiskoodit, radiot ja niiden liitäntäkortit sekä testilähetykset | Vain klusterista |

Verkkotyypit ovat RHA68, HAM ja TEST. TEST on testiverkkoja varten, ja se pidetään erillään samalla tavalla kuin muutkin.

Jokainen kuuntelun, puheen ja kanavan vaihdon tarkistus vaatii lisäksi, että puheryhmän tai radion verkkotyyppi on valittu käyttäjälle. Käyttäjä, jolla ei ole HAM-tyyppiä, ei kuule HAM-puheryhmää, vaikka hänellä olisi oikeus koko klusteriin.

**Poistettu yhdestä puheryhmästä.** Klusterin pääkäyttäjä voi poistaa käyttäjän yksittäisestä puheryhmästä. Vain siihen puheryhmään tai siinä olevaan radioon annetut oikeudet poistuvat. Jos käyttäjällä on siihen vielä oikeus koko klusterin tai verkkotyypin kautta, puheryhmä lisätään myös käyttäjän luetteloon `notIn`. Luettelo ohittaa kaikki oikeudet, joten käyttäjä säilyttää kaikki muut puheryhmät ja saa uudet kuten ennenkin. **Muuta oikeuksia** ei tyhjennä luetteloa: käyttäjä pääsee takaisin, kun pääkäyttäjä valitsee **Palauta** tai antaa oikeuden juuri siihen puheryhmään.

Hallintasivu tarjoaa kolme valmista yhdistelmää koko klusteriin tai yhteen puheryhmään:

| Rooli | Oikeudet |
| --- | --- |
| Kuuntelija | `listen` |
| Operaattori | `listen`, `talk` |
| Päivystäjä | `listen`, `talk`, `channel` |

Yhteen puheryhmään rajattu päivystäjä voi vaihtaa siinä olevien radioiden kanavia. Julkaisussa 0.1.0 tämä ei toiminut: tällainen päivystäjä ei voinut vaihtaa mitään kanavaa.

**Muuta oikeuksia** voi myös jättää olemassa olevan käyttäjän ilman puheryhmiä.

Klusterin pääkäyttäjä voi muuttaa näitä oikeuksia myöhemmin, myös omiaan. Hallintaoikeuksia ei voi muuttaa; ne on vain annettu perustajalle.

Kaikki tarkistukset tehdään ohjaussolmussa. Sivu piilottaa sen, mitä käyttäjä ei saa tehdä, mutta vain mukavuuden vuoksi.

### Verkkosivujen suojaus

- Muutoksia tekevät pyynnöt hylätään, jos ne tulevat toiselta sivustolta, samoin jatkuva yhteys.
- Tiukka sisällön suojauskäytäntö (content security policy) sallii vain sivun omat skriptit, eikä mikään muu sivusto voi upottaa sivua kehykseen.
- Sijainti ja kamera on estetty sivulta. Mikrofoni on sallittu.
- Selaimia käsketään käyttämään tässä osoitteessa vain HTTPS:ää vuoden ajan.
- Pyynnön sisältö saa olla enintään 64 kt, ja sen on saavuttava 10 sekunnissa.
- Yhdestä verkosta voi olla 200 yhteyttä verkkosivujen porttiin ja 200 radiosolmujen porttiin. Kumpikin portti ottaa yhteensä 2 000 yhteyttä. Sen yli yhdistämään pääsevät vain verkot, joita kirjautunut käyttäjä tai hyväksytty radiosolmu on käyttänyt. Luotettuja välityspalvelimia ei rajoiteta.
- Kentät, joita ohjaussolmu ei tunne, hylätään.
- Otsaketta `X-Forwarded-For` uskotaan vain verkoista, jotka ovat asetuksessa `LFM_TRUSTED_PROXIES`.

## Useita ohjaussolmuja

Klusterissa voi olla useita ohjaussolmuja. **Yksi niistä on pääohjaussolmu, ja vain se muuttaa asetuksia.** Muut kopioivat sen muutoslokin ja välittävät liikennettä. Jos niiden välinen yhteys katkeaa, kumpikin puoli jatkaa yksin niillä käyttäjillä ja radioilla, jotka se tavoittaa.

| | Pääohjaussolmu | Muut |
| --- | --- | --- |
| Kirjautuminen, kuuntelu, puhuminen, kanavan vaihto | Kyllä | Kyllä |
| Radiosolmut ottavat yhteyden | Kyllä | Kyllä |
| Käyttäjät, oikeudet, puheryhmät, radiot ja pääsyavaimet | Voi muuttaa | Voi katsoa |
| Käyttäjän poistaminen käytöstä | Kyllä, kaikkialla | Kyllä, kyseisessä ohjaussolmussa heti ja kaikkialla, kun pääohjaussolmu saa tiedon. Klusterin pääkäyttäjää ei voi poistaa käytöstä näin |
| Kirjautumisen lopettaminen | Kyllä, kaikkialla | Kyllä, kaikkialla |

### Ohjaussolmun lisääminen

1. Klusterin pääkäyttäjä, jolla on pääsyavain, tekee liittymiskoodin **Hallinta**-sivun kohdassa **Ohjaussolmut**. Koodissa on `lfmj1.` ja sen jälkeen pääohjaussolmun osoite, sen CA-varmenteen SHA-256-tiiviste, tunniste ja päättymisaika. Se toimii 1 tunnin ja yhdelle ohjaussolmulle.
2. Koodi liitetään uuden ohjaussolmun käyttöönottosivulle. Uusi solmu ottaa yhteyden pääohjaussolmun osoitteeseen `/v1/cluster/join`, tarkistaa CA:n tiivisteen ennen tunnisteen lähettämistä ja osoittaa, että sillä on oman CA:nsa avain.
3. Kumpikin sivu näyttää uuden ohjaussolmun CA:n sormenjäljen: 5 ryhmää, joissa on 4 kirjainta ja numeroa. Pääkäyttäjä vertaa niitä.
4. Pääkäyttäjä hyväksyy pääsyavaimella. Sen allekirjoitus kattaa uuden ohjaussolmun nimen, CA:n ja osoitteet, joten kukaan ei voi muuttaa niitä myöhemmin, ei myöskään se, jolla on vain pääkäyttäjän avoin sivu.
5. Uusi ohjaussolmu saa koko muutoslokin ja tarkistaa jokaisen sen allekirjoituksen. Sitten se avaa porttinsa.

Uusi ohjaussolmu tarvitsee oman nimen (`LFM_NAME`), oman asetuksen `LFM_DOMAINS` ja asetukseen `LFM_NODE_HOST` osoitteen, jonka muut ohjaussolmut ja kaikki radiosolmut tavoittavat. **Näitä ei voi muuttaa jälkeenpäin.** Toiseen osoitteeseen siirtynyt ohjaussolmu on poistettava ja liitettävä uudelleen tyhjällä datakansiolla ja uudella nimellä.

**Se saa kaiken, mitä muutoslokissa on**, myös salasanojen tiivisteet ja todennussovellusten avaimet. Suojaa jokainen ohjaussolmu yhtä hyvin kuin ensimmäinen.

### Ohjaussolmujen välinen yhteys

Jokainen muu ohjaussolmu pitää yhden WebSocketin auki pääohjaussolmuun osoitteessa `/v1/cluster/link` radiosolmujen portissa (TCP 8444). Kumpikin pää näyttää oman CA:nsa varmenteen, ja TLS 1.3 salaa kaiken. Pääroolin siirron jälkeen suunta vaihtuu, joten **TCP 8444:n on oltava auki jokaiseen ohjaussolmuun**. Yhteydessä kulkevat:

- muutoslokin uudet merkinnät
- kunkin puheryhmän puhevuoron haltija 200 ms:n välein ja numero, joka toisen puolen on toistettava
- puhe samoina Opus-paketteina, jotka tulivat puhujalta
- yhteydessä olevat päätteet, radiot ja radiosolmut sekä pyynnöt vaihtaa kanavaa
- lopetetut kirjautumiset ja estetyt käyttäjät

**Vastaanottava ohjaussolmu tarkistaa kaiken uudelleen omasta kopiostaan asetuksista:** että käyttäjä on olemassa, saa puhua kyseiseen puheryhmään ja että hänellä on sen verkkotyyppi, tai että radio kuuluu siihen. Ohjaussolmu ei voi itse ilmoittaa, että sen viesti on sallittu.

**Kuka puhuu.** Pääohjaussolmu päättää. Toisessa ohjaussolmussa puhuja aloittaa heti odottamatta sitä, ja hänet pysäytetään, jos pääohjaussolmu vastaa puhevuoron olevan jollakulla muulla. Kun kaksi aloittaa yhtä aikaa, häviäjä katkaistaan suunnilleen siinä ajassa, jonka viesti kulkee sinne ja takaisin.

**Kun yhteys katkeaa tai jumiutuu**, sitä pitkin tullut puheenvuoro päättyy toisella puolella, kun uusin viesti on yli 0,8 sekuntia vanha. Sen puolen radiot vapauttavat PTT:n. Kun yhteys on ollut hiljaa 5 sekuntia, se suljetaan, ja sitä yritetään uudelleen 1–10 sekunnin välein. Yhteydet kulkevat TCP:llä, joten ohjaussolmujen välillä kadonneet paketit viivästyttävät puhetta.

Radion lähettimen kytkee aina se ohjaussolmu, johon sen radiosolmu on yhteydessä, eikä mikään muu. **Katkon aikana vain radiosolmun kanssa samalla puolella olevat käyttäjät kuulevat radion ja puhuvat sen kautta.**

### Jos pääohjaussolmu menetetään

Liikenne jatkuu ilman sitä, mutta mitään ei voi muuttaa. Kun se on poissa lopullisesti tai pidempään kuin voit odottaa, klusterin pääkäyttäjä kirjautuu pääsyavaimella toiseen ohjaussolmuun ja valitsee **Tee tästä pääohjaussolmu**. Siihen tarvitaan kaksi palautusavaimen osaa. Selain yhdistää ne ja allekirjoittaa siirron, eikä itse avainta lähetetä.

- Muutos saa suuremman numeron (kauden) kuin mikään aiempi siirto. Jokainen ohjaussolmu tarkistaa allekirjoituksen itse.
- Uusi pääohjaussolmu ilmoittaa siitä muille osoitteessa `/v1/cluster/takeover` ja yrittää uudelleen 30 sekunnin välein, kunnes ne seuraavat sitä.
- **Jos vanha palaa, se seuraa uutta.** Vain siinä tehdyt muutokset menetetään, ja sen tapahtumaloki kertoo, kuinka monta niitä oli.
- Jos pääohjaussolmuun palautetaan vanha varmuuskopio, se saa uudemmat muutokset takaisin toiselta ohjaussolmulta.

Poistettu ohjaussolmu sulkee yhteytensä, kun se saa tiedon poistosta, ja muut torjuvat sen. Siihen asti se voi edelleen palvella ihmisiä, jotka ottavat siihen yhteyden.

### Miten sivut ja puhelimet siirtyvät

Verkkosivun ja sovelluksen saamassa tilassa on kaikkien ohjaussolmujen luettelo. Se tulee yhteydellä, jolla ne ovat kirjautuneina, joten se on yhtä luotettava kuin kyseinen ohjaussolmu. Ne käyttävät yhtä ohjaussolmua kerrallaan.

1. Kun ohjaussolmuja on useita, pääte saa myös jatkoluvan (pass), uuden 10 minuutin välein. Ohjaussolmu allekirjoittaa sen. Siinä ovat käyttäjä ja kirjautuminen, ja se toimii 24 tuntia.
2. Kahden peräkkäisen epäonnistumisen jälkeen pääte siirtyy luettelon seuraavaan ohjaussolmuun ja aloittaa viimeisen jälkeen alusta.
3. Se lähettää siellä jatkoluvan pyynnöllä `POST /api/pass`. Ohjaussolmu tarkistaa allekirjoituksen, sen, että kirjautumista ei ole lopetettu, ja sen, että käyttäjä saa edelleen kirjautua samalla salasanalla. Vastauksena on yhden yhteyden lippu (ticket), joka toimii 30 sekuntia.

- **Puheenvuoro ei koskaan siirry.** Se päättyy yhteyden mukana, ja käyttäjän on painettava uudelleen.
- **Sivu** pysyy auki, mutta hallinta on piilossa, kun se käyttää toista ohjaussolmua. Se palaa vasta, kun se ladataan uudelleen tai toinen vikaantuu. Kun ohjaussolmu lisätään, avoin sivu pyytää lataamaan itsensä uudelleen, koska selain sallii sille yhteydet vain niihin ohjaussolmuihin, jotka se tunsi avattaessa.
- **Sivu, joka avataan ohjaussolmun ollessa poissa,** ei voi tulla siitä. Service worker näyttää sivun, jolla on linkit muihin. Se toimii vain selaimessa, jossa sivua on käytetty aiemmin.
- **Sovellus** säilyttää luettelon ja jatkoluvan kirjautumisen kanssa salattuina. Se aloittaa siitä ohjaussolmusta, johon käyttäjä kirjautui. Vain se voi lopettaa kirjautumisen: jos muut hylkäävät vanhan jatkoluvan, sovellus kertoo siitä ja yrittää edelleen ensimmäistä.

### Miten radiosolmut siirtyvät

Ohjaussolmu lähettää luettelon jokaiselle radiosolmulle, joka tallentaa sen tiedostoon `node.json`. Kahden peräkkäisen epäonnistumisen jälkeen solmu siirtyy seuraavaan ohjaussolmuun kaikkien radioidensa kanssa yhtä aikaa. Se vapauttaa ensin PTT:n, joten radiolla ei koskaan ole kahta ohjaussolmua, jotka kertovat sille, mitä lähettää. Se pysyy uudessa, kunnes sekin vikaantuu. ESP32-S3:lla toimiva radiosolmu ei vielä siirry.

### Klusterin päivittäminen

Päivitä ensin muut ohjaussolmut ja viimeiseksi pääohjaussolmu. Ohjaussolmu, joka ei tunne uutta muutoslajia, lopettaa kopioinnin ja kertoo siitä hallintasivullaan. Kunnes se päivitetään, sillä ei ole yhteyttä muihin, ja se toimii [kuten katkon aikana](#ohjaussolmujen-välinen-yhteys).

## Jatkuva yhteys

Selain tai puhelin avaa kirjautumisen jälkeen WebSocketin osoitteeseen `/ws`. Siinä kulkee JSON-viestejä. Ääni kulkee sen rinnalla WebRTC:llä. Täydellinen viestiluettelo on [asiakasrajapinnan kuvauksessa](../client-interface.md).

1. Ohjaussolmu lähettää käyttäjän koko tilan: ohjaussolmun nimen ja version, puheryhmät, radiot, päätteet ja tiedon puhujasta.
2. Se lähettää WebRTC-tarjouksen, jossa on yksi äänen osa mikrofonille ja yksi kullekin puheryhmälle, jota käyttäjä saa kuunnella.
3. Pääte vastaa. Ääniyhteys muodostetaan sen jälkeen suoraan UDP-porttiin 8443 ilman STUN- tai TURN-palvelinta.
4. Siitä lähtien ohjaussolmu lähettää merkin 200 ms:n välein ja uuden tilan aina, kun jokin muuttuu.

Kumpikin pää luovuttaa, jos viestiä ei tule 5 sekuntiin. Pääte yhdistää sitten itse uudelleen.

**Muuttuneet käyttöoikeudet tarkoittavat uutta yhteyttä.** Äänen osat on kiinnitetty yhteyden alkaessa. Jos muuttuvat puheryhmät, joita käyttäjä saa kuunnella tai joissa hän saa puhua, tai hänen RHA68-tunnuksensa tai radioamatöörikutsunsa, ohjaussolmu sulkee yhteyden ja pääte palaa sekunnin tai parin kuluttua. Jos käyttäjä on menettänyt puheryhmän tai oikeuden puhua jossakin, tämä tapahtuu heti. Muuten ohjaussolmu odottaa, kunnes kukaan ei puhu missään käyttäjän puheryhmässä. Julkaisussa 0.1.0 se ei odottanut, joten puheryhmän lisääminen saattoi katkaista puheenvuoron.

**Poistettu puheryhmä** päättää ensin puheenvuoronsa, jottei kukaan jatka puhumista siihen. Sitten sen käyttäjät yhdistävät uudelleen ilman sitä. Uusi nimi näkyy heti eikä katkaise puheenvuoroa.

**Ei puhetta, ennen kuin käyttäjä valitsee uudelleen.** Käyttäjä, joka menettää yhdistettynä olleen puheryhmän, kuulee edelleen muut, mutta sivu ja sovellus poistavat puhepainikkeen käytöstä, kunnes käyttäjä valitsee puheryhmän. Muuten seuraava painallus menisi ihmisille, joita käyttäjä ei valinnut. Sivu tekee näin myös silloin, kun käyttäjä menettää vain oikeuden puhua siellä tai yhden monesta yhdistetystä puheryhmästä. Tieto säilyy, vaikka sivu ladataan tai sovellus käynnistetään uudelleen. Ohjaussolmu ei voi tarkistaa tätä, joten jokaisen asiakasohjelman on tehtävä se itse. Julkaisuun 0.14.0 asti molemmat yhdistivät itse ensimmäisen jäljellä olevan puheryhmän.

**Päätteet.** Jokainen yhteys on puheryhmäpaneeleissa yksi päivystyspääte. Sijainti tai tehtävä on käyttäjän kirjoittamaa tekstiä. Se lyhennetään 40 merkkiin, pidetään vain muistissa eikä kirjoiteta koskaan lokeihin. LFMconnect ei lue laitteen sijaintia.

## Puhuminen

![Mitä tapahtuu, kun käyttäjä puhuu radion kautta](images/talking.png)

*Yksi puheenvuoro painikkeen painamisesta PTT:n vapautumiseen.*

### Kuka saa puhevuoron

Jokaisessa puheryhmässä on yksi puhevuoro, ja vain sen haltija kuuluu. Käyttäjät menevät radioiden ja papukaijan edelle.

| Kenellä puhevuoro on | Käyttäjä painaa painiketta | Radio vastaanottaa puhetta |
| --- | --- | --- |
| Ei kellään | Saa puhevuoron | Saa puhevuoron |
| Käyttäjällä | Hylätään: joku muu puhuu | Ei kuulu ennen kuin puhevuoro on vapaa |
| Radiolla | Ottaa puhevuoron heti | Ei kuulu ennen kuin puhevuoro on vapaa |
| Papukaijalla | Ottaa puhevuoron heti | Ei kuulu ennen kuin puhevuoro on vapaa |

- Käyttäjä ottaa puhevuoron pyynnöllä. Radio ottaa sen lähettämällä ääntä, koska se lähettää vain kohinasalvan ollessa auki.
- Ääni menee kaikille muille jäsenille, ei koskaan takaisin puhujalle. Kaikki muut puheryhmän radiot lähettävät sen.
- Kun käyttäjä ottaa puhevuoron radiolta, radio alkaa lähettää, vaikka joku voi yhä puhua sen kanavalla.
- Sama käyttäjä kahdella laitteella lasketaan kahdeksi jäseneksi.

### Puhuminen useaan puheryhmään

Päivystäjä voi yhdistää sivulla useita puheryhmiä ja puhua niihin kaikkiin yhdellä painalluksella, myös silloin, kun niiden verkkotyypit ovat eri. Tämä vaatii oikeuden puhua jokaisessa niistä eikä mitään muuta oikeutta. Se tuli julkaisussa 0.1.3. Android-sovellus puhuu yhteen puheryhmään kerrallaan.

- **Tämä ei ole ristikytkentä.** Ohjaussolmu kopioi päivystäjän mikrofonin äänen jokaiseen valittuun puheryhmään. Puheryhmästä tuleva ääni menee edelleen vain kyseisen puheryhmän jäsenille. Päivystäjä kuulee ne kaikki, mutta ne eivät kuule toisiaan.
- **Jokaisessa puheryhmässä on oma puheenvuoronsa**, jolla on oma numero, elonmerkkien tarkistus ja aikarajat. Jos yksi on varattu, puhe menee muihin, ja sivu näyttää, mikä ei saa sitä. Varattu ei liity mukaan myöhemmin, vaikka se vapautuisi. Jos yksi puheenvuoro katkeaa, muut jatkuvat.
- **Sivu ei toista mitään, kun käyttäjä puhuu useaan puheryhmään**, jottei mikrofoni välitä kaiuttimen ääntä toiseen verkkoon. Kun käyttäjä puhuu vain yhteen, muut kuuluvat edelleen. Ohjaussolmu ei voi tarkistaa tätä hiljaisuutta, joten jokaisen asiakasohjelman on huolehdittava siitä.
- **Sivun uudelleenlatauksen jälkeen** vain yksi puheryhmä on yhdistetty, jotta kukaan ei puhu vahingossa useaan.

### Puheaikaraja

Jumiin jäänyt painike tai unohtunut mikrofoni ei saa tukkia kanavaa, joten jokaisella puheenvuorolla on aikaraja. Ohjaussolmu valvoo sitä, tekipä sivu tai sovellus mitä tahansa.

- **Missä se asetetaan.** Jokaisella puheryhmällä on raja, 1 minuutti, ellei klusterin pääkäyttäjä muuta sitä. Radiosolmujen ylläpitäjä voi antaa radiolle oman rajan. Sivu tarjoaa vaihtoehtoja 15 sekunnista 3 minuuttiin.
- **Pienin voittaa:** puheryhmän raja, sen kaikkien radioiden rajat ja parhaillaan yhteydessä olevien radiosolmujen lähetysaikarajat. Puhe useaan puheryhmään saa niiden kaikkien pienimmän rajan, myös silloin, kun jokin niistä on varattu, jotta koko puheenvuoro päättyy kerralla.
- **Käyttäjän puheenvuoro** päättyy rajaan. Muutettu raja on voimassa seuraavasta puheenvuorosta. Sivu ja sovellus näyttävät jäljellä olevan ajan ja antavat äänimerkin 10 sekuntia ennen loppua tai, jos raja on alle 30 sekuntia, kun siitä on jäljellä kolmannes.
- **Radio, joka vastaanottaa** tauotta rajaa pidempään, mykistetään: sen ääntä eivät saa päivystäjät eivätkä muut radiot, ja puheryhmä on vapaa muille. Paneeli näyttää, että radion puheaika ylittyi, kunnes radion kanava vapautuu eli siitä ei ole tullut ääntä 0,3 sekuntiin. Aika lasketaan siitä, kun radio alkoi vastaanottaa, myös silloin, kun puhevuoro on jollakin muulla. Mykistys tehdään ohjaussolmussa, joten radiosolmu lähettää ääntä edelleen.
- **Myös radiosolmu saa radion oman rajan**, ja sen lähetysaikaraja pysäyttää lähettimen viimeistään 2 sekuntia sen jälkeen. Raja voi lyhentää tätä ajastinta, ei koskaan pidentää. Rajan muuttaminen käynnistää radion uudelleen, mikä päättää lähetyksen.

### Papukaija

TEST-puheryhmässä voi olla yksi papukaija, joka on osa ohjaussolmua (`internal/control/parrot.go`). Se pitää viimeisimmän puheenvuoron paketit muistissa, odottaa puoli sekuntia puheen loputtua ja lähettää ne jokaiselle jäsenelle omana puheenvuoronaan. Sitten se unohtaa ne. Mitään ei kirjoiteta levylle. Se näkyy päivystyspäätteiden joukossa papukaijana.

- Se ei koskaan keskeytä ketään. Radiot eivät voi keskeyttää sitä, koska radio voi kuulla papukaijan radiotieltä. Käyttäjät voivat.
- Jos joku ottaa puhevuoron tai alkaa puhua ennen vastausta, vanha puheenvuoro hylätään.
- Alle 0,3 sekunnin puheenvuorot ohitetaan, ja pitkästä toistetaan vain ensimmäiset 30 sekuntia.
- Se ei koskaan vastaa itselleen. Jotta kaksi papukaijaa ei vastaisi toisilleen radiotien yli, se ohittaa radion, joka alkaa puhua 1 sekunnin sisällä sen oman puheen jälkeen. Viiden peräkkäisen radion puheenvuoron jälkeen se lakkaa vastaamasta radioille, kunnes käyttäjä puhuu tai viimeisestä vastatusta on kulunut 10 minuuttia.
- Jokainen puheryhmän radio lähettää sen, mitä papukaija sanoo. Siksi se sallitaan vain TEST-puheryhmissä.

### Elonmerkit

Mikään ei lähetä yhden ”päälle”-viestin varassa. Lähetys jatkuu vain niin kauan kuin tuoreita elonmerkkejä saapuu reitin molemmilla puoliskoilla.

- **Selaimesta tai puhelimesta ohjaussolmuun.** Ohjaussolmu lähettää numeroidun merkin 200 ms:n välein, ja pääte palauttaa sen heti. Myös puhepyynnössä on oltava merkki. Yli 0,8 sekuntia vanhoja merkkejä ei lasketa. Jos tuoretta ei tule takaisin 0,7 sekuntiin, puheenvuoro päättyy.
- **Ohjaussolmusta radiosolmuun.** Tässä merkit tekee radiosolmu. Jokainen ohjaussolmun vastaus toistaa uusimman merkin ja kertoo lähetettävän lähetysjakson. Radiosolmu kytkee lähettimen vain merkillä, jonka se on lähettänyt alle 0,8 sekuntia sitten.

Se pää, jota on suojattava, tekee merkit ja mittaa niiden iän omalla kellollaan. Kellojen ei tarvitse olla samassa ajassa, eikä viivästynyt tai nauhoitettu liikenne voi kytkeä lähetintä. Vapautus pätee aina, olipa se miten vanha tahansa.

### Mikä päättää lähetyksen

| Mitä tapahtuu | Mikä päättää puheenvuoron | Kuinka nopeasti |
| --- | --- | --- |
| Käyttäjä vapauttaa painikkeen | Pääte lähettää vapautuksen 120 ms:n loppuhännän jälkeen | Heti hännän jälkeen |
| Selain tai puhelin pysähtyy tai sen yhteys katkeaa | Ohjaussolmu ei saa elonmerkkejä | Noin 0,7 s viimeisestä |
| Puhelinsovelluksen näyttö jumiutuu | Sovelluksen ydin ei saa vahvistusta painikkeesta | 1 s |
| Sivu piilotetaan tai menettää kohdistuksen painikkeen ollessa painettuna | Sivu vapauttaa | Hännän jälkeen |
| Ohjaussolmu pysähtyy tai sen yhteys radiosolmuun katkeaa | Radiosolmu ei saa tuoreita vastauksia | Enintään noin 0,8 s |
| Radiosolmu menettää yhteytensä ja huomaa sen | Radiosolmu vapauttaa PTT:n | Heti |
| Liitäntäkortti lakkaa antamasta ääntä | Radiosolmu vapauttaa PTT:n, jos kortti vielä tottelee | 0,8 s |
| Liitäntäkortti irrotetaan | Kortti menettää virtansa. Virraton RIM-Lite vetää silti radion PTT-linjaa osittain alas, joten [sen kaapeliin](../first-radio-test.md) tarvitaan diodi. Radiosolmu ei päästä tätä puheenvuoroa enää lähetykseen, vaikka kortti palaisi | Heti |
| Käyttäjä puhuu liian kauan | Ohjaussolmu | [Puheaikaraja](#puheaikaraja), 1 minuutti, ellei sitä ole muutettu |
| Radio vastaanottaa liian kauan | Ohjaussolmu mykistää sen, kunnes sen kanava vapautuu | Sama raja |
| Radio lähettää liian kauan | Radiosolmun lähetysaikaraja | 2 minuuttia, ellei sitä ole muutettu |
| Radio lähettää liian suuren osan ajasta | Radiosolmu | 20 minuuttia, josta vähennetään aika ilman lähetystä |
| Radion signaali katoaa | Ohjaussolmu ei saa siitä ääntä | 0,3 s |
| Käyttäjä poistetaan käytöstä, menettää oikeuden puhua tai kirjautuminen lopetetaan | Ohjaussolmu sulkee yhteyden | Heti |

Kun radiosolmun ajastin katkaisee puheenvuoron, se päättyy koko puheryhmässä.

Lähetysaikaraja suojaa lähetintä ylikuumenemiselta, joten sen aika juoksee edelleen, jos puhuja vaihtuu ilman, että PTT vapautuu välillä. Katkaisun jälkeen sama lähetysjakso ei voi enää koskaan kytkeä lähetintä, ei edes radion asetusten muuttuessa.

Viallinen tai kaapattu ohjaussolmu voisi silti aloittaa uuden lähetysjakson jokaisen katkaisun jälkeen. Siksi radiosolmu laskee julkaisusta 0.13.0 alkaen myös kaiken lähetysajan yhteen. Jokainen minuutti ilman lähetystä vähentää laskurista yhden minuutin nollaan asti, eikä tavallinen liikenne pääse lähellekään rajaa. Kun laskuri on 20 minuutissa, solmu katkaisee lähetyksen eikä kytke lähetintä, ennen kuin laskuri on laskenut 19 minuuttiin. Sinä aikana kukaan ei voi puhua radion kautta, mutta radio vastaanottaa edelleen.

Radion, jonka oma puheenvuoro on katkaistu, on oltava hiljaa 0,3 sekuntia ennen kuin se voi saada puhevuoron uudelleen. Muuten jumiin jäänyt kohinasalpa kytkisi muiden radioiden lähettimet heti takaisin.

**Kun radiosolmun ohjelma itse vikaantuu.** USB-liitäntäkortti pitää PTT-lähtönsä ennallaan, kun ohjelma pysähtyy, joten jonkin ohjelman ulkopuolisen on vapautettava se:

| Mikä vikaantuu | Mikä vapauttaa PTT:n | Kuinka nopeasti, mitattuna virtuaalikoneessa |
| --- | --- | --- |
| Ohjelma kaatuu tai tapetaan | systemd ajaa komennon `lfm-node -release` (`ExecStopPost`) | Noin 0,1 s |
| Koko ohjelma jumiutuu | Ohjelma ei enää ilmoittaudu systemd:lle, joka tappaa sen ja vapauttaa sitten PTT:n (`WatchdogSec`) | Noin 5 s |
| Vain kortti jumiutuu, eikä PTT:tä voi vapauttaa | Ohjelma huomaa sen 2 sekunnin kuluttua ja lakkaa tahallaan ilmoittautumasta. Sitten käy samoin | 6–7 s. Laskettu koodista, ei mitattu |
| Koko tietokone jumiutuu | Laitetason vahtikoira käynnistää tietokoneen uudelleen, jos sellainen on | Enintään noin 30 s ja uudelleenkäynnistys |
| Mikä tahansa näistä, kun kortissa on oma puuttuvan pulssin ilmaisin | Kortti itse | RIM-Lite V2:lla noin 1,1 s, laskettu sen piirustuksesta. Ei vielä mitattu |

Oikealla radiopaikalla on luotettava viimeiseen riviin, koska se ei tarvitse ohjelmistoa. RIM-Litessä on tällainen ilmaisin, joka seuraa piirin USB-liikenteen merkkivaloa. Kortin juotossilta SJ1 kytkee sen suljettuna pois päältä. Emme ole vielä nähneet ilmaisimen toimivan, joten testaa se ennen kuin jätät radion ilman valvontaa: katso [Ensimmäinen koe oikealla radiolla](../first-radio-test.md).

### Verkkotyypit pysyvät erillään

Puheryhmällä on pysyvästi yksi verkkotyyppi. Se tarkistetaan neljässä kohdassa: kun radio lisätään, kun oikeudet tarkistetaan, kun jäsen liittyy jakajaan, ja vielä jokaisesta äänipaketista jokaiselle jäsenelle.

## Äänen reitti

Kaikki ääni on Opusta 48 kHz:n näytetaajuudella 20 ms:n paketteina. Ohjaussolmu ei koskaan pura sitä. Se vain välittää paketteja, joten se käyttää vähän suoritinaikaa eikä heikennä laatua.

| Vaihe | Selaimesta radioon | Radiosta selaimeen |
| --- | --- | --- |
| 1 | Selaimen kaiunpoisto, kohinanvaimennus ja automaattinen taso | Radioajuri antaa 20 ms:n kehyksiä |
| 2 | Käyttäjän mikrofonitaso | Radiosolmu hylkää ne kohinasalvan ollessa kiinni |
| 3 | Selain koodaa Opuksen | Radiosolmu koodaa Opuksen, mono, 32 kbit/s, viritetty puheelle |
| 4 | WebRTC ohjaussolmuun | UDP ohjaussolmuun tai WebSocket |
| 5 | Jakaja kopioi paketin jokaiselle jäsenelle | Jakaja kopioi paketin jokaiselle jäsenelle |
| 6 | UDP radiosolmuun tai WebSocket | WebRTC selaimeen |
| 7 | Radiosolmu purkaa sen ja antaa sen ajurille | Selain tasaa ajoituksen, purkaa ja toistaa |

- **Salaus.** Selaimen ja puhelimen ääni käyttää SRTP:tä, jonka avaimet sovitaan DTLS:llä. Radiosolmun ääni salataan UDP:llä ChaCha20-Poly1305:llä, ja WebSocketissa se kulkee TLS:n sisällä. Ohjaussolmu itse käsittelee ääntä salaamattomana, joten siihen on voitava luottaa.
- **Kaistan tarve.** Puheenvuoro vie noin 60 kbit/s, katso [Verkkoliikenne](#verkkoliikenne).
- **Tauot.** Ohjaussolmu, radiosolmut ja sovellus lähettävät ääntä vain jonkun puhuessa. Verkkosivu lähettää välillä hiljaisuutta, ja ohjaussolmu heittää sen pois. Ohjaussolmu antaa pakettien kellon käydä hiljaisuuden yli, jottei selain luule taukoa verkon viiveeksi.
- **Kadonneet paketit radion puolella.** Jokainen UDP-paketti radiosolmuun tai siitä pois sisältää myös kopion 40 ms aiemmasta puheesta. Siksi yksittäinen tai kaksi peräkkäistä kadonnutta pakettia korvautuu. Vastaanottava pää odottaa kopiota enintään 45 ms ja vain, kun jotakin puuttuu. Lopullisesti kadonneen paikkaa Opus-purkaja, enintään 3 pakettia peräkkäin.
- **Ajoitus radion puolella.** Liitäntäkortin ajuri tasaa ajoituksen vain lähetyksen alussa ja katkon jälkeen. Ohjaussolmu pitää hitaalle solmulle odottamassa enintään 50 pakettia (1 sekunti) ja hylkää loput.

## Verkkoliikenne

Puheenvuoro vie noin 60 kbit/s yhteen suuntaan. Se on vähän mille tahansa nykyaikaiselle yhteydelle. Yhteyden tasaisuus on nopeutta tärkeämpää.

### Paljonko kukin yhteys kuljettaa

Luvut on laskettu kokonaisista IP-paketeista, TLS, TCP ja UDP mukaan lukien. Ne on mitattu julkaisulla 0.4.0, paitsi uudempi rivi radiosolmusta UDP:llä. Puhe oli keinotekoista. *Alas* on ohjaussolmusta poispäin ja *ylös* sitä kohti.

| Yhteys | Vapaana, alas / ylös | Kun käyttäjä tai radio kuulee puhetta | Kun käyttäjä tai radio puhuu |
| --- | --- | --- | --- |
| Radiosolmu, 1 radio, UDP | 5 / 6 kbit/s | 102 / 13 kbit/s | 5 / 95 kbit/s |
| Radiosolmu, 1 radio, ilman UDP:tä | 7 / 8 kbit/s | 71 / 17 kbit/s | 15 / 73 kbit/s |
| Radiosolmu, 4 radiota, ilman UDP:tä | 27 / 27 kbit/s | 91 / 35 kbit/s | 35 / 92 kbit/s |
| Android-sovellus, 1 puheryhmä | 7 / 5 kbit/s | 62 / 5 kbit/s | 8 / 60 kbit/s |
| Verkkosivu, 1 puheryhmä | 13 / 45 kbit/s | 68 / 45 kbit/s | 14 / 61 kbit/s |

Radiosolmun kohdalla keskimmäinen sarake on lähettävä radio ja viimeinen vastaanottava radio.

- **Mistä liikenne tulee.** Opus vie 32 kbit/s. Loput on 50 pienen paketin pakkaamista sekunnissa. Kun kukaan ei puhu, jäljelle jäävät lähinnä elonmerkit, viisi sekunnissa kumpaankin suuntaan jokaista radiota ja päätettä kohti.
- **Verkkosivu lähettää koko ajan.** Sen mikrofoniraita on hiljainen, kun kukaan ei puhu, mutta selain lähettää silti noin 40 kbit/s hiljaisuutta. Sovellus ei lähetä ääntä ollessaan hiljaa.
- **Kadonnutta puhetta korvaavat kopiot** lisäävät radiosolmun UDP-puheenvuoroon noin 30 kbit/s.
- **Useita puheenvuoroja yhtä aikaa.** Jokainen puheryhmä, jossa puhutaan, lisää kuuntelijalle noin 55 kbit/s:n virran. Jokainen lisäradio solmussa lisää noin 6 kbit/s kumpaankin suuntaan. Yhdeksän puheryhmää lisää kasvatti sovelluksen lähetystä 6 kbit/s.
- **Ohjaussolmu** kuljettaa kaikkien yhteyksien summan. Se lähettää yhden virran jokaiselle kuuntelijalle: 20 kuuntelijalla yksi puheenvuoro vie lähetystä vähän yli 1 Mbit/s.
- **Sivun avaaminen** lataa ohjaussolmusta noin 0,13 Mt.
- **Radiosolmun päivitys** on suurin siirto: julkaisussa 0.4.0 se oli PC:lle 188 Mt ja Raspberry Pi:lle 96 Mt. Nopeudella 500 kt/s eli 4 Mbit/s se kestää vähintään noin 6 tai 3 minuuttia. Solmut lataavat yksi kerrallaan. Lataus ei odota hiljaista hetkeä, joten se voi häiritä puhetta hitaalla yhteydellä.

Datan määrä 30 päivän kuukaudessa, laskettu mittauksista, molemmat suunnat yhteensä:

| Yhteys | Vapaana kuukauden | Jokainen puhetunti lisää |
| --- | --- | --- |
| Radiosolmu, 1 radio, UDP | 3–4 Gt | 0,05 Gt |
| Radiosolmu, 1 radio, ilman UDP:tä | 5 Gt | 0,03 Gt |
| Android-sovellus | 4 Gt | 0,03 Gt |
| Verkkosivu, auki koko ajan | 19 Gt | Enintään 0,03 Gt |

### Satelliittiyhteydellä, kuten Starlinkillä

**Lyhyesti:** Starlinkissä on nopeutta reilusti enemmän kuin tarvitaan. Kuuntelu toimii hyvin, ja sovelluksella puhuminen toimii enimmäkseen. Radiosolmu toimii hyvin, kun sen ääni kulkee UDP:llä: puhe ei katkea, ja lähetin pysyy päällä. Tämä on testattu vain simuloidulla yhteydellä, ei koskaan oikealla Starlinkillä. Kokeile sitä siellä ennen kuin teet siitä tärkeän radiosolmun ainoan yhteyden.

**Mitä Starlinkistä on julkaistu**

| Ominaisuus | Julkaistu arvo | Mitä se merkitsee tässä |
| --- | --- | --- |
| Viive edestakaisin | Mediaani 45 ms erään ohjelman käyttäjillä [1]. Oulusta 85 ms Helsinkiin ja 55 ms Frankfurtiin, kiinteässä verkossa 15 ja 33 ms, vuonna 2024 [2] | Selvästi rajojen sisällä; rajat ovat 700–800 ms |
| Kadonneet paketit | Noin 1,4 %, enimmäkseen antennin vaihtaessa satelliittia [3] | Suurin ongelma, katso testi |
| Satelliitin vaihdot | Verkko järjestetään uudelleen 15 sekunnin välein [4]. Vaihto voi lisätä hetkeksi 80–100 ms [3] | Suurin ongelma, katso testi |
| Lähetysnopeus | Mediaani yli 19,9 Mbit/s Oulussa vuonna 2024 [2] | Yli 200-kertainen siihen nähden, mitä yksi puheenvuoro tarvitsee |
| Osoite | Yhteinen muiden kanssa (CGNAT). Ulkopuolelta ei voi yhdistää sisään. Yritysliittymissä voi olla julkinen osoite [5] | Radiosolmut, sivut ja puhelimet yhdistävät vain ulospäin, joten ne eivät tarvitse mitään. **Ohjaussolmu ei voi olla sen takana** ilman julkista osoitetta |

**Mitä testi näytti.** Ohjaussolmun ja toisen pään välissä oleva ohjelma viivytti ja hukkasi paketteja. Kussakin tapauksessa oli neljä tai kuusi 50 sekunnin puheenvuoroa kumpaankin suuntaan. Viive oli edestakaisin noin 48 ms, ja joka 15. sekunti puolen sekunnin ajan 90 ms pidempi kumpaankin suuntaan. Julkaistut luvut eivät kerro, miten häviöt jakautuvat ajassa, joten testissä oli kaksi samansuuruista lajia, yhteensä vähän yli 1 %:

| | Häviöt tasaisesti | Häviöt pääosin satelliitin vaihdoissa |
| --- | --- | --- |
| Sovellus, kuuntelu | Ei katkoja | Ei katkoja |
| Sovellus, puhuminen | 4 puheenvuoroa 4:stä onnistui | 5 puheenvuoroa 6:sta onnistui, 1 katkesi |
| Radiosolmu ilman UDP:tä, lähetys | PTT putosi kerran 4 puheenvuorossa | PTT putosi 16 kertaa 6 puheenvuorossa, enintään 0,13 sekunniksi |
| Radiosolmu ilman UDP:tä, lähetyksestä puuttuva puhe | Noin 0,5 % | Noin 2 % |
| Radiosolmu ilman UDP:tä, vastaanotto | 1 puheenvuoro 4:stä katkesi kahtia | 5 puheenvuoroa 6:sta katkesi osiin |

Kun viive oli sama mutta häviöitä ei ollut, radiosolmulle ei käynyt mitään tästä. Pidemmällä viiveellä (92 ms) ja 1 %:n tasaisilla häviöillä 1 puheenvuoro 4:stä katkesi sovelluksesta, eikä radiosolmun PTT pudonnut. Paljon huonommalla yhteydellä (110 ms, 4 % hukassa) sovelluksella kuuntelu toimi yhä, mutta vain 3 puheenvuoroa 4:stä alkoi ja ne kaikki katkesivat, ja radiosolmun PTT putosi 37 kertaa 6 puheenvuorossa. Verkkosivu ei ollut mukana testissä. Sen ääni käyttää UDP:tä ja elonmerkit TCP:tä, kuten sovelluksessa.

**Radiosolmu UDP:llä** testattiin myöhemmin samanlaisilla yhteyksillä, Linux-reitittimen ja NATin takana. Kussakin tapauksessa oli 50 sekunnin puheenvuoroja kumpaankin suuntaan:

| Yhteys | Lähetys: montako kertaa PTT putosi | Lyhyet tauot lähetetyssä puheessa, puheenvuoroa kohti | Vastaanotto: osiin katkenneet puheenvuorot |
| --- | --- | --- | --- |
| Ei häviöitä | 0 kertaa 3 puheenvuorossa | Ei yhtään | 0 / 3 |
| Häviöt tasaisesti | 0 kertaa 3 puheenvuorossa | Yhteensä noin 0,1 s | 0 / 3 |
| Häviöt pääosin satelliitin vaihdoissa | 0 kertaa 6 puheenvuorossa | Yhteensä noin 0,2 s | 0 / 6 |
| Sama, ja reititin vaihtaa solmun porttia 10 sekunnin välein | 0 kertaa 3 puheenvuorossa | Yhteensä noin 0,2 s | 0 / 3 |
| Paljon huonompi, 110 ms ja 4 % hukassa | 1 kerran 3 puheenvuorossa | Yhteensä noin 0,2 s | 0 / 3 |

Rinnalla uudelleen testattu vanhempi versio pudotti PTT:n 4 kertaa 3 puheenvuorossa satelliitin vaihdoissa, siinä oli 0,5–1 sekunti taukoja jokaisessa puheenvuorossa, ja kaikki 3 vastaanotettua puheenvuoroa katkesivat. UDP:llä jäljelle jäävät tauot johtuvat satelliitin vaihdon pidemmästä viiveestä, eivät kadonneista paketeista.

**Miksi UDP on tärkeä.** Kun paketti katoaa, TCP pidättää kaikki myöhemmät, kunnes se on lähetetty uudelleen, niin elonmerkit kuin puheenkin. Jos elonmerkit myöhästyvät yli 0,8 sekuntia, turvasääntö vapauttaa PTT:n, ja seuraava kytkee lähettimen taas päälle. UDP:llä puuttuu vain kadonnut paketti, ja myöhemmässä paketissa oleva kopio korvaa sen. Sovelluksen ääni käyttää UDP:tä mutta sen elonmerkit TCP:tä, joten riittävän pitkä viive katkaisee sen puheenvuoron. Rajat ovat osa suojausta päälle jäävää lähetintä vastaan, joten niiden pidentäminen ei ole oikea lääke.

**Kun yhteys pysähtyy hetkeksi** kesken puheen (kutakin tapausta kokeiltiin kerran tai kahdesti, viive noin 48 ms ja radiosolmu UDP:llä):

| Katko | Radiosolmu | Sovellus |
| --- | --- | --- |
| 0,3 s | PTT pysyy päällä lähetettäessä. Vastaanotettu puheenvuoro katkeaa kahtia | Kuuntelu jatkuu. Sovelluksesta tuleva puheenvuoro katkeaa |
| 0,6 s | PTT pysyy päällä lähetettäessä. Vastaanotettu puheenvuoro katkeaa kahtia | Puheenvuoro päättyy noin 0,5 sekunnin kuluttua. Käyttäjän on painettava uudelleen |
| 1–3 s | PTT vapautuu noin 0,7 sekunnin kuluttua ja palaa 0,4 sekunnissa yhteyden palattua. Vastaanotettu puheenvuoro jatkuu 0,5 sekunnissa | Sama kuin 0,6 sekunnin katkossa |
| 6 s tai enemmän | Yhteys suljetaan ja muodostetaan uudelleen. Se kesti 1–1,5 s 6 sekunnin katkon jälkeen ja voi kestää 15 s tai enemmän pitkän jälkeen | Yhteys suljetaan ja muodostetaan uudelleen. Se kesti noin 1 s, mutta 40 sekunnin katkon jälkeen 17 s tai enemmän, koska sovellus odottaa pidempään yritysten välillä |

Jokaisessa vähintään 1 sekunnin katkossa lähetin vapautui, kuten pitääkin.

**Mikä vielä auttaisi:** sivun ja sovelluksen elonmerkit WebRTC:llä. Sitä ei ole vielä olemassa.

Lähteet, luettu 22.12.2026:

1. Speedify, [Starlink updates December 2026](https://speedify.com/blog/satellite-internet/starlink-december-2026/). Yhteysohjelmiston valmistaja, omien käyttäjiensä tiedoista.
2. VTT, Maanpuolustuskorkeakoulu ja Oulun yliopisto, [Starlink in Northern Europe](https://arxiv.org/html/2502.15552v1). Mitattu touko- ja kesäkuussa 2024.
3. APNIC Labs, [Starlink-esitys LACNICissa, toukokuu 2025](https://labs.apnic.net/presentations/store/2025-05-07-starlink-lacnic.pdf).
4. Fries ja muut, [Looking at Stars, IMC 2026](https://www.nitindermohan.com/documents/2026/pubs/imc26-looking-stars.pdf).
5. NATChecker, [Starlink port forwarding](https://natchecker.com/blog/starlink-port-forwarding), joka viittaa Starlinkin omiin tukisivuihin.

## Radiosolmun sisällä

### Liittäminen

![Miten uusi radiosolmu liittyy](images/enrolment.png)

*Radiosolmu liittyy koodilla, joka toimii kerran.*

Liittämiskoodi on `lfm1.` ja sen perässä base64url-tekstiä. Siinä on JSON-muodossa ohjaussolmun osoite (`a`), klusterin CA-varmenteen SHA-256 (`c`), solmun ID (`r`), 32 satunnaisen tavun tunniste (`t`) ja päättymisaika (`e`). Se on salainen, kunnes se on käytetty.

- Solmu tarkistaa CA:n tiivisteen **ennen** kuin se lähettää tunnisteen, joten koodia ei voi antaa huijarille.
- Yksityinen avain luodaan solmussa, eikä se koskaan poistu sieltä.
- Ohjaussolmu muistaa solmun julkisen avaimen tiivisteen. Se, eikä vain varmenne, ratkaisee, hyväksytäänkö solmu.
- **Vaihda solmu** tekee uuden koodin ja poistaa vanhan avaimen tiivisteen. Vanha solmu katkaistaan heti, ja sen varmenne on hyödytön.
- Koodissa oleva osoite tulee asetuksesta `LFM_NODE_HOST` ja tallentuu solmuun. Jos muutat asetusta myöhemmin, nykyiset solmut käyttävät yhä vanhaa osoitetta, ja ne on liitettävä uudelleen.
- Yhdessä ohjaussolmussa liitetty solmu kelpaa niille kaikille, koska jokainen tarkistaa sen avaimen tiivisteen.

### Tiedostot

| Tiedosto | Sisältö |
| --- | --- |
| `/var/lib/lfmconnect/node.json` | Osoite, solmun ID, yksityinen avain, varmenne, klusterin CA sekä kaikkien ohjaussolmujen osoitteet ja CA:t |
| `/var/lib/lfmconnect/cards-in-use.json` | Liitäntäkortit, joiden lähetin voi olla kytkettynä. Lukijana `lfm-node -release` ja käynnistys |
| `/var/lib/lfmconnect/channels.json` | Kunkin radion viimeksi valittu kanava, radion ID:n mukaan |
| `/etc/lfmconnect/node.env` | Asetukset |
| `/etc/lfmconnect/enrol.txt` | Uusi liittämiskoodi. Siirretään ja poistetaan, kun palvelu käynnistyy |
| `/boot/firmware/lfmconnect-enrol.txt` | Sama, kun Raspberry Pi:n muistikortti on valmisteltu toisella tietokoneella |

### Yhteydet ohjaussolmuun

Kaikki yhteydet ottaa solmu. Se avaa yhden WebSocketin osoitteeseen `/v1/setup` ja kutakin radiotaan kohti yhden osoitteeseen `/v1/node?radio=ID`, kaikki varmenteellaan. Ohjaussolmu hyväksyy vain radiot, jotka kuuluvat kyseiselle solmulle. Ilman `radio`-parametria radiolla on sama ID kuin solmulla. Näin yhdistävät solmut julkaisuun 0.2.0 asti, ja ne toimivat edelleen.

**Asetusyhteydessä** kulkee ohjaussolmulta tuleva radioiden luettelo, jossa on kunkin kortti ja asetukset. Luettelo korvaa aina koko aiemman luettelon: siitä puuttuva radio pysähtyy, ja radio, jonka asetukset muuttuivat, käynnistyy uudelleen. PTT vapautetaan ensin. Jos ohjaussolmu katoaa, radiot säilyttävät asetuksensa mutta eivät voi lähettää. Toiseen suuntaan kulkevat solmun versio ja malli, sen kortit ja kunkin radion lukemat 2 sekunnin välein tai 5 kertaa sekunnissa, kun ylläpitäjä katsoo niitä. Solmu lähettää myös raportin, kun ylläpitäjä pyytää sitä. Asetuksia ei tallenneta solmuun.

**Radioyhteyksissä** kulkevat puhe ja lähetys. Kussakin on WebSocket ja sen rinnalla [UDP-reitti](#puhe-ja-elonmerkit-udpllä). Jos yhteys katkeaa, solmu yrittää uudelleen noin 1 sekunnin kuluttua ja kaksinkertaistaa sitten odotuksen 15 sekuntiin asti. Odotusta vaihdellaan satunnaisesti, jotta monta solmua ei palaa samalla hetkellä.

| Radiosolmusta | Merkitys |
| --- | --- |
| `hello` | Versio ja se, mihin radioliitäntä pystyy. Lähetetään ensin |
| `tick` | Numeroitu merkki, 200 ms:n välein |
| `status` | Vastaanottaa, lähettää, liitäntä paikallaan, kanava. Lähetetään jokaisesta muutoksesta ja sekunnin välein |
| `timeout` | Lähetysjakso, jonka lähetysaikaraja katkaisi |

| Ohjaussolmusta | Merkitys |
| --- | --- |
| `beat` | Uusin merkki ja lähetettävä lähetysjakso (0 vapauttaa) |
| `setChannel` | Kanava, jolle vaihdetaan |
| `media` | UDP-portti, ID ja kaksi avainta. Lähetetään kerran solmulle, jonka `hello` kertoo sen osaavan UDP:n |

Radiosolmu toistaa äänen vain, jos se kuuluu lähetysjaksoon, jota se on lähettämässä.

Kanavan vaihto hylätään radion lähettäessä sekä ohjaussolmussa että radiosolmussa. Sivu näyttää uuden kanavan vasta, kun radiosolmu ilmoittaa sen.

#### Puhe ja elonmerkit UDP:llä

TCP pidättää kaiken kadonneen paketin jälkeisen, kunnes paketti on lähetetty uudelleen. Puheelle ja elonmerkeille se on pahempaa kuin itse häviö, joten ne käyttävät UDP:tä aina, kun se toimii. Koodi on tiedostoissa `internal/link/udp.go`, `internal/node/media.go` ja `internal/control/media.go`.

- **Portti.** Radiosolmut käyttävät samaa UDP-porttia 8443 kuin selaimet ja puhelimet, joten palomuuriin ei tarvita uutta aukkoa. Jokaisen paketin ensimmäinen tavu on 12, jota WebRTC ei koskaan käytä, ja se erottaa ne toisistaan. Solmu lähettää samaan IP-osoitteeseen, johon sen WebSocket menee.
- **Avaimet.** Ohjaussolmu luo jokaiselle yhteydelle kaksi satunnaista avainta, yhden kumpaankin suuntaan, ja lähettää ne WebSocketissa. Siinä TLS on jo osoittanut kummallekin päälle, kuka toinen on. Jokainen paketti salataan ja varmistetaan ChaCha20-Poly1305:llä, ja siinä on laskuri. Väärät, muutetut ja toistetut paketit heitetään pois.
- **Sisältö.** Kaikissa ohjaussolmun paketeissa on uusin merkki, lähetettävä lähetysjakso ja numero, joten **jokainen puhepaketti on myös elonmerkki**. Kun radio lähettää, solmu lähettää merkin 100 ms:n välein. PTT putoaa siis vain, jos mitään ei pääse läpi noin 0,8 sekuntiin. Avaintimen säännöt ovat samat kuin ennenkin.
- **Järjestys.** Vastauksia tulee yhä myös WebSocketissa, ja ne voivat jäädä jälkeen. Jokaisessa vastauksessa on numero, ja avainnin ohittaa sellaisen, joka on vanhempi kuin uusin sen näkemä. Myöhästynyt ”vapauta” ennen puheenvuoroa ei siis voi keskeyttää sitä.
- **Varareitti.** Jokainen paketti kertoo, kuuleeko sen lähettäjä toista päätä. Jos kumpaankaan suuntaan ei ole tullut mitään 1 sekuntiin, puhe siirtyy WebSocketiin ja palaa UDP:lle heti, kun se taas toimii. Kun UDP ei toimi, solmu kokeilee sitä kahdesti sekunnissa ja uudesta portista 10 sekunnin välein. Hallintasivulla lukee silloin **Yhdistetty ilman UDP:tä**.
- **WebSocket pysyy auki.** Siinä kulkee kaikki muu ja myös elonmerkkejä: yksi sekunnissa, kun UDP toimii eikä kukaan puhu, muuten viisi. Jos se katkeaa, UDP-reitti päättyy ja PTT vapautetaan. UDP:n toimiessa WebSocket saa olla hiljaa 15 sekuntia 5:n sijaan, koska TCP tarvitsee enemmän aikaa toipuakseen katkosta.
- **Vanhemmat versiot.** Solmuissa ja ohjaussolmuissa julkaisuun 0.7.2 asti ei ole UDP-reittiä, ja ne käyttävät vain WebSocketia. Siinä äänessä on 8 tavua lähetysjakson numeroa ja sitten Opus-paketti.

#### NATin takana

Radiosolmu voi olla kotireitittimen, mobiiliyhteyden tai palveluntarjoajan yhteisen osoitteen (CGNAT) takana. Siellä ei tarvitse asettaa mitään eikä ohjata portteja.

- **Solmu aloittaa kaiken.** Se lähettää ensimmäisen UDP-paketin, joka avaa paluureitin reitittimen läpi. Ohjaussolmu vastaa osoitteeseen, josta paketti tuli. Se ei käytä solmun itse kertomaa osoitetta.
- **Reitti pysyy auki,** koska paketteja kulkee kumpaankin suuntaan vähintään kahdesti sekunnissa silloinkin, kun kukaan ei puhu. Reitittimet sulkevat reitin tavallisesti vasta vähintään 30 sekunnin hiljaisuuden jälkeen.
- **Osoite saa muuttua** kesken puheen. Ohjaussolmu seuraa uusinta aitoa pakettia, ja lokiin tulee `a radio node's UDP address changed`.
- **Jos verkko estää UDP:n,** kaikki kulkee TCP-portin 8444 kautta kuten vanhemmissa julkaisuissa.
- **Ohjaussolmu** on se, johon muut yhdistävät. Se tarvitsee julkisen osoitteen tai ohjatut portit ja asetuksen `LFM_PUBLIC_IP`.

### Radion tiedot ja kanavat

Radiosolmujen ylläpitäjä kirjaa, mikä kukin radio on ja miten se on ohjelmoitu: hallintasivun **Tiedot**. Kentät, tarkistukset ja vaihtoehdot ovat tiedostossa `internal/radio/details.go`.

| Kuuluu | Tiedot |
| --- | --- |
| Radiolle | Tyyppi, miten sen kanavan voi vaihtaa (käsin, kanavalinjoilla tai datakomennoilla) ja nykyinen kanava, jos kortti ei voi kertoa sitä |
| Jokaiselle kanavalle, enintään 128 | Numero, virallinen nimi, taktinen nimi, vastaanotto- ja lähetystaajuus, vastaanoton ja lähetyksen CTCSS-ääni, modulaatio, lähetysteho |

- **Mikään tässä ei ohjelmoi radiota.** Ohjaussolmu säilyttää tiedot eikä lähetä niitä radiosolmuun. Niiden muuttaminen ei käynnistä radiota uudelleen eikä katkaise sen yhteyttä.
- **Ne eivät koskaan ratkaise, minne ääni menee.** Sen ratkaisevat vain puheryhmä ja sen verkkotyyppi. Kahta radiota, joilla on sama taajuus, ei yhdistetä toisiinsa.
- **Nimet.** Virallinen nimi, kuten RHA CH12, on sama kaikkialla, missä kanavaa käytetään. Taktinen nimi, kuten SAR OPS 1, on valinnainen ja kuuluu yhdelle radiolle, joten samalla kanavalla voi olla eri taktisia nimiä eri radiosolmuissa. Sivu näyttää molemmat: SAR OPS 1 (RHA CH12).
- **Mikä kanava on käytössä.** Jos kortti voi valita useasta kanavasta, käytössä on se, jonka radiosolmu ilmoittaa. Muuten se on se, jonka ylläpitäjä on asettanut kohtaan **Radio on nyt kanavalla**. Jos joku kääntää radion kanavanvalitsinta, sivu ei huomaa sitä.
- **Vain kuunteluun tarkoitetulla kanavalla** ei ole lähetystaajuutta. Kun radio on sillä, ohjaussolmu lähettää vastaukset ilman lähetysjaksoa, joten radiosolmu ei kytke lähetintä. Testilähetykset hylätään. Sama pätee, kun usean kanavan radio ei ole vielä ilmoittanut, millä kanavalla se on. Tämä edellyttää, että tiedot ovat oikein.
- **Kanavan vaihto.** Kun radiolla on kanavaluettelo, siitä puuttuva kanava hylätään. Ilman luetteloa voi valita minkä tahansa kortin kanavan, kuten ennenkin.
- **RHA68-kanavat** voi lisätä 26 kanavan luettelosta, joka on otettu Traficomin määräyksen 15 AW/2026 M kohdasta 11.3. Sitä tarjotaan vain radioille, joiden verkkotyyppi on RHA68. Määräys rajoittaa säteilytehoa (ERP), joka riippuu myös antennista, joten sivu jättää lähetystehon tyhjäksi.

Päivystäjät näkevät käytössä olevan kanavan numeron, molemmat nimet ja taajuudet mutta eivät sen ääniä, modulaatiota tai tehoa.

### Avainnin

Avainnin (`internal/node/keyer.go`) on ainoa koodi, joka kytkee lähettimen, eikä mikään viesti, asetus tai ajuri voi ohittaa sen neljää sääntöä: lähetä vain, kun tuoreita vastauksia saapuu, vain, kun liitäntäkortti antaa ääntä, ei koskaan pidempään kuin lähetysaikaraja sallii eikä yhteensä yli 20 minuuttia, kuten [yllä kerrotaan](#mikä-päättää-lähetyksen). Jokaisella radiolla on oma avaintimensa. Se tarkistaa säännöt 20 ms:n välein. Jos PTT-linja on päällä, vaikka ei pitäisi lähettää, se vapauttaa linjan uudelleen.

Jos radio ei voi vastaanottaa lähettäessään, sen kohinasalpaa ei myöskään huomioida 150 ms:iin PTT:n vapautumisen jälkeen, koska kohinasalpa voi avautua hetkeksi radion vaihtaessa suuntaa.

### Useita radioita yhdessä solmussa

`internal/node/manager.go` ajaa ohjaussolmun luettelemia radioita. Jokaisella radiolla on oma kortti, yhteys, avainnin ja lähetysaikaraja, joten viallinen tai puuttuva kortti ei häiritse muita. Uudet asetukset käynnistävät radion uudelleen uudella avaintimella, mutta hallinta säilyttää jokaiselle kortille lähetysajan laskurin ja katkaistun lähetysjakson. Poikkeus on kortti, joka jumiutuu, kun sen radio voi olla lähetyksellä. Silloin koko ohjelma pysäytetään, mikä vapauttaa PTT:n kaikista korteista, ja se käynnistyy uudelleen 5 sekunnin kuluttua.

Kaksi radiota ei voi koskaan käyttää samaa korttia. Sekä ohjaussolmu että solmu estävät sen. Jos solmu ei voi kirjoittaa tiedostoa `cards-in-use.json`, se ei käynnistä uutta radiota.

### Liitäntäkortit

Radioliitännässä on kolme kerrosta, jotta uusi kortti tarvitsee mahdollisimman vähän uutta koodia:

| Kerros | Tehtävä | Missä |
| --- | --- | --- |
| Yhteinen kerros | Turvasäännöt, kohinasalpa, ääni, näytettävät tasot, uudelleenyhdistys, raportti. Sama kaikille korteille | `internal/node` |
| Ajuri | Yksi korttiperhe: löytää kortit, kuljettaa ääntä, asettaa PTT:n, lukee kohinasalvan. Tarjoaa rajapinnan `Port` | `internal/radio/cmedia` C-Median piireille, `internal/radio/sim.go` |
| Profiili | Yksi korttimalli: mikä ajuri ja mikä linja tekee mitäkin | `internal/radio/settings.go` |

| Profiili | Kortti | Tilanne |
| --- | --- | --- |
| `rim-lite` | Repeater Builder RIM-Lite, V2 | Testattu vain simuloidulla USB-kortilla |
| `rim-maxtrac` | Repeater Builder RIM-Maxtrac, jonka nimi piirustuksessa on RIM-Max v2. Se voi [vaihtaa kanavaa](#kanavan-vaihtaminen-rim-maxtrac-kortilla) | Testattu vain simuloidulla USB-kortilla |
| `cm119-allstar` | Muut kortit, joissa on C-Median CM108- tai CM119-piiri ja tavallinen AllStarLink-kytkentä | Testattu vain simuloidulla USB-kortilla |
| `simulated` | Ohjelmallinen radio, jossa on 7 kanavaa. Se voi puhua itsestään ja toistaa lähetetyn | Testejä varten |

**Kortin löytäminen.** Solmu etsii C-Median USB-valmistajanumeroa `0d8c`. Kortti, jolla on oma sarjanumero, tunnetaan siitä, ja sen voi siirtää toiseen USB-porttiin. Muut kortit ja kortit, joilla on sama sarjanumero, tunnetaan USB-portistaan. Jos siirrät tällaisen kortin toiseen porttiin, radio ilmoittaa kortin puuttuvan, kunnes ylläpitäjä valitsee sen uudelleen. Puuttuvaa tai kadonnutta korttia etsitään sekunnin välein, ja radio toimii taas, kun kortti palaa.

**C-Media-ajuri** keskustelee suoraan Linuxin omien ääni- ja HID-ajurien kanssa ilman äänikirjastoa. Se käyttää 48 kHz:n ääntä 20 ms:n kehyksinä.

- **PTT** on piirin lähtö GPIO 3, päällä ylätilassa. Se vapautetaan, kun kortti avataan ja kun se suljetaan.
- **Kohinasalpa (COS)** on piirin äänenvoimakkuutta pienentävä tulo ja ääni (CTCSS) sitä suurentava tulo. Ajuri lukee ne 40 ms:n välein. Tavallisesti alatila tarkoittaa, että radio vastaanottaa. Asetuksella tämän voi kääntää kohinasalvalle. CTCSS-tulo luetaan, mutta sitä ei vielä käytetä.
- **Vastaanotettu ääni** tulee mikrofonitulosta. **Lähetettävä ääni** lähtee vasemmasta kanavasta, ja oikea on hiljaa. Kortin oma reitti mikrofonista kaiuttimeen on mykistetty.
- **Kaiutinvirta on käynnissä koko ajan**, lähetysten välillä hiljaisena. Jos ohjelma jumiutuu, Linux pysäyttää virran 0,1 sekunnissa. Silloin USB-liikenne loppuu, ja juuri sitä RIM-Liten puuttuvan pulssin ilmaisin odottaa.
- **Lähetyksen alussa** ajuri kerää 3 kehystä ennen toistoa, jottei pieniä verkon viiveitä kuule. Ääni lähtee kortista 130–140 ms PTT:n jälkeen. Lopussa vielä odottava ääni hylätään, koska PTT on jo vapautettu.
- **Kanava** asetetaan piirin muilla lähdöillä, jos kortissa on kanavalinjat. Profiilissa on kunkin kanavan lähdöt. Radio ei voi vaihtaa kanavaa lähettäessään, eikä sitä voi kytkeä lähettämään 0,3 sekuntiin vaihdon jälkeen, jottei se lähetä väärällä kanavalla. Jos kortti ei hyväksy vaihtoa, ajuri avaa kortin uudelleen ja asettaa aiemman kanavan.

**Kanava säilyy.** Solmu kirjoittaa kunkin radion kanavan tiedostoon `channels.json`. Radio palaa kanavalle, kun kortti palaa, kun radion asetukset muuttuvat ja kun solmu käynnistyy uudelleen. Radio, jonka kanavaa ei ole koskaan vaihdettu, aloittaa kanavalta 1. Radio ei kerro, millä kanavalla se on, joten sivuilla näkyy pyydetty kanava.

**Tasot.** Vastaanotto- ja lähetystaso, 0–100 %, säätävät kortin omia äänenvoimakkuuksia. Uusi radio alkaa arvoista 50 % ja 10 %. Hallintasivu näyttää vastaanotetun äänen, olipa kohinasalpa auki tai ei. **Testilähetys** on 5 sekunnin 1 kHz:n ääni puolella täydestä tasosta. Se käyttää samoja elonmerkkejä ja samaa avainninta kuin puhe, hylätään radion ollessa käytössä, päättyy, jos joku puhuu, ja kirjataan tapahtumalokiin.

**Raportti.** Hallintasivun **Tallenna raportti** antaa tekstitiedoston solmusta, sen korteista ja viimeisimmistä tapahtumista. Siinä ei ole nimiä, osoitteita, sarjanumeroita eikä avaimia, joten sen voi lähettää auttajalle.

### Kanavan vaihtaminen RIM-Maxtrac-kortilla

RIM-Maxtrac kiinnitetään ilman kaapelia monien Motorolan ajoneuvoradioiden lisälaiteliittimeen. LFMconnect käyttää sillä enintään **4 kanavaa**. **Mitään tästä ei ole kokeiltu oikealla kortilla tai radiolla.** Kytkentä on Repeater Builderin piirustuksesta RB_RIM_Max_v2, joka on päivätty 29.3.2023.

Kaksi nastaa valitsee kanavan, ja yksi kertoo kohinasalvan tilan. Radion ohjelmoija asettaa ne radion ohjelmointiohjelmalla (CPS):

| Radion nasta | Asetus radiossa | Kortissa |
| --- | --- | --- |
| 3 | Ulkoinen PTT, aktiivisena alhaalla | GPIO 3 |
| 8 | Channel Select 1, aktiivisena alhaalla | GPIO 6 |
| 12 | Lähtö, joka kertoo kanavan olevan varattu tai kantoaallon havaituksi, aktiivisena alhaalla | Äänenvoimakkuutta pienentävä tulo |
| 14 | Channel Select 2, aktiivisena alhaalla | GPIO 7 |

Piirustuksen omissa huomautuksissa kanavalinjoilla on toiset numerot ja kohinasalpa on aktiivisena ylhäällä. Käytä yllä olevaa taulukkoa tai valitse hallintasivulla kohinasalvan linjan asennoksi **ylhäällä**.

Myös kortin CTCSS-tulo on nastassa 8, joten LFMconnect ei käytä sitä tämän kortin kanssa.

Alas vedetyt nastat muodostavat binääriluvun:

| Kanava | Nasta 8 | Nasta 14 |
| --- | --- | --- |
| 1 | Alhaalla | Auki |
| 2 | Auki | Alhaalla |
| 3 | Alhaalla | Alhaalla |
| 4 | Auki | Auki |

**Jätä radion oma kanavanvalitsin kanavalle 4.** Kun molemmat nastat ovat auki, radio on etupaneelista valitulla kanavalla. Jos joku kääntää valitsinta, LFMconnectin kanava 4 on sen jälkeen se kanava, eikä sivu voi tietää sitä. Älä luota radion kanavaan myöskään silloin, kun solmun ohjelma on pysäytetty tai kortissa ei ole virtaa.

Tämä koodaus on [kuvattu Motorola GM300:lle](https://repeater-builder.com/motorola/maxtrac/remote-channel-select.html). Oletamme CM360:n toimivan samoin, mutta emme ole varmistaneet, että sen ohjelmointiohjelma tarjoaa näille nastoille toiminnon Channel Select. Ennen kuin käytät korttia minkään radion kanssa ensimmäistä kertaa, tarkista nämä keinokuorman kanssa:

- **Kaikki neljä kanavaa** toisella vastaanottimella.
- **Nasta 9.** Kortti yhdistää sen maahan. CM360:ssa se on hätätulo, ja Motorolan ohjeen mukaan sen maadoittaminen käynnistää radion hätätilassa. Poista toiminto käytöstä radion ohjelmoinnissa. Jos se ei ole mahdollista, älä käytä korttia tämän radion kanssa, ennen kuin nasta 9 on irrotettu.
- **PTT ilman USB-virtaa.** Kuten RIM-Lite, virraton kortti vetää nastaa 3 osittain alas, laskelmamme mukaan noin 0,75 volttiin, ja CM360 lähettää alle 0,66 voltissa. Diodille ei ole paikkaa, koska kaapelia ei ole. Mittaa nasta 3 USB-kaapeli irrotettuna, kuten [ensimmäisen kokeen](../first-radio-test.md) kohdassa 10.
- **Juotossilta SJ1.** Tässä kortissa se yhdistää nastat 15 ja 16 vanhempien radioiden sisäistä kaiutinta varten. Piirustuksen mukaan sen on oltava auki CDM-radion kanssa. Se ei liity puuttuvan pulssin ilmaisimeen, joka on aina toiminnassa.

Päivitä kaikki ohjaussolmut ja radiosolmu julkaisuun, jossa on tämä profiili, ennen kuin valitset radiolle tämän tyypin. Vanhemmat ohjelmat hylkäävät sen, eikä ohjaussolmu voi sen jälkeen palata vanhempaan julkaisuun.

### Radiosolmu ESP32-S3:lla

`firmware/esp32-s3` on toisenlainen radiosolmu: C-kielinen ohjelma pienelle ESP32-S3-piirilevylle, joka palvelee yhtä radiota. **Se on prototyyppi työpöytäkokeisiin, eikä sitä ole vielä ajettu oikealla piirilevyllä.** Sen verkko-osuus on testattu Espressifin emulaattorissa simuloidulla radiolla. Osat, kytkentä, asennus ja työpöytäkoe ovat [laiteohjelmiston omalla sivulla](../../../firmware/esp32-s3/README.fi.md).

Ohjaussolmuun ei tarvita muutoksia, ja se näkee tavallisen radiosolmun. Liittäminen, yhteydet, UDP ja tasot toimivat samalla tavalla. Nämä asiat ovat toisin:

- **Avaintimella** (`core/keyer.c`) on samat neljä sääntöä. Testi antaa sille ja Go-kieliselle avaintimelle samat syötteet, ja molempien on toimittava samoin. Lähetysaikaraja on 2 minuuttia, ja se asetetaan laiteohjelmistoa käännettäessä.
- **Työ on jaettu kolmelle tehtävälle.** Äänisilmukka seuraa koodekin äänikelloa. Suojatehtävä soveltaa avaintimen sääntöjä 10 ms:n välein eikä koskaan odota verkkoa tai koodekkia. Yhteystehtävä hoitaa verkon ja puheen koodauksen.
- **PTT on jono pulsseja, ei tasainen jännite.** Ajastinkeskeytys tekee ne ja lopettaa 60 ms sen jälkeen, kun suojatehtävä viimeksi salli ne. Piirin ulkopuolinen suojapiiri pitää radion lähetyksellä vain, kun pulsseja tulee. Jumiutuva tai pysähtyvä ohjelma vapauttaa siis PTT:n, jäipä nasta mihin tilaan tahansa.
- **Aika.** Piirilevyllä ei ole kelloa, joka kävisi ilman virtaa, ja varmenteet tarvitsevat ajan. Se kysyy ajan ohjaussolmulta jokaisella käynnistyksellä ja silloin, kun se yhdistää uudelleen yli päivän jälkeen. Se tarkistaa varmenteen päivämääriä lukuun ottamatta ja ottaa ajan vastauksesta. Se hylkää ajan, joka on yli päivän ennen laiteohjelmiston kääntämistä tai yli päivän ennen aikaa, jonka se viimeksi tallensi. Se tallentaa ajan vasta tavallisen kirjautumisen jälkeen.
- **Tunnistetiedot.** Avain, varmenteet ja ohjaussolmun osoite ovat piirin flash-muistissa, jota ei vielä salata. Avaimen voi lukea varastetusta piirilevystä, joten poista solmu hallintasivulla, jos piirilevy katoaa. Komento `forget` piirilevyn USB-konsolissa poistaa ne.
- **Ääni** käsitellään 16 kHz:n näytetaajuudella.
- **Vielä puuttuu:** päivitykset ohjaussolmun kautta, kanavalinjat ja CTCSS-tulo. Piirilevy päivitetään USB:n kautta. Valitse sille hallintasivulla tyyppi **Muu CM108/CM119-kortti**.

GitHub kääntää laiteohjelmiston jokaisesta muutoksesta. Se ei ole julkaisun tiedostojen joukossa.

## Verkkosivu päivystäjälle

Sivu on tavallista HTML:ää, CSS:ää ja JavaScriptiä ilman kehystä tai ulkopuolista koodia.

| Tiedosto | Tehtävä |
| --- | --- |
| `app.js` | Kirjautuminen, jatkuva yhteys, puhepainikkeet, puheryhmäpaneelit |
| `sound.js` | Mikrofoni, kaiutin, tasot, merkkiäänet ja kokeet |
| `admin.js`, `cluster.js`, `keys.js` | Hallinta, ohjaussolmut ja pääsyavaimet |
| `nodes.js` | Ohjaussolmujen luettelo ja siirtyminen toiseen |
| `sw.js`, `offline.html`, `offline.js` | Sivu, joka näkyy, kun ohjaussolmu ei vastaa |
| `setup.js`, `shamir.js` | Käyttöönotto-ohjelma ja palautusavain |
| `lang.js`, `fi.js` | Kielen valinta ja suomenkieliset tekstit |

- **Mikrofoni on auki, kun sivu kuuntelee**, mutta sen raita on kytketty pois muulloin kuin käyttäjän puhuessa. Selaimet näyttävät sen olevan käytössä koko ajan.
- **Jos mikrofonia ei ole, sivu kertoo syyn** ja tarjoaa uutta yritystä: selain tai tietokone estää mikrofonin käytön, mikrofonia ei ole kytketty tai se ei käynnisty. Puhepainikkeissa lukee silloin **Ei mikrofonia**. Sivu yrittää itse uudelleen, kun selain ilmoittaa käyttäjän antaneen luvan tai kun jokin laite kytketään.
- **Yksi raita koko istunnon ajan.** Mikrofoni kulkee tasonsäädön kautta yhteen pysyvään raitaan, joten kuulokkeet voi vaihtaa ilman uutta yhteyttä.
- **Sivu ei koskaan näytä puheenvuoroa ennen kuin ohjaussolmu on vahvistanut sen.** Lupaääni kuuluu silloin.
- **Se vapauttaa itsestään**, kun ikkuna menettää kohdistuksen painikkeen ollessa painettuna, sivu piilotetaan, mikrofoni katoaa tai merkkiä ei ole tullut 1,5 sekuntiin.
- **Katkaisun jälkeen** käyttäjän on vapautettava painike ja painettava uudelleen.
- **Lukittuva puhepainike** on selainkohtainen valinta, joka on aluksi pois. Yksi painallus aloittaa puheen ja seuraava lopettaa. Kaikki turvasäännöt pysyvät ennallaan: sivu vastaa edelleen merkkeihin, ja puheaikaraja päättää puheenvuoron. Lukittu puheenvuoro jatkuu, kun käyttäjä työskentelee toisessa ikkunassa, mutta päättyy, kun sivu piilotetaan. Katkaisun jälkeen sivu ohittaa painallukset 1 sekunnin ajan, jottei lopettaa aikonut aloita uudelleen.
- **Sen voi asentaa sovellukseksi.** Tiedosto `app.webmanifest` antaa nimen, kuvakkeet ja oman ikkunan. Sivu tulee aina ohjaussolmusta, joten asennettu sovellus ei voi pitää vanhaa kopiota. Service worker säilyttää vain sivun, joka näkyy, kun ohjaussolmu ei vastaa.
- **Ohjaussolmun päivityksen jälkeen** avoin sivu näkee tilassa eri version kuin yhdistäessään ensimmäisen kerran. Silloin se tarjoutuu lataamaan itsensä uudelleen. Se ei tee sitä itsestään, koska ääni pysähtyy, kunnes käyttäjä käynnistää sen uudelleen.
- **Selaimessa säilyvät:** valittu mikrofoni ja kaiutin, tasot, äänenvoimakkuudet, lukittuva puhepainike, viimeksi yksin yhdistetty puheryhmä tai tieto siitä, että käyttäjän on valittava sellainen, sijainti tai tehtävä ja kieli, jos käyttäjä on valinnut sen. Salasana ei säily.

## Android-sovellus

Sovelluksessa on kaksi puoliskoa. Go-kielisessä ytimessä (`phone/`) ovat yhteys, puhumisen säännöt ja äänen purku. Java-puoliskossa ovat näyttö, kaiutin, mikrofoni ja ilmoitukset. iOS-sovellus voisi käyttää samaa ydintä.

- **Taustalla.** Kun käyttäjä on kirjautunut, etualan palvelu ja pysyvä ilmoitus pitävät yhteyden, ja suoritin pidetään hereillä. Kuuntelu jatkuu näytön ollessa sammuksissa. Puhuminen ei.
- **Puhuminen.** Kun painiketta pidetään painettuna, näyttö vahvistaa sen 150 ms:n välein. Jos vahvistus loppuu 1 sekunniksi, ydin päättää puheenvuoron. Mikrofoni on auki vain käyttäjän puhuessa ja 120 ms sen jälkeen.
- **Lukittuva PTT**, jonka nimi kohdassa **Asetukset** on **Lukittuva puhepainike**, on puhelinkohtainen valinta, joka on aluksi pois. Yksi painallus aloittaa puheen ja seuraava lopettaa. Näyttö vahvistaa puheenvuoron edelleen 150 ms:n välein, ja puheaikaraja päättää sen. Se päättyy myös, kun sovellus ei ole enää näytöllä. Puhelin pitää näytön päällä puheenvuoron ajan ja ohittaa painallukset 1 sekunnin ajan katkaisun jälkeen.
- **Aikaa jäljellä.** Puheenvuoron aikana puhepainike näyttää jäljellä olevan ajan. Kun raja päättää puheenvuoron, sovellus kertoo puheajan päättyneen.
- **Kanavat.** Sovellus näyttää kunkin radion kanavan nimet ja taajuudet. Taktinen nimi on ensin, jos kanavalla on sellainen, ja virallinen nimi sen jälkeen. Jos kukaan ei ole kuvannut kanavaa, sovellus näyttää vain sen numeron, tai ei mitään, jos liitäntäkortti ei voi vaihtaa kanavaa.
- **Kaiutin.** Ydin pitää kutakin puheryhmää varten odottamassa 3 pakettia (60 ms) verkon tasaamiseksi ja huonossa verkossa enintään 12 (240 ms). Se paikkaa enintään kaksi peräkkäistä puuttuvaa pakettia ja sekoittaa puheryhmät. Kaiutin on hiljaa käyttäjän puhuessa.
- **Puhelimen kääntäminen.** Vaakasuorassa puhepainike on puheryhmien vieressä eikä niiden alla. Kääntäminen ei luo näyttöä uudelleen, joten lukittu puheenvuoro jatkuu, ja avoin valintaikkuna ja kirjoitettu teksti säilyvät. Kun sormi on puhepainikkeella, näyttö ei käänny, koska se päättäisi puheenvuoron.
- **Äänenvoimakkuus ja mykistys.** Jokaisella puheryhmällä on äänenvoimakkuus ja painike **Mykistä**, ja puhelin muistaa ne. Ydin hylkää paketit puheryhmästä, joka on mykistetty tai jonka äänenvoimakkuus on 0, joten sen puheenvuorot eivät keskeytä muita sovelluksia. Ohjaussolmu lähettää paketit silti.
- **Merkkiäänet.** Niillä on sama korkeus ja pituus kuin verkkosivulla: yksi 880 Hz:n ääni, kun puheenvuoro alkaa, kaksi 660 Hz:n ääntä, kun puheaika on loppumassa, ja kaksi 330 Hz:n ääntä, kun kukaan ei kuule käyttäjää. Puhelin voi niellä äänen alun, kun kaiutin on ollut lepotilassa, joten sovellus toistaa hiljaisuutta painalluksesta alkaen. Ensimmäisen äänen voi kytkeä pois kohdasta **Asetukset**, muita ei. Ne noudattavat puhelimen median äänenvoimakkuutta.
- **Muut sovellukset.** Sovellus pyytää Androidilta äänen käyttöönsä, kun radioliikenne alkaa, joten musiikki keskeytyy. Puhelun aikana radioliikenteen ääni hylätään ja puhuminen estetään.
- **Kirjautuminen.** Salaisuus tallennetaan salattuna (AES-GCM) Androidin avainsäilössä olevalla avaimella, eikä sitä oteta varmuuskopioihin. Sovellus varoittaa 1 päivä ennen 30 päivän kirjautumisen päättymistä tai 1 tunti ennen 12 tunnin kirjautumisen päättymistä.
- **Pääkäyttäjä kirjaa ulos.** Sovellus pysäyttää äänen ja palvelun, unohtaa kirjautumisen ja näyttää ilmoituksen.
- **Varmenteet.** Vain testikoonti voi hyväksyä ohjaussolmun oman testivarmenteen, ja se näyttää ensin sormenjäljen.
- **Uudelleen yhdistäminen** alkaa 1–2 sekunnin kuluttua ja harvenee 15–30 sekuntiin. Kun ohjaussolmuja on useita, sovellus [siirtyy toiseen](#miten-sivut-ja-puhelimet-siirtyvät) kahden epäonnistumisen jälkeen.
- **Tietoja** kirjautumisnäytöllä ja puheryhmien alla näyttää version, tekijänoikeuden, lisenssitiedon, lähdekoodin osoitteen ja kaikkien sovelluksen osien lisenssit.
- **Versio.** Julkaisusta 0.2.0 alkaen sovelluksella on sama versionumero kuin julkaisulla.

## Kielet

Verkkosivu, myös **Hallinta** ja käyttöönotto-ohjelma, sekä Android-sovellus ovat englanniksi ja suomeksi. Julkaisua 0.13.0 vanhemmat ovat vain englanniksi. Kieli noudattaa selaimen tai puhelimen kieltä. Jos se ei ole kumpikaan näistä, kieli on englanti. Kieltä vaihdetaan painikkeella, joka on jokaisella verkkosivulla, sovelluksen kirjautumisnäytössä ja sovelluksen kohdassa **Asetukset**. Valinta säilyy kyseisessä selaimessa tai puhelimessa, ja ääni jatkuu kielen vaihtuessa.

- **Englanti on alkuperäinen kieli.** Koodi, asetukset, lokit, muutosloki, tapahtumaloki tallennettuna, komentoriviohjelmat ja asennusohjelmat ovat vain englanniksi.
- **Verkkosivun** englanninkieliset tekstit ovat koodissa. Tiedostossa `fi.js` on kullekin suomenkielinen teksti. `lang.js` vaihtaa ne paikoilleen.
- **Ohjaussolmu** kirjoittaa viestinsä sisäisesti englanniksi. Kun se vastaa asiakasohjelmalle, `internal/lang` valitsee kielen otsakkeesta `Accept-Language` ja kääntää viestin. Jatkuvalla yhteydellä on oma kielensä, jonka asiakasohjelma voi vaihtaa viestillä `language`. Ihmisten kirjoittamia tekstejä, kuten puheryhmien ja radioiden nimiä, ei koskaan käännetä.
- **Android-sovelluksen** suomenkieliset tekstit ovat tiedostossa `android/app/src/main/res/values-fi/strings.xml`. Go-kielinen ydin käyttää omissa viesteissään samoja `internal/lang`-tekstejä.
- **Puuttuva suomenkielinen teksti** näkyy englanniksi. Testit epäonnistuvat, jos verkkosivun tekstiltä tai ohjaussolmun viestiltä puuttuu suomennos, ja Androidin oma tarkistus tekee saman sovellukselle.
- Käytettävät sanat ovat [suomenkielisessä termiluettelossa](../../finnish-terms.md).

## Asennus: mitä asennetaan

### Ohjaussolmun palvelin

`deploy/control/cloud-init.yaml` tekee uudesta Debian 13 -palvelimesta ohjaussolmun. Se asentaa:

| Osa | Mitä se tekee |
| --- | --- |
| Tili | `lfmadmin`, jolla on SSH-avaimesi eikä salasanaa. Root- ja salasanakirjautuminen on estetty |
| SSH | Tunnelit sallitaan vain osoitteeseen `localhost:8445` käyttöönotto-ohjelmaa varten |
| Palomuuri | nftables hylkää kaiken paitsi yllä luetellut portit, loopbackin, ICMP:n ja vastaukset. SSH on rajattu tiedoston `admin-addresses.nft` osoitteisiin ja 10 uuteen yhteyteen minuutissa |
| Ytimen asetus | Porttia 443 voi käyttää ilman root-oikeuksia |
| Päivitykset | Debianin tietoturvapäivitykset asentuvat itsestään, ja tarvittaessa palvelin käynnistyy uudelleen klo 03.30 palvelimen aikaa |
| Palvelu | `lfm-control` ajaa samannimistä konttia `lfm-control` komennolla `docker compose run` ja käynnistää sen uudelleen 5 sekunnin kuluttua, jos se pysähtyy. Palvelutiedosto kirjoitetaan palvelinta asennettaessa, eikä `lfm-update` muuta sitä |
| Komento | `lfm-update 0.8.0` vaihtaa kyseiseen versioon, katso [alta](#ohjaussolmun-päivitys). Ilman versiota `lfm-update` hakee asetuksessa `LFM_IMAGE` nimetyn version ja käynnistää uudelleen |
| Tunnisteen tarkistus | `lfm-token-check` toimii joka päivä ja kysyy GitHubilta, milloin palvelimen lataustunniste vanhenee, katso [alta](#lataustunniste) |
| Varmuuskopio | `lfm-backup` tallentaa ohjelman, asetukset ja datan, katso [alta](#varmuuskopiot). Se ei ole tiedostossa `cloud-init.yaml`, koska jotkin palveluntarjoajat hyväksyvät vain 16 kt, ja se on asennettava kontista |

Kontissa on vain ohjelma, lisenssit ja julkisten CA-varmenteiden luettelo. Siinä ei ole komentotulkkia. Se toimii käyttäjänä 10001 vain luettavassa tiedostojärjestelmässä ilman Linuxin erityisoikeuksia, ja sillä on enintään 1 Gt muistia ja 200 prosessia. Se käyttää palvelimen verkkoa suoraan, jotta ääni näkee oikeat osoitteet ja käyttöönotto-ohjelma pysyy palvelimen omassa loopback-osoitteessa.

Palomuurin porttinumerot ovat tiedostossa `/etc/nftables.conf`. Jos muutat porttia tiedostossa `control.env`, muuta se myös sinne.

#### Ohjaussolmun päivitys

`sudo lfm-update 0.8.0` toimii palvelimella kontin ulkopuolella. Numeron alussa voi olla `v`, ja myös `latest` käy. Julkaisut versioon 0.8.0 asti eivät huomioi numeroa.

1. Se lataa kontin komennolla `docker pull` osoitteesta, joka on jo asetuksessa `LFM_IMAGE`.
2. Jos tietokanta on olemassa, se ajaa komennon `lfm-backup`. Uudella palvelimella ei ole varmuuskopioitavaa.
3. Se kirjoittaa uuden version asetukseen `LFM_IMAGE` tiedostossa `control.env` ja käynnistää palvelun uudelleen. Jos aiempi vaihe epäonnistuu tai `lfm-backup` löytää vioittuneen varmuuskopion, skripti pysähtyy ennen tätä eikä mitään ole muutettu.
4. Se odottaa enintään noin 40 sekuntia, että sama kontti on ollut käynnissä 10 sekuntia. Jos näin ei käy, se päättyy virheeseen. **Se ei palaa itsestään takaisin**, koska uusi versio on voinut jo muuttaa dataa niin, ettei vanha osaa lukea sitä.

Ilman versiota skripti ei tee varmuuskopiota eikä muuta tiedostoa `control.env`.

#### Lataustunniste

Hanke on ollut julkinen 23.12.2026 alkaen, joten palvelin ei tarvitse GitHub-tunnistetta uusien versioiden hakemiseen. Palvelin, jolle on aiemmin annettu sellainen, käyttää sitä, kunnes `sudo docker logout ghcr.io && sudo lfm-token-check` poistaa sen. Kun tällainen tunniste vanhenee, kaikki toimii edelleen, mutta päivitykset loppuvat. Varoitus toimii näin:

1. `lfm-token-check` toimii palvelimella kontin ulkopuolella: kerran päivässä systemd-ajastimesta ja komennon `lfm-update` lopussa. Se lukee tunnisteen, jonka `docker login` tallensi tiedostoon `/root/.docker/config.json`, ja luopuu sitten root-oikeuksista.
2. Se lähettää pyynnön `GET https://api.github.com/rate_limit` tunnisteella ja lukee otsakkeen `GitHub-Authentication-Token-Expiration`. Tila 401 tarkoittaa, että tunniste on vanhentunut tai poistettu.
3. Se kirjoittaa vain vastauksen tiedostoon `/var/lib/lfmconnect/download-token.json`: `{"expires": ...}`, `{"refused": true}` tai `{}`, jos tunnisteella ei ole päättymispäivää. Jos palvelimella ei ole tunnistetta, se poistaa tiedoston. Jos GitHubiin ei saada yhteyttä, aiempi vastaus säilyy. **Itse tunniste ei koskaan päädy ohjaussolmulle.**
4. Ohjaussolmu lukee tiedoston minuutin välein. Se kirjoittaa varoituksen lokiinsa 7 päivää ennen päivämäärää ja siitä eteenpäin ja lähettää klusterin pääkäyttäjille tilassa kohdan `downloadToken`, jossa on `replace`, jotta sivu näyttää ohjeet. Sen saavat 2 päivää ennen päivämäärää myös kaikki muut, ja heitä pyydetään kertomaan asiasta klusterin pääkäyttäjälle. Verkkosivu näyttää sen puheryhmien yläpuolella ja **Hallinta**-sivulla. Android-sovellus ei näytä sitä.

Palvelimen komennot eivät ole osa konttia, joten `lfm-update` ei uusi niitä. Kontissa uusimmat ovat kansiossa `/server`, ja sen skripti `install` asentaa ne paikalleen, katso `deploy/control/README.md`.

#### Varmuuskopiot

`sudo lfm-backup` toimii palvelimella kontin ulkopuolella. Se tekee yhden varmuuskopion, poistaa vanhimmat niin, että 10 jää jäljelle, ja näyttää kaikkien tilan. `sudo lfm-backup status` näyttää vain tilan. Jokainen varmuuskopio on oma kansionsa polussa `/var/backups/lfmconnect`, ja sen nimessä ovat UTC-aika ja versio. Vain root voi avata sen.

| Tiedosto | Sisältö |
| --- | --- |
| `files.tar.gz` | `/var/lib/lfmconnect`, `/etc/lfmconnect` sekä LFMconnectin palomuuri-, SSH-, ydin-, päivitys- ja systemd-tiedostot ja komennot. Ei GitHub-tunnistetta |
| `image.tar.gz` | Käynnissä oleva kontti komentoa `docker load` varten. Saman version varmuuskopiot jakavat sen kovana linkkinä, joten se vie levytilaa vain kerran |
| `info.json` | Aika, versio, kontin nimi ja ID |
| `SHA256SUMS` | Kolmen tiedoston tarkistussummat |

- **Kopio on yhtenäinen.** Skripti keskeyttää kontin komennolla `docker pause`, kopioi datakansion ja antaa sen jatkaa, mikä kestää noin 0,1 sekuntia. Tietokanta on silloin kuin äkillisen sähkökatkon jälkeen, ja se on rakennettu kestämään sellainen. Jos skripti keskeytetään, se antaa ensin ohjaussolmun jatkaa.
- **Käynnissä oleva ohjelma tallennetaan**, vaikka asetus `LFM_IMAGE` tiedostossa `control.env` nimeäisi jo toisen version. Skripti varoittaa siitä.
- **Vanhat varmuuskopiot poistetaan viimeiseksi**, kun uusi on valmis. Epäonnistunut varmuuskopio ei poista mitään. Ennen aloittamista skripti tarkistaa, että levytilaa jää vähintään 500 Mt.
- **Raportti lukee jokaisen tiedoston uudelleen** ja vertaa sitä tarkistussummaan. Paluuarvo on 1, jos jokin varmuuskopio on vioittunut, jos yhtään ei ole tai jos varmuuskopiota ei voitu tehdä.

### Radiosolmun tietokone

Debian-paketti `lfm-node` asentaa ohjelman, palvelun ja sen asetukset. Se on valmiissa levykuvissa ja toimii Debian 13:ssa ja 64-bittisessä Raspberry Pi OS:ssä. Solmu, johon on asennettu vain paketti, ei päivitä itseään.

- Palvelu toimii omana käyttäjänään `lfm-node`, jolle on lisätty vain ryhmä `audio`. systemd estää sen pääsyn lähes kaikkeen muuhun tietokoneessa.
- Udev-sääntö `70-lfm-node.rules` antaa tälle käyttäjälle C-Media-korttien ohjauslinjat.
- Kun ohjelma on pysähtynyt mistä tahansa syystä, `ExecStopPost` ajaa sen uudelleen valitsimella `-release`. **Älä koskaan poista tätä riviä**, koska juuri se vapauttaa PTT:n kaatumisen jälkeen. systemd myös tappaa ohjelman, jos se ei ole ilmoittautunut 5 sekuntiin.
- Se käynnistyy uudelleen 5 sekuntia pysähtymisen jälkeen niin kauan kuin tarvitaan.
- Jos tietokoneessa on laitetason vahtikoira, systemd käyttää sitä käynnistämään uudelleen tietokoneen, joka on jumissa 30 sekuntia.

**Valmiit levykuvat** ovat tavallinen tapa asentaa solmu. Yksi on USB-tikulle, joka asentaa pienet UEFI-käynnisteiset x86-64-tietokoneet, ja yksi on muistikortti Raspberry Pi 4:lle, 5:lle ja Zero 2 W:lle. Sama levykuva sopii kaikkiin solmuihin, eikä siinä ole minkään verkon koodia, salasanaa tai nimeä.

- Järjestelmä on Debian 13 ja `lfm-node`-paketti vain luettavassa tiedostojärjestelmässä. Raspberry Pi:n levykuva käyttää Raspberry Pi:n omaa ydintä ja laiteohjelmistoa.
- Järjestelmäosioita on kaksi, A ja B, joten uusi versio ei koskaan kirjoitu käynnissä olevan päälle. Säilytettävä on osiolla `/data`: solmun avain kansiossa `/data/node` ja päivitysten tila kansiossa `/data/system`. Loki on vain muistissa.
- Liittämiskoodi otetaan käynnistyksessä asemalta LFMCONNECT tai miltä tahansa USB-tikulta ja poistetaan sieltä.
- Raspberry Pi voi käyttää myös Wi-Fiä. Tiedosto `lfmconnect-wifi.txt` asemalla LFMCONNECT antaa verkon nimen, salasanan ja maan, ja se poistetaan sieltä samalla tavalla. Vain salasanasta tehty avain säilytetään tiedostossa `/data/system/wifi.conf`. `wpa_supplicant` liittyy verkkoon vain WPA2:lla. Wi-Fi-piirin virransäästö on pois, koska se pätkisi puhetta. Kun molemmat toimivat, käytetään ensisijaisesti kaapelia.
- Palomuuri ei päästä mitään sisään, SSH:ta ei ole, eikä näppäimistöltä voi kirjautua. Tiedosto `admin-password.txt` USB-tikulla käynnistyksen aikana asettaa salasanan paikalliselle tilille `lfmadmin` toisessa konsolissa (Alt+F2). Alle 12 merkin salasana ohitetaan.
- USB-tikun asennusohjelma näyttää sisäiset levyt eikä kirjoita mitään ennen kuin joku kirjoittaa `ERASE`.
- Dell Wyse 3040:ssä levykuva poistaa käytöstä ajurin, joka voi jumiuttaa uudelleenkäynnistyksen. Muihin malleihin tämä ei vaikuta.

### Radiosolmujen päivitykset

Tämä koskee levykuvasta asennettuja solmuja. Ohjaussolmun kontissa ovat sen oman julkaisun päivitystiedostot kansiossa `/node-updates`.

1. Solmu kertoo versionsa ja alustansa (`pc` tai `rpi`) asetusyhteydessä. Jos ohjaussolmulla on uudempi versio kyseiselle alustalle, se tarjoaa sitä solmun asetuksissa. Yksi solmu kerrallaan saa vuoron, ja vuoro päättyy, kun solmussa on uusi versio, kun päivitys epäonnistui tai 10 minuutin kuluttua yhteyden katkettua. **Solmu, joka ei palaa uudelleenkäynnistyksestään, pitää vuoron**, joten huono versio ei voi kaataa solmua toisensa jälkeen. Muut odottavat, kunnes se palaa tai ohjaussolmu käynnistetään uudelleen. Ne odottavat myös, kun solmu, jonka radio on hyvin vilkas, ei löydä hiljaista hetkeä.
2. Solmu hakee tiedoston pyynnöllä `GET /v1/update` enintään nopeudella 500 kt/s ja jatkaa siitä, mihin jäi, jos yhteys katkeaa. Ohjelmalla ei ole oikeutta muuttaa järjestelmää: se jättää tiedoston kansioon `/data/node/update`.
3. `/usr/lib/lfmconnect/updater`, joka toimii root-oikeuksin, siirtää tiedoston ohjelman ulottumattomiin ja antaa sen RAUCille. RAUC tarkistaa allekirjoituksen levykuvassa olevalla varmenteella ja sen, että tiedosto on tälle alustalle. Päivitysohjelma hylkää kaiken muun kuin uudemmat versiot. RAUC kirjoittaa sitten osion, joka ei ole käytössä.
4. Kun jokainen radio on ollut hiljaa 10 minuuttia, päivitysohjelma pysäyttää ohjelman, mikä vapauttaa PTT:n, ja käynnistää tietokoneen uuteen versioon.
5. Uusi versio on koeajalla. Sen on saatava yhteys ohjaussolmuun 15 minuutissa ja pysyttävä yhteydessä puoli minuuttia. Vasta sitten se jää käyttöön. Muuten tietokone käynnistyy edelliseen versioon. Niin käy myös, jos uusi versio ei käynnisty lainkaan tai sähkö katkeaa koeajalla.
6. Epäonnistumisen jälkeen kyseistä versiota ei tarjota millekään solmulle 24 tuntiin. Ohjaussolmu muistaa tämän, vaikka epäonnistunut solmu ei olisi yhteydessä, mutta ei oman uudelleenkäynnistyksensä jälkeen. Uudempi versio tarjotaan heti.

PC:ssä käynnistyslatain GRUB laskee yritykset. Raspberry Pi:n laiteohjelmisto käynnistää uuden version kerran, ja päivitysohjelma muuttaa pysyvän valinnan tiedostossa `autoboot.txt` vasta, kun versio jää käyttöön. Raspberry Pi 4 ja 5 tekevät sen *tryboot*-toiminnolla, joka on Raspberry Pi 4:ssä vasta 25.11.2022 tai myöhemmin päivätyssä käynnistyslataimessa. Zero 2 W:ltä pyydetään osiota sen numerolla. Sen laitetason vahtikoira käynnistäisi jumiutumisen jälkeen saman version uudelleen, joten päivitysohjelma palaa takaisin, jos versio käynnistyy koeaikanaan toisen kerran.

**Ohjaussolmu ei voi tehdä omia päivityksiä solmuille**, koska sillä ei ole avainta, jolla ne allekirjoitetaan. Avain kuuluu hankkeelle, ja sitä käytetään vain julkaisua koottaessa. [Levykuvien oma sivu](../../../deploy/node/image/README.fi.md) kertoo, miten levykuvat kootaan ja miten avain tehdään ja säilytetään.

## Asetukset

### Ohjaussolmun asetukset

Jokainen asetus toimii ympäristömuuttujana tai valitsimena. Valitsin menee muuttujan edelle. Palvelimella muuttujat asetetaan tiedostossa `/etc/lfmconnect/control.env`, minkä jälkeen ajetaan `sudo systemctl restart lfm-control`. Muuttuja, joka on tiedostossa mutta tyhjä, tarkoittaa tyhjää eikä oletusta, joten poista rivi, jos haluat oletuksen takaisin.

| Muuttuja | Valitsin | Oletus | Mitä se tekee |
| --- | --- | --- | --- |
| `LFM_NAME` | `-name` | Pakollinen | Ohjaussolmun nimi. Siitä tulee osa uusien käyttäjien tunnisteita ja jokaista muutoslokin merkintää. Älä koskaan muuta sitä. Ohjelma ei huomaa, jos teet niin. Klusterin jokainen ohjaussolmu tarvitsee oman nimen. Siinä ei saa olla välilyöntejä eikä merkkejä `/`, `"`, `:` ja `@` |
| `LFM_DATA` | `-data` | `data` | Tietokannan ja avainten kansio. Kontissa `/data` |
| `LFM_DOMAINS` | `-domains` | Tyhjä | Verkko-osoitteen nimet pilkuilla erotettuina. Ottaa käyttöön Let's Encryptin, joka tarvitsee portin 443. Ensimmäinen nimi näytetään käyttäjille |
| `LFM_WEB_ADDR` | `-web` | `:8443` | Verkkosivujen osoite ja portti |
| `LFM_NODE_ADDR` | `-nodes` | `:8444` | Osoite ja portti, jotka ohjaussolmu avaa radiosolmuille |
| `LFM_NODE_HOST` | `-node-host` | Katso oikealle | Liittämiskoodeihin kirjoitettava osoite ja portti. Jos asetusta ei ole, käytetään ensimmäistä nimeä asetuksesta `LFM_DOMAINS` tai nimeä `localhost` ja porttia asetuksesta `LFM_NODE_ADDR`. Nykyiset solmut säilyttävät vanhan arvon |
| `LFM_MEDIA_PORT` | `-media-port` | `8443` | Selainten, puhelinten ja radiosolmujen äänen UDP-portti |
| `LFM_PUBLIC_IP` | `-public-ip` | Tyhjä | Julkinen osoite, jos palvelin on osoitteenmuunnoksen takana. Ilman sitä päätteille kerrotaan osoite, johon ne eivät tavallisesti saa yhteyttä, eikä ääntä kuulu |
| `LFM_SETUP_ADDR` | `-setup` | `127.0.0.1:8445` | Missä käyttöönotto-ohjelma kuuntelee, kunnes klusteri on perustettu. Sen on oltava loopback-IP-osoite. `localhost`, `0.0.0.0` ja julkiset osoitteet pysäyttävät ohjelman. Muuta vain porttia, ja vain, jos se on varattu |
| `LFM_TLS_CERT` | `-tls-cert` | Tyhjä | Verkko-osoitteen varmennetiedosto Let's Encryptin sijaan. Käynnistä uudelleen, kun olet vaihtanut tiedoston |
| `LFM_TLS_KEY` | `-tls-key` | Tyhjä | Avaintiedosto asetukselle `LFM_TLS_CERT` |
| `LFM_TRUSTED_PROXIES` | `-trusted-proxies` | Tyhjä | Verkot, kuten `192.0.2.0/24`, joiden `X-Forwarded-For`-otsaketta uskotaan. Jätä tyhjäksi, jos sinulla ei ole omaa välityspalvelinta |
| `LFM_NODE_UPDATES` | `-node-updates` | Tyhjä | Radiosolmujen päivitystiedostojen kansio, kontissa `/node-updates`. Ilman sitä solmuja ei päivitetä |
| Ei ole | `-debug` | Pois | Kirjoittaa lokiin enemmän |
| Ei ole | `-reset-passkeys` | | Poistaa kaikki sen käyttäjän [pääsyavaimet](#pääsyavaimet), jolla on tämä käyttäjätunnus, ja pysähtyy. Vain pääohjaussolmussa, kun se on pysäytetty |
| Ei ole | `-version` | | Tulostaa version, tekijänoikeuden ja lisenssin ja pysähtyy |

Ohjelma ei lue asetusta `LFM_IMAGE` tiedostosta `control.env`. Docker Compose valitsee sillä version, esimerkiksi `ghcr.io/lfmsoftware/lfm-control:v0.15.2`. Arvo `latest` tarkoittaa uusinta julkaisua sillä hetkellä, kun ajat komennon `lfm-update`.

### Radiosolmun asetukset

Asennetussa solmussa nämä asetetaan tiedostossa `/etc/lfmconnect/node.env`, minkä jälkeen ajetaan `sudo systemctl restart lfm-node`.

| Muuttuja | Valitsin | Oletus | Mitä se tekee |
| --- | --- | --- | --- |
| `LFM_DATA` | `-data` | `data-node` | Tiedoston `node.json` kansio. Palvelu käyttää kansiota `/var/lib/lfmconnect` |
| `LFM_ENROL_FILE` | `-enrol` | Tyhjä | Tiedosto, jossa on liittämiskoodi. Poistetaan käytön jälkeen. Jos koodi ei toimi, jo liitetty solmu pysyy ennallaan |
| `LFM_PLATFORM` | `-platform` | Tyhjä | Millaisesta levykuvasta solmu toimii, `pc` tai `rpi`. Silloin solmu päivittää itsensä. Vain levykuvat asettavat tämän |
| Ei ole | `-max-tx` | `2m` | Jokaisen radion lähetysaikaraja. Sen voi asettaa vain tässä, ei ohjaussolmusta |
| Ei ole | `-cards` | | Luettelee tämän tietokoneen liitäntäkortit ja pysähtyy. Ei voi lähettää |
| Ei ole | `-release` | | Vapauttaa PTT:n käytössä olleista korteista ja pysähtyy. Tarkoitettu systemd:lle |
| Ei ole | `-sim` | Pois | Yksi simuloitu radio oikeiden korttien sijaan |
| Ei ole | `-sim-calls` | Pois | Sama, ja se puhuu näin usein, esimerkiksi `20s` |
| Ei ole | `-sim-parrot` | Pois | Sama, ja se toistaa jokaisen lähetyksen takaisin |
| Ei ole | `-version` | | Tulostaa version, tekijänoikeuden ja lisenssin ja pysähtyy |

Asetuksessa `LFM_OPTIONS` tiedostossa `node.env` ovat valitsimet, joilla ei ole omaa muuttujaa, esimerkiksi `LFM_OPTIONS=-max-tx 90s`. Paketti jättää sen tyhjäksi. Julkaisuun 0.2.0 asti paketti asetti siihen arvon `-sim-parrot`, ja `LFM_DRIVER` valitsi ajurin. Tämä muuttuja ei tee enää mitään. Radiot ja kortit määritellään hallintasivulla. Solmu ei koskaan käytä simuloituja ja oikeita kortteja yhtä aikaa.

## Verkkopyynnöt

Asiakasohjelmat käyttävät ensimmäistä ryhmää. Hallintasivu käyttää toista. Sisältö on JSON-muodossa.

| Pyyntö | Kuka | Mitä tekee |
| --- | --- | --- |
| `GET /` | Kuka tahansa | Sivut |
| `GET /healthz` | Kuka tahansa | Vastaa `ok`, kun verkko-osoite toimii. Ei kerro mitään radioista tai äänestä |
| `GET /api/session` | Kuka tahansa | Onko pääte kirjautunut ja mihin asti |
| `POST /api/login` | Kuka tahansa | Kirjaa sisään |
| `POST /api/logout` | Kirjautunut | Kirjaa ulos |
| `POST /api/invite` | Kutsulinkin haltija | Asettaa salasanan |
| `POST /api/authenticator` | Salasanan haltija, jolla ei ole todennussovellusta | Luo salaisuuden sovellukselle ja tallentaa sen, kun koodi on oikein |
| `POST /api/passkey/options` | Kuka tahansa | Mitä pääsyavaimen on allekirjoitettava |
| `POST /api/passkey/login` | Pääsyavaimen haltija | Kirjaa sisään |
| `POST /api/pass` | Klusterin minkä tahansa ohjaussolmun jatkoluvan haltija | Jatkaa kirjautumista täällä ja antaa lipun yhteen yhteyteen |
| `GET /ws` | Kirjautunut tai lipun haltija | Jatkuva yhteys |
| `GET /api/admin` | Kumpi tahansa hallintaoikeus | Kaikki, minkä hallintasivu näyttää. Käyttäjät, kirjautumiset ja tapahtumaloki vain klusterin pääkäyttäjälle |
| `POST /api/admin/talkgroups` | Klusterin pääkäyttäjä | Lisää puheryhmän |
| `POST /api/admin/talkgroups/rename` | Klusterin pääkäyttäjä | Nimeää puheryhmän uudelleen |
| `POST /api/admin/talkgroups/remove` | Klusterin pääkäyttäjä | Poistaa puheryhmän, jossa ei ole radioita |
| `POST /api/admin/talkgroups/member` | Klusterin pääkäyttäjä | Poistaa käyttäjän yhdestä puheryhmästä tai palauttaa hänet |
| `POST /api/admin/talkgroups/parrot` | Klusterin pääkäyttäjä | Lisää tai poistaa puheryhmän papukaijan |
| `POST /api/admin/talkgroups/limit` | Klusterin pääkäyttäjä | Asettaa puheryhmän puheaikarajan |
| `POST /api/admin/radios/limit` | Radiosolmujen ylläpitäjä | Asettaa radion oman puheaikarajan |
| `POST /api/admin/users` | Klusterin pääkäyttäjä | Lisää käyttäjän |
| `POST /api/admin/users/access` | Klusterin pääkäyttäjä | Muuttaa käyttäjän käyttöoikeuksia |
| `POST /api/admin/users/disable` | Klusterin pääkäyttäjä | Poistaa käyttäjän käytöstä tai ottaa takaisin käyttöön |
| `POST /api/admin/users/invite` | Klusterin pääkäyttäjä | Tekee uuden kutsulinkin |
| `POST /api/admin/sessions/end` | Klusterin pääkäyttäjä | Lopettaa kirjautumisen |
| `POST /api/admin/nodes` | Radiosolmujen ylläpitäjä | Lisää radiosolmun ja tekee sen liittämiskoodin |
| `POST /api/admin/nodes/enrol` | Radiosolmujen ylläpitäjä | Tekee uuden liittämiskoodin |
| `POST /api/admin/nodes/remove` | Radiosolmujen ylläpitäjä | Poistaa solmun, jolla ei ole radioita |
| `GET /api/admin/nodes/live` | Radiosolmujen ylläpitäjä | Solmun kortit ja lukemat nyt |
| `GET /api/admin/nodes/report` | Radiosolmujen ylläpitäjä | Raportti vikojen etsintään |
| `POST /api/admin/radios` | Radiosolmujen ylläpitäjä | Lisää radion solmuun |
| `POST /api/admin/radios/interface` | Radiosolmujen ylläpitäjä | Muuttaa radion korttia ja asetuksia |
| `POST /api/admin/radios/details` | Radiosolmujen ylläpitäjä | Muuttaa radiosta ja sen kanavista kirjattuja tietoja |
| `POST /api/admin/radios/remove` | Radiosolmujen ylläpitäjä | Poistaa radion |
| `POST /api/admin/radios/test` | Radiosolmujen ylläpitäjä | Lähettää äänimerkkiä 5 sekuntia |
| `POST /api/admin/passkeys/options` | Kumpi tahansa hallintaoikeus | Mitä uusi pääsyavain tarvitsee |
| `POST /api/admin/passkeys` | Kumpi tahansa hallintaoikeus | Lisää käyttäjälle itselleen pääsyavaimen |
| `POST /api/admin/passkeys/remove` | Kumpi tahansa hallintaoikeus | Poistaa käyttäjän oman pääsyavaimen |
| `POST /api/admin/control/invite` | Klusterin pääkäyttäjä, jolla on pääsyavain | Tekee liittymiskoodin ohjaussolmulle |
| `POST /api/admin/control/cancel` | Klusterin pääkäyttäjä | Lopettaa liittymiskoodin voimassaolon |
| `POST /api/admin/control/challenge` | Klusterin pääkäyttäjä | Mitä pääsyavaimen tai palautusavaimen on allekirjoitettava |
| `POST /api/admin/control/approve` | Klusterin pääkäyttäjä, jolla on pääsyavain | Lisää odottavan ohjaussolmun |
| `POST /api/admin/control/remove` | Klusterin pääkäyttäjä, jolla on pääsyavain | Poistaa ohjaussolmun |
| `POST /api/admin/control/takeover` | Klusterin pääkäyttäjä, jolla on kaksi palautusavaimen osaa | Tekee tästä pääohjaussolmun |

Muissa kuin pääohjaussolmussa asetuksia muuttavat pyynnöt hylätään, paitsi käyttäjän poistaminen käytöstä ja pääroolin siirto.

Käyttöönotto-ohjelmalla on oma osoite ja neljä pyyntöä: `POST /api/setup/manager`, `POST /api/setup/recovery`, `POST /api/setup/finish` ja `POST /api/setup/join`. Radiosolmuportissa niitä on neljä radiosolmuja varten: `POST /v1/enrol`, `GET /v1/setup`, `GET /v1/node` ja `GET /v1/update`, joka lähettää päivitystiedoston. Ohjaussolmuja varten siinä on kolme: `POST /v1/cluster/join`, `GET /v1/cluster/link` ja `POST /v1/cluster/takeover`.

## Ajat ja rajat

Nämä arvot ovat osa koodia, eikä niitä voi asettaa. Viimeisessä sarakkeessa on täsmällinen koodi, jotta löydät sen. Englanninkielisen käsikirjan taulukkoa verrataan testissä lähdekoodiin.

| Mikä | Arvo | Tiedosto | Koodi |
| --- | --- | --- | --- |
| Merkkien väli | 200 ms | `internal/link/link.go` | `BeatInterval = 200 * time.Millisecond` |
| Vanhin hyväksyttävä merkki | 0,8 s | `internal/link/link.go` | `MaxAge = 800 * time.Millisecond` |
| Hiljaisuus, joka sulkee yhteyden. Radion osalta sekä UDP että WebSocket ovat hiljaa | 5 s | `internal/link/link.go` | `DeadAfter = 5 * time.Second` |
| Puuttuvat elonmerkit, jotka päättävät käyttäjän puheenvuoron | 0,7 s | `internal/core/hub.go` | `userSilence = 700 * time.Millisecond` |
| Puuttuva ääni, joka päättää radion puheenvuoron | 0,3 s | `internal/core/hub.go` | `radioHang = 300 * time.Millisecond` |
| Pisin puheaikaraja | 3 min | `internal/core/hub.go` | `MaxTalk = 3 * time.Minute` |
| Puheaikaraja, jos ei asetettu | 60 s | `internal/store/state.go` | `DefaultTalkLimit = 60` |
| Lyhin puheaikaraja | 10 s | `internal/store/state.go` | `MinTalkLimit     = 10` |
| Radiosolmun ajastimen vara radion rajan yli | 2 s | `internal/node/manager.go` | `limitMargin = 2 * time.Second` |
| Papukaija: tauko ennen vastausta | 0,5 s | `internal/control/parrot.go` | `parrotWait = 500 * time.Millisecond` |
| Papukaija: pisin vastaus | 30 s | `internal/control/parrot.go` | `parrotMax = 30 * time.Second` |
| Papukaija: lyhin puheenvuoro, johon se vastaa | 0,3 s | `internal/control/parrot.go` | `parrotMin = 300 * time.Millisecond` |
| Papukaija: ohittaa radiot oman puheensa jälkeen | 1 s | `internal/control/parrot.go` | `parrotDeaf = time.Second` |
| Papukaija: vastaukset radioille peräkkäin | 5 | `internal/control/parrot.go` | `parrotRadioCalls = 5` |
| Papukaija: lepo niiden jälkeen | 10 min | `internal/control/parrot.go` | `parrotRest = 10 * time.Minute` |
| Lähetysaikaraja, jos ei asetettu | 2 min | `cmd/lfm-node/main.go` | `defaultMaxTX = 2 * time.Minute` |
| Lähetysaika enintään yhteensä | 20 min | `internal/node/keyer.go` | `maxAir  = 20 * time.Minute` |
| Lepo sen jälkeen, vähintään | 1 min | `internal/node/keyer.go` | `airRest = time.Minute` |
| Kortin puuttuva ääni, joka vapauttaa PTT:n | 0,8 s | `internal/node/keyer.go` | `maxSilence = 800 * time.Millisecond` |
| Kohinasalpaa ei huomioida lähetyksen jälkeen | 150 ms | `internal/node/agent.go` | `afterTX = 150 * time.Millisecond` |
| Lähetyksellä oleva radio, joka katsotaan jumiutuneeksi | 2 s | `internal/node/agent.go` | `stuckAfter = 2 * time.Second` |
| Puuttuvan kortin etsintäväli | 1 s | `internal/radio/cmedia/port.go` | `retryEvery = time.Second` |
| Kohinasalvan lukuväli | 40 ms | `internal/radio/cmedia/port.go` | `pollEvery = 40 * time.Millisecond` |
| Aika, jonka radio saa kanavan vaihtoon ennen kuin sen voi kytkeä lähettämään | 0,3 s | `internal/radio/cmedia/port.go` | `settle = 300 * time.Millisecond` |
| Testilähetys | 5 s | `internal/control/interfaces.go` | `testLength = 5 * time.Second` |
| Puheen bittinopeus, radiosolmu | 32 kbit/s | `internal/node/agent.go` | `voiceBitrate = 32000` |
| Hiljainen aika ennen kuin radiosolmu käynnistyy päivitykseen | 10 min | `internal/node/update.go` | `updateQuiet = 10 * time.Minute` |
| Yhteys poikki latauksen aikana, kunnes vuoro päättyy | 10 min | `internal/control/updates.go` | `updateGiveUp = 10 * time.Minute` |
| Aika ennen kuin epäonnistunutta päivitystä yritetään uudelleen | 24 h | `internal/link/update.go` | `RetryUpdateAfter = 24 * time.Hour` |
| Elonmerkkien väli WebSocketissa UDP:n toimiessa | 1 s | `internal/link/link.go` | `RelaxedInterval = time.Second` |
| Merkkien väli UDP:llä lähetyksen aikana | 100 ms | `internal/node/media.go` | `keyedInterval = 100 * time.Millisecond` |
| UDP-yritysten väli, kun se ei toimi | 0,5 s | `internal/node/media.go` | `probeInterval = 500 * time.Millisecond` |
| Hiljaisuus ennen kuin UDP:tä yritetään uudesta portista | 10 s | `internal/node/media.go` | `newSocketAfter = 10 * time.Second` |
| Hiljaisuus ennen kuin puhe siirtyy pois UDP:ltä | 1 s | `internal/link/udp.go` | `PathTimeout = time.Second` |
| Radion WebSocketin hiljaisuus, joka sulkee sen, vaikka UDP toimii | 15 s | `internal/link/udp.go` | `DeadBesideUDP = 15 * time.Second` |
| Pisin odotus puuttuvalle puheelle | 45 ms | `internal/link/udp.go` | `sortWait = 45 * time.Millisecond` |
| Peräkkäin paikattavat puuttuvat paketit | 3 | `internal/link/udp.go` | `maxLost = 3` |
| Pisin odotus ennen radiosolmun uutta yritystä | 15 s | `internal/node/agent.go` | `maxBackoff = 15 * time.Second` |
| Kirjautuminen | 12 h | `internal/auth/session.go` | `SessionLife = 12 * time.Hour` |
| Kirjautuminen puhelimella | 30 päivää | `internal/auth/session.go` | `PhoneSessionLife = 30 * 24 * time.Hour` |
| Yritykset ennen lukitusta | 5 | `internal/auth/session.go` | `freeTries = 5` |
| Pisin lukitus | 15 min | `internal/auth/session.go` | `maxLockout = 15 * time.Minute` |
| Yhtä aikaa odottavat kirjautumiset | 8 | `internal/control/limits.go` | `maxSignIns = 8` |
| Epäonnistuneesta kirjautumisesta tallennettava osa nimestä | 254 merkkiä | `internal/control/limits.go` | `maxSignInName = 254` |
| Pyynnön sisällön saapumisaika | 10 s | `internal/control/limits.go` | `bodyTime = 10 * time.Second` |
| Yhteydet yhdestä verkosta porttia kohti | 200 | `internal/control/limits.go` | `maxNetworkConns = 200` |
| Yhteydet porttia kohti | 2 000 | `internal/control/limits.go` | `maxConns = 2000` |
| Lyhin salasana | 12 merkkiä | `internal/auth/auth.go` | `MinPassword = 12` |
| Aika vahvistaa uusi todennussovelluksen salaisuus | 30 min | `internal/control/authenticator.go` | `authenticatorSetupLife = 30 * time.Minute` |
| Ohjaussolmun liittymiskoodin voimassaolo | 1 h | `internal/control/join.go` | `joinLife = time.Hour` |
| Ensimmäinen odotus, ennen kuin ohjaussolmu yrittää uudelleen | 1 s | `internal/control/cluster.go` | `retryLink    = time.Second` |
| Pisin odotus, ennen kuin ohjaussolmu yrittää uudelleen | 10 s | `internal/control/cluster.go` | `maxRetryLink = 10 * time.Second` |
| Pääroolin siirrosta ilmoittamisen yritysväli | 30 s | `internal/control/cluster.go` | `announceEvery = 30 * time.Second` |
| Toisessa ohjaussolmussa olevan radion lisäaika puheenvuorolle | 2 s | `internal/control/bridge.go` | `remoteLimit = 2 * time.Second` |
| Jatkoluvan voimassaolo | 24 h | `internal/control/pass.go` | `passLife = 24 * time.Hour` |
| Uusien jatkolupien väli | 10 min | `internal/control/pass.go` | `passEvery = 10 * time.Minute` |
| Lipun voimassaolo | 30 s | `internal/control/pass.go` | `ticketLife = 30 * time.Second` |
| Aika vastata pääsyavaimella | 5 min | `internal/auth/passkey.go` | `ChallengeLife = 5 * time.Minute` |
| Radiosolmu: epäonnistumiset ennen siirtymistä toiseen ohjaussolmuun | 2 | `internal/node/uplink.go` | `triesBeforeMoving = 2` |
| Puhelin: sama | 2 | `phone/nodes.go` | `triesBeforeMoving = 2` |
| Puhelin: vastauksen odotus, kun ohjaussolmuja on useita | 6 s | `phone/nodes.go` | `dialTime = 6 * time.Second` |
| Kutsulinkin voimassaolo | 7 päivää | `internal/control/admin.go` | `inviteLife = 7 * 24 * time.Hour` |
| Varoitus ennen lataustunnisteen vanhenemista | 7 päivää | `internal/control/token.go` | `tokenWarning = 7 * 24 * time.Hour` |
| Milloin ennen vanhenemista varoitetaan kaikkia päivystäjiä | 2 päivää | `internal/control/token.go` | `tokenWarnAll = 2 * 24 * time.Hour` |
| Tunnisteen päivämäärän tarkistusväli | 1 min | `internal/control/token.go` | `tokenRecheck = time.Minute` |
| Liittämiskoodin voimassaolo | 7 päivää | `internal/control/admin.go` | `enrolLife = 7 * 24 * time.Hour` |
| Klusterin CA:n voimassaolo | 20 vuotta | `internal/control/pki.go` | `caLife = 20 * 365 * 24 * time.Hour` |
| Radiosolmun varmenteen voimassaolo | 2 vuotta | `internal/control/pki.go` | `nodeLife = 2 * 365 * 24 * time.Hour` |
| Radiosolmuportin varmenteen voimassaolo | 90 päivää | `internal/control/pki.go` | `serverLife = 90 * 24 * time.Hour` |
| Säilytettävät tapahtumat | 100 000 | `internal/store/store.go` | `auditKeep = 100_000` |
| Pisin sijainti tai tehtävä | 40 merkkiä | `internal/control/browser.go` | `maxText = 40` |
| Puhelin: loppuhäntä vapautuksen jälkeen | 120 ms | `phone/session.go` | `tail = 120 * time.Millisecond` |
| Puhelin: painiketta ei vahvistettu | 1 s | `phone/session.go` | `holdLost = time.Second` |
| Puhelin ja sivu: ei merkkiä, yhteysongelma | 1,5 s | `phone/session.go` | `tickLost = 1500 * time.Millisecond` |

## Lokien lukeminen

Molemmat ohjelmat kirjoittavat jokaisesta tapahtumasta yhden rivin järjestelmän lokiin: `sudo journalctl -fu lfm-control` ja `sudo journalctl -fu lfm-node`.

Kontti ei pidä omaa lokia, joten `docker logs` ei näytä mitään. Julkaisulla 0.1.0 asennetulla palvelimella lisää ensimmäiseen komentoon `-a`. Ilman sitä tekstin tilalla näkyy vain `blob data`.

| Viesti | Ohjelma | Merkitys |
| --- | --- | --- |
| `this control node is not set up yet` | Ohjaus | Käyttöönottolinkki seuraa. Käytä uusinta |
| `control node running` | Ohjaus | Kaikki portit ovat auki |
| `the change log cannot be trusted` | Ohjaus | Tietokanta ei vastaa avainta tai sitä on muutettu. Palauta koko kansio varmuuskopiosta |
| `the database is in use by another control node process` | Ohjaus | Kaksi kopiota on käynnissä |
| `no domain is set` | Ohjaus | `LFM_DOMAINS` on tyhjä, joten selaimet varoittavat |
| `talk started`, `talk ended` | Ohjaus | Jokainen puheenvuoro, puheryhmän ID ja puhuja |
| `browser disconnected` | Ohjaus | `why` kertoo syyn. Tässä myös puhelimia kutsutaan selaimiksi |
| `not repeating more radio calls for now` | Ohjaus | Papukaija vastasi 5 radion puheenvuoroon peräkkäin. Radio saattaa kuulla papukaijan |
| `radio node connected`, `radio node disconnected` | Ohjaus | Osoite tai syy |
| `radio's speech and heartbeats over UDP` | Ohjaus | `working` kertoo, pääseekö UDP läpi. Radiosolmu kirjoittaa samanlaisen rivin |
| `a radio node's UDP address changed` | Ohjaus | Sen reititin antoi toisen osoitteen tai portin. Puhe jatkuu |
| `found an update for radio nodes` | Ohjaus | Kontissa on päivitystiedosto tälle alustalle |
| `offering an update`, `update of the radio node` | Ohjaus | Solmun päivitys ja sen tila: lataa, asentaa, valmis, käynnistyy uudelleen, koeajalla tai epäonnistui |
| `refused an enrolment` | Ohjaus | Koodi oli käytetty, korvattu tai liian vanha |
| `refused to connect network types` | Ohjaus | Väärän verkkotyypin jäsen pidettiin ulkona |
| `connected to another control node`, `control node disconnected`, `not connected to the main control node` | Ohjaus | Ohjaussolmujen välinen yhteys ja syy |
| `this is the main control node now` | Ohjaus | Pääroolin siirron jälkeen |
| `not connected to the control node` | Radio | Virhe ja aika, jolloin yritetään uudelleen |
| `the control node does not accept this node` | Radio | Solmu on vaihdettu. Se tarvitsee uuden koodin |
| `radio started`, `this radio cannot run` | Radio | Kortti tai syy |
| `the radio interface card cannot be used`, `the radio interface card failed` | Radio | Syy. Solmu etsii korttia edelleen |
| `a radio may be stuck on the air; waiting to be stopped` | Radio | Kortti on jumiutunut. systemd on tappamassa ohjelman, mikä vapauttaa PTT:n |
| `transmitting`, `stopped transmitting` | Radio | PTT päälle ja pois. `why` kertoo, vapautettiinko se, täyttyikö aika vai katosivatko elonmerkit tai kortti |

## Koonti ja julkaisu

`make build` kokoaa molemmat ohjelmat, ja `make check` ajaa tarkistimet ja kaikki testit. Jokaisesta muutosehdotuksesta (pull request) ajetaan GitHubissa kahdeksan työtä:

| Työ | Mitä se tarkistaa |
| --- | --- |
| `test` | Testit kilpatilannetunnistimella ja koonnit molemmille suoritintyypeille |
| `android` | Kokoaa sovelluksen, ajaa Androidin tarkistukset ja allekirjoittaa julkaisukoonnin kertakäyttöisellä avaimella |
| `lint` | golangci-lint |
| `vulnerabilities` | Tunnetut tietoturvaongelmat koodissamme ja riippuvuuksissa |
| `usb-cards` | Liitäntäkorttien ajuri Debianin oikealla ytimellä virtuaalikoneessa ja simuloidulla USB-kortilla |
| `esp32-s3` | Kokoaa ESP32-S3-laiteohjelmiston ja ajaa sen Espressifin emulaattorissa ohjaussolmua vasten |
| `esp32-s3-memory` | Ajaa saman laiteohjelmiston muistivirheet tarkistavana ohjelmana ohjaussolmua ja vääriä ohjaussolmuja vasten ja syöttää sille vioittuneita viestejä |
| `installers` | Skriptit, palomuurisäännöt, kontti ja paketin asennus Debian 13:een |

Kun levykuvien tiedostot muuttuvat, kaksi muuta työtä (`node-images.yml`) kokoaa molemmat levykuvat ja allekirjoittaa päivityksen kertakäyttöisellä avaimella.

Uudet versiot tehdään GitHubissa: **Actions**, **Create new LFMconnect version**, **Run workflow**. Työnkulku (`.github/workflows/new-version.yml`) laskee eteenpäin uusimmasta tunnisteesta: `fix` nostaa viimeistä numeroa, `feature` keskimmäistä ja `major` ensimmäistä. Se luettelee uudet ja vielä avoimet muutosehdotukset ja odottaa, että haaran `main` tarkistukset ovat menneet läpi. Se pysähtyy, jos ne epäonnistuivat tai jos mitään uutta ei ole. Sitten se kokoaa kaiken ja tekee viimeiseksi tunnisteen ja julkaisun. Valinnalla **Only show what the version would contain** se pysähtyy ennen koontia. Palvelimet eivät päivity tästä; se tehdään komennolla `lfm-update`.

Käsin GitHubissa julkaistu versio toimii edelleen, mutta mikään ei tarkista sitä ensin.

Kummallakin tavalla kootaan kontti osoitteeseen `ghcr.io/lfmsoftware/lfm-control` ja `lfm-node`-paketit tarkistussummineen. Android-sovellus kootaan ensin ja allekirjoitetaan avaimella, jota GitHub säilyttää salaisuuksina `ANDROID_KEY` ja `ANDROID_KEY_PASSWORD`. Jos avain on vioittunut tai salasana väärä, ajo pysähtyy ennen kuin mitään julkaistaan. Samoin käy avaimella, jonka sormenjälki ei ole tiedostossa `android/signing-certificate.sha256`, koska puhelimet hyväksyvät päivityksen vain samalla avaimella allekirjoitettuna. Ilman avainta julkaisu tehdään ilman sovellusta. [Sovelluksen oma sivu](../../../android/README.fi.md#allekirjoitusavain) kertoo, miten avain tehdään. Radiosolmujen levykuvat kootaan molemmille alustoille samalla tavalla, ja niiden päivitykset allekirjoitetaan salaisuuksilla `NODE_UPDATE_KEY` ja `NODE_UPDATE_KEY_PASSWORD`. Ilman niitä julkaisussa ei ole levykuvia eikä kontissa päivityksiä. Avain, jonka sormenjälki ei ole tiedostossa `deploy/node/image/update-key.sha256`, pysäyttää ajon. Kaikki neljä salaisuutta kuuluvat ympäristöön `release`: allekirjoittavat työt odottavat omistajan hyväksyntää, ja vain `main` ja versiotunnisteet voivat käyttää sitä. Versionumero kirjoitetaan ohjelmiin koonnin aikana, ja `-version` näyttää sen ja muutoksen (commit) tunnisteen.

Useimmat testit käyttävät simuloitua radiota. Ne kattavat turvasäännöt päästä päähän: pysähtynyt ohjaussolmu, vastaamasta lakkaava pääte, lähetysaikaraja, vanhat elonmerkit ja verkkotyyppien sekoittaminen. `deploy/node/test-usb.sh` testaa C-Media-ajurin: se käynnistää virtuaalikoneen, jossa on ohjelmallinen CM119, ja tarkistaa äänen molempiin suuntiin, PTT:n, kohinasalvan, irrottamisen ja sen, että PTT vapautuu kaatumisen jälkeen. Se toimii myös arm64:lle, hitaasti. **Mikään testi ei korvaa oikeaa korttia ja oikeaa radiota.**

## Lisenssi

Koko LFMconnect, tämä käsikirja mukaan lukien, on lisenssillä GNU General Public License, versio 2 tai mikä tahansa uudempi, ellei tiedostossa sanota muuta. Kansion `android/` Gradle-käynnistysskriptit ovat muiden tekemiä, lisenssinä Apache-2.0. Julkaisu 0.2.0 on ensimmäinen tällä lisenssillä.

- Tietovaraston `LICENSE` sisältää koko tekstin. Tiedostojen alussa on kaksi riviä, jotka kertovat tekijänoikeuden haltijan ja lisenssin, ja testi (`internal/version/notice_test.go`) epäonnistuu, jos ne puuttuvat. Se ei tarkista asiakirjoja eikä kuvia.
- Jokaisen verkkosivun alareunassa on rivi, jossa ovat tekijänoikeus ja lisenssi. Rivin avaaminen näyttää koko tiedon ja lähdekoodin osoitteen. `-version` tulostaa samat tiedot.
- Kontissa teksti on tiedostossa `/LICENSE`. Paketissa `lfm-node` on tiedote tiedostossa `/usr/share/doc/lfm-node/copyright`.
- `docs/dependencies.md` luettelee ohjelmien käyttämät muiden kirjastot. `deploy/licences.sh` kerää niiden lisenssitekstit koonnin aikana, ja puuttuva teksti pysäyttää sen. Ne ovat kontissa kansiossa `/licences` ja paketissa tiedostossa `/usr/share/doc/lfm-node/libraries.txt`. Sovellus näyttää ne tietosivullaan lisenssien kohdalla.
- Valmiissa ESP32-S3-laiteohjelmistossa ovat myös wolfSSL (GPLv3) ja ESP-IDF (Apache-2.0), joten sitä saa levittää vain GPLv3:n ehdoilla. Sen oma lähdekoodimme on samalla lisenssillä kuin muukin.

## Rajoitukset ja suunnitelmat

Näitä asioita ei ole tässä versiossa. Yleissuunnitelma kuvaa tavoitellun rakenteen, ja osa siitä on vielä ehdotuksia.

| Mitä ei vielä ole | Mitä se tarkoittaa tänään |
| --- | --- |
| Koe oikealla radiolaitteistolla | RIM-Lite-ajuri on testattu vain simuloidulla kortilla. Tee [ensimmäinen koe](../first-radio-test.md) keinokuormaan |
| Kanavan vaihto oikeassa radiossa | RIM-Litessä ei ole siihen linjoja, joten radio pysyy kanavalla, jolle se on asetettu. [RIM-Maxtrac-kortin](#kanavan-vaihtaminen-rim-maxtrac-kortilla) ajuri voi vaihtaa 4 kanavan välillä, mutta sitä ei ole kokeiltu oikealla kortilla |
| CTCSS-kohinasalpa | CTCSS-tulo luetaan, mutta sitä ei käytetä |
| Useiden ohjaussolmujen koe oikeilla palvelimilla | Niitä on kokeiltu vain yhdellä tietokoneella simuloiduilla radioilla ja katkoilla |
| Muutokset pääohjaussolmun ollessa poissa | Mitään ei voi muuttaa, ennen kuin se palaa tai toinen ottaa pääroolin. Käyttäjän voi kuitenkin poistaa käytöstä |
| Radiot ja käyttäjät katkon molemmilla puolilla | Puoli, jolla ei ole yhteyttä radiosolmuun, ei kuule radiota eikä voi puhua sen kautta |
| Itsestään palaaminen | Radiosolmut, sivut ja sovellukset pysyvät toisessa ohjaussolmussa, kunnes se vikaantuu tai kunnes ne käynnistetään tai ladataan uudelleen |
| Ohjaussolmun nimen tai osoitteiden muuttaminen | Poista se ja liitä se uudelleen |
| Ohjaussolmujen välinen puhe UDP:llä | Se käyttää TCP:tä, joten huono yhteys viivästyttää sitä |
| Pääsyavaimet Android-sovelluksessa ja käyttäjille, joilla ei ole hallintaoikeuksia | He kirjautuvat salasanalla ja kertakoodilla, jos käyttävät sellaista |
| Pääsyavaimen allekirjoitus jokaisessa muutoksessa | Se vaaditaan vain ohjaussolmuja koskeviin muutoksiin. Pääohjaussolmu allekirjoittaa muut muutokset, joten siihen on luotettava |
| Useampi kuin yksi pääkäyttäjä | Jos ainoa pääkäyttäjä menettää kaikki pääsyavaimet, puhelimen ja tallennetun todennussovelluksen avaimen, kukaan ei voi hallita klusteria |
| Hallintaoikeuksien muuttaminen, käyttäjien poistaminen sekä käyttäjien, radioiden ja radiosolmujen nimeäminen uudelleen | Käyttäjän voi poistaa käytöstä ja hänen muita oikeuksiaan voi muuttaa. Puheryhmät voi nimetä uudelleen ja poistaa, ja radiosolmut ja radiot voi poistaa |
| Radion siirtäminen toiseen puheryhmään | Poista radio ja lisää se uudelleen |
| Radiosolmun varmenteen uusiminen | Solmu on liitettävä uudelleen 2 vuoden kuluttua |
| Muiden kuin levykuvasta asennettujen radiosolmujen päivitys | Asenna uusi paketti käsin |
| ESP32-S3-radiosolmun koe oikealla piirilevyllä | Sitä on ajettu vain emulaattorissa simuloidulla radiolla. Käytä sitä vain työpöydällä ja keinokuormaan |
| Levykuvien koe oikeissa tietokoneissa | Niitä on kokeiltu vain virtuaalikoneissa ja Wi-Fiä vain simuloidulla piirillä. Oikean Raspberry Pi Zero 2 W:n käynnistys, nopeus ja USB-ääni ovat testaamatta |
| Tallennus, yhteenkytkennät, hätäristikytkentä, usean puhujan sekoitus | Ei saatavilla |
| Toistimet ja dupleksi | Ajurirajapinta sallii ne. Puhumisen säännöt eivät |
| Sivun ja sovelluksen elonmerkit UDP:llä | Ne käyttävät TCP:tä, joten niistä tuleva puheenvuoro voi katketa paketteja hukkaavalla yhteydellä, katso [satelliittitesti](#satelliittiyhteydellä-kuten-starlinkillä) |
| Koe oikealla satelliittiyhteydellä | Vain simuloitua on kokeiltu |

## Käsikirjan pitäminen oikeana

- **Koodin muutos ja vastaava muutos käsikirjaan kuuluvat samaan muutosehdotukseen.** Muokkaa englanninkielistä Markdown-tiedostoa ja jätä versionumero ennalleen. Suomennos päivitetään sen jälkeen.
- **Testi vertaa englanninkielistä käsikirjaa koodiin** (`docs/manual/manual_test.go`). Se epäonnistuu, jos siitä puuttuu asetus, verkkopyyntö tai muutoksen laji tai jos jokin luvun [Ajat ja rajat](#ajat-ja-rajat) arvo ei enää täsmää. Selityksiä se ei voi tarkistaa, joten lue kohta, johon kosket.
- **Käsikirjan uusi versio** saa uuden numeron ja päivämäärän, uuden A4-PDF:n ja päivitetyn verkkokopion.
- Kaaviot ovat SVG-tiedostoja kansiossa `docs/fi/manual/images`, ja asiakirjat käyttävät niiden PNG-kopioita.
- Mitään todellista asennusta koskevaa ei kuulu tänne. Käytä `example.com`-nimiä.
