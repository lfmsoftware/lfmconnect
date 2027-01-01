[English](../../design/concept-plan.md) | **Suomi**

# LFMconnect: yleissuunnitelma (luonnos)

Versio 0.34 · 22.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai uudempi (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.34. Englanninkielinen asiakirja on ensisijainen.*

## Visio ja tavoitteet

LFMconnect on turvallinen ja vikasietoinen radio over IP -verkko, joka välittää radioliikennettä IP-verkon yli. Pienet radiosolmut ovat radioiden ja toistimien vieressä, varmennettu ohjausklusteri yhdistää ne puheryhmiksi, ja ihmiset kuuntelevat, puhuvat ja hallitsevat verkkoa selaimella tai puhelinsovelluksella.

**Ensimmäiset käyttäjät ja laajuus.** Ensimmäiset käyttäjät ovat suomalaisia vapaaehtoisjärjestöjä, jotka käyttävät RHA68-kanavasuunnitelmaa. Radioamatööriverkot ja muut verkot voivat tulla myöhemmin, tiukasti erillään pidettyinä. Aivan ensimmäisessä testissä on yksi ohjaussolmu ja kaksi keskenään puhuvaa päivystyspäätettä; ensimmäinen radiosolmu tulee seuraavaksi. Android-sovellusta kehitetään samaan aikaan, ja se toimii myös liikkuvana päivystyspäätteenä. Pitkän aikavälin yläraja on alle 100 radiosolmua ja suunnilleen yhtä monta puheryhmää, ja kullakin radiolla on kourallinen käyttäjiä, joilla on siihen oikeus.

**Tavoitteet**

- Kytkeä verkkoon mikä tahansa analogisesti liitettävä radio: ensin Motorola CM360, tavalliset FM-ajoneuvo- ja tukiasemaradiot sekä FM-toistimet, myöhemmin DMR ja muut.

- Järjestää kaikki ääni **puheryhmiin**: nimettyihin radioiden, toistimien ja käyttäjien ryhmiin, joiden jäsenet kuulevat toisensa. Radio voi kuulua yhteen tai useampaan puheryhmään.

- Tukea dupleksitoistimia tavallisten vuorosuuntaisten radioiden rinnalla, jotta toisiinsa linkitetyt toistimet toimivat kuin yksi laajan alueen järjestelmä.

- Toimia, vaikka osia vikaantuu: jokainen ohjaussolmu toimii myös yksin, ja radiosolmun radio pysyy paikallisesti käyttökelpoisena, kun verkko on poikki.

- Antaa käyttöoikeudet tarkasti käyttäjän, puheryhmän ja radion mukaan: kuuntelu, lähetys (PTT) ja kanavan vaihto.

- Vaihtaa radion kanavaa ja lukea kohinasalvan (kantoaallon) tila etänä radion lisälaiteliittimen kautta.

- Hallita ja päivittää jokaista radiosolmua etänä.

- Olla riittävän yksinkertainen muillekin kuin tekniikan ammattilaisille: yksi suuri puhepainike puheryhmää kohti, selkeä tila, ei radioalan erikoissanoja päänäytöllä.

**Versiosta 1 jää pois:** radioiden ohjelmointi (codeplugin luku ja kirjoitus), tallennus, toisto ja julkinen kuuntelu, hätäristikytkentä, yhteenkytkentä DTMF:llä, usean ihmisen puhuminen yhtä aikaa, CTCSS:n tulkinta vastaanotossa, dupleksitoistimet, DMR, SIP- ja puhelinyhteydet, iPhone-sovellus, osa Androidin ominaisuuksista, ESP32-S3-solmu sekä salatut digitaaliset puhemuodot. Sovitut version 1.0.0 vaatimukset ovat luvussa Vaiheittainen etenemissuunnitelma. Kaikki muut paitsi radioiden ohjelmointi ja salattu puhe on suunniteltu version 1.0.0 jälkeen. GPS- ja sijaintiseuranta jätetään tässä vaiheessa pois (päätetty).

**Johtavat periaatteet**

1.  Tietoturva oletuksena: verkkoon ei luoteta, kaikki tunnistautuu ja kaikki salataan, oikeuksia annetaan vain tarpeen verran.

2.  Ei yhtä vikaantumispistettä, ja vian sattuessa toiminta heikkenee hallitusti eikä pysähdy kokonaan.

3.  Yksi tapa kuvata radiot: jokainen radiotyyppi liitetään ajurilla, jolla on sama rajapinta.

4.  Tylsä ja koeteltu tekniikka uutuuksien sijaan.

5.  Ei sidottu laitteisiin: eri solmutietokoneita (Raspberry Pi, x86-kevytpäätteet, minitietokoneet) ja eri liitäntäkortteja (USB-kortit, Raspberry Pi HAT -kortit) tuetaan profiileilla, eikä mikään sido yhteen tuotteeseen.

**Avointa lähdekoodia GPL-lisenssillä.** LFMconnect on vapaa ohjelmisto, jonka lisenssi on GNU General Public License, versio 2 tai uudempi (GPL-2.0-or-later). Lähdekoodi, liitäntöjen suunnitelmat ja dokumentaatio ovat julkisia, eikä hanketta myydä. Suunnitelmassa suositaan laitteita, joita kuka tahansa voi ostaa valmiina. Katso Lisenssi.

## Tähänastiset päätökset

| Päätetty | Päätös |
|---|---|
| 20.12.2026 | Ensimmäiset käyttäjät ovat RHA68-kanavasuunnitelmaa käyttäviä vapaaehtoisjärjestöjä. Radioamatööriverkkoja ja muita verkkoja voidaan lisätä myöhemmin erillisinä verkkotyyppeinä |
| 20.12.2026 | Eri verkkotyyppejä ei koskaan yhdistetä toisiinsa. Erityinen hätäristikytkentä voidaan suunnitella, harkiten |
| 20.12.2026 | Ensimmäinen testi: yksi radiosolmu, yksi ohjaussolmu ja yksi päivystyspääte, todennäköisesti verkkosovellus. Puhelimet tulevat myöhemmin. Pitkän aikavälin tavoite on alle 100 radiosolmua ja noin 100 puheryhmää |
| 20.12.2026 | Aloitetaan simpleksiradioilla. Toistimet tulevat paljon myöhemmin, mutta ääniydin ja reititys suunnitellaan alusta asti dupleksille |
| 20.12.2026 | Puheryhmäkohtaisesti valitaan, kuuluuko kerrallaan yksi puhuja vai sekoitetaanko äänet |
| 20.12.2026 | Radioita ei ohjelmoida. CM360:n kanavanvaihto (enintään 7 kanavaa, riittää) ja kohinasalpa hoidetaan lisälaiteliittimen kautta |
| 20.12.2026 | Avointa lähdekoodia, ei myydä. Lisenssi vaihdettiin GPL:ään 22.12.2026 (katso alla) |
| 20.12.2026 | Ohjaussolmut toimivat kontteina yhtä hyvin omissa tietokoneissa kuin pilvipalvelussa |
| 20.12.2026 | Tallennus ja tallenteiden toisto halutaan, tiukasti rajatuin oikeuksin. Osa puheryhmistä voi olla kaikkien kuunneltavissa |
| 20.12.2026 | RHA68-radioiden etäkäyttö on mahdollista Traficomin kiinteän tukiaseman luvalla |
| 20.12.2026 | Hätäristikytkentä: luvan antaa pelastustoimen tai lainvalvontaviranomaisen edustaja (organisaatio ja henkilö kirjataan), ja vain pääsysop voi ottaa sen käyttöön |
| 20.12.2026 | Tallennusta pyytää puheryhmän tai radiosolmun oikeuksien omistaja, ja vain pääsysop voi ottaa sen käyttöön |
| 20.12.2026 | Kauto omistaa toistaiseksi tekijänoikeuden ja hankkeen nimen; ne voidaan myöhemmin siirtää radiokerholle tai vastaavalle. Lisenssi päätettiin 22.12.2026: GPL-2.0-or-later |
| 20.12.2026 | Tulevissa toistimissa oletetaan olevan ohjain- tai linkkiportti, jossa on COS ja ääni |
| 20.12.2026 | Hätäristikytkentä kestää enintään 24 tuntia kerrallaan; kaikki asianomaisten radiosolmujen ja puheryhmien käyttäjät saavat siitä viestin käyttöliittymässä |
| 20.12.2026 | Julkisessa kuuntelussa ei ole viivettä niissä puheryhmissä, joissa se on sallittu |
| 22.12.2026 | Lisenssi: GNU GPL (versio päätettiin myöhemmin samana päivänä: GPL-2.0-or-later; katso Lisenssi). GPL sallii kaupallisen käytön, ja aiempi vaatimus ei-kaupallisuudesta on poistettu |
| 22.12.2026 | Yhteistyöhön valtuutetut ohjaussolmut muodostavat LFMconnect-klusterin. Uusi ohjaussolmu liittyy vain, kun hallintakäyttäjä, jolla on klusterin hallintaoikeus, valtuuttaa sen turvallisesti |
| 22.12.2026 | Hallintakäyttäjien hallintaoikeudet annetaan yksitellen; ensimmäiset oikeudet ovat klusterin hallinta ja radiosolmujen hallinta |
| 22.12.2026 | Oikeudet muodostavat puun; yhdellä käyttäjällä voi olla mikä tahansa yhdistelmä. Pääsysop on puheryhmään tai verkkotyyppiin annettava oikeus. Hätäristikytkentä vaatii pääsysopin oikeuden molempiin puheryhmiin ja lisäksi ristikytkentäoikeuden, jonka klusterin pääkäyttäjä on antanut kyseiselle pääsysopille |
| 22.12.2026 | Klusterin pääkäyttäjillä on ylin valta, ja he nimittävät pääsysopit. Verkkotyyppiin annettu oikeus kattaa sen puheryhmät. Tallennuksen käyttöönotto vaatii pääsysopin oikeuden kyseiseen puheryhmään |
| 22.12.2026 | Käyttäjien sisäiset tunnisteet ovat UUID-tunnisteita, jotka on sidottu kotiohjaussolmun nimeen |
| 22.12.2026 | Yhteyden menettäneellä solmulla tehdyt oikeuksien muutokset voivat vaatia muualla olevien klusterin pääkäyttäjien hyväksynnän; vikasietoisuus on tärkeää, mutta vihamieliset valtaukset on estettävä |
| 22.12.2026 | Ehdotus: hallinnan muutoksiin vaaditaan solmujen enemmistö (kvoorumi) tai kaksi yhdessä allekirjoittavaa klusterin pääkäyttäjää; hallintatapahtumat allekirjoitetaan henkilön omalla avaimella; palautusavain säilytetään irti verkosta |
| 22.12.2026 | Pääpalautusavain luodaan ja varmistetaan ennen klusterin käyttöönottoa. Monivaiheinen tunnistautuminen (MFA) kaikille, joilla on ylläpito-oikeuksia; klusterin pääkäyttäjien on käytettävä pääsyavainta tai suojausavainta. Ensimmäisessä versiossa vain omistajapuoli voi lähettää radiosolmun kautta |
| 22.12.2026 | Käyttäjän tiedot: nimi, sähköposti, puhelin, valinnainen radioamatöörikutsu, RHA68-tunnus, käyttäjätunnus. Kirjautuminen sähköpostilla tai käyttäjätunnuksella |
| 22.12.2026 | Ohjaus- ja radiosolmun ohjelmistot tehdään Go-kielellä. Kehitys alkaa yksityisessä GitHub-tietovarastossa; lisenssi GPL-2.0-or-later (päätetty 22.12.2026). Radioliitännän laitteisto pidetään avoinna: yksi ajurirajapinta tukee useita korttityyppejä ja lisäksi simuloitua korttia (katso radioliitännän vaihtoehdot v0.5) |
| 22.12.2026 | Asennus kattaa käyttöjärjestelmän molemmissa solmutyypeissä. Suunnitteluasiakirjoissa ja tietovarastossa ei ole todellisten klusterien käyttöönottotietoja (verkkotunnuksia, solmujen nimiä, palveluntarjoajia) |
| 22.12.2026 | Käyttäjien verkko-osoitteen eteen harkitaan välityspalvelua, esimerkiksi Cloudflaren ilmaista palvelua |
| 22.12.2026 | Aivan ensimmäinen testi: yksi ohjaussolmu ja kaksi päivystyspäätettä. Android-sovellus aloitetaan nyt, myös liikkuvaksi päivystyspäätteeksi. Käyttöohjeet viidelle roolille: klusterin pääkäyttäjä, päivystäjä, puheryhmän ylläpitäjä, ohjaussolmun ylläpitäjä, radiosolmujen ylläpitäjä |
| 22.12.2026 | Päivystäjän käyttöliittymä: jokainen puheryhmä on paneeli (oma alue näytöllä), jossa näkyvät sen radiot ja muut päivystyspäätteet. Päivystyspääte näyttää muille päivystäjille käsin kirjoitetun sijainnin tai tehtävän; GPS-sijaintia ei käytetä tässä vaiheessa |
| 22.12.2026 | Puhelimessa kirjautuminen kestää tavallisella päivystäjällä 30 päivää ja ylläpito-oikeuksilla 12 tuntia. Ohjaussolmun ylläpitäjä voi lopettaa käyttäjän kirjautumisen ja yhteyden heti |
| 22.12.2026 | Verkkotyyppi TEST testiverkoille. Papukaija on testipääte, joka toistaa kuulemansa äänen takaisin puheryhmään |
| 22.12.2026 | Päivystäjä saa puhua useaan puheryhmään yhdellä painalluksella, myös eri verkkotyyppeihin, kun hänellä on puheoikeus jokaiseen. Varatut puheryhmät ohitetaan ja näytetään; vastaanotettu ääni vaimennetaan, kun puhutaan useampaan kuin yhteen |
| 22.12.2026 | Lisenssi GPL-2.0-or-later ja tekijänoikeus Kauto Huopio OH2LFM kaikelle tietovarastossa olevalle, myös asiakirjoille |
| 24.12.2026 | ESP32-S3-radiosolmu: koepöytäprototyyppi aloitettu (kirjattiin ensin myöhemmäksi ajatukseksi). GPLv3 sallitaan vain valmiille ESP32-laiteohjelmistolle; LFMconnectin oma lähdekoodi pysyy lisenssillä GPL-2.0-or-later |
| 25.12.2026 | Yksi pääohjaussolmu: käyttäjiä ja oikeuksia muutetaan vain siinä, mikä tahansa ohjaussolmu voi estää käyttäjän, ja palautusavain siirtää pääroolin toiselle, jos pääohjaussolmu menetetään lopullisesti. Korvaa ehdotuksen kvoorumista ja kahdesta pääkäyttäjästä |
| 25.12.2026 | Selain- ja Android-päätteet tuntevat kaikki ohjaussolmut ja siirtyvät itse toiseen |
| 25.12.2026 | Version 1.0.0 vaatimukset ja luettelo sen jälkeisistä töistä sovittu (katso Vaiheittainen etenemissuunnitelma) |
| 31.12.2026 | CM360:een saadaan enintään 4 kanavaa, ei 7: sen lisälaiteliittimessä on vain kolme ohjelmoitavaa nastaa, ja yksi niistä kertoo kohinasalvan tilan, joten kanavalinjoja jää kaksi |

## Järjestelmän rakenne

Järjestelmässä on kolme kerrosta. Käyttäjät yhdistävät mihin tahansa ohjaussolmuun, ohjaussolmut pitävät tilansa samana keskenään, ja jokainen radiosolmu ottaa itse yhteyden vähintään kahteen ohjaussolmuun.

![Järjestelmän rakenne · päätteet, ohjausklusteri, radiosolmut, radiot](images/system-architecture.png)

Järjestelmän rakenne · päätteet, ohjausklusteri, radiosolmut, radiot

Koska jokaisessa kerroksessa on useampi kuin yksi reitti, ohjaussolmun tai yhteyden menetys siirtää liikenteen toiselle solmulle eikä katkaise radiota pois. SIP-yhdyskäytävä voi myöhemmin liittyä klusteriin yhtenä äänen osapuolena lisää.

## Radiosolmu

Radiosolmu on pieni, kodinkoneen tapaan toimiva tietokone, joka on kytketty yhteen (tai muutamaan) radioon tai toistimeen. Se muuttaa ääni- ja ohjauslinjat tunnistautuneeksi, salatuksi verkon päätepisteeksi, ja sitä hallitaan kokonaan klusterista.

**Tuetut laitteet**

Kaikki laitteet kytketään samanlaisilla linjoilla: vastaanottoääni, lähetysääni, PTT, kohinasalvan (kantoaallon) signaali ja valinnaiset kanavanvalintalinjat. Laitekohtainen profiili kertoo solmulle, mitä linjoja on ja miten ne toimivat.

| Laite | Suuntaisuus | Käytettävät ohjauslinjat | Huomautuksia |
|---|---|---|---|
| Motorola CM360 | Vuorosuuntainen | Ääni sisään ja ulos, PTT, kohinasalvan tunnistus, kanavanvalinta takana olevasta lisälaiteliittimestä | Ensimmäinen kohde; nastojen toiminnot asetetaan kerran radion omalla ohjelmoinnilla |
| Tavallinen FM-ajoneuvo- tai tukiasemaradio | Vuorosuuntainen | Ääni sisään ja ulos, PTT, kohinasalvan tai kantoaallon tunnistus (COS), kanavalinjat, jos radiossa on ne | Mikä tahansa radio, jossa on data- tai lisälaiteportti; jos COS-nastaa ei ole, varalla on äänen tunnistus |
| FM-toistin | Dupleksi | Vastaanottoääni ja COS (sekä CTCSS-tunnistus, jos saatavana) vastaanottimesta, lähetysääni ja PTT lähettimeen, toistimen ohjain- tai linkkiportin kautta | Vastaanottaa ja lähettää yhtä aikaa, joten solmu pitää molemmat äänireitit auki yhdessä |
| DMR ja muut digitaaliradiot | Vuorosuuntainen | Myöhemmässä vaiheessa omien liitäntöjensä kautta | Sama ajurirajapinta |

**Kanavanvalinta ja kohinasalpa lisälaiteliittimestä**

CM360:n takana olevassa lisälaiteliittimessä on ohjelmoitavia nastoja. Yksi tai useampi niistä asetetaan kohinasalvan tilan lähdöksi, jolloin solmu tietää tarkasti, milloin radio vastaanottaa. Muita asetetaan kanavanvalintatuloiksi, jolloin solmu voi vaihtaa kanavaa ohjaamalla näitä linjoja optoerottimien kautta. Motorolan CM-sarjan huolto-ohjeessa on vain kolme ohjelmoitavaa nastaa, ja yksi niistä kertoo kohinasalvan tilan. Jäljelle jää kaksi binäärikoodattua linjaa, joilla saadaan enintään 4 kanavaa (Kauto hyväksyi tämän 31.12.2026). Linjat ovat radion tuloja, joten ne eivät ilmoita käytössä olevaa kanavaa takaisin. Solmu pitää kirjaa käsketystä kanavasta ja näyttää sen käyttöliittymässä.

**Liitäntäkortit.** Radiosolmu kytketään radioon aina erillisellä liitäntäkortilla, joko CM108/CM119-luokan USB-kortilla tai Raspberry Pi HAT -kortilla; solmutietokoneen omia GPIO-nastoja ei koskaan kytketä radioon. Vaihtoehtojen arviointi ja CM360:n kytkentä ovat erillisessä asiakirjassa [LFMconnect: radioliitännän vaihtoehdot](radio-interface-considerations.md).

**Laitteisto (ehdotus)**

| Osa | Ehdotus | Miksi |
|---|---|---|
| Tietokone | Teollisuuskäyttöön tehty Raspberry Pi Compute Module 4/5 -alusta (eMMC, laaja tasajännitesyöttö, DIN-kisko) tai tuulettimeton x86- tai ARM-teollisuustietokone | Ei SD-korttia, kestää ajoneuvon ja mastopaikan sähkönsyötön |
| Ääni | Valmis CM108/CM119-luokan USB-radioliitäntä (katso radioliitännän vaihtoehdot), ja erotusmuuntajat, jos liitännässä ei ole niitä | Puhdas ääni, ei maasilmukoita, sopii toistimille |
| Ohjauslinjat | Optoerotetut lähdöt PTT:lle ja kanavanvalinnalle; optoerotetut tulot COS:lle (kohinasalvalle) ja CTCSS-tunnistukselle | Galvaaninen erotus radiosta |
| Sovitinkortti | Pieni kortti laiteperhettä kohti, oikea liitinkaapeli ja äänitasot | Yksi kaapeli radiotyyppiä kohti, ei johdotusta käsin |
| Virransyöttö | Radion kanssa yhteinen 12 V:n syöttö, superkondensaattori tai pieni UPS hallittua sammutusta varten | Estää tallennustilan vioittumisen sähkökatkossa |
| Vahtikoira | Laitetason vahtikoira käytössä | Toipuu jumiutumisesta itsestään |
| Verkko | Ensisijaisesti Ethernet, valinnaisena LTE/5G-modeemi varayhteydeksi | Kestää kohteen verkkokatkon |

**Ohjelmisto**

- Muuttumaton, vain luettava käyttöjärjestelmän levykuva A/B-osioilla (esimerkiksi Mender, RAUC tai balenaOS). Päivitys kirjoitetaan käyttämättömään osioon, solmu käynnistyy siihen ja tarkistaa kuntonsa. Vian sattuessa se palaa itsestään edelliseen.

- Päivitykset allekirjoitetaan, ja klusteri jakaa ne vaiheittain (laboratoriosolmu, koesolmut, sitten kaikki). Ne voi keskeyttää solmukohtaisesti.

- Solmun ohjelmistossa on **radioajurikerros**. Jokainen laitetyyppi toteuttaa saman rajapinnan: PTT, kohinasalvan (COS) tila, kanavanvalinta, suuntaisuus ja tila. Yksi radiosolmu voi käyttää useita radioita, kutakin omalla liitäntäkortillaan. Ohjelmistossa on kolme kerrosta: yhteinen turvakerros, ajuri korttiperhettä kohti ja profiili korttimallia kohti. Ne valitaan ja säädetään Hallinta-sivulla. Ensimmäinen oikea ajuri, joka on tehty RIM-Lite-USB-kortille, on kehitteillä. Tällä kortilla CM360 pysyy yhdellä kanavalla; kanavanvaihto vaatii kortin, jossa on kanavalähdöt (katso radioliitännän vaihtoehdot).

- Solmu ei koskaan ota vastaan yhteyksiä internetistä. Se ottaa itse yhteyden klusteriin molemminpuolisella TLS:llä tai WireGuardilla ja pitää yhteyden useaan ohjaussolmuun yhtä aikaa.

- Paikallinen varatoiminta: jos yhteenkään ohjaussolmuun ei saada yhteyttä, solmu vapauttaa PTT:n, jatkaa lokin kirjoittamista ja palaa toimintaan, kun yhteys palautuu. Toistin jatkaa paikallista toistamista itsenäisesti.

## Ohjausklusteri

Klusterissa on 1–N samanlaista ohjaussolmua. Jokaisella on täydellinen kopio asetuksista, ja jokainen voi pyörittää koko verkkoa yksin. Lisäsolmut tuovat kapasiteettia ja vikasietoisuutta, mutta mikään solmu ei ole välttämätön.

**Mitä ohjaussolmu tekee**

- Ottaa vastaan radiosolmujen ja päätteiden yhteydet ja tunnistaa jokaisen.

- Ajaa ääniydintä: sekoittaa ja reitittää kunkin puheryhmän äänen sen radioiden, toistimien ja käyttäjien välillä.

- Päättää, kuka saa lähettää kuhunkin puheryhmään, tärkeysjärjestyksessä (päivystäjä ennen kenttäradiota, kenttäradio ennen DTMF:llä käynnistettyä).

- Tarjoaa verkkokäyttöliittymän ja ohjelmointirajapinnan, käyttäjien ja oikeuksien hallinnan, radiosolmujen päivityspalvelimen, tapahtumalokit ja mittaustiedot.

**Kahdenlaista tilaa, kaksi synkronointitapaa (ehdotus)**

| Tila | Esimerkkejä | Synkronointi | Verkon jakautuessa |
|---|---|---|---|
| Asetukset | Käyttäjät, roolit, solmuluettelo, kanavasuunnitelmat, puheryhmät ja niiden jäsenet | Kopioidaan jokaiseen solmuun; muutosloki versiovektoreilla tai CRDT-tietovarasto; pienissä klustereissa voidaan käyttää Raftia (etcd:n tapaan), kun enemmistö on koossa | Kumpikin puoli toimii edelleen täysin; ristiriidat ratkaistaan yhdistyttäessä, ja ylläpidon muutokset kirjataan ja merkitään |
| Käynnissä oleva liikenne | Kuka puhuu, käynnissä olevat puheryhmät, mikä pääte käyttää mitäkin radiota | Omistajana se ohjaussolmu, johon radio on yhteydessä; tieto leviää muille solmuille | Kumpikin puoli käyttää niitä radioita, jotka se tavoittaa |

Tärkein valinta on, että **yksin jäänyt ohjaussolmu ei koskaan lopeta palvelua** siksi, ettei enemmistö ole koossa. Se sulkee pois pelkän Raftin asetuksille, koska vähemmistössä asetuksia voisi vain lukea. Usean samanarvoisen solmun tietovarasto, joka sietää ristiriitoja, sopii paremmin vaatimukseen, että jokainen solmu toimii yksin. Tämä on suunnitteluehdotus, joka varmistetaan prototyypillä.

**Radion omistajuus.** Jokainen radiosolmu on yhteydessä vähintään kahteen ohjaussolmuun. Yksi niistä omistaa kulloinkin radion äänen ja PTT:n, ja muut ovat valmiina varalla. Jos omistaja katoaa, varalla oleva ottaa tehtävän muutamassa sekunnissa. Aitaustunniste (fencing token) estää kahta omistajaa ohjaamasta samaa radiota.

**Käyttöönotto.** Jokainen ohjaussolmun palvelu toimitetaan konttina, joten sama julkaisu toimii päivystyspaikan minitietokoneessa ja pilvipalvelussa. Yksi Compose-tiedosto (Docker tai Podman) käynnistää yhden solmun; Kubernetesia ei tarvita tässä laajuudessa. Kun radiosolmuja ja puheryhmiä on alle 100, yksi ohjaussolmu pystyy hoitamaan koko verkon, joten lisäsolmut ovat vikasietoisuutta eivätkä kapasiteettia varten. Järkevässä tuotantokäytössä on kolme solmua, esimerkiksi yksi pilvessä ja kaksi omissa tiloissa eri paikoissa.

## Hallinta: klusterit, hallintakäyttäjät ja solmujen valtuutus

Yhteistyöhön valtuutettujen ohjaussolmujen joukkoa kutsutaan **LFMconnect-klusteriksi**. Ohjaussolmusta tulee klusterin osa vain, kun hallintakäyttäjä, jolla on klusterin hallintaoikeus, hyväksyy sen. Jokainen hyväksyntä kirjataan lokiin.

**Hallintakäyttäjät ja hallintaoikeudet**

Hallintakäyttäjillä on hallintaoikeuksia. Jokainen oikeus annetaan erikseen, joten uusi hallintakäyttäjä saa juuri ne oikeudet, jotka hän tarvitsee.

| Hallintaoikeus | Mitä se sallii |
|---|---|
| Klusterin hallinta | Ohjaussolmujen valtuutus ja poisto, koko klusterin asetusten muutokset, varmuuskopioiden hallinta |
| Radiosolmujen hallinta | Radiosolmujen liittäminen, asetukset, päivitys ja käytöstä poisto |

Ehdotetut säännöt: hallintakäyttäjä voi antaa vain oikeuksia, jotka hänellä itsellään on; jokainen annettu oikeus ja jokainen hallintatoimi kirjataan lokiin; kaikki hallintatoimet vaativat monivaiheisen tunnistautumisen. Oikeuksien luettelon odotetaan kasvavan. Ehdolla ovat käyttäjien hallinta, puheryhmien hallinta, ohjelmistojulkaisujen hallinta, tallennuksen hyväksyntä ja hätäristikytkennän käyttöönotto.

**Uuden ohjaussolmun valtuutus (ehdotus)**

1.  Ensimmäisellä käynnistyksellä uusi ohjaussolmu luo oman avainparinsa (TPM-piiriin, jos sellainen on) ja näyttää avaimensa sormenjäljen tekstinä ja QR-koodina omalla konsolillaan.

2.  Hallintakäyttäjä, jolla on klusterin hallintaoikeus, luo kertakäyttöisen liittymistunnisteen minkä tahansa nykyisen solmun käyttöliittymässä. Tunnisteessa on odotetun solmun nimi, ja se vanhenee nopeasti, esimerkiksi 15 minuutissa.

3.  Uusi solmu ottaa nykyiseen solmuun TLS-yhteyden ja esittää tunnisteen.

4.  Nykyinen solmu näyttää uuden solmun avaimen sormenjäljen. Hallintakäyttäjä tarkistaa, että se on sama kuin uuden solmun konsolilla, ja hyväksyy sen monivaiheisella tunnistautumisella.

5.  Klusteri antaa uudelle solmulle varmenteen ja lisää kaikkialle kopioituviin asetuksiin allekirjoitetun jäsenyystiedon. Solmut hyväksyvät yhteyksiä vain jäsenluettelossa olevilta solmuilta.

6.  Hallintakäyttäjä voi mitätöidä solmun milloin tahansa; sen varmenne mitätöidään, ja kaikki muut solmut katkaisevat siihen yhteyden heti.

Klusterissa voidaan haluttaessa vaatia kahden hallintakäyttäjän hyväksyntä jokaiselle uudelle ohjaussolmulle. Radiosolmut liittää samalla tavalla hallintakäyttäjä, jolla on radiosolmujen hallintaoikeus.

**Oikeudet muodostavat puun**

Kaikki oikeudet, niin hallinta- kuin käyttöoikeudetkin, annetaan yhden puun johonkin kohtaan: LFMconnect-klusteriin, verkkotyyppiin (kuten RHA68 tai HAM) tai yksittäiseen puheryhmään tai radiosolmuun. Samalla käyttäjällä voi olla mikä tahansa yhdistelmä oikeuksia missä tahansa puun kohdassa.

![Oikeuspuu · klusteri, verkkotyypit, puheryhmät ja radiosolmut](images/rights-tree.png)

Oikeuspuu · klusteri, verkkotyypit, puheryhmät ja radiosolmut

Verkkotyypin tasolla annettu oikeus kattaa kaikki sen tyypin puheryhmät ja radiosolmut. **Klusterin pääkäyttäjillä on järjestelmän ylin valta**: he nimittävät pääsysopit ja antavat kaikki muutkin oikeudet.

**Käyttäjien tunnisteet.** Jokaisen käyttäjän sisäinen tunniste on UUID, joka on sidottu käyttäjän kotiohjaussolmuun ja kirjoitetaan muotoon \<uuid\>@\<ohjaussolmun-nimi\>. Kotisolmu luo tunnisteen, joten tunnisteet ovat yksikäsitteisiä ilman sopimista solmujen välillä, myös verkon ollessa jakautunut. Käyttäjän tiedot (kirjautumistiedot, pääsyavaimet, oikeudet) kopioidaan jokaiseen ohjaussolmuun, joten käyttäjä voi kirjautua missä tahansa, myös kotisolmun ollessa poissa toiminnasta. Solmun nimi pysyy osana tunnistetta, vaikka solmu myöhemmin poistettaisiin käytöstä. Se kertoo, missä käyttäjä luotiin, ei sitä, mihin hänen on yhdistettävä.

**Käyttäjän tiedot.** Tunniste uuid@kotisolmu on sisäinen, ja oikeudet ja lokit viittaavat siihen. Sen lisäksi jokaisesta käyttäjästä on vähintään nämä perustiedot:

| Tieto | Pakollinen | Käyttö |
|---|---|---|
| Nimi | Kyllä | Näytetään ylläpitäjille ja tapahtumalokissa |
| Sähköposti | Kyllä | Kirjautumisnimi; yhteydenpito ja ilmoitukset |
| Puhelinnumero | Kyllä | Ylläpitäjien yhteydenotot, esimerkiksi tilanteen aikana |
| Radioamatöörikutsu | Valinnainen | Näytetään käyttäjän kohdalla HAM-puheryhmissä |
| RHA68-tunnus | Pakollinen käyttäjille, joilla on RHA68-oikeuksia (oletus, varmistettava) | Näytetään käyttäjän kohdalla RHA68-puheryhmissä |
| Käyttäjätunnus | Kyllä | Näytetään muilla päivystyspäätteillä, kun käyttäjä puhuu omalta päivystyspäätteeltään; kirjautumisnimi |

Käyttäjä kirjautuu joko sähköpostilla tai käyttäjätunnuksella sekä salasanalla tai pääsyavaimella, ja lisäksi monivaiheisella tunnistautumisella, jos hänen oikeutensa vaativat sen. Kummankin kirjautumisnimen on siksi oltava **yksikäsitteinen koko klusterissa**, eikä isoja ja pieniä kirjaimia erotella.

**Kirjautumisen kesto (päätetty).** Puhelimessa tavallisen päivystäjän kirjautuminen kestää 30 päivää, jotta liikkuva pääte kuuntelee pitkienkin päivystysten ajan. Jos käyttäjällä on ylläpito-oikeuksia, hän kirjautuu uudelleen 12 tunnin välein. Ohjaussolmun ylläpitäjä voi lopettaa kenen tahansa kirjautumisen ja katkaista yhteyden heti, esimerkiksi puhelimen kadotessa.

**Henkilötiedot.** Nimi, sähköposti ja puhelinnumero ovat henkilötietoja. Klusterin päivystäjät voivat hakea käyttäjän tiedot käyttäjätunnuksella (päätetty). Ehdotus: päivystäjän näytöllä näkyy oletuksena vain käyttäjätunnus ja tarvittaessa radioamatöörikutsu tai RHA68-tunnus, ja täydet tiedot vasta erikseen haettaessa. Jokainen haku kirjataan. Käyttäjät, joilla ei ole päivystäjän tai hallinnan oikeuksia, eivät näe muiden yhteystietoja. Säännöt käsitellään samassa GDPR-selvityksessä tallenteiden kanssa.

**Pääsysop on rajattu oikeus.** Pääsysop ei ole koko järjestelmän rooli. Oikeus annetaan puheryhmään tai verkkotyyppiin.

- **Hätäristikytkentä** vaatii kaksi asiaa: pääsysopin oikeuden *molempiin* yhdistettäviin puheryhmiin ja erillisen ristikytkentäoikeuden, jonka klusterin pääkäyttäjä antaa juuri tälle pääsysopille.

- **Tallennuksen käyttöönotto** vaatii pääsysopin oikeuden kyseiseen puheryhmään.

- Vain klusterin pääkäyttäjä voi antaa pääsysopin oikeuden.

**Roolit (ehdotus).** Rooli on nimetty joukko puun oikeuksia, jota käytetään käyttöohjeissa ja nopeaan määrittelyyn käyttöliittymässä. Yhdellä henkilöllä voi olla useita rooleja. Oman käyttöohjeen saavat viisi roolia ovat:

| Rooli | Oikeudet puussa | Tyypillisiä tehtäviä |
|---|---|---|
| Klusterin pääkäyttäjä (”cluster master”) | Klusterin hallinta koko klusterin tasolla | Hyväksyy ohjaussolmut, nimittää klusterin pääkäyttäjät, pääsysopit ja muut ylläpitäjät, antaa ristikytkentäoikeuden, säilyttää osaa palautusavaimesta |
| Päivystäjä | Kuuntelu, puhe ja kanavan vaihto omissa puheryhmissä ja radiosolmuissa; käyttäjän tietojen haku käyttäjätunnuksella | Hoitaa liikennettä selaimessa toimivalta päivystyspäätteeltä tai Android-sovelluksella, joka on liikkuva päivystyspääte |
| Puheryhmän ylläpitäjä | Puheryhmien hallinta, rajattuna puheryhmiin tai verkkotyyppiin | Luo ja muokkaa puheryhmiä, valitsee puhevuorotavan, lisää jäseniä ja antaa niihin kuuntelu- ja puheoikeuksia |
| Ohjaussolmun ylläpitäjä (”core node admin”) | Ohjaussolmun käyttö (uusi, erikseen annettava hallintaoikeus) | Pääsee palvelimelle (käyttöjärjestelmään ja konttiin) asentamaan, päivittämään ja varmuuskopioimaan ohjaussolmuja, ja järjestelmässä hänellä on oikeus nähdä niiden kunto, käynnistää päivityksiä sekä lopettaa kenen tahansa kirjautuminen ja yhteys heti. Ei voi hyväksyä solmua klusteriin eikä antaa oikeuksia; ne kuuluvat klusterin pääkäyttäjille |
| Radiosolmujen ylläpitäjä | Radiosolmujen hallinta, rajattuna radiosolmuihin tai verkkotyyppiin | Liittää ja vaihtaa radiosolmuja, valitsee kortti- ja radioprofiilit, tekee testilähetyksiä kohteen vapaaehtoisten kanssa |

Pääsysop pysyy erillisenä oikeutena, jonka vain klusterin pääkäyttäjä antaa. Puheryhmän ylläpitäjä ei saa sitä itsestään, mutta hänellä on usein sekin. Pääsysopille ei tehdä omaa ohjetta. Hänen tehtävänsä (hätäristikytkentä ja tallennuksen käyttöönotto) käsitellään puheryhmän ylläpitäjän ja klusterin pääkäyttäjän ohjeissa.

## Verkon jakautuminen ja yhdistyminen (ehdotus)

**Päätetty (25.12.2026): yksi pääohjaussolmu.** Kauto valitsi yksinkertaisemman mallin kuin alla olevat kvoorumisäännöt. Yksi ohjaussolmu on pääohjaussolmu. Radioliikenne jatkuu katkon molemmilla puolilla. Käyttäjiä ja oikeuksia muutetaan vain pääohjaussolmussa, mutta mikä tahansa ohjaussolmu voi silti estää käyttäjän heti. Jos pääohjaussolmu menetetään lopullisesti, klusterin palautusavain siirtää pääroolin toiselle ohjaussolmulle. Tämä korvaa tämän luvun ehdotukset enemmistöstä, todistajasolmusta ja kahdesta klusterin pääkäyttäjästä. Ne on säilytetty alla vain taustaksi myöhempiä, suurempia klustereita varten. Yksityiskohdat ovat toteutuksessa ja teknisessä käsikirjassa.

Nyrkkisääntö: **radioliikenne toimii aina, tavallisen käyttäjän voi aina sulkea nopeasti ulos, ja mikään klusterin määräysvaltaa muuttava ei ole lopullista ilman joko ohjaussolmujen enemmistöä tai kahta klusterin pääkäyttäjää.** Verkon jokainen osa on käyttökelpoinen yksinkin, mutta erilleen jäänyt tai varastettu ohjaussolmu tai yksi varastettu klusterin pääkäyttäjän tili ei voi ottaa muuta verkkoa haltuunsa. Tämä koskee myös oikeuksien poistamista: oikeiden pääkäyttäjien oikeuksien poistaminen on yksi tapa vallata klusteri, joten se on suojattu samalla tavalla kuin vallan antaminen.

**Miten muutokset kirjataan ja allekirjoitetaan**

Jokainen muutos käyttäjiin, oikeuksiin, puheryhmiin tai klusterin jäsenyyteen on tapahtuma, josta näkyy sen tekijä, ohjaussolmu ja looginen aikaleima. Kellonaikaan ei koskaan luoteta tietoturvaa koskevissa päätöksissä.

Hallintatapahtumat allekirjoitetaan **tekijän omalla avaimella, ei ohjaussolmun avaimella.** Jokaisen, jolla on mikä tahansa hallinta- tai ylläpito-oikeus, on käytettävä monivaiheista tunnistautumista (päätetty); kirjautumiseen kelpaavat kertakoodi, pääsyavain ja suojausavain. Hallintatapahtuma allekirjoitetaan tekohetkellä avaimella, joka on henkilön omassa laitteessa. Kertakoodilla ei voi allekirjoittaa mitään, joten klusterin pääkäyttäjien on käytettävä pääsyavainta tai laitteena olevaa suojausavainta, kun taas muut ylläpitäjät voivat käyttää mitä tahansa monivaiheisen tunnistautumisen muotoa (päätetty). Pelkkää kertakoodia käyttävän ylläpitäjän toimet allekirjoittaa ohjaussolmu, ja niihin luotetaan vähemmän. Ohjaussolmuissa on vain julkisia avaimia. Vallattu ohjaussolmu ei siis voi väärentää klusterin pääkäyttäjän antamaa tai poistamaa oikeutta eikä käyttää vanhaa allekirjoitusta uuteen toimeen, ja se voi toimia vain niiden puolesta, jotka parhaillaan kirjautuvat sen kautta. Ensimmäisessä testiytimessä pääkäyttäjät käyttävät vielä salasanaa ja kertakoodia, ja ohjaussolmu allekirjoittaa heidän muutoksensa. Klusterin pääkäyttäjien pääsyavainten on oltava käytössä, ennen kuin toinen ohjaussolmu voi liittyä. Pääsyavaimet toimivat vain verkkotunnuksella, jolla on luotettu varmenne, eivät IP-osoitteella. Tavallisten käyttäjien arkiset toimet (puhe, kuuntelu, kanavan vaihto) tunnistetaan kirjautumisen perusteella, eivätkä ne kuulu allekirjoitettuun hallintalokiin.

**Mistä terveen puolen tunnistaa: kvoorumi**

Allekirjoitettu jäsenluettelo kertoo, mitkä ohjaussolmut kuuluvat klusteriin. Verkon jakautuessa kvoorumi on sillä puolella, joka tavoittaa **yli puolet jäsenistä**. Sen muutokset ovat heti lopullisia, aivan kuin verkko ei olisi jakautunut. Ilman kvoorumia oleva puoli on **vähemmistöpuoli**, ja sen muutokset ovat väliaikaisia, kuten alla kuvataan.

- Tasajaossa (esimerkiksi 2 + 2) kummallakaan puolella ei ole kvoorumia. Sen välttämiseksi klusterissa pitäisi olla pariton määrä jäseniä tai **todistajasolmu**: hyvin pieni ohjaussolmukontti (esimerkiksi pilvessä), jossa on vain jäsenluettelo ja joka antaa äänen mutta ei käsittele käyttäjätietoja eikä puhetta.

- **Kahden klusterin pääkäyttäjän yhdessä allekirjoittama** muutos on lopullinen kummalla puolella tahansa, kvoorumista riippumatta. Se on nopein tie, kun kvoorumia ei ole, esimerkiksi kahden solmun klusterissa ilman todistajaa. Yhdellä varastetulla tilillä sitä ei voi käyttää.

**Muutosten neljä luokkaa**

| Luokka | Esimerkkejä | Vähemmistöpuolella | Yhdistyttäessä |
|---|---|---|---|
| Käynnissä oleva toiminta | Puhe, kuuntelu, kanavan vaihto, puheryhmien liikenne, radiosolmujen omistajuus | Toimii täysin niiden jäsenten kanssa, jotka tavoitetaan | Puheryhmät yhdistyvät itsestään; mitään ei tarvitse hyväksyä |
| Tavallinen rajoitus | Käyttäjän oikeuden poisto, tavallisen käyttäjän sulkeminen pois, ristikytkennän lopetus, tallennuksen lopetus | Voimaan heti | Voimaan kaikkialla; tällainen poisto voittaa ristiriitaisen myönnön |
| Laajennus | Uusi käyttäjä, uusi oikeus, uusi puheryhmä, uusi radiosolmu, pääsysopin nimitys | Sallittu, mutta **väliaikainen** ja voimassa vain sillä puolella | Lopullinen, kun kvoorumipuolen klusterin pääkäyttäjä hyväksyy sen; muuten se perutaan ja kirjataan |
| Määräysvallan muutos | Klusterin pääkäyttäjän tai muun hallintakäyttäjän poisto tai nimitys; ohjaussolmun mitätöinti, lisäys tai poisto; ristikytkentäoikeuden anto | **Jää odottamaan**: kirjataan pyyntönä, jolla ei ole vaikutusta missään, elleivät kaksi klusterin pääkäyttäjää allekirjoita sitä | Lopullinen, kun kvoorumipuoli tai toinen klusterin pääkäyttäjä vahvistaa sen |

Ennen jakautumista olleiden oikeuksien käyttöä ei koskaan rajoiteta. Pääsysop, jolla oli jo tarvittavat oikeudet, voi edelleen ottaa hätäristikytkennän tai tallennuksen käyttöön omalla puolellaan, ja 24 tunnin rajaa valvotaan paikallisesti.

Vähemmistöpuolella epäilyttävän ohjaussolmun voi silti heti **eristää paikallisesti**: paikalliset solmut lopettavat synkronoinnin sen kanssa eivätkä enää hyväksy sitä, mutta siitä ei tule koko klusterin laajuista mitätöintiä. Näin pieni kohde voi suojautua sillä aikaa, kun päätöstä vahvistetaan.

**Muut säännöt**

- **Puheryhmät jakautumisen yli:** kumpikin puoli käyttää omaa osaansa puheryhmästä niiden jäsenten kanssa, jotka se tavoittaa, ja käyttöliittymä näyttää, mitä jäseniä ei tavoiteta.

- **Radiosolmu päättää itse omistajansa:** radiosolmu hyväksyy PTT:n vain siltä yhdeltä ohjaussolmulta, jonka se kulloinkin hyväksyy omistajaksi, ja vaihtaa omistajaa vasta, kun nykyinen on poissa. Kaksi puolta ei voi koskaan ohjata samaa radiota. Radiosolmu noudattaa ohjaussolmun mitätöintiä vasta, kun se on lopullinen (kvoorumi tai kaksi klusterin pääkäyttäjää), joten vähemmistöpuoli ei voi erottaa radiota terveestä puolesta.

- **Tavalliset tietoristiriidat** (esimerkiksi puheryhmä nimetty uudelleen molemmilla puolilla): loogisessa järjestyksessä myöhempi muutos voittaa, ja ristiriita näytetään klusterin pääkäyttäjille.

- **Klusteria ei voi ottaa käyttöön ennen kuin sen pääpalautusavain on luotu ja varmistettu** (päätetty), esimerkiksi koepalautuksella käyttöönoton aikana. Silloin yksi klusterin pääkäyttäjä riittää. Suositus on vähintään kaksi, koska yhden varassa määräysvallan muutokset riippuvat jakautumisen aikana kvoorumista tai palautusavaimesta.

**Pysyvästi menetetyt ohjaussolmut ja palautus**

Kuolleen ohjaussolmun poistaminen on määräysvallan muutos siinä missä muutkin. Se vaatii nykyisten jäsenten kvoorumin (menetetty solmu lasketaan mukaan, kunnes se on poistettu) tai kahden klusterin pääkäyttäjän yhteisen allekirjoituksen. Poiston jälkeen kvoorumi lasketaan uudesta, pienemmästä jäsenluettelosta, joten menetetty solmu ei koskaan lukitse klusteria pysyvästi.

Jos klusteri ei tavoita kvoorumia eikä kahta klusterin pääkäyttäjää (esimerkiksi kahden solmun klusteri on menettänyt toisen solmun pysyvästi ja jäljellä on vain yksi pääkäyttäjä), käytetään **klusterin palautusavainta**. Avain luodaan ja varmistetaan ennen klusterin käyttöönottoa, jaetaan kolmeen osaan, joista mitkä tahansa kaksi riittävät sen kokoamiseen, ja säilytetään irti verkosta (esimerkiksi paperilla eri kassakaapeissa). Avain luodaan perustajan selaimessa, ja ohjaussolmu tallentaa vain sen julkisen osan. Palautus kirjataan ja näytetään jokaiselle käyttäjälle seuraavan kirjautumisen yhteydessä.

**Tarkistetut tilanteet**

| Tilanne | Mitä tapahtuu |
|---|---|
| Ohjaussolmu varastetaan tai vallataan | Kvoorumipuoli tai kaksi klusterin pääkäyttäjää mitätöi sen heti. Se ei voi väärentää kenenkään allekirjoitusta, sen odottavat pyynnöt eivät koskaan tule lopullisiksi, ja radiosolmut hylkäävät sen, kun lopullinen mitätöinti tavoittaa ne |
| Varastettu solmu tai varastettu pääkäyttäjän tili poistaa oikeiden klusterin pääkäyttäjien oikeudet | Jää odottamaan pyyntönä ilman vaikutusta; oikeat pääkäyttäjät pysyvät voimassa kaikkialla ja hylkäävät pyynnön yhdistyttäessä |
| Klusterin pääkäyttäjän oikeus poistetaan kvoorumipuolelta, kun yksi solmu on erillään | Erillään olevalla puolella pääkäyttäjä näyttää yhä olevan voimassa, mutta hänen muutoksensa siellä ovat väliaikaisia tai odottavat. Yhdistyttäessä poisto on lopullinen ja hänen muutoksensa perutaan |
| Tasajako, tai kahden solmun klusteri jakautuu | Kummallakaan puolella ei ole kvoorumia. Todistaja ratkaisee tasatilanteen; muuten määräysvallan muutoksiin tarvitaan kaksi yhdessä allekirjoittavaa klusterin pääkäyttäjää. Käynnissä oleva toiminta ja paikallinen eristäminen toimivat molemmilla puolilla |
| Molemmat puolet muuttavat saman käyttäjän oikeuksia | Tavalliset poistot voittavat; vähemmistöpuolen lisäykset odottavat hyväksyntää |
| Käyttäjän kotiohjaussolmu on poissa toiminnasta tai poistunut | Käyttäjä kirjautuu missä tahansa muussa solmussa; tunnisteessa säilyy vanhan solmun nimi |
| Yksi ohjaussolmu on menetetty pysyvästi | Se poistetaan kvoorumilla tai kahden klusterin pääkäyttäjän päätöksellä, ja kvoorumi lasketaan sen jälkeen ilman sitä; viimeisenä keinona on palautusavain |
| Etäkohde on pitkään erillään | Kohde toimii nykyisillä käyttäjillään ja oikeuksillaan. Uudet paikalliset käyttäjät toimivat paikallisesti ja odottavat hyväksyntää, kun yhteys palaa |
| Sama sähköposti tai käyttäjätunnus luodaan jakautumisen molemmilla puolilla | Jakautumisen aikana yksikäsitteisyys tarkistetaan vain kummallakin puolella erikseen. Yhdistyttäessä nimen pitää se käyttäjä, joka on jo lopullinen (tehty kvoorumipuolella tai hyväksytty ensin). Toinen käyttäjä säilyttää UUID-tunnisteensa ja oikeutensa mutta saa väliaikaisen käyttäjätunnuksen ja joutuu valitsemaan uuden seuraavalla kirjautumisella; klusterin pääkäyttäjä saa ilmoituksen |

## Radiosolmun toiminta yhteysvioissa (ehdotus)

Radiosolmu on tavallisesti yhteydessä vähintään kahteen ohjaussolmuun. Vaikein tapaus on se, että se tavoittaa yhä kaksi ohjaussolmua, jotka eivät enää tavoita toisiaan. Suunnitelma noudattaa yhtä yksinkertaista periaatetta: **vain radiosolmu itse päättää omasta lähettimestään.** Ohjaussolmujen ei koskaan tarvitse sopia keskenään siitä, kuka saa ohjata radiota, joten jakautuminen ei voi saada kahta puolta kiistelemään siitä.

**Perussäännöt**

- **Yksi omistaja, monta kuuntelijaa.** Vastaanottoääni ja kohinasalvan tila lähetetään jokaiselle valtuutetulle ohjaussolmulle, jonka radiosolmu tavoittaa, joten jakautumisen molempien puolten käyttäjät kuulevat radion edelleen. PTT ja kanavan vaihto hyväksytään vain nykyiseltä omistajalta. Ensimmäisestä versiosta on jätetty pois se, että toinen puoli saisi lähettää omistajan ollessa vapaana (päätetty).

- **Radiosolmu valitsee omistajansa.** Omistajuus on radiosolmun antama vuokra, ja järjestys tulee solmun asetuksista (esimerkiksi ensisijainen ja toissijainen ohjaussolmu). Omistaja uusii vuokran elonmerkillä muutaman sekunnin välein. Radiosolmu siirtää omistajuuden vasta, kun vuokra vanhenee, eikä koskaan radion lähettäessä.

- **Ei välittämistä.** Radiosolmu ei koskaan välitä ohjausviestejä, hallintatapahtumia eikä puhetta ohjaussolmulta toiselle. Se on järjestelmän alttein osa, usein valvomattomassa paikassa, ja välittämällä se voisi väärentää tiedon siitä, mitkä ohjaussolmut tavoittavat toisensa, ja vääristää näin valtauksia estävää kvoorumia. Se ainoastaan kertoo, mitä se näkee (”Tavoitan myös solmun B”), jotta päivystäjät ja klusterin pääkäyttäjät näkevät, missä jakautuminen on.

- **Lähetintä suojataan paikallisesti.** Radiosolmu noudattaa kuolleen miehen sääntöä: se lähettää numeroidun merkin, omistaja palauttaa sen, ja radio lähettää vain niin kauan kuin viimeksi palautettu merkki on alle 0,8 sekuntia vanha. Tämä kattaa myös yksisuuntaiset ja viivästyneet yhteydet. Lisäksi lähetysaika on rajattu (esimerkiksi kolme minuuttia, säädettävissä), sanoipa mikä tahansa ohjaussolmu mitä tahansa. Yhteyden katkeaminen ei voi koskaan jättää lähetintä päälle.

- **Myös käyttäjien sovelluksilla on kaksi yhteyttä.** Päivystys- ja puhelinsovellukset pitävät yhteyden vähintään kahteen ohjaussolmuun, ja kirjautuminen on voimassa niissä kaikissa. Kun sovellus tavoittaa radion omistavan ohjaussolmun, se lähettää PTT:n suoraan sinne. Päätetty (25.12.2026): selain- ja Android-päätteet tuntevat kaikki klusterin ohjaussolmut ja siirtyvät itse toiseen, kun yhteys omaan katkeaa.

**Vikatilanteet**

| Vika | Toiminta |
|---|---|
| Radiosolmu tavoittaa kaksi ohjaussolmua, jotka eivät tavoita toisiaan | Molemmat puolet kuulevat radion. PTT pysyy omistajalla; toinen puoli näyttää radion tilana ”vain kuuntelu, ohjaus solmusta A” |
| Käyttäjän sovellus tavoittaa vain puolen B, radion omistaa puoli A | Käyttäjä kuulee radion mutta ei voi lähettää, ja käyttöliittymä kertoo syyn. Jos sovellus tavoittaa myös A:n, se lähettää A:n kautta |
| Yhteys katkeaa kesken lähetyksen | Radio lopettaa lähetyksen noin sekunnissa; käyttäjän sovellus näyttää, että lähetys katkesi |
| Yksisuuntainen yhteys (liikenne kulkee vain toiseen suuntaan) | Yhteys katsotaan toimivaksi vain, kun elonmerkkeihin vastataan molempiin suuntiin, joten yksisuuntainen yhteys käsitellään katkenneena |
| Pätkivä yhteys | Omistajuus vaihtuu vasta vuokran vanhennuttua, ei koskaan liikenteen aikana, ja radiosolmu odottaa vakaata jaksoa ennen kuin se palauttaa omistajuuden korkeammalla järjestyksessä olevalle solmulle. Toistuvasta pätkimisestä tulee hälytys |
| Hidas tai paketteja hukkaava yhteys | Äänessä käytetään Opuksen virheenkorjausta ja puskuria, joka tasaa viiveen vaihtelun. Pelkkä huono laatu ei siirrä omistajuutta; päivystäjä tai radiosolmujen ylläpitäjä voi siirtää sen käsin, kun radio on vapaa |
| Omistaja tavoitetaan, mutta se ei toimi oikein (esimerkiksi sen äänimikseri on vikaantunut) | Elonmerkissä on omistajan oma kuntotarkistus. Vikaantunut omistaja lakkaa uusimasta vuokraa, ja omistajuus siirtyy |
| Radiosolmu käynnistyy uudelleen jakautumisen aikana | Se yhdistää jokaiseen ohjaussolmuun, jonka se tavoittaa, ja antaa omistajuuden järjestysluettelonsa mukaan. Aiempaa vuokraa ei käytetä uudelleen |
| Radiosolmu menettää kaikki ohjaussolmut | Se lopettaa lähetyksen, pysyy nykyisellä kanavallaan ja yrittää yhdistää uudelleen. Mitään ei lähetetä ilman ohjaussolmua |
| Radiosolmu vallataan | Se voi vaikuttaa vain omaan radioonsa. Se ei voi välittää viestejä, allekirjoittaa hallintatapahtumia eikä muuttaa muita solmuja, ja radiosolmujen ylläpitäjä mitätöi sen klusterista |

## Uusien solmujen asennus (ehdotus)

Asennus noudattaa neljää sääntöä. Kenenkään radiopaikalla ei tarvitse olla tekniikan osaaja. Yhtään salaisuutta ei koskaan kirjoiteta käsin. Jokaisen solmun hyväksyy henkilö, jolla on siihen kuuluva hallintaoikeus. Jokainen solmu luo oman yksityisen avaimensa, joka ei koskaan poistu solmusta.

**Käyttöjärjestelmän perusta**

Molemmat solmutyypit toimivat Debianin päällä, joten sama osaaminen, samat paketit ja samat tietoturvapäivitykset riittävät kaikkeen.

| | Ohjaussolmu | Radiosolmu |
|---|---|---|
| Tyypillinen kohde | Pieni pilvipalvelin (esimerkiksi 2 vCPU:ta ja 4 Gt) EU:ssa lähellä käyttäjiä tai palvelin järjestön omassa laitteessa | Raspberry Pi tai x86-kevytpääte, kuten Wyse 3040 |
| Käyttöjärjestelmä | Debian 13 (pilvipalvelimessa tarjoajan oma Debian-levykuva) | Debian 13 x86-koneissa; Pi:ssä Raspberry Pi OS Lite (pohjana Debian 13) laitteistotuen vuoksi |
| Miten asennetaan | Tietovarastossa oleva **cloud-init**-tiedosto asentaa uuden palvelimen. Myöhemmin koko palvelin voidaan kuvata OpenTofulla tai Terraformilla pilvipalvelun liitännäistä käyttäen, jolloin uusi ohjaussolmu syntyy yhdellä komennolla | Ensimmäinen testi: tavallinen Debian ja asennusskripti tai -paketti radiosolmun ohjelmistolle. Pilotista alkaen: hankkeessa koottu valmis LFMconnect-levykuva, jossa on vain luettava järjestelmä ja A/B-päivitykset |
| Asennusohjelman tekemä kovennus | Ylläpitokäyttäjä vain SSH-avaimella; root- ja salasanakirjautuminen pois; SSH auki vain ylläpidon osoitteille tai WireGuardin yli; tarjoajan palomuuri, jos sellainen on, sekä nftables, joista auki vain LFMconnectin portit; automaattiset tietoturvapäivitykset; konttiympäristö ja Compose; LFMconnect toimii systemd:n hallitsemana palveluna | Ei lainkaan sisään tulevia portteja; SSH oletuksena pois ja käytössä vain nimetyille ylläpitäjille avaimilla; laitetason vahtikoira päällä; automaattiset päivitykset A/B-menetelmällä |

Wyse 3040:n osalta asiakirja radiosolmun tietokoneen valinnasta luettelee BIOS-asetukset, jotka asennusohjeessa on käsiteltävä, kuten AC Recovery -asetus päällä.

**Klusterin perustaminen pilvipalvelimelle.** Pilvipalvelimessa ei ole tavanomaista paikallista konsolia, joten käyttöönoton vaiheet kulkevat reittejä, joihin vain perustaja pääsee:

- Käyttöönotto-ohjelma kuuntelee vain palvelimen localhost-osoitetta, kunnes klusteri on otettu käyttöön. Perustaja avaa sen SSH-tunnelin kautta omalla SSH-avaimellaan, joten kukaan internetistä ei voi ehtiä avata perustamissivua ensin.

- Solmun avaimen sormenjälki ja kertakäyttöinen käyttöönottolinkki luetaan samasta SSH-yhteydestä tai lisätarkistuksena tarjoajan verkkokonsolista.

- Palautusavaimen osat näytetään vain perustajan selaimessa tulostettavaksi tai kirjoitettavaksi muistiin. Palvelin säilyttää vain sen, mitä palautuksen tarkistamiseen tarvitaan, ei koskaan itse avainta, joten avain ei ole tarjoajan varmuuskopioissa eikä tilannekuvissa.

- Muiden pilvessä olevien ohjaussolmujen liittäminen toimii samoin: sormenjälki luetaan SSH:n yli, ja liittymistunniste annetaan cloud-init-tiedostossa tai liitetään SSH:n yli.

**Luottamus pilveen.** Pilvipalvelun tarjoaja pääsee teknisesti käsiksi palvelimeen ja sen levyyn. Testeissä se on hyväksyttävää. Ennen tuotantokäyttöä vähintään yhden ohjaussolmun pitäisi olla laitteessa, jota järjestö itse hallitsee, ja tarjoajan varmuuskopiot kannattaa ottaa käyttöön yhdessä tapahtumalokin säännöllisen viennin kanssa.

**Käyttöönottotiedot pidetään erillään suunnitelmasta (päätetty).** Suunnitteluasiakirjat ja tietovarasto kuvaavat LFMconnectia yleisesti. Kaikki todelliseen klusteriin kuuluva, kuten verkkotunnukset, solmujen nimet, valitut palveluntarjoajat ja osoitteet, pidetään kyseisen klusterin omissa käyttöönottoasetuksissa. Tässä esimerkeissä käytetään keksittyä verkkotunnusta `example.com`.

**Nimet.** Jokainen klusteri valitsee oman verkkotunnuksensa, esimerkiksi lfmconnect.example.com käyttäjille, ja sen alle numeroidut ohjaussolmujen nimet, kuten cn1.lfmconnect.example.com. Pääsyavaimet rekisteröidään käyttäjien verkkotunnukselle, joten sama pääsyavain toimii pääosoitteessa ja jokaisen ohjaussolmun omalla nimellä.

**Välityspalvelu edessä, esimerkiksi Cloudflaren ilmainen palvelu (harkittava vaihtoehto, ei päätetty).** Käyttäjien verkko-osoitteen edessä oleva välityspalvelu voi torjua hyökkäyksiä, mutta ilmaisen palvelun rajoitukset määräävät, miten sitä voi käyttää:

| Ilmaisen palvelun rajoitus | Vaikutus LFMconnectiin |
|---|---|
| Välitetyt nimet kuljettavat vain HTTP:tä ja HTTPS:ää | Verkkokäyttöliittymän ja sen WebSocket-merkinannon voi välittää. WebRTC-ääntä (UDP), radiosolmujen yhteyksiä ja ohjaussolmujen keskinäisiä yhteyksiä ei voi, vaan ne kulkevat suoraan |
| UDP:n välitys vaatii Spectrumin, joka ei kuulu ilmaiseen palveluun | Ääni kulkee aina suoraan ohjaussolmuihin |
| Ilmainen reunavarmenne kattaa vain ensimmäisen tason alitunnukset | lfmconnect.example.com on katettu välitettynä. cn1.lfmconnect.example.com ei ole, joten ohjaussolmujen nimet pysyvät pelkkinä DNS-niminä, joilla on omat varmenteensa |
| Välityspalvelu purkaa kuljettamansa liikenteen salauksen | Kirjautumis- ja hallintaliikenne näkyisi välityspalvelun ylläpitäjälle. Hallintatoimet pysyvät turvallisina, koska ne allekirjoitetaan henkilön omalla avaimella, mutta asia on käsiteltävä tietosuoja- ja GDPR-arviossa |
| Palvelimen osoite näkyy silti suorien yhteyksien kautta | Välityspalvelu ei piilota ohjaussolmuja, joten niiden omat palomuurit ja nopeusrajoitukset ovat edelleen välttämättömiä |
| Välityspalvelu itse voi vikaantua | Sovellukset tuntevat jokaisen ohjaussolmun oman nimen ja siirtyvät käyttämään niitä suoraan, joten välityspalvelun katko ei koskaan pysäytä radioliikennettä |

Ehdotus: aloitetaan testit ilman välityspalvelua ja lisätään sellainen myöhemmin verkon pääosoitteen eteen vain, jos verkkokäyttöliittymään kohdistuvista hyökkäyksistä tulee todellinen ongelma.

**Ensimmäinen ohjaussolmu: klusterin perustaminen**

1.  Asenna ohjaussolmun kontti (Compose-tiedosto ja levykuva) palvelimelle tai pilvipalvelimelle, tai LFMconnect-ohjaussolmun levykuva x86-koneeseen.

2.  Ensimmäisellä käynnistyksellä solmu tulostaa kertakäyttöisen käyttöönottolinkin omaan konsoliinsa tai lokiinsa. Linkistä avautuva käyttöönotto-ohjelma kysyy klusterin nimen ja luo ensimmäisen klusterin pääkäyttäjän tilin. Koska pääsyavaimet on sidottu verkkotunnukseen, localhost-osoitteessa tehty pääsyavain ei toimisi oikeassa osoitteessa. Siksi perustaja kirjautuu käyttöönoton aikana salasanalla ja kertakoodilla ja rekisteröi pääsyavaimensa klusterin verkko-osoitteessa (jolla on luotettu varmenne) heti käyttöönoton jälkeen, ennen kuin muita määräysvallan muutoksia sallitaan.

3.  Käyttöönotto-ohjelma luo pääpalautusavaimen, jakaa sen osiin ja tulostaa ne. Perustaja osoittaa avaimen toimivan syöttämällä osat takaisin koepalautuksessa.

4.  Vasta sitten klusteri otetaan käyttöön. Seuraavaksi vaiheeksi tarjotaan todistajasolmun lisäämistä.

**Muut ohjaussolmut**

1.  Asenna sama kontti tai levykuva. Ensimmäisellä käynnistyksellä solmu näyttää avaimensa sormenjäljen omalla konsolillaan.

2.  Klusterin pääkäyttäjä luo käyttöliittymässä kertakäyttöisen liittymistunnisteen (voimassa noin 15 minuuttia) ja antaa sen uudelle solmulle liittämällä sen solmun käyttöönottosivulle tai asetuksena sen Compose-tiedostossa.

3.  Klusterin pääkäyttäjä vertaa sormenjälkeä ja hyväksyy pääsyavaimellaan. Kun pääohjaussolmuja on yksi (päätetty 25.12.2026), hyväksyntä tehdään pääohjaussolmussa.

4.  Klusteri antaa solmulle varmenteen ja allekirjoitetun jäsenyystiedon. Uusi solmu kopioi ensin koko tapahtumalokin ja näkyy tilassa ”synkronoidaan”. Se ottaa vastaan käyttäjiä ja radiosolmuja vasta, kun se on ajan tasalla.

**Radiosolmut**

Kullekin alustalle on yksi valmis radiosolmun levykuva (Raspberry Pi ja x86-64, esimerkiksi Wyse 3040). Se kirjoitetaan SD-kortille tai USB-tikulle tavallisella ohjelmalla, kuten Raspberry Pi Imagerilla. x86-koneissa USB-asennustikku kopioi sen sisäiseen flash-muistiin. Levykuva käyttää A/B-päivitystä ja päivittää itsensä liittämisen jälkeen.

Liittämiseen on kaksi tapaa:

- **Liittäminen etukäteen (suositus vapaaehtoisten kohteisiin).** Radiosolmujen ylläpitäjä luo radiosolmun ensin käyttöliittymässä: nimi, paikka, verkkotyyppi ja radioprofiili. Käyttöliittymä tekee liittämistiedoston, joka laitetaan levykuvan käynnistysosioon, ja saman koodin QR-koodina. Vapaaehtoinen kytkee vain radiokaapelin, verkon ja virran. Liittämiskoodi on kertakäyttöinen, sidottu kyseisen radiosolmun tietoihin, voimassa rajoitetun ajan (esimerkiksi 7 päivää, jotta laite ehtii perille postissa) ja koodin luoneen ylläpitäjän allekirjoittama. Sen käyttäminen lasketaan ylläpitäjän hyväksynnäksi, ja ylläpitäjä saa ilmoituksen, kun solmu tulee verkkoon.

- **Liittäminen paikan päällä.** Jos liittämistiedostoa ei ole, solmu avaa langallisessa verkossaan paikallisen käyttöönottosivun, esimerkiksi osoitteessa lfmconnect-setup.local. Sivulla näkyvät lyhyt lunastuskoodi ja solmun avaimen sormenjälki. Radiosolmujen ylläpitäjä syöttää koodin käyttöliittymään ja hyväksyy sen monivaiheisella tunnistautumisella.

Liittämisen jälkeen solmu tekee loput itse:

1.  Se ottaa yhteyden ohjaussolmuihinsa. Yhteydet avataan vain solmusta ulospäin, joten se toimii NATin ja 4G-reitittimien takana ilman avoimia portteja.

2.  Se hakee asetuksensa.

3.  Se tunnistaa liitäntäkortin USB-tunnuksesta tai HAT-kortin EEPROMista ja valitsee siihen sopivan korttiprofiilin.

4.  Se testaa kortin: kortti on paikallaan, kohinasalvan linjan voi lukea ja PTT on pois päältä.

5.  Se ilmoittaa olevansa valmis.

Viimeinen tarkistus on testilähetys, jonka radiosolmujen ylläpitäjä tekee vapaaehtoisen ollessa puhelimessa. Verkkoasetuksissa oletuksena on DHCP, ja kiinteän osoitteen voi asettaa samassa käynnistysosion tiedostossa.

**Radiosolmun vaihtaminen.** Ylläpitäjä merkitsee vanhan laitteen vaihdetuksi ja luo uuden liittämiskoodin samoille radiosolmun tiedoille. Vanhan laitteen varmenne mitätöidään heti, mutta paikan asetukset, oikeudet ja puheryhmien jäsenyydet säilyvät ennallaan.

## Ääniydin ja puheryhmät

Kaikki ääni kulkee **puheryhmien** kautta. Puheryhmä on nimetty joukko jäseniä: radioita, toistimia, sovellusten ja selaimen käyttäjiä ja myöhemmin SIP-puheluita. Muut ryhmän jäsenet kuulevat sen, mitä yksi jäsen lähettää. Kahden radion yhdistäminen on yksinkertaisesti puheryhmä, jossa molemmat radiot ovat. Ensimmäiset käyttöönotot käyttävät vain simpleksiradioita, mutta ydin rakennetaan alusta asti dupleksijäsenille, joten toistimet voi lisätä myöhemmin ilman uudelleensuunnittelua.

![Puheryhmän ääni · kaksi linkitettyä toistinta, radio ja päivystäjä](images/talkgroup-audio.png)

Puheryhmän ääni · kaksi linkitettyä toistinta, radio ja päivystäjä

**Jäsenet ja suuntaisuus**

| Jäsen | Suuntaisuus | Toiminta puheryhmässä |
|---|---|---|
| Vuorosuuntainen radio (CM360, tavallinen FM) | Vuorosuuntainen | Välittää ääntä, kun sen kohinasalpa on auki; lähettää ryhmän äänen, kun kukaan ei puhu sen kanavalla. Ei voi kuulla ja puhua yhtä aikaa, joten vuorottelee |
| Dupleksitoistin | Dupleksi | Vastaanotto ja lähetys ovat auki yhtä aikaa. Toistin lähettää ryhmän ääntä myös omien käyttäjiensä puhuessa, joten linkitetyt toistimet toimivat kuin yksi laajan alueen toistin |
| Sovelluksen tai selaimen käyttäjä | Oletuksena vuorosuuntainen | Paina ja puhu valittuun puheryhmään; voi kuunnella useaa puheryhmää yhtä aikaa |
| SIP-puhelu (myöhemmin) | Dupleksi | Liittyy kuten toistin, samoin oikeuksin |
| Papukaija (testipääte) | Vuorosuuntainen | Toistaa jokaisen kuulemansa puheenvuoron takaisin puheryhmään peittoalueen ja äänen kokeilua varten. Pitää muistissa yhtä enintään 30 sekunnin puheenvuoroa ja poistaa sen toiston jälkeen, joten se ei ole tallenne. Ehdotus: sallitaan vain TEST-puheryhmissä, koska se saa radiot lähettämään itsestään |

**Miten ääniydin toimii (ehdotus)**

- **Yksi mikseri käynnissä olevaa puheryhmää kohti**, siinä ohjaussolmussa, joka omistaa puheryhmän, ja toisessa solmussa varalla.

- **Mix-minus:** jokainen jäsen saa kaikkien *muiden* äänessä olevien lähteiden yhdistelmän, ei koskaan omaa ääntään. Tämä estää kaiun ja kierron, kun dupleksitoistimia linkitetään.

- **Puhevuorotapa valitaan puheryhmittäin:** *yksi puhuja* (perinteinen radio: ensimmäinen tai tärkein lähde voittaa, muut odottavat) ja *sekoitettu* (useita lähteitä kuuluu yhtä aikaa, luonteva linkitetyille dupleksitoistimille). Vuorosuuntaiset jäsenet vuorottelevat aina, valittiinpa kumpi tahansa.

- **Lähetyksen säännöt:** radion tai toistimen lähetin menee päälle, kun jokin muu ryhmän lähde on äänessä, pysyy päällä lyhyen jälkipidon ajan ja vapautuu. Jäsenkohtaisesti voi valita kuittausäänen ja lähetysaikarajan.

- **Äänen siistiminen:** vastaanotetusta äänestä poistetaan CTCSS-äänet (alle 300 Hz), kohinahäntä leikataan ja DTMF-numerot vaimennetaan, jotta niitä ei välitetä eteenpäin.

- **Silmukoiden esto:** jäsen voi olla vain yhdessä sekoitetussa puheryhmässä kerrallaan, ja toistimet, joiden radiopeitto menee päällekkäin, merkitään asetuksiin, jotta niitä ei linkitetä silmukaksi.

- **Koodekki ja siirtotapa:** Opus 16 kHz:n näytetaajuudella, päätteisiin WebRTC:llä (DTLS-SRTP) ja radiosolmuihin mTLS- tai WireGuard-tunnelissa. Kun puheryhmässä on yksi puhuja, ohjaussolmu välittää Opus-äänen purkamatta sitä. Purku, sekoitus ja uudelleenkoodaus jäsentä kohti tarvitaan vain sekoitetussa tavassa, ja siihen on varaa sadoille jäsenille ohjaussolmua kohti (varmistettava kuormitustestillä). Ensimmäinen testiydin kuljettaa radiosolmun äänen molemminpuolisella TLS:llä suojatussa WebSocketissa (TCP); paketteja hukkaavat mobiiliyhteydet tarvitsevat myöhemmin luultavasti UDP-siirtotavan.

- **Viivetavoite:** dupleksitoistimien linkit tarvitsevat pienen viiveen, joten tavoite on hyvässä verkossa alle 150 ms yhteen suuntaan toistimien välillä ja alle 300 ms puhelinsovellukseen. Molemmat luvut ovat arvioita, jotka varmistetaan prototyypillä.

- **PTT:n turvallisuus:** käyttäjän PTT on voimassa vain niin kauan kuin elonmerkkejä saapuu, ja jokaisella lähettimellä on solmussa ehdoton aikaraja, joten mikään radio ei jää lähettämään.

**Radion jäsenyys.** Vuorosuuntaisella radiolla on tavallisesti yksi *kotipuheryhmä*, jonka äänen se lähettää. Se voi myös seurata muutamaa muuta pienemmällä tärkeydellä; kun kaksi sen ryhmistä on äänessä, tärkeämpi voittaa.

**Yhteenkytkennät.** Päivystäjä voi kytkeä kaksi tai useampia puheryhmiä väliaikaisesti yhteen tilannetta varten ja purkaa kytkennän sen jälkeen.

**DTMF kentältä (valinnainen).** Kenttäkäyttäjä lähettää PIN-koodin ja lyhyen komennon, jolla liitytään ennalta määrättyyn puheryhmään, poistutaan siitä tai otetaan käyttöön yhteenkytkentä. Komennot tulevat ylläpitäjän tekemästä luettelosta, PIN-koodit vaihtuvat, ja jokainen käyttö kirjataan.

**SIP (myöhemmin).** Klusterin SIP-yhdyskäytävä liittyy puheryhmiin dupleksijäsenenä.

## Radioverkkotyypit ja niiden erottelu

Jokainen radiosolmu ja jokainen puheryhmä kuuluu täsmälleen yhteen **verkkotyyppiin**, kuten RHA68, radioamatööriliikenne (HAM) tai testiverkkojen TEST (päätetty). TESTillä on samat oikeudet ja sama erottelu kuin muillakin. Järjestelmä ei koskaan sekoita ääntä verkkotyypistä toiseen, joten radioamatööriradiota ei voi vahingossa kytkeä RHA68-radioon.

- **Merkintä:** ylläpitäjä asettaa radiosolmun verkkotyypin, kun solmu liitetään. Puheryhmällä on yksi verkkotyyppi, ja se hyväksyy vain sen tyypin jäseniä.

- **Käyttäjän verkkotyyppioikeudet:** jokaisella käyttäjätilillä on oma oikeus kutakin verkkotyyppiä kohti (RHA68, HAM, TEST, myöhemmin muita). Klusterin pääkäyttäjät voivat muuttaa näitä ja muita nykyisten käyttäjien oikeuksia milloin tahansa. Käyttäjä näkee vain niiden tyyppien puheryhmät, joihin hänellä on oikeus, ja voi liittyä vain niihin.

- **Puhuminen useaan puheryhmään yhtä aikaa (päätetty):** päivystäjä saa puhua useaan puheryhmään yhdellä painalluksella, myös eri verkkotyyppeihin. Siihen tarvitaan vain puheoikeus jokaiseen puheryhmään. Tämä ei ole ristikytkentä: kaikkiin menee vain päivystäjän oma ääni, eikä yhden puheryhmän ääni koskaan päädy toiseen. Varattu puheryhmä jätetään pois ja näytetään varattuna. Kun päivystäjä puhuu useampaan kuin yhteen puheryhmään, hänen päätteensä vastaanottama ääni vaimennetaan, jottei mikrofoni välitä yhden verkon ääntä toiseen.

- **Päivystyspöydät:** päivystäjä, jolla on oikeus useaan verkkotyyppiin, voi seurata useita verkkoja rinnakkain, ja jokainen PTT menee päivystäjän valitsemiin puheryhmiin. Niitä on tavallisesti yksi tai edellä kuvatusti useita, mutta ääni ei koskaan kulje puheryhmästä toiseen.

- **Valvonta kolmessa paikassa:** asetusten tarkistus hylkää sekatyyppisen puheryhmän tai yhteenkytkennän, mikseri tarkistaa jokaisen jäsenen tyypin toiminnan aikana ja pudottaa sopimattomat pois, ja jokainen hylkäys kirjataan. Yhden kerroksen virhe ei avaa reittiä.

**Hätäristikytkentä.** Hätätilanteessa voidaan sallia yhteenkytkentä yli verkkotyyppien rajoitetuksi ajaksi.

1.  **Kuka antaa luvan:** kuka tahansa pelastustoimen tai lainvalvontaviranomaisen virkahenkilö. Järjestelmään kirjataan luvan antanut organisaatio ja henkilön nimi.

2.  **Kuka ottaa käyttöön:** pääsysop, jolla on pääsysopin oikeus molempiin puheryhmiin ja klusterin pääkäyttäjän antama ristikytkentäoikeus. Hän kirjaa ensin luvan tiedot ja kytkee sitten yhteyden päälle.

3.  **Rajat:** kytkentä kestää enintään 24 tuntia kerrallaan ja päättyy itsestään. Jokainen asianomaisten radiosolmujen ja puheryhmien käyttäjä saa käyttöliittymäänsä viestin sen alkaessa ja päättyessä, ja sen ajan näkyvissä on ilmoituspalkki. Pääsysop voi lopettaa sen milloin tahansa.

4.  **Kirjaus:** jokainen käyttöönotto kirjataan kokonaan, ja siitä raportoidaan ylläpitäjille jälkikäteen.

5.  **Oletuksena pois:** jokaisessa käyttöönotossa päätetään, onko toimintoa lainkaan. Radioamatöörimääräykset rajoittavat yleensä kolmannen osapuolen liikennettä, joten HAM-verkkoa koskevat ristikytkennät on tarkistettava oikeudellisesti ennen kuin ne sallitaan.

**Etäkäytön luvat.** Traficom sallii RHA68-radioiden etäkäytön erityisellä kiinteän tukiaseman luvalla. Sääntöjä ei ole kuvattu yksityiskohtaisesti, joten jokaisen järjestön on varmistettava, että sen lupa kattaa sen käyttämät radiosolmut. Taustaa: Traficomin [määräys 15AV](https://www.traficom.fi/sites/default/files/media/regulation/M%C3%A4%C3%A4r%C3%A4ys%2015AV2025M.pdf) koskee luvasta vapautettuja laitteita.

## Tallennus, toisto ja julkinen kuuntelu

Tallennus on puheryhmäkohtainen asetus, ja tallenteiden kuuntelu on eri oikeus kuin suora kuuntelu.

- **Puheryhmän tallennuskäytäntö:** oletuksena pois. Puheryhmän tai radiosolmun oikeuksien omistaja pyytää tallennusta, ja vain kyseisen puheryhmän pääsysop voi hyväksyä sen ja ottaa sen käyttöön. Samalla asetetaan säilytysaika (esimerkiksi 30 päivää), jonka jälkeen tallenteet poistetaan itsestään.

- **Säilytys:** tallenteet säilytetään ohjaussolmuissa salattuina, ja niissä on puhujan, ajan ja puheryhmän tiedot.

- **Toisto-oikeus:** uusi, puheryhmittäin annettava oikeus, joka on erillään kuunteluoikeudesta. Jokainen toisto ja lataus kirjataan.

- **Tietosuoja:** puhetallenteet ovat GDPR:n mukaan henkilötietoja. Niiden käsittely (oikeusperuste, rekisterinpitäjä, säilytysaika, tietosuojaseloste ja ihmisten oikeus saada tallenteensa) on selvitettävä huolellisesti ennen kuin tallennusta rakennetaan.

- **Julkinen kuuntelu:** puheryhmän voi merkitä kaikkien kuunneltavaksi. Silloin kuka tahansa voi kuunnella sitä kirjautumatta julkisella verkkosivulla. Sivulla voi vain kuunnella, viivettä ei ole, se toimii erillisellä, nopeudeltaan rajoitetulla reitillä, jotta yleisön kuorma ei koskaan vaikuta varsinaiseen toimintaan, ja ylläpitäjä voi sulkea sen heti.

## Käyttöliittymät

Kaikkeen on yksi näytön kokoon mukautuva verkkosovellus, ja operaattorin roolia varten lisäksi puhelinsovellukset. Operaattorin näytöllä näkyy vain se, mitä käyttäjä saa käyttää: jokainen hänen puheryhmänsä omana paneelinaan, joka on oma suorakulmainen alueensa näytöllä eikä erillinen ikkuna (päätetty). Paneelissa on puhepainike, tieto puhujasta ja äänenvoimakkuuden säädin. Lisäksi jokainen puheryhmäpaneeli näyttää, mitä siihen on liitetty: radiot kanavineen ja kohinasalvan tiloineen sekä muut puheryhmässä parhaillaan olevat päivystyspäätteet. Jos käyttäjä saa vaihtaa radion kanavaa, radion kohdalla näkyy nykyinen kanava, jonka voi vaihtaa.

**Päivystyspäätteen sijainti.** Jokaisella päivystyspäätteellä on lyhyt, käsin kirjoitettu sijainti tai tehtävä, kuten ”Asema 2, pöytä 1” tai ”Tilannejohtaja”, jonka muut päivystäjät näkevät. Se näkyy päätteen käyttäjätunnuksen vieressä jokaisessa puheryhmäpaneelissa. Teksti annetaan, kun pääte otetaan käyttöön, ja päivystäjä voi muuttaa sitä. GPS-sijaintia ei kerätä eikä näytetä tässä vaiheessa (päätetty).

| Käyttöliittymä | Käyttäjät | Huomautuksia |
|---|---|---|
| Verkkosovellus (tietokoneen selain) | Operaattorit, päivystäjät, ylläpitäjät | PTT pitämällä hiiren painiketta tai valittavaa näppäintä painettuna (oletuksena välilyönti; myös jalkapoljin tai USB-näppäin); useita radioita yhdellä näytöllä; päivystäjille puheryhmien ja yhteenkytkentöjen taulu |
| Verkkosovellus (puhelimen selain) | Ylläpitäjät, satunnaiset operaattorit | Hallintasivut on aseteltu puhelimelle; PTT toimii, mutta selain rajoittaa ääntä taustalla |
| Android- ja iOS-sovellukset | Kentällä ja liikkeellä olevat operaattorit | Android-kehitys alkaa ensimmäisen testin rinnalla, ja Android-sovellus toimii myös liikkuvana päivystyspäätteenä. Sovellukset pitävät äänen päällä taustalla ja tukevat Bluetooth-kuulokkeen puhepainiketta ja lukitusnäytön painikkeita; toteutus todennäköisesti yhdellä yhteisellä koodilla (Flutter tai React Native) |

**Käytettävyyden säännöt**

- Päänäytöllä puhutaan pitämällä painiketta painettuna ja kuunnellaan vapauttamalla se. Asetuksia siinä ei ole.

- Selkeät tilat värein ja tekstein: vapaa, vastaanottaa (kuka), lähettää, varattu (joku muu puhuu), ei yhteyttä.

- Lyhyt lupaääni, kun puhevuoro saadaan, ja selvästi erilainen ääni, kun sitä ei saada.

- Ääni ohjautuu laitteen tavalliseen lähtöön: kaiuttimiin, kuulokkeisiin tai Bluetoothiin.

- Ylläpidon tehtävät (käyttäjän lisäys, radion käyttöoikeuden anto, päivityksen hyväksyntä) tehdään ohjatusti ja selkokielellä.

Selaimessa puhuminen vaatii yhden painalluksen, ennen kuin ääni voi alkaa (selainten automaattisen toiston sääntö). Käyttöliittymä hoitaa sen yhdellä ”Aloita kuuntelu” -vaiheella kirjautumisen yhteydessä.

## Tietoturva ja käyttöoikeudet

Jokainen yhteys tunnistetaan ja salataan, jokaisella laitteella on oma tunnistautumisensa, ja jokainen käyttäjä saa vain ne oikeudet ja vain niihin radioihin, joita hän tarvitsee.

**Oikeuksien malli**

Oikeudet annetaan käyttäjälle (tai käyttäjäryhmälle) puheryhmiin ja yksittäisiin radioihin. Kuuntelu- ja puheoikeus annetaan tavallisesti puheryhmään, kanavan vaihto ja asetukset radioon. Jokainen myöntö on joukko oikeuksia:

| Oikeus | Mitä se sallii |
|---|---|
| Kuuntelu | Vastaanotetun äänen kuuleminen ja liikenteen näkeminen |
| Puhe (PTT) | Lähettäminen puheryhmään tai radiolla |
| Kanavan vaihto | Toisen kanavan valinta radiossa |
| Puheryhmien hallinta | Puheryhmien ja yhteenkytkentöjen luonti, jäsenten lisäys ja poisto |
| Asetukset | Radiosolmun asetusten, kanavien nimien ja dupleksiprofiilin muokkaus |
| Ylläpito | Käyttäjien, myöntöjen ja päivitysten hallinta |
| Toisto | Puheryhmän tallenteiden kuuntelu ja lataus |

Roolit (kuuntelija, operaattori, päivystäjä, radioiden ylläpitäjä, järjestelmän ylläpitäjä) ovat näiden oikeuksien valmiita yhdistelmiä, joten ylläpitäjän tarvitsee harvoin valita oikeuksia yksitellen. Myönnön voi rajata ajallisesti, esimerkiksi tapahtumaan tai työvuoroon.

Näiden lisäksi jokaisella tilillä on **verkkotyyppioikeudet** (RHA68, HAM, myöhemmin muita). Puheryhmään tai radioon annettu oikeus toimii vain, jos käyttäjällä on oikeus myös kyseiseen verkkotyyppiin. Katso Radioverkkotyypit ja niiden erottelu.

**Omistajat ja pääsysopit.** Jokaisella puheryhmällä ja radiosolmulla on **oikeuksien omistaja**: siitä vastaava organisaatio ja henkilö, joka päättää, kenelle oikeuksia annetaan. **Pääsysop** on puheryhmään tai verkkotyyppiin annettava oikeus. Sitä tarvitaan tallennuksen käyttöönottoon ja yhdessä ristikytkentäoikeuden kanssa hätäristikytkentään. Kaikki oikeudet ovat yhdessä puussa (katso Hallinta), ja jokainen pääsysopin toimi kirjataan henkilön nimellä.

**Kovennuksen perustaso (ehdotus)**

- **Laitteen tunnistautuminen:** jokaisella radiosolmulla on oma avain, mieluiten TPM-piirissä tai muussa turvapiirissä. Solmu liitetään kerran, ja klusteri voi mitätöidä sen.

- **Siirtotie:** kaikkialla TLS 1.3, molemminpuolinen TLS tai WireGuard; ei salaamattomia yhteyskäytäntöjä; radiosolmuissa ei sisään tulevia portteja.

- **Käyttäjien tunnistautuminen:** salasanat ja monivaiheinen tunnistautuminen (TOTP tai pääsyavaimet), valinnainen kertakirjautuminen OIDC:llä tai SAML:lla; lyhytikäiset tunnisteet; laitekohtaiset kirjautumiset, jotka ylläpitäjä voi mitätöidä.

- **Toimitusketju:** allekirjoitetut levykuvat ja paketit, toistettavat koonnit, ohjelmiston osaluettelo (SBOM), riippuvuuksien tarkistus.

- **Solmun käyttöjärjestelmä:** vain luettava järjestelmäosio, mahdollisimman vähän paketteja, oletuksena estävä palomuuri, secure boot, jos laite tukee sitä, SSH oletuksena pois (hätäpääsy vain klusterin kautta).

- **Tapahtumaloki:** loki, johon voi vain lisätä: kirjautumiset, PTT-tapahtumat, kanavan vaihdot, puheryhmien ja yhteenkytkentöjen muutokset, asetusten muutokset ja päivitykset.

- **Viitekehykset:** OWASP ASVS verkkosovellukselle ja ohjelmointirajapinnalle, CIS-ohjeet käyttöjärjestelmälle ja IEC 62443:n ajattelutapa kenttälaitteille. Tarkista, koskeeko EU:n kyberkestävyyssäädös (Cyber Resilience Act) hanketta, jos siitä tulee tuote.

## Luotettavuus ja ylläpito

Järjestelmä suunnitellaan niin, että mikä tahansa yksittäinen vika maksaa enintään muutaman sekunnin yhden radion ääntä eikä mistään toipuminen vaadi ihmistä paikan päälle.

| Vika | Mitä tapahtuu |
|---|---|
| Ohjaussolmu kuolee | Radiosolmut ja päätteet yhdistävät toiseen ohjaussolmuun; varalla oleva ottaa sen radioiden ja puheryhmien mikserien omistajuuden |
| Verkko jakautuu ohjaussolmujen välillä | Kumpikin puoli toimii niiden radioiden ja käyttäjien kanssa, jotka se tavoittaa; asetukset yhdistetään yhteyden palattua |
| Radiosolmu menettää verkkonsa | Siirtyy varayhteyteen, jos sellainen on; muuten PTT vapautetaan, radio on käytettävissä paikallisesti, ja solmu yhdistää itsestään uudelleen |
| Radiosolmu jumiutuu | Laitetason vahtikoira käynnistää sen uudelleen; klusteri hälyttää, jos se ei palaa |
| Viallinen päivitys | Kuntotarkistus epäonnistuu, ja solmu palaa edelliseen levykuvaan |
| Käyttäjän sovellus katkeaa kesken lähetyksen | PTT:n elonmerkit loppuvat, ja solmu lopettaa radion lähetyksen noin sekunnissa |

**Ylläpito**

- Yleisnäkymä kaikista solmuista: onko solmu yhteydessä, yhteyden laatu, ohjelmistoversio, radion tila, lämpötila ja syöttöjännite.

- Mittaukset ja hälytykset (Prometheuksen tapaan), ilmoitukset sähköpostilla, sovellusilmoituksina tai tekstiviestillä.

- Vianselvitys etänä klusterista: lokit, äänen kierrätystesti, PTT-testi keinokuormaan.

- Asetukset ja puheryhmien määrittelyt versioidaan, joten minkä tahansa muutoksen voi perua.

- Klusterin tilan säännölliset varmuuskopiot ja ohje yhden ohjaussolmun palauttamiseen alusta asti.

## Tekniikkavalinnat (ehdotus)

Nämä ovat keskustelun pohjaksi tarkoitettuja ehdotuksia, eivät päätöksiä.

| Alue | Ehdotus | Vaihtoehtoja |
|---|---|---|
| Radiosolmun ohjelmisto | Go, yksi staattinen ohjelmatiedosto (päätetty) | C++ |
| Ohjaussolmun palvelut | Go (päätetty) | Elixir/Erlang (vahva hajautetuissa, vikasietoisissa järjestelmissä) |
| Median ja äänen reititys | Pion (Go-kielinen WebRTC) tai valikoiden välittävä yksikkö (SFU), kuten mediasoup tai LiveKit, sekä oma puheryhmien mix-minus-mikseri | Janus, FreeSWITCH (kattaa myöhemmin myös SIPin) |
| Kopioituva asetustietovarasto | CRDT tai usean samanarvoisen solmun tietovarasto (esimerkiksi muutosloki NATS JetStreamissa tai CockroachDB:n tapainen kopiointi) | etcd/Raft, jos hyväksytään kirjoittaminen vain kvoorumilla |
| Solmujen välinen viestintä | NATS (klusterointi, lehtisolmut kohteille) | MQTT |
| Solmun käyttöjärjestelmä ja päivitykset | Yocto- tai Debian-pohjainen muuttumaton levykuva sekä RAUC tai Mender | balenaOS |
| Verkkokäyttöliittymä | TypeScript sekä React tai Svelte, PWA-sovelluksena | Vue |
| Puhelinsovellukset | Flutter tai React Native, natiivi ääni ja taustatoiminta | Natiivi Swift/Kotlin |
| Käyttäjien tunnistus | Omat käyttäjät, monivaiheinen tunnistautuminen ja pääsyavaimet, valinnainen OIDC Keycloakin kautta | Authentik |
| Valvonta | Prometheus, Grafana, Loki | OpenTelemetry-kokonaisuus |
| Ohjaussolmun paketointi | OCI-kontit Docker- tai Podman Composella, samat kontit omissa tiloissa ja pilvessä | k3s (kevyt Kubernetes), jos solmujen määrä kasvaa |

Lisäksi kannattaa tutustua olemassa oleviin avoimen lähdekoodin radio over IP -hankkeisiin (esimerkiksi SvxLink, AllStarLink ja DVSwitch) oppimisen ja mahdollisen uudelleenkäytön vuoksi, ennen kuin kaikki rakennetaan alusta.

## Vaiheittainen etenemissuunnitelma

Aloitetaan sovitulla testikokoonpanolla: yksi ohjaussolmu ja kaksi päivystyspäätettä, sitten yksi CM360-radiosolmu. Android-sovellusta tehdään rinnalla alusta asti. Sen jälkeen kasvetaan hitaasti. Jokainen vaihe päättyy porttiin, joka on läpäistävä ennen seuraavan alkua. Kestoja ei ole vielä asetettu; ne riippuvat tekijöiden määrästä ja vastauksista alla oleviin avoimiin kysymyksiin.

![Etenemissuunnitelma · 4 vaihetta, 3 porttia](images/roadmap.png)

Etenemissuunnitelma · 4 vaihetta, 3 porttia

Puheryhmien mikseri ja verkkotyyppien erottelu tulevat pilottivaiheessa, koska kaikki myöhempi rakentuu niiden varaan. Toistimet odottavat laajennusvaiheeseen, ja dupleksiin valmiin ytimen ansiosta ne eivät silloin vaadi uudelleensuunnittelua.

### Version 1.0.0 vaatimukset (sovittu 25.12.2026)

LFMconnectista tulee versio 1.0.0 vasta, kun kaikki nämä toteutuvat:

1. **Klusterissa on useampi kuin yksi toimiva radiosolmu.**
2. **Aito usean ohjaussolmun klusteri,** jota on testattu erilaisissa vikatilanteissa.
3. **Kokeet oikeilla radioilla:** vähintään kaksi radiosolmua, joissa on oikeat radiot, on ollut käytössä muutaman viikon. Tähän asti liitäntäkortteja ja solmujen levykuvia on kokeiltu enimmäkseen simuloimalla.
4. **Turvallinen lähetin:** jos sähkö, verkko tai ohjaussolmu katkeaa kesken puheenvuoron, radio lopettaa lähettämisen joka kerta.
5. **Mikään ei ole yhden ihmisen varassa:** klusterilla on toinen pääkäyttäjä, ja palautusavain on osoitettu toimivaksi.
6. **Varmuuskopiot muualla kuin palvelimella.** Ne tehdään automaattisesti, ja täyttä palautusta uudelle palvelimelle on harjoiteltu.
7. **Hälytykset,** kun ohjaussolmu tai radiosolmu hiljenee.
8. **Varmenteet, jotka uusiutuvat itse,** joten radiosolmuja ei enää tarvitse liittää uudelleen kahden vuoden kuluttua.

**Toivotaan versioon 1.0.0, mutta ei vaadita** (ei vielä aloitettu):

- Käyttäjien ja puheryhmien uudelleennimeäminen ja poistaminen.
- Hallintaoikeuksien muuttaminen sekä puheryhmän ylläpitäjän ja ohjaussolmun ylläpitäjän roolit.
- Kanavan vaihto oikeassa radiossa. Se vaatii kortin, jossa on kanavalinjat, koska RIM-Litessä niitä ei ole. RIM-Maxtrac-kortin ajuri (4 kanavaa CM360:ssa) on kehitteillä.
- Komento, joka tarkistaa palvelimen koventamisen vaatimuksia vasten, ja ohjaussolmun allekirjoitetut kontit.

**Version 1.0.0 jälkeen** (sovittu):

- Tallennus ja julkinen kuuntelu yhdessä GDPR-selvityksen kanssa.
- Hätäristikytkentä, yhteenkytkentä DTMF:llä ja usean ihmisen puhuminen yhtä aikaa.
- CTCSS-äänet vastaanotossa.
- Toistimet ja dupleksi, DMR ja SIP.
- iPhone-sovellus.
- Androidissa kuulokemikrofonin puhepainike, puhuminen näyttö pois päältä ja puhuminen useaan puheryhmään yhdellä painalluksella.
- ESP32-S3-solmu, jota on tähän asti ajettu vain emulaattorissa.

### ESP32-S3-radiosolmu: koepöytäprototyyppi (aloitettu 24.12.2026)

Kauto kirjasi tämän ensin myöhemmäksi ajatukseksi ja päätti sitten 24.12.2026 aloittaa koepöytäprototyypin. ESP32-S3-mikro-ohjaimen ympärille rakennetusta LFMconnect-solmusta voisi tulla edullinen solmu yhdelle radiolle, esimerkiksi aurinkosähköllä toimivaan kohteeseen. Raspberry Pi ja pienet PC:t pysyvät pääasiallisina radiosolmuina. Yksityiskohdat ovat erillisessä asiakirjassa LFMconnect: ESP32-S3-radiosolmun toteutettavuusselvitys.

- **Vaiheet:** 1. koepöytäprototyyppi valmiilla kortilla (Waveshare ESP32-S3-ETH, kiinteä Ethernet, noin 17–28 USD), jossa on äänikoodekkimoduuli, PTT-suojaus ja keinokuorma; 2. kokeet oikealla radiolla; 3. avoin LFMconnect-kortti, joka suunnitellaan vasta koepöytätestin läpäisyn jälkeen.
- **Lisenssipoikkeus (päätetty):** koepöydän laiteohjelmisto rakennetaan ESP-IDF:n (Apache-2.0) ja wolfSSL:n (GPLv3) päälle, eivätkä ne sovi GPLv2:een. Kauto salli GPLv3:n vain valmiille ESP32-laiteohjelmistolle. LFMconnectin oma lähdekoodi pysyy lisenssillä GPL-2.0-or-later, joten sitä voi edelleen yhdistellä kummin päin tahansa; Go-ohjelmistojen osalta mikään ei muutu. Ennen kuin kortteja annetaan muille, hankkeen on ratkaistava, miten saajat voivat asentaa oman muutetun laiteohjelmistonsa, koska GPLv3 voi vaatia sitä.
- **Miksi se houkuttaa:** pieni hinta ja virrankulutus, nopea käynnistyminen, ei Linuxia eikä muistikorttia vikaantumassa. Piirissä on allekirjoitettu laiteohjelmisto, salattu tallennustila ja turvalliset päivitykset ([ESP-IDF:n tietoturva](https://docs.espressif.com/projects/esp-idf/en/v5.3.6/esp32s3/security/security.html)). Paperilla se on riittävän nopea: [yhdessä mittauksessa](https://components.espressif.com/components/esphome/micro-opus/versions/0.4.1/examples/encode_benchmark) 16 kHz:n puheen Opus-koodaus nopeudella 32 kbit/s vei 26–68 % reaaliajasta laadun mukaan. 48 kHz:lle ei löytynyt lukuja, joten tällainen solmu käyttäisi luultavasti 16 kHz:n näytetaajuutta, joka riittää FM-radiolle hyvin.
- **Miksi työ on suuri:** Go-kielinen solmuohjelmisto ei toimi siinä, joten yhteys, salaus, ääni, PTT:n turvasäännöt ja päivitykset on kirjoitettava uudelleen C- tai C++-kielellä ja pidettävä samassa tahdissa Go-version kanssa. Se tarvitsee USB-liitäntäkortin sijaan oman kortin, jossa on äänikoodekki, erotetut PTT- ja kohinasalpalinjat ja kiinteä Ethernet. Varaudu yhteen radioon korttia kohti ja siihen, että myöhemmille ominaisuuksille jää vähän tilaa.
- **Vaikutus ohjaussolmuun:** luultavasti pieni, koska kortti käyttäisi samaa radiosolmun yhteyskäytäntöä.

## Lisenssi

LFMconnectin lisenssi on **GNU General Public License**. Versio päätettiin 22.12.2026: GPL-2.0-or-later, tekijänoikeus Kauto Huopio OH2LFM, kaikelle tietovarastossa olevalle, myös asiakirjoille. Lisenssin vaihtaminen myöhemmin vaatisi jokaisen osallistujan suostumuksen, ellei käytössä ole osallistujien lisenssisopimusta. Alla oleva vertailu on säilytetty päätöksen taustana. Jokainen versio antaa kenelle tahansa oikeuden käyttää, tutkia, muuttaa ja jakaa ohjelmistoa, ja muutetun version levittäjän on julkaistava sen lähdekoodi samalla lisenssillä.

GPL sallii kaupallisen käytön. Se ei estä yritystä käyttämästä tai myymästä LFMconnectia, mutta se estää tekemästä siitä suljettua versiota. Kauto omistaa tekijänoikeuden ja hankkeen nimen, joten nimi ja virallinen päivityspalvelu pysyvät Kauton hallinnassa.

**Mikä GPL:n versio**

| Aihe | GPL-2.0-or-later | GPL-3.0-or-later | AGPL-3.0-or-later |
|---|---|---|---|
| SvxLinkin koodin (GPL-2.0-or-later) käyttö | Kyllä | Kyllä | Kyllä |
| AllStarLinkin app_rpt:n ja Asteriskin koodin (pelkkä GPL-2.0) käyttö | Kyllä; yhdistetty teos levitetään GPL-2.0:n ehdoin | Ei | Ei |
| Apache-2.0-kirjastojen käyttö (yleisiä WebRTC:ssä ja pilvityökaluissa) | Ei, Apache-2.0 ei sovi yhteen GPLv2:n kanssa | Kyllä | Kyllä |
| Patenttisuoja | Vain epäsuora | Nimenomainen patenttilisenssi jokaiselta osallistujalta ja kielto tehdä patenttisopimuksia, jotka suosivat vain osaa käyttäjistä | Sama kuin GPLv3 |
| Lukitut laitteet (”tivoisaatio”) | Sallittu: myyjä voi toimittaa radiosolmuja, jotka eivät hyväksy muutettua ohjelmistoa | Ei sallittu kuluttajalaitteissa: myyjän on annettava avaimet tai asennustiedot, joita muutetun ohjelmiston käyttö vaatii | Sama kuin GPLv3 |
| Verkkopalvelut | Ei velvollisuutta jakaa muutoksia, kun ohjelmisto toimii vain palvelimella | Sama kuin GPLv2 | Muutettua versiota verkon yli tarjoavan on julkaistava sen lähdekoodi |
| Lisenssin rikkominen | Oikeudet päättyvät heti | 30 päivän korjausaika ensimmäisellä kerralla | Sama kuin GPLv3 |
| ”Or later” -ehto | Käyttäjä voi valita myös GPLv3:n | Käyttäjä voi valita tulevan GPLv4:n | Sama AGPL:lle |

**Mitä tämä merkitsee LFMconnectille.** GPL-2.0-or-later pitää AllStarLinkin käytön mahdollisena mutta sulkee pois Apache-2.0-kirjastot, millä on merkitystä WebRTC-pohjaiselle ääniytimelle. GPL-3.0-or-later sopii nykyaikaisiin riippuvuuksiin ja suojaa radiosolmulaitteiden käyttäjiä. AGPL-3.0-or-later kattaa myös pilvipalveluna tarjotut ohjaussolmut, millä on merkitystä, koska ohjaussolmut voivat olla pilvessä. Valittiin GPL-2.0-or-later. Sen ”or later” -ehto antaa kenen tahansa käyttää koodia myös GPLv3:n ehdoin, joten tietovaraston koodin on sovittava sekä GPLv2:een että GPLv3:een.

Lisenssimerkinnät tarkistettu 22.12.2026: SvxLinkin lähdetiedostoissa lukee ”version 2 of the License, or (at your option) any later version”; [app_rpt](https://raw.githubusercontent.com/AllStarLink/app_rpt/master/apps/app_rpt.c) ja [Asterisk](https://raw.githubusercontent.com/asterisk/asterisk/master/LICENSE) ilmoittavat GPL:n version 2.

**Muut harkitut lisenssimallit**

**Lisenssimallien vertailu**

| Malli | Estääkö kaupallisen käytön? | OSI:n mukaan avointa lähdekoodia? | Edut | Haitat |
|---|---|---|---|---|
| Salliva (MIT, Apache-2.0) | Ei | Kyllä | Yksinkertaisin; laajimmin käytetty; sopii yhteen lähes kaiken kanssa; Apache-2.0 lisää patenttiluvan | Kuka tahansa voi myydä sitä tai rakentaa sen päälle suljettuja tuotteita |
| Käyttäjänoikeus eli copyleft (GPL-3.0) | Ei | Kyllä | Levitettyjen muutosten on pysyttävä avoimina; voi yhdistää muuhun GPL-koodiin | Kaupallinen käyttö sallittu; yritys voi tarjota sitä verkkopalveluna jakamatta muutoksia |
| Verkkopalvelut kattava copyleft (AGPL-3.0) | Ei, mutta vähentää intoa siihen | Kyllä | Kattaa myös verkkopalvelut: muutettua versiota käyttäjille tarjoavan on julkaistava muutokset; moni yritys välttää AGPL-koodia periaatteesta | Kaupallinen käyttö on edelleen laillista, jos muutokset jaetaan |
| AGPL-3.0 ja tavaramerkkikäytäntö | Osittain | Kyllä | Koodi pysyy täysin avoimena; vain hyväksytyt käyttäjät saavat käyttää hankkeen nimeä ja virallista päivityspalvelua | Uudelleen nimetty kaupallinen haara on silti sallittu |
| Kaksoislisenssi (julkisesti AGPL-3.0, omistaja antaa muita ehtoja) | Omistaja päättää tapaus kerrallaan | Kyllä, julkisen lisenssin osalta | Omistaja voi sanoa kyllä tai ei jokaiselle muita ehtoja haluavalle organisaatiolle | Vaatii yhden tekijänoikeuden omistajan, joten jokaisen osallistujan on allekirjoitettava lisenssisopimus |
| PolyForm Noncommercial 1.0.0 | Kyllä | Ei (lähdekoodi nähtävillä) | Kirjoitettu ohjelmistoille; sallii nimenomaisesti hyväntekeväisyysjärjestöt, yleisen turvallisuuden toimijat, julkishallinnon ja oman harrastuskäytön | Ei virallisen määritelmän mukaan avointa lähdekoodia; osa osallistujista ja jakeluista välttää sitä; siihen ei voi liittää GPL-koodia; harmaita alueita (katso alla) |
| Business Source License 1.1 | Kyllä, määräajan | Ei aluksi, myöhemmin kyllä | Rajoituksia enintään 4 vuotta, minkä jälkeen koodista tulee itsestään avointa lähdekoodia (esimerkiksi Apache-2.0) | Muutospäivän jälkeen kaupallinen käyttö on sallittu |
| Creative Commons BY-NC-SA 4.0 | Kyllä | Ei | Hyvä dokumentaatiolle ja laitepiirustuksille | Ei tarkoitettu ohjelmistoille; älä käytä koodille |

**Asiat, jotka pätevät mallista riippumatta**

- **Osallistuminen.** Osallistujat joko vahvistavat jokaisen muutoksensa (Developer Certificate of Origin) tai allekirjoittavat osallistujan lisenssisopimuksen. Sopimus tarvitaan vain, jos Kauto tai kerho, jolle hanke siirretään, haluaa ehkä myöhemmin vaihtaa lisenssin.

- **Riippuvuudet.** Vain lisenssejä, jotka sopivat sekä GPLv2:een että GPLv3:een, kuten MIT, BSD, LGPL ja GPL-2.0-or-later. Apache-2.0 ei ole sallittu, koska se ei sovi GPLv2:een. Sääntö on tiedostossa CONTRIBUTING.md. Yksi poikkeus (päätetty 24.12.2026): valmiin ESP32-S3-laiteohjelmiston saa levittää GPLv3:n ehdoin, koska ESP-IDF ja wolfSSL vaativat sen; LFMconnectin oma lähdekoodi siinä pysyy lisenssillä GPL-2.0-or-later.

- **Radion pään koodin uudelleenkäyttö.** SvxLinkin koodia voi käyttää suoraan. AllStarLinkin ja Asteriskin koodi on pelkkää GPL-2.0:aa: kysy ensin, koska sitä sisältävää ohjelmaa saa levittää vain GPLv2:n ehdoin.

- **Nimi ja päivityspalvelu.** LFMconnect-nimen ja virallisen päivityspalvelimen hallinta antaa vaikutusvaltaa siihen, miten hanke esitetään, olipa haaroja mitä tahansa.

- **Laitteisto ja dokumentaatio:** liitäntäkorttien suunnitelmille CERN-OHL-S (GPL:n kaltainen laitteistolisenssi) (ehdotus). Asiakirjat ovat lisenssillä GPL-2.0-or-later kuten muukin tietovarasto; CC BY-SA 4.0 on niille mahdollinen myöhempi valinta.

Tämä on tekninen yhteenveto, ei oikeudellinen neuvo. Avoimen lähdekoodin lisenssejä tuntevan juristin lyhyt tarkistus kannattaa ennen ensimmäistä julkista julkaisua.

## Riskit ja avoimet kysymykset

**Tärkeimmät riskit**

| Riski | Vaikutus | Miten pienennetään |
|---|---|---|
| CM360:n lisälaitenastat sallivat vain muutaman kanavan tai eivät kerro valittua kanavaa | Kanavan etävaihto on rajallista tai sitä ei voi varmistaa | Tarkista huoltodokumentit ajoissa; pidä solmussa kirjaa käsketystä kanavasta; valitse monta kanavaa tarvitseviin kohteisiin niihin pystyvä radio |
| Viive ja kierto linkitetyissä dupleksitoistimissa | Kaikua, ulinaa tai hankalaa päällekkäin puhumista paikkojen välillä | Mix-minus, pienet puskurit, CTCSS:n poisto, silmukkamerkinnät päällekkäisille peittoalueille; kokeile ajoissa kahdella oikealla toistimella |
| Etäohjattujen lähettimien ja linkitettyjen toistimien luvat ja määräykset | Osa käytöstä voi vaatia lupaehtoja tai kansallisen hyväksynnän (esim. Suomessa Traficom) | Tarkista käytettävien taajuuksien ja käyttäjien säännöt ennen kenttäkokeita |
| Usean samanarvoisen solmun tilaristiriidat | Sekavia tuloksia verkon jakautumisen jälkeen | Pidä ristiriitoihin alttiit tiedot vähäisinä, anna puheryhmien käynnissä olevalle tilalle omistaja, kirjaa ristiriidat ja näytä ne ylläpitäjille |
| Puhelinten rajoitukset taustaäänelle | iOS tai Android voi pysäyttää äänen tai PTT:n taustalla | Natiivit sovellukset, joissa on asianmukainen äänen käsittely; kokeile ajoissa oikeilla laitteilla |
| Jäsenkohtaisen sekoituksen kuorma palvelimelle | Odotettua vähemmän puheryhmiä ohjaussolmua kohti | Kuormita mikseriä pilotissa; välitä ääni sekoittamatta, kun ryhmässä on yksi puhuja |
| Laajuuden kasvu (monta radiotyyppiä, SIP, sovellukset) | Hidas valmistuminen | Ajurirajapinta alusta asti; tiukat vaiheportit |
| Ääntä vuotaa verkkotyypistä toiseen (esim. radioamatööriliikennettä RHA68:aan) | Määräysten rikkominen, luottamuksen menetys | Verkkotyyppi tarkistetaan asetuksissa, mikserissä toiminnan aikana ja tapahtumalokissa; automaattiset testit, jotka yrittävät ylittää verkkojen rajan |
| Tallenteita käytetään väärin tai säilytetään liian kauan | Organisaatio rikkoo GDPR:ää | Erillinen toisto-oikeus, tallenteiden salaus, automaattinen poisto, jokainen toisto kirjataan |

**Avoimet kysymykset**

- [ ] GPL:n versio: päätetty 22.12.2026, GPL-2.0-or-later (katso Lisenssi).

- [ ] Tallenteiden GDPR: oikeusperuste, rekisterinpitäjä, säilytysaika ja tietosuojaseloste. Vaatii huolellisen selvityksen, mahdollisesti tietosuoja-asiantuntijan kanssa.

- [ ] Mitkä puheryhmät sallitaan julkiseen kuunteluun, ja kuka sen hyväksyy?

- [ ] Rajataanko papukaijat vain TEST-puheryhmiin (ehdotus)? Vahvistetaanko jakautumisen aikana annetut vähäriskiset oikeudet (esimerkiksi kuuntelu) itsestään yhdistyttäessä? Mikä UDP-siirtotapa korvaa TCP:n radiosolmujen äänelle (WebRTC vai QUIC-datagrammit)?

- [ ] Mitä muita hallintaoikeuksia tarvitaan, ja pitäisikö ohjaussolmun liittäminen vaatia kaksi hallintakäyttäjää?
