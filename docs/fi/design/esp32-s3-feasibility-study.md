[English](../../design/esp32-s3-feasibility-study.md) | **Suomi**

# LFMconnect: ESP32-S3-radiosolmun toteutettavuusselvitys

Versio 0.1b · 24.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai uudempi (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.1. Englanninkielinen asiakirja on ensisijainen.*

## Yhteenveto

ESP32-S3-radiosolmu on toteutettavissa, ja se voi toimia nykyisen ohjaussolmun kanssa ilman, että ohjaussolmua muutetaan. Kertakäyttöinen testiohjelma, jota ajettiin emuloidussa ESP32-S3:ssa, liittyi oikealla liittämiskoodilla, välitti puhetta molempiin suuntiin, vaihtoi kanavaa, noudatti PTT:n turvasääntöjä ja latasi päivityksen. Ohjaussolmussa oli nykyinen, muuttamaton ohjelmisto.

Kolmea asiaa ei ole vielä osoitettu: toimintaa oikeassa laitteessa, äänen kytkentää radioon ja luotettavuutta pitkällä aikavälillä. Niihin tarvitaan testikortti koepöydälle.

**Suositus:** edetään vaiheittain ja aloitetaan edullisella valmiilla kortilla. LFMconnect-korttia ei suunnitella ennen kuin koepöytätesti on läpäisty. Raspberry Pi- ja pien-PC-solmut pysyvät pääasiallisina.

**Yksi päätös tarvitaan ensin.** Tälle piirille helpoimmin saatavat ohjelmisto-osat eivät sovi hankkeen nykyiseen lisenssisääntöön. Suositeltu ratkaisu on vain tätä laiteohjelmistoa koskeva poikkeus (katso Lisenssit).

## Mitä testattiin

Testi ajettiin Espressifin omassa emulaattorissa 24.12.2026 päivättyä ohjaussolmun ohjelmistoa vasten. Testiohjelma on noin 490 riviä C-kieltä ESP-IDF 6.1.1:n, wolfSSL 5.9.6:n ja libopus 1.6.1:n päällä.

| Testi | Tulos |
|---|---|
| Liittäminen oikealla kertakäyttöisellä koodilla ja klusterin varmenteen tarkistus | Toimii |
| TLS 1.3 -yhteys solmun omalla Ed25519-varmenteella | Toimii |
| Puhe radioon UDP:llä, 3 s | Kaikki noin 150 kehystä purettiin, yhtään ei kadonnut, taso oikea |
| Puhe radiosta, 2 s, lähetetty 16 kHz:n näytetaajuudella | Nykyinen Go-purkaja purki kaikki 100 pakettia, taso oikea |
| Puhe, kun UDP on estetty | Siirtyy TCP-yhteydelle, toimii |
| Kanavan vaihto ohjaussolmusta | Toimii |
| Solmun oma lähetysaikaraja, asetettu 6 sekuntiin | Katkaisi PTT:n 6,0 sekunnin kuluttua |
| Verkkokaapeli irrotettu kesken lähetyksen | PTT vapautui noin 0,7 sekunnissa (raja on 0,8 s) |
| Ohjaussolmu pysäytetty kesken lähetyksen | PTT vapautui heti |
| Paluu verkkokatkon jälkeen | Toimii itsestään, mutta kesti yhdellä kerralla 27 s |
| Päivitys tarjottu ja ladattu puheen aikana | 1,5 Mt vastaanotettu virheettä, puhe ei häiriintynyt |

Emulaattori ei näytä todellista nopeutta, sähköistä käyttäytymistä eikä todellisia verkkovikoja. Puheena käytettiin testiääntä, joten kukaan ei ole arvioinut, miltä se kuulostaa.

Kaksi testiohjelman heikkoa kohtaa on tehtävä paremmin oikeassa laiteohjelmistossa. Uudelleenyhdistäminen oli hidasta, koska yksi yhteysyritys odotti toista. Lisäksi hallintayhteys katkesi kerran latauksen jälkeen, koska ohjelma ei lähettänyt tilatietoja latauksen aikana.

## Yhteensopivuus verkon kanssa

Ohjaussolmu ei huomaa eroa, kunhan laiteohjelmisto noudattaa samoja sääntöjä kuin Go-radiosolmu.

| Toiminto | ESP32-S3:ssa | Muutos ohjaussolmuun |
|---|---|---|
| Liittäminen, salaus, solmun tunnistautuminen | Sama; testattu | Ei muutosta |
| Puhe ja elonmerkit UDP:llä, NATin takana | Samat paketit, joiden lähetyksen aloittaa aina solmu; oikeaa NAT-reititintä ei kokeiltu | Ei muutosta |
| PTT:n turvallisuus: tuoreet elonmerkit, lähetysaikaraja, kortin tarkistus | Samat kolme sääntöä sekä erillinen laitetason suojaus | Ei muutosta |
| Puheen koodaus | Opus, koodataan 16 kHz:n eikä 48 kHz:n näytetaajuudella; jokainen Opus-vastaanotin osaa molemmat | Ei muutosta |
| Tila, tasot ja vikaraportti | Samat viestit; tasoja ja raporttia ei testattu tarkemmin | Ei muutosta |
| Kanavan vaihto | Sama; testattu ohjaussolmun käskyyn asti | Ei muutosta |
| Liitännän valinta Hallinta-sivulla | Toimii jo nyt nimellä ”Muu CM108/CM119-kortti” | Yksi uusi kohta luetteloon, jotta näkyy oikea nimi |
| Päivitykset ohjaussolmun kautta | Sama menetelmä; lataus testattu, asennus ei | Ei muutosta ohjelmaan. Jokaisessa julkaisussa on lisäksi koottava, allekirjoitettava ja toimitettava ESP32-tiedosto |

Jotkin asiat ovat luonnostaan erilaisia:

- **Yksi radio korttia kohti.** Go-solmu voi käyttää useita radioita. Verkolle ei ole ongelma, että solmussa on vain yksi.
- **Oma laiteohjelmisto.** Go-solmun päivitystä ei voi käyttää siinä eikä päinvastoin.
- **Kiinteä liitäntä.** Ääni- ja ohjauslinjat ovat kortilla eivätkä USB-liitäntäkortissa.

## Onko piiri riittävän tehokas?

Kyllä, yhdelle radiolle. Alla olevat luvut ovat arvioita 240 MHz:n ESP32-S3:lle, jossa on kaksi suoritinydintä.

| Työ | Osuus yhdestä ytimestä |
|---|---|
| Puheen koodaus 16 kHz:n näytetaajuudella, keskilaatu | noin 49 % ([julkaistu mittaus](https://components.espressif.com/components/esphome/micro-opus/versions/0.3.5/examples/encode_benchmark?language=)) |
| Puheen koodaus 48 kHz:n näytetaajuudella, keskilaatu | noin 64 % (arvio) |
| Puheen purku 16 kHz:n näytetaajuudella | noin 4 % (arvio) |
| Puhepakettien salaus | alle 1 % (arvio) |

Arviot on saatu laskemalla käskyjen määrä emulaattorissa ja suhteuttamalla se julkaistuun mittaukseen. Koepöytätestissä ne on korvattava oikeilla mittauksilla. Suositus on 16 kHz:n näytetaajuus. Se kattaa äänet 8 kHz:iin asti, selvästi enemmän kuin FM-puhekanava välittää.

Suojatun yhteyden muodostaminen vie noin yhdestä kahteen sekuntia yhden ytimen ajasta testissä käytetyllä pienikokoisella salauskoodilla. Näin käy vain yhdistettäessä, ja puhe voi kulkea toisella ytimellä.

**Muisti** riittää ilman lisämuistipiirejä. Kun molemmat yhteydet olivat auki ja puhe kulki, 300 kt:sta oli vapaana noin 140 kt, ja pahimmillaan päivityksen aikana 88 kt. Ohjelman koko on 0,7 Mt. 8 Mt:n flash-muistiin mahtuu hyvin kaksi versiota, joten epäonnistunut päivitys voidaan perua.

Tällä on merkitystä kylmissä ja kuumissa kohteissa. Moduuli ilman lisämuistia on luvattu lämpötiloihin −40–105 °C, ja 8 Mt:n nopealla lisämuistilla varustettu vain −40–65 °C:seen ([moduulin tietolehti](https://documentation.espressif.com/esp32-s3-wroom-1_wroom-1u_datasheet_en.html)). Ethernet-piiri W5500 on luvattu −40–85 °C:seen ([jälleenmyyjän tiedot](https://www.digikey.ca/en/products/detail/wiznet/W5500/4425702)).

## Laitteisto

Aloitetaan valmiilla kortilla ja suunnitellaan LFMconnect-kortti vasta koepöytätestin jälkeen.

**Koepöytätesti:** [Waveshare ESP32-S3-ETH](https://www.waveshare.com/esp32-s3-eth.htm) -kortissa on piiri, kiinteä Ethernet ja valinnaisena virransyöttö verkkokaapelin kautta, hinta noin 17–28 USD. Siihen lisätään äänikoodekkimoduuli ja pieni PTT- ja kohinasalpakytkentä.

**Oma kortti, myöhemmin:**

![Ehdotettu kortti: ESP32-S3 sekä verkkopiiri, äänikoodekki, PTT-suojaus ja erotetut linjat ohjaussolmun ja radion välissä](images/esp32-s3-board.png)

- **PTT-suojaus:** pieni kytkentä pitää PTT:n päällä vain niin kauan kuin piiri lähettää tasaisia pulsseja. Jos ohjelma pysähtyy tai piiri käynnistyy uudelleen, radio lopettaa lähetyksen. Suojaus tekee sen, minkä nykyisin hoitavat järjestelmän vahtikoira ja USB-kortin oma katkaisu.
- **Erotus:** PTT, kohinasalpa, kanavalinjat ja ääni on erotettu radiosta maasilmukoiden ja ukkosen varalta.
- **Vain kiinteä verkko.** Wi-Fi jätetään pois: se on epäluotettavampi, ja sen ohjelmisto on saatavana vain valmiiksi käännettynä.
- **Virrankulutus:** suunnilleen 1 W tietolehtien perusteella arvioituna. Piiri ottaa enintään noin 80 mA ja Ethernet-piiri 132 mA 3,3 voltista ennen häviöitä ja äänen osuutta.

**Mahdollinen oikotie:** ESP32-S3 voi toimia myös USB-isäntänä, ja Espressifillä on [ajuri USB-äänikorteille](https://components.espressif.com/components/espressif/usb_host_uac/versions/1.5.0/readme). Se voisi siis ehkä käyttää nykyistä RIM-Lite-korttia. Äänen ja PTT-ohjauksen toimimista yhtä aikaa samassa kortissa ei ole varmistettu, joten tämä on sivukokeilu eikä suunnitelma.

**Seurattava uudempi piiri:** ESP32-S31 on ollut tuotannossa heinäkuusta 2026, ja siinä on [Ethernet sisäänrakennettuna](https://blog.quadmeup.com/2026/11/09/esp32-s31-specs-architecture-and-esp32-s3-c3-comparison/). S3 on turvallisempi alku, koska se on ollut käytössä vuosia. Laiteohjelmisto kannattaa kirjoittaa niin, että sen voi myöhemmin siirtää S31:een.

## Tietoturva

Verkon puolella tietoturva voi olla yhtä vahva kuin nykyisessä solmussa. Vaikeampi tapaus on henkilö, jolla on kortti käsissään.

- **TLS-kirjasto ratkaisee paljon.** Klusteri käyttää Ed25519-varmenteita. ESP-IDF:n mukana tuleva Mbed TLS [ei tue niitä](https://github.com/Mbed-TLS/mbedtls/issues/3757). wolfSSL tukee, ja testissä käytettiin sitä.
- **Allekirjoitetut päivitykset:** kortti hyväksyy vain hankkeen avaimella allekirjoitetun laiteohjelmiston. Tämä toimii ensimmäisestä versiosta alkaen.
- **Piirin lukitseminen:** Secure Boot ja flash-muistin salaus suojaavat solmun avaimen kortin varastajalta. Lukitsemista [ei voi perua](https://docs.espressif.com/projects/esp-idf/en/v6.1.1/esp32s3/security/secure-boot-v2.html), ja allekirjoitusavainten katoaminen lopettaisi päivitykset pysyvästi. Pidä testikortit lukitsemattomina ja päätä asiasta ennen kenttäkoetta.
- **Varastettu solmu** voidaan sulkea pois ohjaussolmusta, kuten nytkin.
- **Kello:** kortissa ei ole paristovarmennettua kelloa, mutta varmenteet tarvitsevat oikean ajan. Laiteohjelmiston on haettava aika turvallisesti käynnistyessään. Testiohjelma sai sen ulkopuolelta, joten tämä on vielä ratkaisematta.

## Lisenssit

Hanke hyväksyy vain osia, jotka sopivat sekä GPLv2:een että GPLv3:een. ESP-IDF:n lisenssi on Apache-2.0, joka sopii [GPLv3:een mutta ei GPLv2:een](https://www.gnu.org/l/license-list.html). wolfSSL [siirtyi GPLv3:een vuonna 2025](https://www.wolfssl.com/?p=46088).

| Vaihtoehto | Mitä se tarkoittaa |
|---|---|
| **A. Poikkeus tälle laiteohjelmistolle (suositus)** | Oma lähdekoodimme pysyy lisenssillä GPL-2.0-or-later. Valmis ESP32-laiteohjelmisto levitetään GPLv3:n ehdoin. Ohjaussolmun, Go-radiosolmun ja sovellusten osalta mikään ei muutu. |
| B. Pidetään sääntö ja kirjoitetaan Rustilla | Tärkeimmät osat saa MIT-lisenssillä, esimerkiksi [esp-hal](https://github.com/esp-rs/esp-hal). Mitään tästä ei ole testattu tässä, ja osa osista on nuorempia. |
| C. Muutetaan ohjaussolmu hyväksymään muita varmenteita | Poistaa wolfSSL:n tarpeen mutta ei ESP-IDF:n, joten poikkeus tarvitaan silti. Rikkoo myös tavoitteen muuttamattomasta ohjaussolmusta. |

Vaihtoehdolla A on kaksi seurausta. ESP32-laiteohjelmistoon ei voisi ottaa pelkän GPLv2:n koodia, kuten AllStarLinkin. GPLv3 voi myös vaatia, että kortin saaneet voivat asentaa siihen oman muutetun laiteohjelmistonsa, mikä on ratkaistava ennen kuin lukittuja kortteja annetaan eteenpäin. Tämä on tulkinta lisensseistä, ei oikeudellinen neuvo.

Yksi pieni ESP-IDF:n valmiiksi käännetty Cadence-kirjasto, libxt_hal, päätyy laiteohjelmistoon. Sen lisenssi ja alkuperä on tarkistettava ennen kuin mitään julkaistaan.

## Tärkeimmät riskit

| Riski | Vaikutus | Mitä tehdään |
|---|---|---|
| Solmuohjelmiston kaksi versiota erkanevat toisistaan | Muutos toimii vain yhdessä solmutyypissä | Yksi yhteinen testisarja, joka molempien on läpäistävä ennen jokaista julkaisua. Emulaattoritesti osoittaa, että sen voi ajaa ilman laitteita |
| PTT ei ole turvallinen ohjelmavian vuoksi | Lähetin jää päälle | Laitetason PTT-suojaus ja testit, joissa ohjelma pysäytetään tahallaan |
| Kohinaa tai hurinaa äänessä | Huono puheen laatu | Koepöytätesti oikealla radiolla ennen kortin suunnittelua |
| C-koodissa on helpompi tehdä virheitä kuin Go:ssa | Kaatumisia tai tietoturva-aukkoja | Pieni ohjelma, tiukat tarkistukset, testit vioittuneilla viesteillä, ulkopuolinen katselmointi |
| Työ on pois pääasialliselta solmulta | Ensimmäinen koe oikealla radiolla viivästyy | Go-solmu ja sen ensimmäinen radiokoe menevät edelle |

## Työsuunnitelma

Jokainen vaihe päättyy selvään kyllä- tai ei-päätökseen ennen seuraavan alkua.

1. **Koepöytäprototyyppi.** Valmis kortti, äänikoodekki ja keinokuorma. Hyväksytty: todellinen suoritinkuorma alle 70 % yhdestä ytimestä, puhdas puhe molempiin suuntiin, PTT pois päältä jokaisen vian jälkeen ja viikko ilman vikaa.
2. **Täysi laiteohjelmisto.** Kaikki, minkä Go-solmu tekee yhdelle radiolle: vastattava noin 3 500 riviä Go-koodia ilman testejä. Hyväksytty: yhteiset testit ja päivitys, joka peruuntuu itsestään epäonnistuessaan.
3. **Oma kortti.** Avoin suunnitelma, jossa on PTT-suojaus, erotus ja 10–15 V:n syöttö. Hyväksytty: lämpötila-, häiriö- ja sähkökatkotestit.
4. **Kenttäkoe.** Ensin yksi sisätilakohde, sitten yksi lämmittämätön kohde.

Muille annettavaan tai myytävään korttiin voi soveltua EU:n radio- ja kyberturvallisuussääntely. Espressifin mukaan [lopputuotteen valmistaja on vastuussa](https://developer.espressif.com/blog/2025/04/esp32-red-da-en18031-compliance-guide/), vaikka moduuli olisi sertifioitu. Tämä on selvitettävä ennen vaihetta 3.

## Tarvittavat päätökset

- Käykö GPLv3 valmiille ESP32-laiteohjelmistolle (vaihtoehto A)?
- Voiko vaiheen 1 aloittaa yhdellä tai kahdella Wavesharen kortilla ja äänimoduuleilla?

## Mitä selvitys ei kata

Samankaltaisia avoimia hankkeita on olemassa, esimerkiksi [svxlink-esp32](https://github.com/UR5KBE/svxlink-esp32) ja [SVX-Talkie](https://github.com/s1lviu/SVX-Talkie). Niiden sivuja ei saatu auki selvityksen aikana. Ne kannattaa lukea vaiheessa 1, koska niissä on ehkä jo ratkaistu ääneen ja PTT:hen liittyviä ongelmia.
