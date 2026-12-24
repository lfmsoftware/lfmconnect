[English](README.md) | **Suomi**

# Radiosolmu ESP32-S3:lla: työpöytäprototyyppi

*Suomennos englanninkielisestä sivusta, tilanne 24.12.2026. [Englanninkielinen sivu](README.md) on ensisijainen.*

Tämä laiteohjelmisto tekee pienestä ESP32-S3-piirilevystä LFMconnectin radiosolmun yhdelle radiolle. Ohjaussolmuun ei tarvita muutoksia. [Toteutettavuusselvitys](../../docs/fi/design/esp32-s3-feasibility-study.md) kertoo, miksi näin tehdään ja mitä tulee seuraavaksi.

**Tämä on vain työpöytäkokeisiin, eikä mitään tästä ole vielä ajettu oikealla piirilevyllä.** Verkko-osuus on testattu emulaattorissa simuloidulla radiolla. Äänikoodekki, PTT-suojapiiri ja tasot perustuvat tietolehtiin ja piirisimulaatioon. Käytä keinokuormaa, älä koskaan antennia, äläkä jätä radiota kytketyksi ilman, että joku on sen vieressä.

## Mitä se tekee

| Toimii, testattu emulaattorissa | Puuttuu vielä |
| --- | --- |
| Liittäminen tavallisella liittämiskoodilla | Päivitykset ohjaussolmun kautta. Piirilevy päivitetään USB:n kautta |
| Salatut yhteydet, puhe ja elonmerkit UDP:llä, ja TCP:llä, jos UDP on estetty | Piirin lukitseminen: solmun avaimen voi lukea varastetusta piirilevystä |
| PTT samoilla säännöillä kuin Go-kielisessä radiosolmussa, 2 minuutin lähetysaikaraja ja lepo, kun lähetysaikaa on kertynyt yhteensä 20 minuuttia | Kanavalinjat ja äänisalvan linja |
| Puheaikarajat, tasot ja vikaraportti hallintasivulla | Oma nimi liitäntäkorttien tyyppien luettelossa |
| Turvallisesti haettu aika ohjaussolmulta jokaisella käynnistyksellä | |

## Mitä ostaa

