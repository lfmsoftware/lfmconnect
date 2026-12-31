[English](../../design/radio-interface-considerations.md) | **Suomi**

# LFMconnect: radioliitännän vaihtoehdot

Versio 0.10 · 22.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai uudempi (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.10. Englanninkielinen asiakirja on ensisijainen.*

## Yhteenveto

Jokainen LFMconnectin radiosolmu kytketään radioonsa **erillisellä liitäntäkortilla**. Solmutietokoneen omia GPIO-nastoja ei koskaan kytketä radioon: ääni, PTT, kohinasalpa ja kanavanvalinta kulkevat kaikki kortin kautta, ja kortti huolehtii erotuksesta.

Kortista tarkastellaan kahta muotoa. C-Median CM108- tai CM119-piiriin perustuva **USB-liitäntä** toimii minkä tahansa solmutietokoneen kanssa; ensimmäisinä kokeillaan Masters Communicationsin RA-sarjaa ja DMK Engineeringin URI-liitäntää. **Raspberry Pi HAT** -lisäkortti kytketään suoraan Pi:hin; valmiista tuotteista lähimpänä ovat ICS:n PI-REPEATER-kortit, ja oma avoin LFMconnect-HAT on realistinen vaihtoehto. Molemmat käyttävät solmun ohjelmistossa samaa ajurirajapintaa.

**Suunnitteluperiaate: monipuolinen ja mukautuva.** LFMconnect ei sitoudu yhteen korttiin eikä yhteen solmutietokoneeseen. Mitä tahansa liitäntäkorttia, joka tarjoaa tarvittavat signaalit, voidaan tukea lisäämällä sille korttiprofiili. USB-kortit ja HAT-lisäkortit ovat tasavertaisia vaihtoehtoja, samoin Raspberry Pi- ja x86-solmutietokoneet.

Motorola CM360 kytketään takana olevasta lisälaiteliittimestä. Siitä saadaan vastaanotto- ja lähetysääni, PTT, tieto kohinasalvan avautumisesta ja kahden kanavanvalintatulon kautta enintään 4 kanavaa. Radiota ei ohjelmoida tämän liitännän kautta.

## Mitä liitännän on tarjottava

| Tarve | Tarkennus | Miksi |
|---|---|---|
| Vastaanottoääni | Linjatasoinen ääni radiosta solmuun | Päivystäjät ja puheryhmän jäsenet kuulevat sen |
| Lähetysääni | Linjatasoinen ääni solmusta radion mikrofoni- tai datatuloon | Päivystäjän ja puheryhmän puhe radioon |
| PTT-lähtö | Kytkee lähettimen optoerottimella tai avokollektorikytkimellä | Lähetyksen ohjaus, jonka ehdottoman aikarajan solmu valvoo |
| Kohinasalpa- eli COS-tulo | Radion signaali, kun se vastaanottaa kantoaallon (tai oikean CTCSS-äänen) | Ääntä lähetetään vain, kun joku puhuu; liikenne näkyy käyttöliittymässä |
| Kanavanvalintalähdöt | Muutama digitaalinen linja radioille, joiden kanava vaihdetaan nastoilla (CM360: enintään 4 kanavaa 2 linjalla) | Kanavan vaihto etänä |
| Galvaaninen erotus | Erotetut ääni- ja ohjauslinjat | Estää maasilmukat ja suojaa solmua radion puolen vioilta |
| Dupleksiääni | Vastaanotto ja lähetys auki yhtä aikaa | Tarvitaan myöhemmin toistimissa; ei haittaa simpleksiradioissa |
| Linux-tuki ilman omia ajureita | USB:n vakioääniluokka ja HID GPIO, tai HAT-kortissa Linuxin vakioytimen tukema I2S-koodekki | Yksinkertainen ja luotettava levykuva ja etäpäivitykset |

## Valmiiden USB-radioliitäntöjen vertailu

USB-radioliitännät ovat vakiintunut tuoteryhmä, jota on tehty lähinnä radioamatöörien linkitykseen (AllStarLink, EchoLink). Useimmissa on CM108- tai CM119-USB-äänipiiri. Piirin omat GPIO-nastat välittävät PTT:n ja COS:n, ja Linux näkee sen tavallisena äänikorttina ilman lisäajuria. Yksi ajuri solmun ohjelmistossa riittää siis koko ryhmälle.

| Liitäntä | Signaalit | Sopivuus LFMconnectiin |
|---|---|---|
| [Masters Communicationsin RA-sarja](https://allstarlink.github.io/adv-topics/radio-connections) (esim. RA-35, RA-40) | CM119A-ääni, PTT, COS, CTCSS-tulo | Vahva ehdokas radioille ja myöhemmin toistimille; kaupallinen, toistinlinkityksessä koeteltu |
| [DMK Engineering URI](https://allstarlink.github.io/adv-topics/radio-connections) | CM108-luokan ääni, PTT, COS, vapaita GPIO-nastoja | AllStarLinkin pitkäaikainen vertailuliitäntä |
| [SHARI](https://allstarlink.github.io/adv-topics/radio-connections) (Kits4Hams), USB tai Pi HAT | Liitäntä, jossa on sisäänrakennettu pienitehoinen radio | Hyvä laboratorio- tai testisolmuun, ei ulkoisen radion kytkemiseen |
| [AIOC, All-In-One-Cable](https://github.com/skuep/aioc) | Avoin laitteisto (MIT): äänikortti, PTT sarjaportilla tai CM108-tyylisellä HID:llä, ulkoinen COS-tulo laiteversiosta 1.2 alkaen | Halpa ja avoin; tarkoitettu TRS-liittimin varustetuille käsiradioille, joten ajoneuvoradiot ja toistimet tarvitsevat sovitinkortin |
| [Digirig Mobile](https://digirig.net/product/digirig-mobile/) | CM108-ääni, PTT sarjaportin RTS-linjalla, erillinen sarjaportti radion ohjaukseen | Hyvä sarjaportilla ohjattaville radioille (CAT); COS-tuloa ei ole dokumentoitu |
| Itse tehty CM108/CM119-USB-äänitikku | GPIO-nastat juotettu PTT:lle, COS:lle ja CTCSS:lle | Halvin, mutta käsin tehty eikä toistettavissa suurina määrinä |

Avoimen lähdekoodin AllStarLink ohjaa jo näitä liitäntöjä, ja sen ajurien toimintaan kannattaa tutustua. Sen app\_rpt-koodi on pelkkää GPL-2.0:aa ja LFMconnect on GPL-2.0-or-later, joten koodia voisi käyttää uudelleen. Ohjelmaa, jossa sitä on, saa kuitenkin levittää vain GPLv2:n ehdoin, joten hankkeen sääntö on kysyä ensin. Koodi toimii lähinnä esikuvana.

## Vaihtoehtona Raspberry Pi HAT

HAT on lisäkortti, joka painetaan Raspberry Pi:n 40-nastaiseen liittimeen. Radioliitäntänä se korvaa USB-äänikortin ja kaapelin yhdellä pienellä, ruuvein kiinnitetyllä yksiköllä.

**Valmiit HAT-kortit**

| Tuote | Mitä se tarjoaa | Sopivuus LFMconnectiin |
|---|---|---|
| [ICS PI-REPEATER-2X](https://manuals.online/ics/computer-hardware/pi-repeater-2x/user-manual/17g84) (myös yksiporttinen 1X) | Kaksi radioporttia; kussakin COS-tulo (3–18 V, napaisuus valittavissa), CTCSS-tulo ja -lähetys, avokollektori-PTT, säädettävät äänitasot; SGTL5000-koodekki Pi:n I2S-väylässä; ylimääräiset GPIO-, ADC- ja I2C-liittimet | Lähin vastine; tehty SvxLink-toistinohjaimille. Erotusta ei ole dokumentoitu, ja kanavanvalintalinjat pitäisi ottaa sen GPIO-laajennuksesta |
| [NW Digital Radio DRAWS](https://nwdigitalradio.com/products/draws™) | Kaksi radioporttia Mini DIN-6 -liittimillä, GPS ja PPS, lisälaiteportti, 9–15 V:n syöttö | Merkitty loppuunmyydyksi; tarkoitettu digitaalisille lähetteille |
| [DL1COM SvxLink interface HAT](https://github.com/dl1com/c14_rpi_svxlink_if) | Avoin laitteisto (CC-BY-SA-4.0, KiCad): erotetut ääni, PTT ja kohinasalpa, tasonsäätimet, DB9-radioliitin, ADC mittauksille | Hyvä lähtökohta omalle suunnitelmalle, mutta siinä ei ole äänipiiriä (tarvitaan USB-äänikortti) eikä testaustilannetta ole julkaistu |
| [SHARI Pi HAT](https://allstarlink.github.io/adv-topics/radio-connections) (Kits4Hams) | Liitäntä, jossa on sisäänrakennettu pienitehoinen radio | Ei ulkoisen radion kytkemiseen |
| [Raspberry Pi Codec Zero](https://www.raspberrypi.com/products/codec-zero/) | Virallinen ääni-HAT, DA7212-koodekki, tuotannossa ainakin tammikuuhun 2028 | Vain ääni, ei radion signaaleja; mahdollinen rakenneosa, ei radioliitäntä |

**Uusi LFMconnect-radio-HAT (luonnos)**

- I2S-äänikoodekki, jota Linuxin vakioydin tukee (SGTL5000- tai DA7212-luokka), dupleksi.

- Muuntajalla erotetut vastaanotto- ja lähetysäänet, joissa on tasonsäätimet.

- Optoerotettu PTT-lähtö ja vähintään 3 optoerotettua kanavanvalintalähtöä.

- Optoerotetut COS- ja CTCSS-tulot, joiden napaisuuden voi valita.

- 12 V:n syöttö ja DC-DC-muunnin, joka syöttää myös Pi:n, sekä superkondensaattori hallittua sammutusta varten.

- HAT-tunniste-EEPROM, jotta solmun ohjelmisto tunnistaa kortin itsestään.

- Yksi radioliitin (esimerkiksi DB15 tai RJ45) ja lyhyt sovitinkaapeli radioperhettä kohti, ensimmäisenä CM360.

- Julkaistaan avoimena laitteistona KiCad-muodossa lisenssillä CERN-OHL-S.

**USB-liitäntä vai HAT**

| Näkökohta | USB-liitäntäkortti | Raspberry Pi HAT |
|---|---|---|
| Solmutietokoneet | Kaikki: Raspberry Pi, x86-kevytpäätteet, minitietokoneet | Vain Raspberry Pi (ja nastoiltaan yhteensopivat kortit) |
| Saatavuus | Useita tuotteita myynnissä nyt | Vähän tuotteita; ICS:n kortit lähimpänä; oman suunnittelu vie kuukausia |
| Ajurit | USB:n vakioääni ja HID, ei asennusta | Koodekkikohtainen device tree -määritys; yleiset koodekit hyvin tuettuja |
| Kestävyys | Kaapeli ja liitin voivat löystyä; USB voi nollautua | Yksi ruuvein kiinnitetty yksikkö, ei kaapelia kortin ja tietokoneen välissä |
| Virransyöttö | USB:stä; radio ja solmu syötetään erikseen | Voi syöttää Pi:n radion 12 V:n virtalähteestä |
| Hinta solmua kohti | Kohtuullinen, myyjän määräämä | Oma malli sarjatuotantona halpa, mutta vaatii suunnittelun ja EMC-testit |

**Suositus:** tuetaan alusta asti molempia, saman ajurirajapinnan takana solmun ohjelmistossa. Jokainen tuettu kortti saa pienen profiilin: äänilaite, mitkä linjat ovat PTT, COS, CTCSS ja kanavanvalinta, sekä niiden napaisuus. Prototyyppi aloitetaan USB-liitäntäkortilla, koska se toimii missä tahansa solmutietokoneessa, ja rinnalla kokeillaan ICS:n PI-REPEATER-korttia Pi:ssä. Avoin LFMconnect-HAT voi seurata pilottivaiheessa DL1COMin suunnitelman ideoita hyödyntäen.

## Radioajurien malli (ehdotus)

Liitäntäkortin valinta pidetään avoinna (päätetty), ja ohjelmisto rakennetaan tukemaan useita liitäntätyyppejä rinnakkain. Go-kielinen radiosolmun ohjelmisto keskustelee jokaisen kortin kanssa **yhden ajurirajapinnan** kautta. Yksi radiosolmu voi käyttää useita radioita, kutakin omalla kortillaan. Ohjelmistossa on kolme kerrosta: kaikille korteille yhteinen turvakerros (kuolleen miehen sääntö, lähetysaikaraja, lähetyksen katkaisu vikatilanteessa), ajuri korttiperhettä kohti ja profiili korttimallia kohti. Kortit valitaan ja säädetään Hallinta-sivulla. Muun järjestelmän ei koskaan tarvitse tietää, mikä kortti on käytössä.

**Mitä jokainen ajuri tarjoaa**

| Toiminto | Käyttäytyminen |
|---|---|
| Vastaanottoääni | Jatkuva virta samankokoisia kehyksiä radiosta (esimerkiksi 20 ms, 48 kHz mono) ja ajurin ilmoittama viive |
| Lähetysääni | Kehykset radioon samassa muodossa, auki yhtä aikaa vastaanottoäänen kanssa, jos kortti tukee dupleksia |
| PTT | Lähetys päälle tai pois käskystä; linjan todellinen tila ilmoitetaan takaisin. Solmun ydin valvoo kuolleen miehen sääntöä ja lähetysaikarajaa; ajuri myös katkaisee lähetyksen, jos solmun ohjelmisto pysähtyy |
| Kohinasalpa / COS | Aikaleimattu tapahtuma jokaisesta muutoksesta. CTCSS-tunnistus ilmoitetaan erikseen, jos kortissa on se |
| Kanavanvalinta | Aseta kanava *n*. Profiili kertoo, miten kanavat vastaavat linjoja (binäärikoodi tai linja kanavaa kohti); valittu kanava luetaan takaisin, jos radio tukee sitä |
| Ominaisuudet | Käynnistyessään ajuri kertoo, mihin kortti pystyy: radioporttien määrä, dupleksi, COS, CTCSS-tunnistus, kanavalinjojen määrä, kanavan takaisinluku, säädettävät äänitasot |
| Kunto | Tapahtuma, kun laite katoaa, palaa tai nollautuu, jotta solmu voi hälyttää ja yhdistää uudelleen |

Kortti, jossa on kaksi radioporttia (kuten ICS PI-REPEATER-2X), näkyy kahtena erillisenä radiona.

**Tilanne (22.12.2026):** ensimmäinen oikea ajuri, joka on tehty Repeater Builderin RIM-Lite-kortille (CM108-luokan USB-kortti), on kehitteillä USB CM108/CM119 -ajurin osana. Sitä on kokeiltu vain simuloidulla USB-kortilla, ei vielä oikealla laitteella. Ensimmäinen radiokoe on suunniteltu tehtäväksi Raspberry Pi 4:llä tai 5:llä.

**Suunnitellut ajurit**

| Ajuri | Kattaa |
|---|---|
| USB CM108/CM119 | USB:n vakioääni ja HID GPIO: Mastersin RA-sarja, DMK URI, AIOC HID-tilassa, itse tehdyt äänitikut |
| USB-ääni ja sarjaportti-PTT | PTT sarjaportin RTS- tai DTR-linjalla: Digirig Mobile, AIOC sarjaporttitilassa |
| I2S HAT | Pi HAT -kortit, joissa on I2S-koodekki ja profiilissa kuvatut GPIO-linjat: ICS PI-REPEATER -kortit, tuleva LFMconnect-HAT |
| **Simuloitu** | Ohjelmallinen kortti kehitykseen ja testaukseen: testiääni tai äänen kierrätys takaisin, simuloitu kohinasalpa, kirjatut PTT- ja kanavalinjat sekä keinotekoiset viat, kuten jumiin jäänyt kohinasalpa tai kadonnut laite. Kehitys ja automaattiset testit alkavat sillä, ennen kuin laitteita on valittu |

**Profiilit**

Profiili on osa solmun ohjelmistoa (yksi korttimallia kohti), ei erillinen tekstitiedosto. Se kertoo, miten kortti tunnistetaan (USB:n valmistaja- ja tuotetunnus tai HAT-kortin tunniste-EEPROM), mitkä linjat välittävät PTT:n, COS:n, CTCSS:n ja kanavanvalinnan, mikä niiden napaisuus on, sekä oletusäänitasot ja kanavien koodauksen. CM360:ssa koodaus on 2 binäärilinjaa, joilla saadaan 4 kanavaa. Kun uusi kortti sopii olemassa olevaan ajuriin, tarvitaan vain uusi profiili eikä uutta ajuria.

## Motorola CM360:n kytkeminen

CM360:n takana olevassa lisälaiteliittimessä on ohjelmoitavia nastoja. Niiden toiminnot asetetaan kerran radion omalla ohjelmoinnilla, minkä jälkeen LFMconnect vain lukee ja ohjaa linjoja.

- **Kohinasalvan tunnistus:** yksi nasta asetetaan kohinasalvan tilan lähdöksi ja kytketään liitännän COS-tuloon, jolloin solmu tietää tarkasti, milloin radio vastaanottaa.

- **Kanavanvalinta:** muita nastoja asetetaan kanavanvalintatuloiksi. Solmu ohjaa niitä optoerotetuilla lähdöillä, ja käyttöön saadaan enintään 4 kanavaa. Motorolan CM-sarjan huolto-ohjeen mukaan vain nastat 8, 12 ja 14 ovat ohjelmoitavia tuloja ja lähtöjä, ja yksi niistä kertoo kohinasalvan tilan, joten kanaville jää kaksi linjaa. Kauto hyväksyi 4 kanavaa 31.12.2026.

- **Ääni ja PTT:** myös vastaanottoääni, lähetysääni ja PTT tulevat lisälaiteliittimestä, joten yksi kaapeli hoitaa kaiken.

- **Mistä kanavalinjat tulevat:** itse liitäntäkortin erotetuista lähdöistä, ei koskaan solmutietokoneen omista GPIO-nastoista. Kahdella binäärikoodatulla linjalla saadaan käyttöön nuo 4 kanavaa.

- **Kanavan takaisinluku:** vielä ei ole varmistettu, ilmoittaako radio käytössä olevan kanavan takaisin. Siihen asti solmu pitää kirjaa käsketystä kanavasta ja näyttää sen käyttöliittymässä.

Pieni sovitinkaapeli tai -kortti radioperhettä kohti (liitin, äänitasot, optoerottimet kanavalinjoille) pitää asennukset samanlaisina. Sen suunnitelman voi julkaista hankkeen laitteistolisenssillä.

**Ensimmäinen kortti: RIM-Lite.** RIM-Litessä ei ole kanavanvalintalähtöjä, joten sen kanssa CM360 pysyy yhdellä kanavalla. Kanavan vaihtamiseen tarvitaan kortti, jossa on kanavalähdöt, kuten RIM-Maxtrac (alla). CM360:n lisälaiteliittimen nastat ja tasot, jotka on otettu Motorolan CM-sarjan perushuolto-ohjeesta, sekä suunniteltu kaapeli ovat asiakirjassa [Ensimmäinen koe oikealla radiolla](../first-radio-test.md). Repeater Builderin piirustusten mukaan RIM-Lite V2 katkaisee PTT:n itse noin 1,1 sekunnin kuluttua USB-liikenteen loppumisesta (laskettu), mikä on hyödyllinen laitetason varmistus. Virraton kortti kuitenkin vetää PTT-linjan noin 0,75 volttiin, lähelle tasoa, jolla CM360 lähettää, joten kaapelin PTT-linjaan tarvitaan Schottky-diodi. Repeater Builderin RIM-Max v2 (piirustus RB\_RIM\_Max\_v2) on kortti Motorolan 16- ja 20-nastaisille liittimille. Siinä on sama piiri, sama PTT-katkaisu ja neljä kanavanvalintalähtöä. Kehitteillä on RIM-Maxtrac-kortin ajuri, joka antaa CM360:lle 4 kanavaa kahdella näistä lähdöistä. Sitä on kokeiltu vasta simuloidulla kortilla. Kytkentä ja kanavien koodaus ovat teknisen käsikirjan luvussa [Kanavan vaihtaminen RIM-Maxtrac-kortilla](../manual/technical-manual.md#kanavan-vaihtaminen-rim-maxtrac-kortilla). Kortissa ei ole erotusta, ja sen piirustuksessa nasta 9 on kytketty maahan. CM360:ssa nasta 9 on hätätulo, joten tämä on otettava huomioon kaapelin suunnittelussa.

## Valintaperusteet ja seuraavat vaiheet

**Liitännän valintaperusteet**

1.  COS-tulo ja PTT-lähtö CM108/CM119-piirin HID GPIO:lla, jotta yksi ajuri riittää.

2.  Erotetut ääni- ja ohjauslinjat tai tilaa lisätä erotus.

3.  Kortissa vähintään 3 erotettua lähtöä kanavanvalintalinjoille.

4.  Dupleksiääni myöhempiä toistimia varten.

5.  Saatavuus Euroopassa, hinta ja myyjä, joka toimittaa edelleen.

6.  Mekaaninen kestävyys: lukittuvat liittimet, kotelo, ei käsin juotettuja johtoja.

**Seuraavat vaiheet**

- [ ] Hanki yksi RA-sarjan liitäntä ja yksi URI ja kokeile niitä koepöydällä CM360:n kanssa.

- [ ] Varmista huoltodokumenteista CM360:n lisälaiteliittimen nastojen toiminnot (kohinasalvan tunnistus, kanavanvalinta, äänitasot).

- [ ] Tarkista, että valitussa kortissa on tarpeeksi erotettuja lähtöjä kanavanvalintaan.

- [ ] Luonnostele CM360:n sovitinkaapeli tai -kortti.

**Avoimet kysymykset**

- Ilmoittaako CM360 käytössä olevan kanavan jollakin nastalla?

- Kannattaako myöhemmin suunnitella oma avoin liitäntäkortti erotuksen ja pienemmän solmukohtaisen hinnan vuoksi?

## Lähteet

- [AllStarLink: radion kytkentä ja USB-liitännät](https://allstarlink.github.io/adv-topics/radio-connections)

- [AIOC GitHubissa](https://github.com/skuep/aioc)

- [Digirig Mobilen tuotesivu](https://digirig.net/product/digirig-mobile/)

- [ICS PI-REPEATER-2X:n käyttöohje](https://manuals.online/ics/computer-hardware/pi-repeater-2x/user-manual/17g84)

- [NW Digital Radio DRAWS](https://nwdigitalradio.com/products/draws™)

- [DL1COM SvxLink interface HAT](https://github.com/dl1com/c14_rpi_svxlink_if)

- [Raspberry Pi Codec Zero](https://www.raspberrypi.com/products/codec-zero/)
