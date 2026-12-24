[English](../../design/control-node-hardening.md) | **Suomi**

# LFMconnect: ohjaussolmun koventaminen

Versio 0.2 · 24.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai uudempi (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.2. Englanninkielinen asiakirja on ensisijainen.*

## Yhteenveto

Jokaisen ohjaussolmun palvelimen pitäisi täyttää samat vaatimukset riippumatta siitä, missä se toimii ja miten se on asennettu. Koventaminen tarkoittaa palvelimen suojaamista niin, että hyökkääjälle jää mahdollisimman vähän mahdollisuuksia. Tässä asiakirjassa luetellaan vaatimukset ja kerrotaan, mitkä niistä asetustiedosto `deploy/control/cloud-init.yaml` täyttää jo nyt.

**SSH:n ei pitäisi olla auki koko internetille.** Suositeltu tapa päästä palvelimelle on pääsypalvelu, esimerkiksi Cloudflare. Se tarkistaa, kuka olet, ennen kuin yhteys pääsee palvelimelle. Tämä on suositus eikä vaatimus: WireGuard, kiinteä osoite tai jokin muu pääsypalvelu käy yhtä hyvin, jos se täyttää samat säännöt. Minkä tahansa tavan valitsetkin, rinnalla on oltava toinen tapa, joka ei ole riippuvainen ensimmäisestä.

Tämä versio on ehdotus. Luvussa [Avoimet ehdotukset](#avoimet-ehdotukset) on se, mitä ei ole vielä päätetty.

## Miten vaatimuksia luetaan

- **Pakollinen:** palvelin, joka ei täytä vaatimusta, ei saisi välittää oikeaa radioliikennettä.
- **Suositus:** täytä vaatimus, ellei ole syytä jättää sitä täyttämättä. Kirjaa syy klusterin omiin yksityisiin muistiinpanoihin, älä projektin tietovarastoon.
- **Asetustiedosto** kertoo, täyttääkö tiedostolla `cloud-init.yaml` asennettu palvelin vaatimuksen alusta asti. Jos palvelin on asennettu käsin pelkällä tiedostolla `compose.yaml`, siinä on vain kontin suojaus (C1–C3). Kaikki muu on tehtävä käsin.

Vaatimukset koskevat palvelinta ja sen käyttöjärjestelmää. LFMconnectin käyttäjätilit, oikeudet ja protokollat on kuvattu yleissuunnitelmassa ja teknisessä käsikirjassa.

## Vaatimukset

### Ylläpitäjien pääsy

| Nro | Vaatimus | Taso | Asetustiedosto |
| --- | --- | --- | --- |
| A1 | SSH hyväksyy vain avaimet. Root-tunnuksella ja salasanalla ei voi kirjautua | Pakollinen | Kyllä |
| A2 | Portti 22 ei ole auki kaikille osoitteille | Pakollinen | Vasta, kun olet asettanut omat osoitteesi |
| A3 | SSH:hon pääsee pääsypalvelun kautta, joka vaatii kaksivaiheisen kirjautumisen, tai WireGuardilla | Suositus | Ei |
| A4 | Palvelimelle on kaksi toisistaan riippumatonta tapaa päästä, ja molemmat on testattu | Pakollinen | Ei |
| A5 | Jokaisella ylläpitäjällä on oma SSH-avain, joka on suojattu tunnuslauseella tai säilytetään fyysisessä turva-avaimessa. Avain poistetaan, kun henkilö jättää tehtävän | Pakollinen | Yksi avain |
| A6 | SSH-tunnelit johtavat vain käyttöönotto-ohjelmaan, `localhost:8445` | Pakollinen | Kyllä |
| A7 | Pilvipalveluntarjoajan, DNS-palvelun ja pääsypalvelun tileillä on kaksivaiheinen kirjautuminen | Pakollinen | Ei voi asettaa siinä |

Tunnus `lfmadmin` saa root-oikeudet ilman salasanaa. Sen SSH-avain on siis avain koko palvelimeen, ja siksi A5 on pakollinen.

### Verkko

| Nro | Vaatimus | Taso | Asetustiedosto |
| --- | --- | --- | --- |
| N1 | Palvelimen palomuuri hylkää kaiken, mitä ei ole luvussa [Portit](#portit) | Pakollinen | Kyllä |
| N2 | Jos palveluntarjoajalla on oma palomuuri, siinä on samat säännöt | Suositus | Ei voi asettaa siinä |
| N3 | Käyttöönotto-ohjelma kuuntelee vain palvelimen loopback-osoitetta | Pakollinen | Kyllä |
| N4 | Uusia SSH-yhteyksiä hyväksytään enintään 10 minuutissa | Suositus | Kyllä |
| N5 | Palvelimella ei ole mitään muuta, mikä on auki verkkoon | Pakollinen | Kyllä |

### Käyttöjärjestelmä

| Nro | Vaatimus | Taso | Asetustiedosto |
| --- | --- | --- | --- |
| S1 | Debian 13 tai muu järjestelmä, johon tulee edelleen tietoturvapäivityksiä | Pakollinen | Kyllä |
| S2 | Tietoturvapäivitykset asentuvat itsestään, ja palvelin käynnistyy uudelleen, kun ne vaativat sitä | Pakollinen | Kyllä, kello 03.30 palvelimen aikaa |
| S3 | Myös Debianin ulkopuoliset ohjelmat, esimerkiksi pääsypalvelun ohjelma, päivitetään | Pakollinen | Mitään ylimääräistä ei asenneta |
| S4 | Ydin ei noudata verkon uudelleenohjauksia ja piilottaa osoitteensa ja lokinsa tavallisilta käyttäjiltä | Suositus | Kyllä |
| S5 | Kello pysyy oikeassa ajassa verkon avulla, koska kertakoodit ja varmenteet tarvitsevat oikean ajan | Pakollinen | Ei aseta sitä. Tarkista |

### LFMconnectin kontti

| Nro | Vaatimus | Taso | Asetustiedosto |
| --- | --- | --- | --- |
| C1 | Kontti toimii tavallisen käyttäjän oikeuksilla, ilman Linuxin erityisoikeuksia (capabilities) ja ilman keinoa saada lisää oikeuksia | Pakollinen | Kyllä |
| C2 | Sen tiedostojärjestelmää voi vain lukea, datakansiota lukuun ottamatta | Pakollinen | Kyllä |
| C3 | Sen muistin ja prosessien määrä on rajattu | Suositus | Kyllä |
| C4 | Vain kontin käyttäjä ja root voivat avata datakansion | Pakollinen | Kyllä |
| C5 | Uusin julkaisu asennetaan kuukauden kuluessa | Suositus | Käsin komennolla `lfm-update` |

### Varmuuskopiot ja lokit

| Nro | Vaatimus | Taso | Asetustiedosto |
| --- | --- | --- | --- |
| B1 | Varmuuskopio tehdään ennen jokaista päivitystä ja suurempien muutosten jälkeen | Pakollinen | `lfm-update` tekee sen, jos annat sille versionumeron |
| B2 | Varmuuskopioista säilytetään salattu kopio muualla kuin palvelimella | Pakollinen | Käsin |
| B3 | Palautusta uudelle palvelimelle on harjoiteltu | Suositus | Käsin |
| B4 | Myös kirjautumisten ja järjestelmän lokit säilytetään muualla kuin palvelimella | Suositus | Ei |

## Portit

| Portti | Kenelle auki | Käyttö |
| --- | --- | --- |
| TCP 443 | Kaikille | Verkkosivut ja verkkosivujen varmenne |
| TCP 8444 | Kaikille | Radiosolmut |
| UDP 8443 | Kaikille | Ääni ja radiosolmujen elonmerkit |
| TCP 22 | Ei kenellekään tai vain nimetyille osoitteille | SSH, valitun tavan mukaan |
| UDP 51820 | Kaikille, vain jos WireGuard on käytössä | WireGuard |

Nämä portit välittävät radioliikenteen, eikä SSH:n pääsypalvelu muuta niitä. LFMconnectin DNS-nimien on edelleen osoitettava suoraan palvelimeen, ilman verkkoliikenteen välityspalvelinta.

## Tavat päästä SSH:hon

| | Cloudflare | WireGuard | Kiinteä osoite | Avataan tarvittaessa |
| --- | --- | --- | --- | --- |
| Miten se toimii | Palvelimella oleva ohjelma ottaa yhteyden Cloudflareen. Sinä kirjaudut ensin sinne | Tietokoneesi liittyy palvelimen kanssa samaan yksityiseen verkkoon | Palomuuri päästää läpi vain oman osoitteesi | Palveluntarjoajan palomuuri pitää portin 22 kiinni. Avaat sen nykyiselle osoitteellesi palveluntarjoajan hallintasivulla |
| SSH:n avoin portti | Ei ole | UDP 51820 | TCP 22 kyseiselle osoitteelle | TCP 22 hetken aikaa |
| Toimii mistä tahansa verkosta | Kyllä | Kyllä, jos verkko päästää UDP:n läpi | Ei | Kyllä |
| Kaksivaiheinen kirjautuminen ennen SSH:ta | Kyllä, jos vaadit sitä | Ei, vain avain | Ei | Kyllä, palveluntarjoajalla |
| Mistä se riippuu | Cloudflaresta ja siellä olevasta verkkotunnuksesta | Ei mistään palvelimen ulkopuolella | Siitä, että internetyhteytesi osoite pysyy samana | Palveluntarjoajan hallintasivusta |
| Lisäohjelma tietokoneellasi | `cloudflared` | WireGuard | Ei ole | Ei ole |
| Mihin se sopii | **Suositeltu ensimmäinen tapa** | Ensimmäinen tai toinen tapa | Ensimmäinen tai toinen tapa | **Suositeltu toinen tapa** |

Kaikki neljä toimivat käyttöönotto-ohjelman kanssa, koska jokainen niistä välittää tavallista SSH:ta tunneleineen.

### Muun palvelun valitseminen

Cloudflaren tilalla voi käyttää toista pääsypalvelua, jos se täyttää nämä säännöt:

1. Se ei tarvitse palvelimelle avointa SSH-porttia.
2. Se päästää sisään vain nimetyt ihmiset, joilla on kaksivaiheinen kirjautuminen.
3. Palvelimen omat SSH-avaimet pysyvät käytössä, joten murto palveluun ei yksin avaa palvelinta.
4. Se välittää tavallista SSH:ta tunneleineen käyttöönotto-ohjelmaa ja varmuuskopioiden kopiointia varten.
5. Sen voi poistaa asentamatta palvelinta uudelleen.

## Suositus: Cloudflare

Cloudflare tarjoaa useita tapoja välittää SSH:ta. Tähän sopii **SSH, jossa cloudflared on omalla tietokoneellasi**, yhdessä omien SSH-avaintesi kanssa:

- Yhteys on salattu koko matkan tietokoneeltasi palvelimelle. Cloudflare välittää sen mutta ei voi lukea sitä, kunhan tarkistat palvelimen avaimen ensimmäisellä yhteydellä.
- Vaikka joku pääsisi Cloudflaren tilille, hän tarvitsee silti ylläpitäjän SSH-avaimen.
- Palvelimen SSH-asetukset pysyvät sellaisina kuin asetustiedosto ne teki.

Kaksi muuta tapaa on hyvä tuntea:

- **Access for Infrastructure** korvaa SSH-avaimet lyhytikäisillä varmenteilla ja voi tallentaa komennot. Silloin palvelimen on luotettava Cloudflaren varmenteisiin, ja tallennetut komennot kulkevat Cloudflaren kautta. Se tarvitsee jokaiselle tietokoneelle suuremman asiakasohjelman.
- **Selaimessa toimiva pääte** ei tarvitse tietokoneellesi mitään, mutta se ei voi avata tunnelia, joten käyttöönotto-ohjelmaan ei pääse sillä.

### Mitä siihen tarvitaan

- Verkkotunnus, jonka DNS on Cloudflaressa.
- Oma nimi SSH:lle suoraan verkkotunnuksen alla, esimerkiksi `ssh-cn1.example.com`. LFMconnectin käyttämien nimien välitys pidetään pois käytöstä.
- Ilmainen taso riittää pienelle ryhmälle. Joulukuussa 2026 siihen kuuluu 50 käyttäjää, ja lokit säilyvät enintään 24 tuntia. Maksullinen taso maksaa 7 Yhdysvaltain dollaria kuukaudessa käyttäjää kohti, ja siinä lokit säilyvät enintään 30 päivää.

### Käyttöönotto

Vaiheet ovat [ohjaussolmun ylläpitäjän ohjeessa](../guides/control-node-admin.md#esimerkki-ssh-cloudflaren-kautta) yhtenä esimerkkinä pääsypalvelusta. Näiden vaatimusten kannalta tärkeää on tämä:

1. Uudella palvelimella ei ole vielä tunnelia. Ota ensimmäinen yhteys omasta osoitteestasi ja vertaa palvelimen avainta siihen, joka näkyy palveluntarjoajan konsolissa.
2. Päätä Cloudflaressa, kuka saa ottaa yhteyden, ja vaadi kaksivaiheinen kirjautuminen, **ennen kuin** uusi nimi lisätään DNS:ään.
3. Pidä tunnelin asetustiedosto palvelimella ja siinä ainoana palveluna SSH. Cloudflaren hallintanäkymästä ohjattu tunneli voitaisiin muuttaa siellä niin, että se pääsee palvelimen muihinkin palveluihin.
4. Lisää Cloudflaren pakettivarasto automaattisiin päivityksiin. Debianin omat päivitykset eivät kata sitä.
5. Testaa toinen tapa, ennen kuin suljet portin 22, ja pidä yksi istunto auki, kunnes uusi yhteys on toiminut.

### Hyvä tietää

- **Tunneli lähtee palvelimelta** Cloudflaren TCP- ja UDP-porttiin 7844. Asetustiedosto ei rajoita lähtevää liikennettä, joten palomuuria ei tarvitse muuttaa.
- **Palvelimen omassa lokissa jokainen yhteys näyttää paikalliselta.** Cloudflaren loki kertoo, kuka kirjautui, ja palvelimen loki, mitä SSH-avainta käytettiin.
- **Ohjelman `cloudflared` päivitys voi katkaista avoimen SSH-istunnon.** Se ei vaikuta radioliikenteeseen.
- **Tunnelin tunnistetiedot ovat salaisia.** Älä kirjoita niitä asetustiedostoon, koska palveluntarjoaja säilyttää sen.

## Toinen tapa päästä palvelimelle

Pääsypalvelu voi pettää. Marraskuun 18. päivänä 2025 useimmat uudet kirjautumiset Cloudflare Accessiin epäonnistuivat osan päivää. Radioliikenne jatkuisi sellaisessa tilanteessa, mutta kukaan ei voisi ylläpitää palvelinta.

**Palveluntarjoajan konsoli ei yksin riitä.** Palvelimen tunnuksilla ei ole salasanaa, joten sen kautta ei voi kirjautua. Palveluntarjoajan pelastusjärjestelmä toimii, mutta palvelin on sen ajan pois käytöstä. Säästä se viimeiseksi keinoksi.

| Ensimmäinen tapa | Suositeltu toinen tapa |
| --- | --- |
| Cloudflare tai muu pääsypalvelu | Avataan tarvittaessa palveluntarjoajan palomuurista. WireGuard, jos sellaista palomuuria ei ole |
| WireGuard | Avataan tarvittaessa, tai kiinteä osoite |
| Kiinteä osoite | WireGuard tai pääsypalvelu siltä varalta, että osoite muuttuu |

Testaa toinen tapa, kun otat sen käyttöön, jokaisen palomuurin tai SSH:n muutoksen jälkeen ja kahdesti vuodessa.

### Kunkin tavan asetukset

Tiedosto `/etc/lfmconnect/admin-addresses.nft` ratkaisee, kuka pääsee palvelimen oman palomuurin läpi:

| Tapa | Arvot |
| --- | --- |
| Kiinteä osoite | Oma osoitteesi, esimerkiksi `{ 192.0.2.10/32 }` |
| Ei lainkaan suoraa SSH:ta | `{ 127.0.0.1/32 }` arvolle `admin4` ja `{ ::1/128 }` arvolle `admin6`. Tyhjä luettelo ei toimi |
| Avataan tarvittaessa | `{ 0.0.0.0/0 }` ja `{ ::/0 }`. Silloin vain palveluntarjoajan palomuuri sulkee portin 22, joten tarkista ulkopuolelta, että se on kiinni |

WireGuard tarvitsee kaksi riviä lisää tiedoston `/etc/nftables.conf` ketjuun `input`, ennen portin 443 riviä:

```
iifname "wg0" tcp dport 22 accept
udp dport 51820 accept
```

Tarkista säännöt muutoksen jälkeen ja ota ne käyttöön:

```sh
sudo nft -c -f /etc/nftables.conf && sudo systemctl reload nftables
```

## Palvelimen tarkistaminen

Nämä komennot vain lukevat tietoja. Aja ne palvelimella asennuksen jälkeen, jokaisen muutoksen jälkeen ja kahdesti vuodessa.

| Vaatimus | Komento | Oikea vastaus |
| --- | --- | --- |
| A1, A6 | `sudo sshd -T \| grep -E '^(permitrootlogin\|passwordauth\|kbdinteractive\|allowusers\|allowtcp\|permitopen)'` | Kolmessa ensimmäisessä `no`, sitten `lfmadmin`, `local` ja vain portti 8445 |
| A2 | `cat /etc/lfmconnect/admin-addresses.nft` | Vastaa edellä valitsemaasi tapaa |
| A5 | `cat ~/.ssh/authorized_keys` | Yksi avain jokaiselle nykyiselle ylläpitäjälle |
| N1, N4 | `sudo nft list table inet lfmconnect` | `policy drop` ja vain edellä luetellut portit |
| N3, N5 | `sudo ss -tulpn` | Loopback-osoitteiden ulkopuolella vain edellä luetellut portit ja järjestelmän oma osoitepalvelu |
| S2 | `systemctl is-enabled unattended-upgrades` | `enabled` |
| S5 | `timedatectl` | `System clock synchronized: yes` |
| C1, C2, C3 | `sudo docker inspect -f '{{.Config.User}} {{.HostConfig.ReadonlyRootfs}} {{.HostConfig.CapDrop}} {{.HostConfig.SecurityOpt}} {{.HostConfig.Memory}}' lfm-control` | Käyttäjä 10001, `true`, `[ALL]`, `no-new-privileges:true` ja jokin muu luku kuin 0 |
| C4 | `sudo stat -c '%a %u' /var/lib/lfmconnect` | `700 10001` |
| B1 | `sudo lfm-backup status` | Tuore varmuuskopio, eikä yhtään vioittunutta |

Tarkista A2 myös ulkopuolelta, osoitteesta, josta ei pitäisi päästä sisään. Tämän on epäonnistuttava:

```sh
ssh -o ConnectTimeout=5 lfmadmin@cn1.lfmconnect.example.com
```

## Avoimet ehdotukset

Mitään näistä ei ole päätetty eikä tehty.

| Ehdotus | Mitä se muuttaisi |
| --- | --- |
| Tarkistuskomento, esimerkiksi `sudo lfm-check` | Tekee edellä olevat tarkistukset yhdellä komennolla. Se vain raportoi |
| SSH kiinni, kunnes osoite on annettu | Nyt asetustiedosto antaa kaikkien osoitteiden yrittää SSH-yhteyttä, kunnes muutat sen. Sisään pääsee vain avaimella |
| Allekirjoitettu ohjaussolmun kontti | `lfm-update` hylkäisi kontin, jota projekti ei ole allekirjoittanut |
| Lokit ja varmuuskopiot lähtevät itse pois palvelimelta | B2 ja B4 eivät enää olisi jonkun muistin varassa |

## Mitä on testattu

- **Testattu simuloidussa verkossa:** asetustiedoston palomuuri ja SSH-asetukset. Cloudflaren tunnelin tilalla oli pieni testiohjelma. Itse `cloudflared` hyväksyi ohjeen asetustiedoston. Suora SSH toisesta osoitteesta estyi. Tunnelin läpi toimivat kirjautuminen, tiedostojen kopiointi ja käyttöönotto-ohjelman osoite, mutta kirjautuminen root-tunnuksella ja tunneli toiseen porttiin torjuttiin. Palomuuriohjelma hyväksyi asetukset, joilla suoraa SSH:ta ei ole lainkaan, ja WireGuardin rivit.
- **Ei testattu:** oikea Cloudflare-palvelu, oikea WireGuard-yhteys, minkään palveluntarjoajan palomuuri eikä vaatimusten kokonaisuus oikealla palvelimella.

## Lähteet

Luettu 24.12.2026, englanninkielisiä:

- Cloudflare: [tavat ottaa SSH-yhteys](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/use-cases/ssh/), [SSH, jossa cloudflared on omalla tietokoneella](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/use-cases/ssh/ssh-cloudflared-authentication/), [Access for Infrastructure](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/use-cases/ssh/ssh-infrastructure-access/), [tunneli ja palomuuri](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/configure-tunnels/tunnel-with-firewall/), [asetustiedosto](https://developers.cloudflare.com/tunnel/advanced/local-management/configuration-file/), [kaksivaiheinen kirjautuminen](https://developers.cloudflare.com/cloudflare-one/access-controls/access-settings/independent-mfa/), [tasot ja hinnat](https://www.cloudflare.com/plans/sase-zero-trust.md) ja [18.11.2025 tapahtunut käyttökatko](https://blog.cloudflare.com/18-november-2025-outage/)
- LFMconnect: [tekninen käsikirja](../manual/technical-manual.md), [ohjaussolmun ylläpitäjän ohje](../guides/control-node-admin.md), [yleissuunnitelma](concept-plan.md) ja [`cloud-init.yaml`](../../../deploy/control/cloud-init.yaml)
