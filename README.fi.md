<h1 align="center">
  <img src="docs/fi/images/banner.png" alt="LFMconnect: Taktiset radioverkot, mistä tahansa. Kuuntele, puhu ja hallitse radioita verkon yli selaimella tai Android-puhelimella." width="100%">
</h1>

<p align="center">
  <a href="README.md">English</a> · <b>Suomi</b>
</p>

<p align="center">
  <a href="docs/fi/test-setup.md"><b>Kokeile ilman radiota</b></a> ·
  <a href="docs/fi/guides/README.md">Käyttöohjeet</a> ·
  <a href="docs/fi/manual/technical-manual.md">Tekninen käsikirja</a> ·
  <a href="docs/fi/design/README.md">Suunnitteluasiakirjat</a> ·
  <a href="https://github.com/lfmsoftware/lfmconnect/releases">Lataukset</a>
</p>

*Suomennos englanninkielisestä sivusta, tilanne 24.12.2026. [Englanninkielinen sivu](README.md) on ensisijainen.*

Hajautettu RoIP-ohjausjärjestelmä (radio over IP, radioliikenne IP-verkon yli):
pienet radiosolmut yhdistävät radiot ohjausklusteriin, ja ihmiset kuuntelevat,
puhuvat ja hallitsevat verkkoa selaimella tai Android-puhelimella.

