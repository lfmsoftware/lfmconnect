[English](../first-radio-test.md) | **Suomi**

# Ensimmäinen koe oikealla radiolla

Versio 0.4 · 22.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai (valintasi mukaan) mikä tahansa uudempi versio (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.4. Englanninkielinen asiakirja on ensisijainen.*

LFMconnectilla ihmiset voivat puhua radion kautta verkkosivulta. Radion vieressä on pieni tietokone, *radiosolmu*. USB-kortti, *radioliitäntä*, yhdistää nämä kaksi. Tämä sivu opastaa sinut ketjun ensimmäisen kokeen läpi, pöydällä olevasta kortista radioon, jossa on keinokuorma. Sinun ei tarvitse tuntea projektia.

**Mitään tästä ei ole kokeiltu oikealla laitteistolla.** Ohjelmisto on testattu vain simuloidulla kortilla. Tiedot kortin toiminnasta ja alla olevasta kaapelista ovat julkaistuista asiakirjoista. Sanalla **Mittaa** merkityt kohdat ovat ne, joista olemme vähiten varmoja. Varaudu siihen, että jokin on väärin, ja lopeta, kun niin käy.

## Ennen kuin aloitat

Kokeen tekee kaksi ihmistä puhelinyhteydessä:

- **Sinä** radion luona. Sinä kytket, mittaat ja kuuntelet.
- **Pääkäyttäjä** missä tahansa. Hän käyttää ohjaussolmun hallintasivua.

Aikaa kuluu noin kaksi tuntia, ja tarvitset:

- Raspberry Pi 4:n tai 5:n, jolla on oma virtalähde, vähintään 8 Gt:n muistikortin ja verkkokaapelin
- näytön ja näppäimistön Pi:tä varten sekä tietokoneen, jolla voi kirjoittaa muistikortteja
- Repeater Builder RIM-Lite -kortin ja sen USB-kaapelin
- yleismittarin, juotoskolvin, kaksi korttiin sopivaa 9-napaista D-liitintä ja alla mainitut osat
- osiin B ja C radion, sen virtalähteen, **keinokuorman**, joka sopii antenniliittimeen ja kestää radion tehon, sekä toisen vastaanottimen, esimerkiksi käsiradion

### Turvallisuus

1. **Radio voi lähettää milloin tahansa, kun se on kytketty korttiin.** Pidä keinokuorma kiinni siitä hetkestä, kun radio saa virran, kokeen loppuun asti. Älä kytke tässä kokeessa antennia.
2. **Pidä radion virtakytkin käden ulottuvilla.** Jos radio lähettää, vaikka sen ei pitäisi, sammuta se ensin ja kysy syytä vasta sitten.
3. **Aseta radion oma lähetysaikaraja** 1 tai 2 minuuttiin, jos siinä on sellainen. Se toimii, vaikka kaikki muu pettäisi.
4. **Käytä pienintä tehoa ja taajuutta, jota saat käyttää.** Signaalia vuotaa hieman ulos myös keinokuorman kanssa.
5. **Jätä radio pois päältä, kun kukaan ei ole sen vieressä**, kunnes vaihe 7 on osoittanut, että kortti lopettaa lähetyksen itse.

## Osa A: pelkkä kortti

Tässä osassa radiota ei ole kytketty, joten mikään ei voi lähettää.

### 1. Tee testiliitin

Kortin liittimessä on nämä nastat:

| Nasta | Signaali | Suunta |
| --- | --- | --- |
| 1 | Merkkiääni, ei käytössä | Kortista |
| 2 | Lähetysääni | Kortista |
| 3 | Kohinasalpa (COS): alhaalla, kun radio vastaanottaa | Korttiin |
| 4 | Äänisalpa (CTCSS), ei vielä käytössä | Korttiin |
| 5 | PTT: alhaalla, kun radion on lähetettävä | Kortista |
| 6 | Vastaanottoääni | Korttiin |
| 7 | ”PC OK”, alhaalla, kun USB-yhteys toimii | Kortista |
| 8, 9 | Maa | |

Nastat ovat RIM-Lite **V2**:n piirustuksesta. Kortissa on myös kolme valoa: **HB** kertoo USB-liikenteestä, **PC_OK** toimivasta ohjelmasta ja **PTT** lähetyksestä. Etsi kortista juotossilta, jossa lukee **SJ1**. Sen on oltava auki, koska sulkeminen poistaa käytöstä kortin oman suojapiirin. Jos korttiisi on painettu jokin toinen versio, kerro pääkäyttäjälle, ennen kuin kytket mitään.

Yhdistä irtonaisessa liittimessä nastat 3 ja 5 ja kytke nastojen 2 ja 6 väliin 10 kΩ:n vastus. Silloin kortti kuulee itsensä. Jätä nastoihin 5 ja 8 tilaa yleismittarille.

### 2. Asenna radiosolmu

Pääkäyttäjä tekee ensin tämän:

1. Varmuuskopioi ohjaussolmu ja päivitä se julkaisuun 0.4.0 tai uudempaan, koska vanhemmissa ei ole tarvitsemaasi levykuvaa. **Julkaisu 0.2.0 tai vanhempi ei voi enää käynnistyä näillä tiedoilla, kun radiosolmu on lisätty.**
2. Lisää **TEST**-tyyppinen puheryhmä vain tätä koetta varten. Älä lisää siihen papukaijaa äläkä anna oikeuksia kenellekään muulle.
3. Valitse kohdassa **Hallinta** toiminto **Lisää radiosolmu** ja anna solmulle nimi.
4. Lähetä radion luona olevalle henkilölle liittämiskoodi `lfmconnect-enrol.txt` ja saman julkaisun levykuva `lfmconnect-node-rpi_VERSION.img.xz`. Koodi on yhtä salainen kuin salasana.

Sinä:

1. Kirjoita levykuva muistikortille ohjelmalla [Raspberry Pi Imager](https://www.raspberrypi.com/software/). Valitse käyttöjärjestelmäksi **Use custom** ja levykuvatiedosto. Jos Imager tarjoaa asetusten muuttamista, vastaa **No**.
2. Irrota kortti ja laita se takaisin. Näkyviin tulee levyasema **LFMCONNECT**. Jos Windows haluaa alustaa kortin toisen osan, vastaa **Peruuta**. Kopioi `lfmconnect-enrol.txt` asemaan.
3. Vaiheissa 3 ja 7 sinun on kirjoitettava Pi:hin komentoja. Tee samaan asemaan tekstitiedosto `admin-password.txt`, jossa on yhdellä rivillä vähintään 12 merkin salasana.
4. Poista asema turvallisesti ja laita kortti Pi:hin. Kytke näyttö, näppäimistö ja verkkokaapeli ja sitten virta. Ensimmäinen käynnistys kestää muutaman minuutin.
5. Paina Alt+F2 ja kirjaudu käyttäjänä `lfmadmin` omalla salasanallasi.

Pääkäyttäjä valitsee **Päivitä**, ja solmun tilana pitäisi olla **Yhteydessä**. Jos Raspberry Pi 4 ei käynnisty, sen piirilevy voi tarvita [uudemman käynnistysohjelman](../../deploy/node/README.fi.md#2b-raspberry-pi). Jos se ei auta, kerro pääkäyttäjälle: myös tietokone, jossa on Debian tai Raspberry Pi OS, käy, kun siihen asennetaan [paketti](../../deploy/node/README.fi.md).

### 3. Kytke kortti

Kytke kortti Pi:hin testiliitin paikallaan. Suorita sitten:

```sh
lfm-node -cards
```

Komennon pitäisi näyttää yksi kortti, jonka nimessä on `0d8c`, eikä yhtään riviä, jolla lukee *cannot be used*. Komento ei voi lähettää.

### 4. Ota kortti käyttöön

Pääkäyttäjä valitsee solmun kohdalta **Lisää radio** ja:

- antaa radiolle nimen ja valitsee TEST-puheryhmän
- valitsee kortin ja tyypiksi **Repeater Builder RIM-Lite**
- jättää tasot 50 ja 10 prosenttiin ja kohinasalvan linjaksi **alhaalla (tavallinen)**

Sivulla lukee nyt **Kohinasalpa kiinni**, ja äänen taso liikkuu tuskin lainkaan. Valon **PC_OK** pitäisi palaa. Jos se ei pala, kortti ei käynnistä radion lähetystä lainkaan. Kirjaa se muistiin ja lopeta tähän.

### 5. Testaa testiliittimellä

Mittaa jännite nastojen 5 ja 8 väliltä. Odota muutamaa volttia. Sitten pääkäyttäjä valitsee **Testilähetys** kahdesti, koska painike kysyy ensin vahvistusta. Seuraavien 5 sekunnin aikana:

| Kohde | Mitä pitäisi tapahtua |
| --- | --- |
| Nasta 5 | Laskee lähes 0 volttiin ja palaa lopussa |
| Kortti | Valo **PTT** palaa |
| Sivu | **Kohinasalpa auki** ja **LÄHETTÄÄ** |
| Sivu | Vastaanotettu ääni nousee selvästi |

Pääkäyttäjä voi nostaa lähetystasoa ja säätää kanssasi kortin vastaanottopotentiometriä, kunnes äänen huiput ovat noin −12 dB.

### 6. Irrota USB-liitin

Pääkäyttäjä avaa päivystäjän sivun ja pitää puhepainiketta pohjassa. Irrota samalla kortin USB-liitin.

- Sivun pitäisi näyttää kortti puuttuvana sekunnissa tai kahdessa.
- Laita liitin takaisin **samaan** USB-porttiin. Nastan 5 on pysyttävä ylhäällä, vaikka pääkäyttäjä pitäisi yhä painiketta pohjassa. Kortin pitäisi toimia uudelleen muutamassa sekunnissa.

### 7. Lopettaako kortti lähetyksen itse?

Tämä on tärkein vaihe. Kortissa on piiri, *puuttuvan pulssin ilmaisin*, joka seuraa USB-liikenteen valoa ja katkaisee PTT:n noin 1,1 sekuntia sen jälkeen, kun valo lakkaa vilkkumasta. Näin tulkitsemme piirustusta. Seuraa nastan 5 jännitettä ja valoa **PC_OK**. Pääkäyttäjä pitää puhepainiketta pohjassa, jotta nasta 5 on alhaalla, ja sinä jäädytät ohjelman:

```sh
sudo systemctl kill -s STOP lfm-node
```

Mittaa, kuinka kauan kestää, ennen kuin nasta 5 nousee:

| Aika | Merkitys |
| --- | --- |
| Enintään 2 sekuntia, ja **PC_OK** sammuu | Kortti teki sen. Tätä toivomme |
| Noin 4–6 sekuntia | Kortti ei tehnyt sitä. Pi huomasi jäätyneen ohjelman ja katkaisi PTT:n. Radiota ei silloin saa jättää valvomatta |
| Kauemmin tai ei koskaan | **Lopeta koe tähän.** Älä kytke radiota |

Ohjelma käynnistyy itsestään uudelleen noin 10 sekunnissa. Tee vaihe kolme kertaa.

Tee sitten sama niin, että ohjelma lopetetaan väkisin. Nastan 5 pitäisi nousta lähes heti:

```sh
sudo systemctl kill -s KILL lfm-node
```

## Osa B: vastaanotto

### 8. Tee kaapeli

Tämä kaapeli on Motorola **CM360**:lle ja sen takana olevalle 16-napaiselle lisälaiteliittimelle. Nastanumerot ja tasot ovat Motorolan CM-sarjan perushuolto-oppaasta. **Jos radio on jokin muu, etsi samat viisi signaalia sen huolto-oppaasta ja lähetä suunnitelma ensin pääkäyttäjälle.**

| Kortin nasta | Välissä | CM360:n nasta | Signaali |
| --- | --- | --- | --- |
| 5 | **Schottky-diodi**, esimerkiksi BAT85 tai 1N5817, raita (katodi) korttiin päin | 3 | PTT. Radio vetää linjan 3,3 volttiin, ja alhaalla oleva linja tarkoittaa lähetystä |
| 2 | 4,7 kΩ:n vastus | 2 | Mikrofoniääni. Tulo on 500 Ω ja hyvin herkkä: 80 mV antaa 60 % täydestä deviaatiosta |
| 6 | Suoraan | 11 | Vastaanottoääni, 330 tai 660 mV |
| 3 | Suoraan | 8 | Kohinasalpa. Nasta tekee sen, mitä radioon on ohjelmoitu |
| 8 ja 9 | Suoraan | 7 | Maa |

- **Älä koskaan kytke CM360:n nastoja 1, 9, 13, 15 tai 16.** Nastat 1, 15 ja 16 ovat kaiutinlähtö, joka ei saa koskettaa maata, nastassa 13 on 13,8 V ja nasta 9 on hätätulo. Nastassa 4 on akkujännite. Eristä teipillä tai kutistesukalla jokainen johto, joka päättyy niihin.
- Vastus vaimentaa kortin lähdön noin kymmenesosaan. Ilman sitä radio yliohjautuu ja ääni säröytyy helposti.
- **Älä jätä diodia pois.** Kun kortissa ei ole virtaa, esimerkiksi kun Pi on sammutettu tai USB-liitin irti, kortti itse ottaa virtaa PTT-linjasta. Laskemme, että linja putoaa noin 0,75 volttiin, ja radio lähettää alle noin 0,66 voltin jännitteellä. Ero on liian pieni. Diodi lisää siihen noin 0,3 V. Tavallinen piidiodi lisää liikaa, joten radio ei ehkä lähettäisi lainkaan.
- Kortissa on omat kondensaattorit äänilinjoissa, joten kaapeliin niitä ei tarvita.
- **Nasta 8 on ohjelmoitava** radion ohjelmointiohjelmalla (CPS) lähdöksi, joka kertoo kanavan olevan varattu tai kantoaallon havaituksi ja joka on aktiivisena alhaalla. Jos ohjelma tarjoaa vaihtoehdon, aseta nastan 11 vastaanottoääni suodatetuksi ja sellaiseksi, jonka kohinasalpa mykistää.

Tarkista valmis kaapeli yleismittarilla: jokainen taulukon yhteys, eikä yhteyttä vierekkäisten nastojen välillä.

### 9. Vastaanota

1. Jätä **PTT kytkemättä**: irrota johto kortin nastasta 5 tai älä juota sitä vielä.
2. Kytke keinokuorma radioon. Valitse käsin kanava ja pienin teho. Käynnistä radio.
3. **Mittaa** jännite CM360:n nastojen 8 ja 7 väliltä ensin hiljaisuudessa ja sitten, kun toinen vastaanotin, jota nyt käytetään lähettimenä, lähettää kanavalla. Jännitteen pitäisi olla ylhäällä hiljaisuudessa ja alhaalla kutsun aikana.
4. Kytke kaapeli korttiin. Puhu käsiradioon pienimmällä teholla muutaman metrin päästä.

| Kohde | Mitä pitäisi tapahtua |
| --- | --- |
| Hiljaisuus | Sivulla lukee **Kohinasalpa kiinni** |
| Kutsu | **Kohinasalpa auki**, ja pääkäyttäjä kuulee sinut |
| Normaali puheäänesi | Huiput ovat sivulla noin −12 dB |

Jos kohinasalpa toimii väärin päin, pääkäyttäjä muuttaa kohdan **Kun radio vastaanottaa, sen kohinasalvan linja on** arvoon **ylhäällä**. Säädä äänen taso ensin potentiometrillä ja vasta sitten sivun vastaanottotasolla. Käytä valintaa **Vahvista heikkoa vastaanottosignaalia** vain, jos molemmat ovat suurimmillaan ja ääni on silti heikko.

## Osa C: lähetys keinokuormaan

### 10. Lähetä ensimmäisen kerran

1. Sammuta radio. Kytke PTT-johto. Tarkista, että keinokuorma on kiinni.
2. **Irrota kortin USB-kaapeli ja käynnistä sitten radio.** Se ei saa lähettää. **Mittaa** jännite CM360:n nastojen 3 ja 7 väliltä: sen pitäisi olla selvästi yli 0,66 V, noin 1 V. Jos se on alle 0,9 V, sammuta radio ja lopeta. Sammuta radio ja kytke USB-kaapeli takaisin.
3. Pääkäyttäjä asettaa lähetystasoksi **10 %**.
4. Käynnistä radio. **Se ei saa nyt lähettää.** Jos se lähettää, sammuta se ja lopeta.
5. Viritä toinen vastaanotin kanavalle muutaman metrin päässä. Pidä käsi radion virtakytkimellä.
6. Pääkäyttäjä valitsee **Testilähetys**. Radio lähettää ääntä 5 sekuntia ja lopettaa. **Mittaa** sillä aikaa nasta 3: jännitteen pitäisi olla alle 0,5 V.

Jos lähetys ei lopu itsestään, sammuta radio ja lopeta koe.

### 11. Säädä lähetystaso

Pääkäyttäjä nostaa tasoa 10 prosentin askelin ja tekee jokaisen jälkeen testilähetyksen. Parasta on mitata deviaatio: testiäänen pitäisi antaa 60 % suurimmasta deviaatiosta, jonka kanava sallii. Se on 1,5 kHz 12,5 kHz:n kanavalla ja 3 kHz 25 kHz:n kanavalla. Jos et voi mitata sitä, nosta tasoa, kunnes testiääni on suunnilleen yhtä voimakas kuin kutsu toisesta radiosta. Lopeta, kun se ei enää voimistu tai alkaa kuulostaa karhealta.

Jos 100 % on liian heikko, vaihda vastus 2,2 kΩ:n vastukseen. Jos 10 % on liian voimakas, käytä 10 kΩ:n vastusta.

### 12. Puhukaa molempiin suuntiin

1. Pääkäyttäjä puhuu, ja sinä kuuntelet toisella vastaanottimella. Katkeaako sanojen alku tai loppu? Kuuluuko hurinaa?
2. Sinä kutsut käsiradiolla, ja pääkäyttäjä vastaa heti. Tehkää tämä kymmenen kertaa.
3. Kun pääkäyttäjä puhuu, katkaise Pi:n verkko irrottamalla sen kaapeli. Radion on lopetettava noin sekunnissa.
4. Kun pääkäyttäjä puhuu, tee vaihe 7 vielä kerran radion kanssa. Lähetyksen on loputtava samassa ajassa kuin aiemmin.
5. Muuttakaa tasoja, kun kukaan ei puhu. Radio ei saa lähettää, kun pääkäyttäjä valitsee **Tallenna**.

Sammuta radio, kun olette valmiit.

## Mitä lähetät takaisin

Pääkäyttäjä valitsee solmun kohdalta **Tallenna raportti** vaiheen 6, vaiheen 9 ja vaiheen 12 kohdan 3 jälkeen. Ohjelman jäädyttäminen tai lopettaminen tyhjentää raportin, joten tallentakaa se ennen sitä. Tiedostoissa ei ole nimiä, osoitteita, avaimia eikä sarjanumeroita. Lue ne ennen lähettämistä ja lisää nämä vastaukset. Myös valokuva kortista on hyödyllinen, ilman sen sarjanumeroa.

```text
Kortti ja siihen painettu versio:
Radion malli:
Tietokone (Pi 4 tai 5, muisti):

 3. Kortti löytyi (kyllä/ei):
 5. Nasta 5 levossa / lähetyksessä (V):
    PC_OK-valo paloi (kyllä/ei). SJ1 auki (kyllä/ei):
    Testiliitin toimi (kyllä/ei):
 6. Toimi uudelleen irrotuksen jälkeen (kyllä/ei). PTT pysyi pois päältä (kyllä/ei):
 7. Jäädytetty ohjelma, sekunteja PTT:n katkeamiseen, 3 kertaa:
    Lopetettu ohjelma, sekunteja:
 9. CM360:n nasta 8 hiljaisuudessa / kutsun aikana (V):
    Käytetty vastaanottotaso ja potentiometrin asento:
10. CM360:n nasta 3 USB irrotettuna / levossa / lähetyksessä (V):
    Radio ei lähettänyt käynnistyessään (kyllä/ei). Testiääni loppui itsestään (kyllä/ei):
11. Käytetty lähetystaso ja deviaatio, jos mitattiin:
    Käytetty vastus:
12. Sanojen alku tai loppu katkesi:
    Hurinaa tai muuta häiriöääntä:
    Verkko irrotettu, sekunteja radion lähetyksen loppumiseen:

Mitä tahansa outoa, kellonajan kanssa:
```

## Jos jokin menee vikaan

| Ongelma | Kokeile |
| --- | --- |
| Solmu ei saa yhteyttä | `sudo journalctl -u lfm-node -n 50` näyttää syyn. Tarkista verkko ja se, onko koodi vanhentunut |
| Korttia ei löydy | Toinen USB-kaapeli tai -portti. Komennon `lsusb` pitäisi näyttää rivi, jossa on `0d8c` |
| *Korttia ei löydy*, kun olet siirtänyt kortin | Kortti, jolla ei ole sarjanumeroa, tunnetaan USB-portistaan. Laita se takaisin, tai pääkäyttäjä valitsee sen uudelleen |
| Testilähetys ei käynnisty | Kohinasalpa on auki tai joku puhuu. Tarkista kohinasalvan linja ja sen asetus |
| Pi käynnistyy uudelleen tai kortti katoaa, kun radio lähettää | Radiotaajuista energiaa tai heikko virtalähde. Siirrä keinokuorma kauemmas, käytä lyhyempää USB-kaapelia ja Pin omaa virtalähdettä |
| Hurinaa | Pi ja radio käyttävät eri virtalähteitä. Kirjaa, katoaako hurina, kun Pi toimii akulla |

## Mihin tämä versio ei pysty

- Vaihtamaan kanavaa. RIM-Litessä ei ole siihen linjoja, joten radio pysyy kanavalla, jonka valitset käsin.
- Käyttämään äänisalvan tuloa.
- Lähettämään puheen aivan viimeistä hetkeä, noin sekunnin kymmenesosaa, ennen PTT:n katkaisua. Vaihe 12 näyttää, huomaako kukaan sitä.

## Lähteet

- RIM-Lite V2:n kytkentäkaavio, päivätty 3.5.2020, ja tuotesivu, Repeater Builder (`repeater-builder.com`). Sen valmistaja on julkaissut myös kaapelin Motorola Maxtracille ja GM300:lle, joissa on samanlainen 16-napainen liitin. Siinä käytetään samoja nastoja PTT:lle, puheelle, vastaanottoäänelle ja maalle, mutta kohinasalvan linja on nastassa 12 ja aktiivisena ylhäällä.
- Motorola *CM Series Basic Service Manual*, lisälaiteliittimen nastataulukko ja äänitasot.
- C-Media CM119:n tietolehti, ohjauslinjojen osalta.