| Osa | Huomautuksia |
| --- | --- |
| [Seeed XIAO W5500 Ethernet Adapter **V1.2**](https://www.seeedstudio.com/XIAO-W5500-Ethernet-Adapter-p-6472.html) | Mukana tulee sen XIAO ESP32-S3 Plus. Vanhemmissa versioissa on kytkentävika verkkopiirin kohdalla, eivätkä ne toimi tämän laiteohjelmiston kanssa |
| [Teensy 4 Audio Shield, Rev D](https://www.pjrc.com/store/teensy3_audio.html) (SparkFun DEV-15845) | Äänikoodekki, SGTL5000. Myös Rev D2 käy. Teensyä ei tarvita. Toimitetaan ilman nastoja |
| Piikkirimaa, jako 2,54 mm: noin 60 nastaa | Juotetaan äänikorttiin ja myös sovittimeen, jos siinä on vain reiät. Valmistaja ei kerro sitä |
| Transistori BC337, 3 Schottky-diodia (BAT85) | |
| Vastukset: 100 Ω, 1 kΩ, 4,7 kΩ, 3 × 10 kΩ, 47 kΩ | |
| Kondensaattorit: 1 µF, 4,7 µF | |
| Punainen LED, koekytkentälevy ja lyhyitä johtoja | LED näyttää PTT:n ilman radiota |
| USB-C-kaapeli, verkkokaapeli, yleismittari, juotoskolvi | |

Tarkistettu 24.12.2026: sovitinta oli varastossa [BerryBasella](https://www.berrybase.de/en/seeed-studio-xiao-w5500-v1.2-ethernet-adapter-esp32-s3-plus-poe-rj45-10-100mbps-5v), äänikorttia [Electrokitillä](https://www.electrokit.com/en/teensy-4.0-audio-board) ja diodeja [Partcolla](https://partco.shop/product/schottky-diode-0-2a-30v-5ns-10042).

## Kytkentä

Avaa ensin kotelo: siinä on neljä pientä ruuvia. Kaksi nastariviä ovat sisällä.

**Irrota sitten oikosulkupala, jonka kohdalla lukee POE Enable, ennen kuin kytket mitään.** Jos pala on paikallaan ja verkkoportti syöttää virtaa (PoE), piirilevy syöttää 5 V:n jännitteensä suoraan USB-kaapelin päässä olevaan tietokoneeseen. Kun pala on irrotettu, virta tulee vain USB:stä, syöttipä verkkoportti mitä tahansa. Jos haluat myöhemmin käyttää piirilevyä PoE:lla, irrota ensin USB-kaapeli ja laita vasta sitten oikosulkupala takaisin.

Nastojen nimet ovat ne, jotka piirilevyihin on painettu. Ohje noudattaa [Seeedin kytkentäkaaviota](https://files.seeedstudio.com/wiki/xiao_w5500_poe/res/XIAO_POE_RJ45_V30_20260803.pdf). Kerro meille, jos piirilevysi näyttää erilaiselta. Pidä piirilevyjen väliset johdot alle 10 cm:n mittaisina.

### Äänikoodekki

Nimet ovat ne, jotka ovat äänikortin takapuolella. Sen reikien 7 ja 8 kohdalla ei ole numeroa: ne ovat 6:n ja 9:n välissä.

| Äänikortti | XIAO-sovitin | Piirin nasta |
| --- | --- | --- |
| 3V | 3V3 | |
| G, 3V:n vieressä | GND | |
| 18 (SDA) | D4 | GPIO 5 |
| 19 (SCL) | D5 | GPIO 6 |
| 23 (MCLK) | D17 | GPIO 13 |
| 21 (BCLK) | D13 | GPIO 40 |
| 20 (LRCLK) | D14 | GPIO 41 |
| 7 (DIN), 6:n vieressä | D15 | GPIO 42 |
| 8 (DOUT), 9:n vieressä | D3 | GPIO 4 |

Jätä äänikortin 5V-reikä tyhjäksi. Ääni kulkee reikien **LINE IN** ja **LINE OUT** kautta. Niillä on kondensaattorit kortilla. Älä käytä kuulokeliitintä: sen maa, VGND, ei saa koskaan koskettaa GND:tä.

### PTT-suojapiiri

Suojapiiri pitää radion lähetyksellä vain, kun ohjelma lähettää pulsseja. Nasta, joka jää ylös tai alas, ei tee mitään, joten jumiutuva tai pysähtyvä ohjelma vapauttaa radion. Piirisimulaatiossa radio vapautui 27–106 ms pulssien loppumisen jälkeen, radion oman ylösvedon mukaan.

1. Nasta **D11** (GPIO 38) → 100 Ω → 1 µF → piste **A**. Jos kondensaattorilla on napaisuus, plus tulee pisteeseen A.
2. Diodi GND:stä pisteeseen A, raita pisteeseen A päin.
3. Diodi pisteestä A pisteeseen **B**, raita pisteeseen B päin.
4. 4,7 µF pisteestä B GND:hen, plus pisteeseen B.
5. 4,7 kΩ pisteestä B BC337:n kantaan. 47 kΩ kannasta GND:hen.
6. Emitteri GND:hen. Kollektori on **PTT**: se vetää radion PTT-linjan maahan.

Kytke LED ilman radiota tehtäviä kokeita varten 5V:sta 1 kΩ:n vastuksen kautta kollektoriin.

### Kohinasalpa

Nasta **D12** (GPIO 39) menee diodin kautta radion kohinasalvan linjaan, raita radioon päin. D12:sta 3V3:een tulee 10 kΩ. Diodi pitää suuremmat jännitteet poissa piiristä.

### Radio

Tee tämä vasta ilman radiota tehtyjen kokeiden jälkeen. Nastat ovat Motorola CM360:n, kuten [ensimmäisessä kokeessa oikealla radiolla](../../docs/fi/first-radio-test.md), jonka varoitukset koskevat myös tätä.

| Mistä | Välissä | CM360:n nasta |
| --- | --- | --- |
| BC337:n kollektori | Suoraan. Irrota LED | 3, PTT |
| Äänikortin LINE OUT L | 10 kΩ | 2, mikrofoniääni |
| Äänikortin LINE OUT R | 10 kΩ, samaan nastaan | 2, mikrofoniääni |
| Äänikortin LINE IN L | Suoraan | 11, vastaanottoääni |
| Kohinasalvan diodi | Suoraan | 8, kohinasalpa |
| GND | Suoraan | 7, maa |

Molemmissa lähdöissä on sama ääni. Yhdessä ne antavat radiolle suurimmalla tasolla noin 90 mV, ja koodekki sallii kummankin kuormaksi vähintään 10 kΩ. Radiolla, piirilevyllä ja USB-kaapelin päässä olevalla tietokoneella on tässä yhteinen maa, mikä voi aiheuttaa hurinaa. Myöhempi piirilevy erottaa ne toisistaan.

## Asennus

1. Hanki laiteohjelmisto. Jokainen muutosehdotus ja jokainen muutos haaraan `main` kääntää sen: avaa GitHub Actionsissa työ **ESP32-S3** ja lataa **lfm-node-esp32s3**. Ota työpöytäkokeeseen sen sijaan **lfm-node-esp32s3-bench**, jonka tiedostojen nimissä on `-bench`. Siinä on myös komennot `fault crash` ja `fault hang`, jotka pysäyttävät ohjelman tarkoituksella. Voit myös [kääntää sen itse](#kääntäminen).
2. Asenna [esptool](https://github.com/espressif/esptool/releases), kytke USB-kaapeli ja kirjoita uusi piirilevy:

   ```sh
   esptool --chip esp32s3 write-flash 0x0 lfm-node-esp32s3-new-board.bin
   ```

   Jos piirilevyä ei löydy, pidä XIAOn painiketta **BOOT** pohjassa, kun kytket kaapelin. Jos haluat päivittää piirilevyn niin, että se pysyy liitettynä, kirjoita vain ohjelma:

   ```sh
   esptool --chip esp32s3 write-flash 0x20000 lfm-node-esp32s3-program.bin
   ```

3. Kytke verkkokaapeli. Avaa piirilevyn sarjaportti millä tahansa pääteohjelmalla, esimerkiksi PuTTYllä. Nopeudella ei ole väliä. Näet komennot painamalla Enter. Piirilevy ei näytä kirjoittamaasi tekstiä.
4. Lisää hallintasivulla radiosolmu ja kopioi sen liittämiskoodi. Kirjoita `enrol`, välilyönti ja koodi. Piirilevy liittyy ja käynnistyy uudelleen.
5. Lisää solmuun radio **TEST**-puheryhmään. Valitse kortti **ESP32-S3 bench interface** ja tyyppi **Muu CM108/CM119-kortti**, koska ohjaussolmu ei vielä tunne tätä piirilevyä nimeltä.

`forget` poistaa liittämisen ja avaimen, esimerkiksi ennen kuin annat piirilevyn pois.

Jos liitit piirilevyn laiteohjelmistolla, joka on 24.12.2026 tai sitä vanhempi, kirjoita päivityksen jälkeen `forget` ja liitä se uudelleen uudella koodilla. Ne versiot tekivät avaimen ennen kuin piirin satunnaislukujen kohinalähde oli päällä.

`status` näyttää, miten solmu voi, ja suorittimen kuorman.

## Työpöytäkoe

Asenna tätä varten bench-versio ja vaiheen 6 jälkeen tavallinen laiteohjelmisto. Kirjaa jokainen tulos muistiin. Viisi ensimmäistä vaihetta eivät tarvitse radiota.

| Vaihe | Hyväksytty |
| --- | --- |
| 1. Käynnistä piirilevy ja käynnistä se uudelleen kymmenen kertaa | LED ei syty kertaakaan |
| 2. **Testilähetys** hallintasivulla | LED palaa 5 sekuntia ja sammuu |
| 3. Pidä puhepainiketta pohjassa ja kirjoita sillä välin `fault crash`, sitten `fault hang`, irrota sitten verkkokaapeli ja lopuksi koodekin SDA-johto | LED sammuu joka kerta: kahdessa ensimmäisessä heti, kaapelin kohdalla 1 sekunnissa ja johdon kohdalla 2 sekunnissa |
| 4. Yhdistä LINE OUT L johdolla LINE IN L:ään ja valitse **Testilähetys** | Vastaanotettu ääni nousee hallintasivulla selvästi, kun LED palaa |
| 5. Toista musiikkia tai puhetta puhelimen kuulokelähdöstä LINE IN L:ään ja G:hen ja yhdistä D12 GND:hen diodinsa kautta | Kuulet sen selvästi puheryhmässä. `status` näyttää molempien suorittimien kuormaksi alle 70 % eikä yhtään liian myöhään tullutta kehystä |
| 6. Radio keinokuorman kanssa: [ensimmäisen kokeen](../../docs/fi/first-radio-test.md) osat B ja C | Kuten siellä kerrotaan |
| 7. Jätä se käyntiin viikoksi, muutama puheenvuoro päivässä ja radio yöllä **pois päältä** | Ei uudelleenkäynnistyksiä. Hallintasivun raportti näyttää, kuinka kauan se on ollut käynnissä, ja pienimmän vapaan muistin |

Jos jokin vaihe epäonnistuu, lähetä komennon `status` tuloste ja se, mitä konsolissa näkyi.

## Kääntäminen

Dockerilla tietovaraston ylimmästä kansiosta:

```sh
docker run --rm -v "$PWD:/lfm" -w /lfm espressif/idf:v6.1.1 firmware/esp32-s3/build.sh board
```

Tulos on kansiossa `build/board/out`. Kun kirjoitat sanan `board` tilalle `bench`, saat työpöytäkokeen laiteohjelmiston kansioon `build/bench/out`. Nastat ja lähetysaikaraja ovat asetuksia tiedostossa `main/Kconfig.projbuild`.

## Miten se on rakennettu ja testattu

- Kansiossa `core/` on kaikki, mikä ei tarvitse laitteistoa: PTT-säännöt, paketit, puheen järjestys ja liittämiskoodit. `go test -run ESP32 ./internal/node` antaa sille ja Go-kieliselle radiosolmulle saman syötteen, ja molempien on toimittava samoin. **Muutos toiseen on tehtävä myös toiseen.**
- Kansiossa `main/` on loput. `port_board.c` on oikea laitteisto ja `port_sim.c` simuloitu radio, ja käännöksessä on vain toinen niistä.
- `internal/control/esp32_test.go` ajaa simuloitua versiota Espressifin emulaattorissa tämän tietovaraston ohjaussolmua vasten. GitHub Actions tekee sen jokaiselle muutokselle.
- `test/check.sh` ei tarvitse ESP-IDF:ää. Se kääntää verkko- ja radiokoodin Linux-ohjelmaksi, jossa ovat mukana clangin tarkistukset muistivirheille ja määrittelemättömälle toiminnalle. Sama `esp32_test.go` ajaa ohjelmaa ohjaussolmua vasten ja `esp32_tls_test.go` vääriä ohjaussolmuja vasten. Skripti myös syöttää neljälle koodin osalle miljoonia vioittuneita viestejä. GitHub Actions tekee tämänkin kaiken jokaiselle muutokselle:

  ```sh
  firmware/esp32-s3/test/check.sh build
  firmware/esp32-s3/test/check.sh fuzz 30
  LFM_ESP32_NODE=$PWD/firmware/esp32-s3/build/test/node/node go test -run ESP32 ./internal/control
  ```

Työ on jaettu kolmelle tehtävälle. Äänisilmukka seuraa äänikelloa, jonka ESP32-S3 tekee koodekille. Suojatehtävä tarkistaa PTT-säännöt 10 ms:n välein eikä koskaan odota verkkoa tai koodekkia. Yhteystehtävä hoitaa verkon ja puheen koodauksen. PTT-pulssit tulevat ajastinkeskeytyksestä, joka pysähtyy itsestään 60 ms sen jälkeen, kun suojatehtävä viimeksi salli ne.

Piirilevyllä ei ole kelloa, joka kävisi ilman virtaa, ja varmenteet tarvitsevat ajan. Siksi se kysyy ajan jokaisella käynnistyksellä ohjaussolmulta. Se tarkistaa ohjaussolmun varmenteen ja jättää tarkistamatta vain sen päivämäärät. Sitten se ottaa ajan vastauksesta mutta ei koskaan aikaa, joka on ennen laiteohjelmiston kääntämistä tai yli päivän ennen aikaa, jonka se on tallentanut. Se tallentaa ajan vasta tavallisen kirjautumisen jälkeen, sillä se osoittaa, että varmenteet ovat silloin voimassa. Jos se ei pääse kirjautumaan, se kysyy ajan uudelleen.

## Lisenssit

Oman lähdekoodimme lisenssi täällä on GPL-2.0-or-later kuten muuallakin LFMconnectissa. Valmiissa laiteohjelmistossa ovat mukana wolfSSL (GPLv3) ja ESP-IDF (Apache-2.0), joten **valmista laiteohjelmistoa voi levittää vain GPLv3:n ehdoin**. Tämä poikkeus koskee vain tätä laiteohjelmistoa: katso [CONTRIBUTING](../../CONTRIBUTING.fi.md#riippuvuudet-ja-lisenssit) ja [osaluettelo](../../docs/fi/dependencies.md#esp32-s3-laiteohjelmisto).