> [!WARNING]
> **Tämä on varhainen testiversio. Älä luota siihen oikeassa radioliikenteessä,
> kaikkein vähiten hätätilanteessa.**
>
> - **Yhtään oikeaa radiota ei ole vielä kokeiltu.** Ohjelmisto on testattu vain
>   simuloiduilla radioilla. Ensimmäisen oikean liitäntäkortin, Repeater Builder
>   RIM-Liten, ajuria ei ole koskaan käytetty oikean kortin kanssa.
>   [Ensimmäinen koe oikealla radiolla](docs/fi/first-radio-test.md) on tehtävä
>   keinokuormaan.
> - **Radiosolmujen valmiita levykuvia ei ole kokeiltu oikeilla tietokoneilla**,
>   vain virtuaalikoneissa, ja Wi-Fiä vain simuloidulla piirillä.
> - **Pääsyavaimet puuttuvat.** Kaikki kirjautuvat salasanalla ja klusterin
>   pääkäyttäjät lisäksi kertakoodilla. Muutkin käyttäjät voivat käyttää kertakoodia,
>   ja pääkäyttäjä voi vaatia sitä.
> - **Unohdettua salasanaa ei voi vaihtaa itse.** Klusterin pääkäyttäjän on
>   lähetettävä uusi kutsulinkki. Pääkäyttäjiä voi olla vain yksi, eikä
>   palautusavainta voi vielä käyttää missään, joten pääsynsä menettänyt pääkäyttäjä
>   ei pääse takaisin.
> - **Ohjaussolmuja on vain yksi.** Jos se pysähtyy, kaikki pysähtyy.
> - **Kukaan projektin ulkopuolinen ei ole arvioinut tietoturvaa.**
>
> Tekninen käsikirja luettelee, [mitä puuttuu](docs/fi/manual/technical-manual.md#rajoitukset-ja-suunnitelmat).

## Viimeisin kehitys

Uusin julkaisu 24.12.2026 on
[0.12.0](https://github.com/lfmsoftware/lfmconnect/releases/tag/v0.12.0).

- **Raspberry Pi Zero 2 W ja Wi-Fi.** Sama muistikortin levykuva sopii nyt malleihin
  Raspberry Pi 4, 5 ja Zero 2 W, ja ne kaikki voivat käyttää kaapelin sijasta
  [Wi-Fiä](deploy/node/README.fi.md#wi-fi).
- **Radiosolmu mikro-ohjaimella.** [ESP32-S3](firmware/esp32-s3/README.fi.md):lle on
  työpöytäkokeisiin tarkoitettu laiteohjelmisto, osaluettelo ja kytkentäohje. Se
  toimii ohjaussolmun kanssa sellaisenaan. Sitä on ajettu vain emulaattorissa, joten
  seuraavaksi vuorossa on ensimmäinen koe oikealla piirilevyllä.
- **Todennussovellus kaikille.** Jokainen käyttäjä voi suojata kirjautumisensa sillä,
  ja klusterin pääkäyttäjä voi vaatia sitä.
- **Radiosolmut NATin takana.** Niiden puhe kulkee nyt UDP:llä, jonka solmu aina
  aloittaa, joten paikan päällä ei tarvita avoimia portteja.
- **Ohjaussolmun päivitys yhdellä komennolla:**
  [`sudo lfm-update 0.12.0`](deploy/control/README.fi.md#päivitys).

## Miltä se näyttää

Jokaisella puheryhmällä on oma paneeli, jossa ovat sen radiot ja kuuntelevat
päivystäjät. Tässä päivystäjä puhuu yhteen puheryhmään, kun toisesta tulee kutsu.

![Päivystäjän verkkosivu, jossa on kolme puheryhmäpaneelia: puhutaan ryhmään Pelastus 1, vastaanotetaan radiota Satama ryhmässä Pelastus 2, ja testiverkko on vapaa](docs/fi/images/dispatcher.png)

Android-sovellus on taskuun mahtuva päivystyspääte: vasemmalla vastaanotetaan,
oikealla puhutaan.

<p align="center">
  <img src="docs/fi/guides/images/android-app.png" alt="Android-sovellus vastaanotettaessa ja puhuttaessa" width="640">
</p>

Kuvien radiot ovat simuloituja.

## Miten se toimii

![Ihmiset käyttävät päivystäjän verkkosivua tai Android-sovellusta. Molemmat ovat yhteydessä ohjaussolmuun, joka on yhteydessä radiopaikkojen radiosolmuihin. Jokaisessa radiosolmussa on yksi tai useampi radio. Useammat ohjaussolmut ovat suunnitteilla.](docs/fi/images/concept.png)

| Osa | Ohjelma | Mitä se tekee |
| --- | --- | --- |
| Ohjaussolmu | `lfm-control` | Kirjaa käyttäjät sisään, välittää puheryhmien äänen, päättää, kuka saa lähettää, ja tarjoaa päivystäjän verkkosivun |
| Radiosolmu | `lfm-node` | On yhden tai useamman radion vieressä ja hoitaa niiden äänen, PTT:n ja kohinasalvan liitäntäkorttien kautta |
| Radiosolmu ESP32-S3:lla | `firmware/esp32-s3/` | Sama yhdelle radiolle mikro-ohjaimella. Prototyyppi vain työpöytäkokeisiin |
| Android-sovellus | `android/` | Liikkuva päivystyspääte: kuuntele, puhu ja vaihda kanavia |

Tässä versiossa toimivat muun muassa:

- **Puheryhmät.** Yksi ihminen puhuu kerrallaan. Päivystäjä voi puhua moneen
  puheryhmään yhtä aikaa, eivätkä ryhmät silti koskaan kuule toisiaan.
- **Käyttäjäkohtaiset oikeudet.** Vain kuuntelu, puhuminen tai myös kanavan vaihto,
  kaikissa puheryhmissä tai vain yhdessä.
- **Suojat jumiin jäänyttä lähetintä vastaan.** Puheaikarajat ja radiosolmu, joka
  katkaisee PTT:n, kun yhteys ohjaussolmuun katkeaa.
- **Itsestään huolehtivat radiosolmut.** Ne toimivat NATin takana, ja levykuvistamme
  asennetut solmut päivittävät itsensä.

## Kokeile sitä

Voit kokeilla järjestelmää ilman radiota: noudata [testiympäristön ohjetta](docs/fi/test-setup.md).
Vastaat itse siitä, että sinulla on radioidesi vaatimat luvat.

## Tuleva kehitys

Mikään näistä ei toimi vielä. Tarkemmat tiedot ovat
[yleissuunnitelmassa](docs/fi/design/concept-plan.md), ja osa siitä on edelleen
ehdotuksia.

**Useita ohjaussolmuja.** Nyt kaikki pysähtyy, jos ainoa ohjaussolmu pysähtyy.
Suunnitelmana on tasavertaisten ohjaussolmujen klusteri, jonka solmut pitävät
toisensa ajan tasalla. Jokainen radiosolmu on yhteydessä vähintään kahteen niistä, ja
jos yksi vikaantuu, toinen ottaa sen tehtävät muutamassa sekunnissa. Jos verkko
jakautuu, kumpikin osa jatkaa niillä radioilla ja käyttäjillä, jotka se tavoittaa.

![Suunniteltu klusteri: ohjaussolmut A, B ja C pitävät toisensa ajan tasalla. Ihmiset ovat yhteydessä mihin tahansa niistä. Jokaisella radiosolmulla on yksi käytössä oleva yhteys ja toinen yhteys toiseen ohjaussolmuun valmiina ottamaan tehtävän.](docs/fi/images/future-cluster.png)

Muita suunnitelmia:

- **Turvallisempi kirjautuminen** pääsyavaimilla. Sen on oltava valmiina, ennen kuin
  toinen ohjaussolmu voi liittyä.
- **Tallennus ja toisto** valituille puheryhmille tarkoin oikeuksin.
- **Hätäristikytkentä** puheryhmien välillä rajoitetuksi ajaksi ja vain erikseen
  valtuutettujen käytössä.
- **iPhone- ja iPad-sovellus.**
- **Avoin LFMconnect-piirilevy**, jossa on ESP32-S3: edullinen radiosolmu yhdelle
  radiolle. Se suunnitellaan vasta, kun työpöytäprototyyppi on toiminut oikean radion
  kanssa.
- **Lisää radiotyyppejä:** täyden dupleksin toistimet, DMR ja muita.
- **SIP** puhelinjärjestelmien liittämiseen.

## Kääntäminen ja testaus

Tarvitset Go 1.27:n tai uudemman ja komentoa `make lint` varten golangci-lint 2.14:n.

```sh
make build   # programs for this computer, in bin/
make test    # all tests
make check   # linters and tests, before a pull request
```

`make build-all` kääntää ohjelmat x86-64:lle (kuten Dell Wyse 3040) ja arm64:lle
(Raspberry Pi). Jokainen ohjelma on yksi tiedosto, joka ei tarvitse muita kirjastoja.

Android-sovellus ja ESP32-S3:n laiteohjelmisto käännetään erikseen. Katso
[android/README.fi.md](android/README.fi.md) ja
[firmware/esp32-s3/README.fi.md](firmware/esp32-s3/README.fi.md#kääntäminen).

## Kansiot

| Kansio | Sisältö |
| --- | --- |
| `cmd/` | Yksi kansio kutakin ohjelmaa varten |
| `internal/` | Yhteinen koodi |
| `phone/` | Puhelinsovellusten yhteinen ydin: yhteys, puhumisen säännöt ja ääni |
| `android/` | Android-sovellus |
| `deploy/control/` | Ohjaussolmun asennus (kontti) |
| `deploy/node/` | Radiosolmun asennus (Debian) |
| `firmware/esp32-s3/` | Radiosolmun työpöytäprototyyppi ESP32-S3:lla |
| `docs/` | Tekninen käsikirja, käyttöohjeet ja suunnitteluasiakirjat |
| `docs/fi/` | Samat asiakirjat suomeksi |

[Tekninen käsikirja](docs/fi/manual/technical-manual.md) selittää, miten kaikki
toimii sisältä, ja kertoo kaikki asetukset, portit ja rajat.
Puhelinsovellukset ja muut asiakasohjelmat noudattavat
[asiakasrajapintaa](docs/fi/client-interface.md).

Lue [CONTRIBUTING.fi.md](CONTRIBUTING.fi.md), ennen kuin teet muutoksia, ja
[SECURITY.fi.md](SECURITY.fi.md), jos haluat ilmoittaa tietoturvaongelmasta
yksityisesti.

## Lisenssi

© 2026 Kauto Huopio OH2LFM.

LFMconnect on vapaa ohjelmisto: voit levittää sitä edelleen ja muuttaa sitä Free
Software Foundationin julkaiseman GNU General Public License -lisenssin ehtojen
mukaan, joko lisenssin version 2 tai (valintasi mukaan) minkä tahansa uudemman
version.

LFMconnectia levitetään siinä toivossa, että siitä on hyötyä, mutta ILMAN MITÄÄN
TAKUUTA, edes oletettua takuuta MYYNTIKELPOISUUDESTA tai SOPIVUUDESTA TIETTYYN
TARKOITUKSEEN. Tarkemmat tiedot ovat [GNU General Public License -lisenssissä](LICENSE).
Vain lisenssin englanninkielinen teksti on sitova.

Tämä koskee kaikkea tässä tietovarastossa olevaa, ellei tiedostossa sanota toisin.
Kansion `android/` Gradle-käynnistyskomennot ovat muiden tekemiä, ja niiden lisenssi
on Apache-2.0. ESP32-S3:n laiteohjelmiston lähdekoodilla on sama lisenssi kuin
muullakin, mutta valmiissa laiteohjelmistossa on muiden tekemiä osia, ja sitä voi
levittää vain GPLv3:n ehdoin. [Riippuvuudet ja lisenssit](docs/fi/dependencies.md)
luettelee, mitä muiden tekemää ohjelmissamme on.
