[English](../../design/radio-node-computer-considerations.md) | **Suomi**

# LFMconnect: radiosolmun tietokoneen valinta

Versio 0.3 · 22.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai uudempi (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.3. Englanninkielinen asiakirja on ensisijainen.*

## Yhteenveto

Käytä Dell Wyse 3040:tä (2 Gt muistia, 16 Gt flash-muistia) ensimmäisessä Motorola CM360 -testisolmussa ja, jos se läpäisee alla olevat koepöytätestit, sisätiloissa olevissa pilottikohteissa. Lämmittämättömissä mastokohteissa ja ajoneuvoissa käytä teollisuustietokonetta, koska Dell lupaa Wyse 3040:lle vain 10–40 °C:n käyttölämpötilan.

Jos käytettyjä tietokoneita tarvitaan lisää, osta ensin Fujitsu Futro S740. Sitä myydään Saksassa paljon noin 45–75 eurolla, ja sen muistin ja tallennustilan voi vaihtaa. Toinen vaihtoehto on Dell Wyse 5070, joka on parempi, jos tarvitaan sarjaportti.

Arvio perustuu julkaistuihin teknisiin tietoihin ja muiden käyttäjien kokemuksiin. Yhtään laitetta ei ole vielä kokeiltu.

## Mitä solmutietokoneen on tarjottava

| Tarve | Tarkennus | Miksi |
|---|---|---|
| Laskentateho | Yhden radion äänen koodaus, salaus ja solmun ohjelmisto | Kuorma on kevyt; jatkuva toiminta on nopeutta tärkeämpää |
| Tallennustila | Juotettu tai teollisuustason flash-muisti, johon mahtuu kaksi järjestelmän levykuvaa | Päivitykset, jotka peruuntuvat itsestään vian sattuessa; ei SD-korttia |
| USB | Vähintään yksi portti liitäntäkortille ja yksi varalla | Kortti hoitaa äänen, PTT:n, kohinasalvan ja kanavanvalinnan |
| Verkko | Kiinteä Ethernet; valinnaisena LTE/5G-modeemi | Pääyhteys ja varayhteys |
| Toipuminen ilman valvontaa | Käynnistyy, kun sähkö palaa, käynnistyy uudelleen luotettavasti, laitetason vahtikoira | Kukaan ei ole paikalla painamassa nappia |
| Virransyöttö | Toimii kohteen virtalähteestä suoraan tai säätimen kautta | Radion kanssa yhteinen 12 V:n syöttö |
| Olosuhteet | Kohteeseen sopiva käyttölämpötila | Suomen talvi lämmittämättömissä kohteissa |
| Linux-tuki | Toimii tavallisella Linux-ytimellä | Yksinkertainen levykuva ja pitkäaikaiset tietoturvapäivitykset |

## Dell Wyse 3040:n arviointi

Wyse 3040 täyttää sisätiloissa olevan solmun tarpeet. Sen rajoitukset ovat lämpötila ja laitetason vahtikoira, jonka toimintaa ei ole varmistettu.

| Alue | Wyse 3040 | Arvio |
|---|---|---|
| Suoritin | Intel Atom x5-Z8350, neljä ydintä, 1,44 GHz | Oletettavasti runsaasti yhdelle radiolle; varmistetaan prototyypissä |
| Muisti | 2 Gt, juotettu | Oletettavasti riittävä solmulle, jossa ei ole työpöytää |
| Tallennustila | 16 Gt flash-muistia, juotettu | Mahtuu kaksi levykuvaa; pidä lokit RAM-muistissa kulumisen vähentämiseksi |
| USB | Yksi USB 3- ja kolme USB 2.0 -porttia | Riittää liitäntäkortille ja LTE-modeemille |
| Verkko | Gigabitin Ethernet | Hyvä |
| Virrankulutus | [Noin 5 W käynnissä](https://parkytowers.me.uk/thin/wyse/3040), tuulettimeton | Hyvä |
| Virtaliitäntä | [Varhaisissa yksilöissä 5 V, myöhemmissä 12 V](https://etherham.com/wyse-3040-allstarlink-2026-update/) | Tarvitsee säädetyn jännitteen; ei suoraan ajoneuvosta tai akusta |
| Lämpötila | [10–40 °C](https://media.bechtle.com/asrc/180712/1c4b3d4ee288fc9434f5175bf56070570/c3/-/5d41d7d6adf14fcd8cced10231af3ff2/thin-client-dell-wyse-3040-2-16gb-thinos-data-sheet-1) | Vain lämmitetyt sisätilat |
| Ohjausnastat | Teknisistä tiedoista ei löytynyt GPIO-liitintä | Ei haittaa: liitäntäkortti hoitaa radion ohjauksen |
| Vahtikoira | [Ei käytössä yhden hankkeen Ubuntu-pohjaisessa levykuvassa](https://github.com/reliaburger/reliaburger/issues/2582) | Ei varmistettu; testaa tai lisää ulkoinen vahtikoira |
| Linux | Debian toimii alla luetelluilla korjauksilla | Hyvä; radioamatöörit [käyttävät sitä AllStarLink-solmuina](https://etherham.com/wyse-3040-allstarlink-2026-update/) |

**Radion ohjaus.** Erillinen liitäntäkortti hoitaa äänen, PTT:n, kohinasalvan ja kanavanvalinnan. Solmutietokoneen omia GPIO-nastoja ei käytetä, joten USB-korttia voi käyttää missä tahansa tietokoneessa, jossa on vapaa USB-portti. Myös Raspberry Pi HAT -lisäkorttina rakennettua liitäntäkorttia harkitaan. HAT sopisi vain Raspberry Pi -pohjaisiin solmuihin, ei Wyse 3040:een eikä muihin kevytpäätteisiin. Vaihtoehtoja verrataan asiakirjassa radioliitännän vaihtoehdoista.

**Häiriöt äänessä.** Eräs käyttäjä kertoi [lähetysäänen surinasta USB-liitäntäkortin kanssa](https://etherham.com/wyse-3040-allstarlink-2026-update/) Wyse 3040:ssä; syynä oli mahdollisesti virtalähde. Erotettujen äänilinjojen ja puhtaan virransyötön pitäisi kuulua jo ensimmäiseen kokeeseen.

**Lähetysaikaraja.** Lähetysajan ehdoton raja ei saa olla vain tämän tietokoneen varassa. Aseta myös CM360:n oma lähetysaikaraja, jotta jumiutunut solmu ei voi pitää lähetintä päällä.

## Wyse 3040 -solmun vaatimat asetukset

1.  **Tarkista jännitemerkintä** laitteesta ja virtalähteestä. 5 V:n ja 12 V:n liittimet näyttävät samanlaisilta, ja 12 V voi tuhota 5 V:n laitteen.

2.  **Päivitä BIOS** Dellin sivuilta ja aseta uusi BIOS-salasana.

3.  **Aseta AC Recovery -asetuksen arvoksi ”Power On”.** [Oletus on ”Power Off”](https://www.dell.com/support/manuals/en-us/wyse-3040-thin-client/3040_ug/power-management-screen-options?guid=guid-860462da-061c-4321-a9d6-bd76dfb2cc3a&lang=en-us), jolloin solmu jää sähkökatkon jälkeen sammuksiin.

4.  **Tarkista kellon paristo.** Noin vuoden 2017 laitteet [tarvitsevat usein uuden](https://etherham.com/wyse-3040-allstarlink-2026-update/). Väärässä oleva kello voi estää solmun varmenteiden hyväksymisen.

5.  **Asenna käynnistyslatain varapolkuun** EFI/BOOT/BOOTX64.EFI, josta [Wysen laiteohjelmisto etsii sitä](https://www.parkytowers.me.uk/thin/wyse/3040/linux.shtml).

6.  **Estä ajurien dw_dmac ja dw_dmac_core lataaminen.** Muuten Linux [voi jumiutua uudelleenkäynnistyksessä](https://www.parkytowers.me.uk/thin/wyse/3040/linux.shtml), ja etäpäivitys voisi jättää solmun tavoittamattomiin.

7.  **Rajoita kirjoittamista flash-muistiin:** järjestelmä vain luettavaksi, lokit RAM-muistiin ja ohjausklusteriin, ei sivutusosiota.

Vaiheet 5–7 kuuluvat solmun levykuvaan, jotta jokainen laite saa ne itsestään.

## Vaihtoehdot käytettyjen markkinoilla

Sisätilojen solmuksi sopii neljä muuta tuuletinta vailla olevaa kevytpäätettä. Parhaat ovat Futro S740 ja Wyse 5070: molemmissa on neljä suoritinydintä sekä vaihdettava muisti ja tallennustila. Hinnat ovat yksittäisiä ilmoituksia 21.–22.12.2026, eivät markkinoiden keskihintoja.

| Malli | Suoritin | Muisti ja tallennustila | Virtaliitäntä | Luvattu lämpötila | Käytetyn hinta ja saatavuus |
|---|---|---|---|---|---|
| Dell Wyse 3040 | Atom x5-Z8350, 4 ydintä | 2 Gt ja 8 tai 16 Gt, molemmat juotettu | 5 V tai 12 V | 10–40 °C | [27–68 USD](https://www.ebay.com/shop/dell-wyse-3040?_nkw=dell+wyse+3040); 101 tulosta eBay.comissa |
| [Fujitsu Futro S740](https://www.parkytowers.me.uk/thin/Futro/s740/) | Celeron J4105, 4 ydintä | Yksi muistipaikka, M.2 SATA -levy | 20 V:n virtalähde; piirilevyn tietolehti lupaa 8–24 V | [10–35 °C](https://www.karma-group.ru/upload/iblock/8ad/FUTRO%20S740.pdf) | [45–75 €](https://www.ebay.de/shop/fujitsu-futro?_nkw=fujitsu+futro) eBay.de:ssä, yhdestä ilmoituksesta myyty 266; [60–70 €](https://www.ram-koenig.de/refurbished-thin-clients/) saksalaiselta kunnostajalta |
| [Dell Wyse 5070](https://www.parkytowers.me.uk/thin/wyse/5070/) | Celeron J4105 tai Pentium J5005, 4 ydintä | Kaksi muistipaikkaa, juotettu flash-muisti ja M.2 SATA -paikka | 19,5 V | [0–40 °C](https://dl.dell.com/topicspdf/wyse-5070-thin-client_users-guide_en-us.pdf) | [75 €](https://www.ram-koenig.de/refurbished-thin-clients/) Saksassa; [alkaen 55 GBP](https://www.ebay.co.uk/shop/dell-wyse-5070?_nkw=dell+wyse+5070) Britannian eBayssa |
| [HP t430](https://www.parkytowers.me.uk/thin/hp/t430/) | Celeron N4000 tai N4020, 2 ydintä | 2 tai 4 Gt ja 16 tai 32 Gt, kaikki juotettu | 19,5 V | [10–40 °C](https://content.etilize.com/Additional-pdf4/1066934993.pdf) | [58 €](https://computershop.eu/used-pc-hp-t430-thin-client-intel-celeron-n4000-1-10-2-60ghz-2gb-ddr4-16gb-ssd) yhdestä EU-maan kaupasta |
| [HP t640](https://www.parkytowers.me.uk/thin/hp/t640/) | Ryzen R1505G, 2 ydintä | Kaksi muistipaikkaa, M.2-levy | 19,5 V | [10–40 °C](https://h20195.www2.hp.com/v2/GetDocument.aspx?docname=c06392258) | [175–206 GBP](https://www.ebay.co.uk/shop/hp-t640-thin-client?_nkw=hp+t640+thin+client) Britannian eBayssa |

- **Futro S740:** ensisijainen, jos laitteita ostetaan lisää. Laaja syöttöjännitealue voisi sopia suoraan säädettyyn 12 V:n syöttöön, mutta se on testattava. Sarjaportti ja TPM 2.0 -turvapiiri olivat lisävarusteita, joten tarkista ne jokaisesta ilmoituksesta.

- **Wyse 5070:** monipuolisin. Siinä on vakiona sarjaportti ja monta USB-porttia, ja se on näistä ainoa, jonka luvattu lämpötila ulottuu 0 °C:seen. Debian 13 [on asennettu siihen ongelmitta](https://www.parkytowers.me.uk/thin/wyse/5070/linux.shtml). TPM on lisävaruste.

- **HP t430:** ajatukseltaan lähellä Wyse 3040:tä eikä laajennettavissa, joten siitä on vähän lisähyötyä.

- **HP t640:** nopeampi kuin radiosolmu tarvitsee, ja hinta on sen mukainen. Kaikissa on TPM 2.0.

**Virransyöttö.** Dell 5070 ja molemmat HP:t käyttävät 19,5 V:n virtalähteitä. Jos ne halutaan samaan 12 V:n syöttöön radion kanssa, tarvitaan jännitettä nostava muunnin. Se on yksi vikaantuva osa lisää ja mahdollinen häiriölähde äänelle.

**Vältettävät vanhemmat mallit.** Futro S920 on halpa (noin 15 eurosta alkaen), mutta se on vanhempaa DDR3-muistin sukupolvea eikä siitä ole hyötyä uudessa ratkaisussa.

**Ostovinkit.** Valitse koko pilottiin yksi malli ja osta samalla muutama varalle, sillä käytettyjen saatavuus voi loppua. Varmista, että virtalähde kuuluu mukaan, koska se puuttuu monesta ilmoituksesta. Britanniasta tai Yhdysvalloista ostettaessa hintaan voi tulla lisäksi tuonnin arvonlisävero ja tulli.

Kaikki nämä tietokoneet toimivat USB-liitäntäkortin kanssa. Yhtäkään ei ole luvattu pakkaseen.

## Vaihtoehdot vaativampiin kohteisiin

Laitekaappeihin ja kylmiin teknisiin tiloihin tutki ensin teollisuuskoteloitua Raspberry Pi Compute Modulea. Lämmittämättömiin mastokohteisiin valitse tietokone, jonka käyttölämpötila ulottuu −40 °C:seen. Alla olevat tuotteet ovat esimerkkejä luokastaan, eivät valittuja malleja.

| Vaihtoehto | Lämpötila | Virtaliitäntä | Liitäntäkortti ja vahtikoira | Paras käyttö |
|---|---|---|---|---|
| Dell Wyse 3040 | 10–40 °C | 5 V tai 12 V, säädetty | USB-kortti; vahtikoira varmistamatta | Laboratorio ja sisätilojen pilotti |
| Teollisuustietokone, jossa on Compute Module 5, esim. [PiLink PL-R5](https://www.cnx-software.com/2026/02/11/pilink-pl-r5-r5m-series-ip20-ip65-industrial-pcs-powered-by-raspberry-pi-cm5/) | −20–60 °C | 9–40 V DC | USB-kortti tai mahdollisesti HAT sisäisessä 40-nastaisessa liittimessä; laitetason vahtikoira | Tekniset tilat, laitekaapit, 12 tai 24 V:n kohteet |
| Tuulettimeton teollisuus-PC, esim. [Cincoze DA-1200](https://www.cnx-software.com/2024/04/01/cincoze-da-1200-fanless-industrial-embedded-computer-intel-n97-cpu-40-to-70c-temperature-range/) | −40–70 °C | 9–48 V DC | USB-kortti; laitetason vahtikoira | Lämmittämättömät mastokohteet |

Kylmimpiin kohteisiin Raspberry Pi -laitteilla on Compute Module 4:stä [malleja, jotka on luvattu −40 °C:sta alkaen](https://www.raspberrypi.com/news/new-extended-temperature-range-for-compute-module-4/). Tavallinen Compute Module 5 on [luvattu −20 °C:sta alkaen](https://pip-assets.raspberrypi.com/categories/944-raspberry-pi-compute-module-5/documents/RP-008181-DS-10-cm5-product-brief.pdf). Kotelon, virtalähteen ja radioliitännän on kestettävä samat lämpötilat kuin tietokoneen.

Solmun ohjelmiston pitäisi kääntyä sekä Intelille ja AMD:lle (x86-64) että ARMille (arm64), jotta kohteessa voi käyttää kumpaa tahansa.

## Koepöytätestit

Käytä Wyse 3040:tä tai muuta vaihtoehtoa sisätilojen pilotissa vain, jos se läpäisee nämä testit. Hyväksymisrajat ovat ehdotuksia.

| Testi | Menetelmä | Hyväksytty |
|---|---|---|
| Uudelleenkäynnistys | 50 uudelleenkäynnistystä etänä peräkkäin | Palaa verkkoon joka kerta |
| Sähkökatko | 20 katkoa satunnaisina hetkinä, osa kesken päivityksen | Käynnistyy itsestään, järjestelmä ei vaurioidu |
| Vahtikoira | Aiheutetaan koko järjestelmän jumiutuminen | Käynnistyy uudelleen ilman apua |
| Lähetysaikaraja | Solmu jumiutetaan kesken lähetyksen | Radio lopettaa lähetyksen itse |
| Ääni | CM360 USB-liitännän kautta, vastaanotto ja lähetys | Ei kuuluvaa surinaa eikä katkoja |
| Kanavanvaihto | Käydään jokainen ohjelmoitu kanava läpi 100 kertaa | Oikea kanava joka kerta |
| Kuorma ja lämpö | Viikon yhtäjaksoinen käyttö, säännöllistä ääniliikennettä | Ei uudelleenkäynnistyksiä eikä hidastumista kuumuuden vuoksi |
| Päivitys ja peruutus | Asennetaan tahallaan rikottu päivitys | Palaa itsestään edelliseen versioon |

## Avoimet kysymykset

- Ovatko tilatut laitteet 5 V:n vai 12 V:n versioita, ja miltä vuodelta ne ovat?

- Toimiiko laitetason vahtikoira Debianissa? Jos ei, mikä ulkoinen vahtikoira sopii?

- Onko Wyse 3040:ssä turvapiiri (TPM), jolla solmun tunnistautumisavaimet voi suojata?

- Mitkä pilottikohteet ovat lämmitettyjä sisätiloja, ja mitkä tarvitsevat teollisuustietokoneen?

<!-- -->

- Toimiiko Futro S740 luotettavasti säädetyllä 12 V:n syötöllä? Osta yksi kokeiltavaksi Wyse 3040:n rinnalla.

## Lähteet

- [Dell Wyse 3040:n tietolehti (Bechtle)](https://media.bechtle.com/asrc/180712/1c4b3d4ee288fc9434f5175bf56070570/c3/-/5d41d7d6adf14fcd8cced10231af3ff2/thin-client-dell-wyse-3040-2-16gb-thinos-data-sheet-1)

- [Dell Wyse 3040:n käyttöopas: virranhallinta](https://www.dell.com/support/manuals/en-us/wyse-3040-thin-client/3040_ug/power-management-screen-options?guid=guid-860462da-061c-4321-a9d6-bd76dfb2cc3a&lang=en-us)

- [Parky Towers: Wyse 3040:n laitteisto](https://parkytowers.me.uk/thin/wyse/3040) ja [Linux-ohjeet](https://www.parkytowers.me.uk/thin/wyse/3040/linux.shtml)

- [EtherHam: AllStarLink Wyse 3040:ssä, päivitys 2026](https://etherham.com/wyse-3040-allstarlink-2026-update/)

- [Reliaburger: havainto Wyse 3040:n vahtikoirasta](https://github.com/reliaburger/reliaburger/issues/2582)

- [Raspberry Pi Compute Module 5:n tuotetiedot](https://pip-assets.raspberrypi.com/categories/944-raspberry-pi-compute-module-5/documents/RP-008181-DS-10-cm5-product-brief.pdf)

- [Raspberry Pi: Compute Module 4:n laajennettu lämpötila-alue](https://www.raspberrypi.com/news/new-extended-temperature-range-for-compute-module-4/)

- [CNX Software: PiLink PL-R5](https://www.cnx-software.com/2026/02/11/pilink-pl-r5-r5m-series-ip20-ip65-industrial-pcs-powered-by-raspberry-pi-cm5/) ja [Cincoze DA-1200](https://www.cnx-software.com/2024/04/01/cincoze-da-1200-fanless-industrial-embedded-computer-intel-n97-cpu-40-to-70c-temperature-range/)

<!-- -->

- Käytettyjen markkinoiden mallit: teknisten tietojen ja hintojen lähteet on linkitetty kyseisen luvun taulukkoon ja huomautuksiin
