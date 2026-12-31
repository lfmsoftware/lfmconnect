[English](../../guides/dispatcher.md) | **Suomi**

# LFMconnect: päivystäjän ohje

Versio 0.32 · 31.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai (valintasi mukaan) mikä tahansa uudempi versio (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.32. Englanninkielinen asiakirja on ensisijainen.*

Päivystäjänä kuuntelet puheryhmiä, puhut niihin ja vaihdat radioiden kanavia. Tarvitset vain tietokoneen, jossa on selain, ja kuulokemikrofonin. Myös Android-puhelin käy liikkuvaksi päivystyspäätteeksi.

**Tästä versiosta.** LFMconnect on varhaisessa testivaiheessa. Tämän ohjeen vaiheet toimivat testiversiossa, ellei otsikossa lue *suunnitteilla*. Järjestelmää ei ole vielä kokeiltu yhdelläkään oikealla radiolla, joten älä luota siihen tositoiminnassa.

**Mikä julkaisu.** Ohje kuvaa julkaisun 0.15.1 jälkeistä ensimmäistä julkaisua. Julkaisu 0.15.1 ja sitä vanhemmat eivät kerro, miksi mikrofoni ei toimi, eikä niissä ole painiketta **Yritä uudelleen**. Julkaisussa 0.14.0 ja sitä vanhemmissa voit puhua heti toiseen puheryhmään, kun [menetät sen, johon olit yhdistettynä](#jos-menetät-puheryhmän). Julkaisu 0.13.1 ja sitä vanhemmat eivät myöskään siirry [toiseen ohjaussolmuun](#jos-ohjaussolmu-ei-vastaa). Julkaisussa 0.13.0 ja sitä vanhemmissa Android-sovelluksessa ei ole painiketta **Mykistä**, puhepainike pysyy puheryhmien alla, vaikka puhelin on vaakasuorassa, ja puhelimen kääntäminen päättää puheenvuorosi. Julkaisut 0.10.0–0.12.0 ovat vain englanniksi, mutta muuten ne toimivat samalla tavalla. Julkaisussa 0.9.0 ja sitä vanhemmissa päivystäjä ei voi myöskään ottaa käyttöön todennussovellusta. Julkaisussa 0.5.1 ja sitä vanhemmissa Android-sovellus näyttää kanavista vain numerot. Julkaisu 0.5.0 ja sitä vanhemmat näyttävät kaikkialla vain radioiden kanavien numerot ilman nimiä ja taajuuksia, eivätkä ne varoita GitHub-avaimesta. Julkaisun 0.4.0 Android-sovelluksesta puuttuvat lisäksi **Lukittuva puhepainike**, jäljellä oleva aika ja ilmoitus radion puheajan ylittymisestä. Julkaisussa 0.3.0 ja sitä vanhemmissa ei verkkosivullakaan ole lukittuvaa puhepainiketta, jäljellä olevaa aikaa eikä ilmoitusta radion puheajan ylittymisestä, ja yksi puheenvuoro voi kestää 3 minuuttia tai radion kanssa 2 minuuttia. Niiden Android-sovelluksessa ei ole asetuksia: uloskirjautuminen on näytön yläreunassa, eikä lyhyt äänimerkki puhumisen alkaessa välttämättä kuulu. Julkaisussa 0.1.2 ja sitä vanhemmissa ei voi puhua moneen puheryhmään yhtä aikaa. Julkaisuista 0.1.0 ja 0.1.1 puuttuvat myös papukaija, sivun asennus sovelluksena ja ohjaussolmun versio sivun yläreunassa. Julkaisusta 0.1.2 alkaen versio näkyy klusterin nimen perässä.

## Sanoja, joita kohtaat

| Sana | Merkitys |
| --- | --- |
| Puheryhmä | Nimetty joukko ihmisiä ja radioita, jotka kuulevat toisensa |
| Puheryhmäpaneeli | Yhdelle puheryhmälle kuuluva alue näytöllä |
| Käyttäjätunnus | Lyhyt nimesi LFMconnectissa. Muut päivystäjät näkevät sen, kun puhut |
| Papukaija | Testipuheryhmän apuri, joka toistaa puheesi, jotta kuulet, miltä kuulostat |
| Radiosolmu | Radion vieressä oleva pieni tietokone, joka yhdistää radion LFMconnectiin |
| Ohjaussolmu | Palvelin, joka yhdistää kaikki. Klusterissa niitä voi olla useita |
| Verkkotyyppi | Radioverkon laji, kuten RHA68, radioamatööri (HAM) tai testiverkot (TEST). Eri tyyppejä ei normaalikäytössä koskaan yhdistetä |

## Valmistele tietokoneesi

**Käytä ajantasaista Chromea tai Edgeä.** LFMconnectia on testattu Chromiumilla, johon molemmat perustuvat.

| Selain | Kaiuttimen valinta sivulla | Testattu LFMconnectin kanssa |
| --- | --- | --- |
| Chrome tai Edge | Kyllä | Chromiumilla |
| Firefox | Kyllä, versiosta 116 alkaen | Ei vielä |
| Safari Macissa | Kyllä, versiosta 18.4 alkaen | Ei vielä |

Tee päivystyskäytössä olevalla tietokoneella näin:

- **Salli mikrofoni pysyvästi.** Kun selain kysyy lupaa, valitse, että se on voimassa jokaisella käynnillä eikä vain tällä kertaa.
- **Anna LFMconnectille oma ikkuna.** Silloin muut välilehdet eivät peitä sitä. Helpoimmin se käy asentamalla sivu sovelluksena alla olevan ohjeen mukaan.
- **Pidä sivu hereillä.** Hae Chromen tai Edgen asetuksista kohta, joka pitää valitut sivustot aina aktiivisina (englanniksi **Always keep these sites active**), ja lisää siihen klusterisi verkko-osoite.
- **Poista lepotila käytöstä** tietokoneen virta-asetuksista. Nukkuva tietokone ei voi ottaa vastaan kutsuja.

### Asenna sivu sovelluksena

Chromessa ja Edgessä voit asentaa sivun sovelluksena. Silloin sillä on oma ikkuna ja kuvake.

1. Avaa klusterisi verkko-osoite.
2. Valitse sivun yläreunasta **Asenna sovelluksena**. Jos painiketta ei näy, etsi asennus selaimen omasta valikosta tai osoiteriviltä.
3. Vahvista asennus, kun selain kysyy.

Sovellus on sama sivu ja tarvitsee verkkoyhteyden samalla tavalla. Selain hyväksyy sivun asennettavaksi, mutta itse asennusta ei ole vielä kokeiltu.

### Valitse suomi tai englanti

Verkkosivu ja Android-sovellus noudattavat selaimesi tai puhelimesi kieltä. Voit vaihtaa kielen painikkeella, jossa on toisen kielen nimi:

- **Verkkosivulla** se on oikeassa yläkulmassa. Siinä lukee **English**, kun sivu on suomeksi, ja **Suomi**, kun sivu on englanniksi.
- **Android-sovelluksessa** se on kirjautumisnäytössä painikkeen **Kirjaudu sisään** alla ja myöhemmin kohdassa **Asetukset**.

Valintasi säilyy samassa tietokoneessa tai puhelimessa. Se ei muuta sitä, mitä muut näkevät. Nimet, esimerkiksi puheryhmien nimet, pysyvät sellaisina kuin ne on kirjoitettu.

## Ensimmäinen kerta: valitse salasana

Klusterin pääkäyttäjä lähettää sinulle kutsulinkin. Se toimii kerran 7 päivän ajan.

1. Avaa linkki tietokoneellasi.
2. Valitse salasana, jossa on vähintään 12 merkkiä, ja kirjoita se kahdesti.
3. Valitse **Tallenna salasana**.

Älä kirjoita salasanaa paikkaan, josta muut voivat löytää sen. Paras paikka sille on salasanojen hallintaohjelma.

### Ota todennussovellus käyttöön

Kun olet tallentanut salasanan, sivu opastaa sinua ottamaan puhelimessasi käyttöön todennussovelluksen. Sovellus tekee jokaista kirjautumista varten uuden 6-numeroisen koodin, joten kukaan ei voi kirjautua nimissäsi pelkällä salasanallasi. **Suosittelemme sitä vahvasti.** Klusterin pääkäyttäjä voi myös vaatia sitä.

![Sivu, jolla todennussovellus otetaan käyttöön](images/authenticator-setup.png)

*Tämä QR-koodi ja avain ovat vain esimerkkejä. Älä koskaan näytä omiasi kenellekään.*

1. Asenna puhelimeesi todennussovellus, jos sinulla ei vielä ole sellaista. Mikä tahansa 6-numeroisia koodeja tekevä sovellus käy, esimerkiksi Google Authenticator tai Microsoft Authenticator.
2. Lisää sovelluksessa tili ja skannaa sivulla oleva QR-koodi. Jos avasit sivun samalla puhelimella, kirjoita sovellukseen kuvan sijasta QR-koodin alla oleva avain.
3. Kirjoita koodi, jonka sovellus näyttää, ja valitse **Valmis**.

Jos sovellusta ei vaadita, voit valita **Ei nyt**. Sivu muistuttaa silloin asiasta puheryhmien yläpuolella aina, kun kirjaudut sisään. Valitse siellä **Ota käyttöön**, kun sinulla on aikaa, ja kirjoita salasanasi uudelleen.

Jos sovellusta aletaan vaatia myöhemmin, sinut kirjataan ulos ja sivu pyytää ottamaan sen käyttöön, kun seuraavan kerran kirjaudut sisään.

## Aloita kuuntelu

1. Avaa klusterisi verkko-osoite, esimerkiksi `https://lfmconnect.example.com`.
2. Kirjaudu sisään sähköpostillasi tai käyttäjätunnuksellasi ja salasanallasi. Jos käytät todennussovellusta, kirjoita myös sen näyttämä koodi. Muuten jätä kertakoodi tyhjäksi.
3. Valitse **Aloita kuuntelu**.
4. Kun selain pyytää lupaa käyttää mikrofonia, salli se. Mikrofonin ääntä lähetetään vain silloin, kun puhut. Jos mikrofoni ei toimi, sivu kertoo syyn. Kun olet korjannut asian, valitse **Yritä uudelleen**.
5. Kirjoita kohtaan **Sijainti tai tehtävä**, missä olet tai mitä teet, esimerkiksi `Asema 2, pöytä 1` tai `Vuoroesimies`. Puheryhmiesi muut päivystäjät näkevät sen.

Selain muistaa sijaintisi tai tehtäväsi tällä tietokoneella. Muuta sitä, kun siirryt toiseen paikkaan tai vuoro vaihtuu, ja jätä se tyhjäksi, jos et halua näyttää mitään. LFMconnect ei koskaan lue sijaintiasi laitteesta.

Nyt kuulet kaikki puheryhmäsi yhtä aikaa. Säädä kunkin ryhmän voimakkuutta sen liukusäätimellä **Äänenvoimakkuus** tai hiljennä ryhmä painikkeella **Mykistä**. Painike muuttuu keltaiseksi, ja siinä lukee **Mykistetty**, kunnes painat sitä uudelleen. Käytä kuulokkeita, koska kaiuttimen ääni voi päätyä takaisin mikrofoniisi.

![Päivystäjän näkymä, kun radio Mäki vastaanottaa](images/dispatcher-receiving.png)

*Jokaisella puheryhmällä on näytöllä oma paneeli, jossa ovat sen radiot ja päivystyspäätteet. Tässä radio Mäki vastaanottaa kutsua puheryhmässä Pelastus 1.*

## Säädä äänesi

Tee tämä ennen ensimmäistä puheenvuoroasi ja aina, kun vaihdat kuulokkeita. Avaa asetukset valitsemalla puheryhmäpaneelien yläpuolelta **Ääniasetukset**.

![Ääniasetukset](images/sound-settings.png)

1. Valitse kuulokemikrofonisi kohdissa **Mikrofoni** ja **Kaiutin**.
2. Valitse **Testaa kaiutin**. Sinun pitäisi kuulla kaksi matalaa ääntä. Säädä **Yhteinen äänenvoimakkuus** sopivaksi.
3. Puhu normaalisti ja katso kohtaa **Oma äänesi**. Siirrä säädintä **Mikrofonin taso**, kunnes palkki pysyy vihreänä puhuessasi.
4. Valitse **Testaa mikrofoni** ja puhu 3 sekuntia. Sen jälkeen kuulet oman äänesi. Kukaan muu ei kuule testiä.

Selain muistaa nämä valinnat tällä tietokoneella.

- **Firefox** saattaa aluksi näyttää vain oletuskaiuttimen. Valitse toinen kohdasta **Muut kaiuttimet…**
- **Kaikissa selaimissa ei voi valita kaiutinta,** esimerkiksi Android-puhelimissa. Silloin sivu kertoo siitä. Valitse kaiutin laitteen omista ääniasetuksista.
- **Jos kuulokemikrofoni irtoaa kesken puheen,** puheenvuorosi päättyy, jotta et puhu kenenkään kuulematta. LFMconnect vaihtaa oletusmikrofoniin ja kertoo siitä. Kun kytket kuulokemikrofonin takaisin, se on taas käytössä.

## Puhu

1. Tarkista, ettei kukaan puhu puheryhmässä.
2. Paina painiketta **Pidä pohjassa ja puhu** ja pidä se pohjassa.
3. Odota lyhyttä korkeaa ääntä ja tekstiä **Sinä puhut**. Puhu vasta sitten.
4. Vapauta painike, kun olet lopettanut, tai ennen kuin aika loppuu.

![Päivystäjän näkymä, kun puhut](images/dispatcher-talking.png)

*Puheryhmäpaneeli on punainen, kun muut kuulevat sinut. Jäljellä oleva aika näkyy sen oikeassa reunassa.*

Voit pitää pohjassa myös **välilyöntiä**. Silloin puhut puheryhmään, jossa lukee **YHDISTETTY** ja jonka paneelilla on siniset kehykset. Yhdistä puheryhmään napsauttamalla sen paneelia. Kuulet kaikki puheryhmäsi riippumatta siitä, mihin olet yhdistetty.

Kaksi matalaa ääntä tarkoittaa, että sinua ei kuulla. Vapauta painike, lue näytöllä oleva ilmoitus ja yritä uudelleen.

### Tunne puheaikarajasi

Jokaisella puheenvuorolla on aikaraja, jotta jumiin jäänyt painike ei voi tukkia kanavaa. Raja on 1 minuutti, ellei klusterin pääkäyttäjä ole valinnut puheryhmälle tai jollekin sen radioista toista rajaa. Kun puhut moneen puheryhmään, pienin raja on voimassa.

- Paneeli näyttää puhuessasi **jäljellä olevan ajan**. Kaksi lyhyttä ääntä ja keltainen tausta varoittavat 10 sekuntia ennen loppua.
- Lopussa sivulla lukee **Puheaikasi päättyi.** Jos sinulla on vielä asiaa, vapauta painike ja paina uudelleen.

### Puhu pitämättä painiketta pohjassa

Valitse paneelien yläpuolelta **Lukittuva puhepainike**. Nyt yksi painallus aloittaa puheen ja seuraava lopettaa sen. Tämä toimii myös välilyönnillä, ja selain muistaa valintasi.

![Lukittu puheenvuoro, jota on jäljellä 4 sekuntia](images/dispatcher-sticky.png)

*Lukittuva puhepainike on käytössä, ja aika on loppumassa.*

- **Katso paneelia painalluksen jälkeen.** Lähetyksesi jatkuu, kunnes painat uudelleen tai aika loppuu.
- **Voit työskennellä toisessa ikkunassa** sivun vieressä, ja puheenvuoro jatkuu. Se päättyy, jos sivu jää piiloon, esimerkiksi kun vaihdat selaimen välilehteä tai pienennät ikkunan.
- **Kun puheenvuoro on päättynyt itsestään,** sivu ei reagoi painalluksiin 1 sekuntiin, jotta et vahingossa aloita uudelleen.

### Puhu moneen puheryhmään yhtä aikaa

Voit lähettää saman puheen moneen puheryhmään, myös eri verkkotyyppeihin. Sinulla pitää olla puheoikeus niistä jokaiseen.

1. Pidä **Ctrl**-näppäin pohjassa ja napsauta jokaisen lisättävän puheryhmän paneelia. Macissa näppäin on **Cmd**. Voit myös valita paneelista **Yhdistä**, esimerkiksi kosketusnäytöllä.
2. Tarkista, että kaikissa haluamissasi puheryhmissä lukee **YHDISTETTY** eikä missään muussa. Sivu luettelee ne paneelien yläpuolella.
3. Pidä pohjassa välilyöntiä tai minkä tahansa yhdistetyn puheryhmän puhepainiketta ja puhu. Painike kertoo, moneenko puheryhmään puhut.

![Kaksi yhdistettyä puheryhmää](images/dispatcher-connected.png)

*Pelastus 1 ja Testiverkko on yhdistetty. Yksi puheenvuoro kuuluu molemmissa.*

Poista ryhmä napsauttamalla sitä uudelleen Ctrl-näppäin pohjassa tai valitsemalla **YHDISTETTY**. Palaa yhteen puheryhmään napsauttamalla sen paneelia ilman Ctrl-näppäintä. Myös yhdistämättömän puheryhmän puhepainike palauttaa vain siihen yhteen ryhmään.

- **Kaikkiin ryhmiin menee vain sinun äänesi.** Puheryhmät eivät kuule toisiaan, joten joku voi vastata yhdessä ryhmässä muiden tietämättä. Sano, ketä kutsut.
- **Et kuule mitään, kun puhut moneen ryhmään.** Näin yhden verkon ääni ei pääse muihin. Kuulet taas kaikki, kun vapautat painikkeen.
- **Varattu puheryhmä jää pois.** Sen paneelissa lukee **Varattu**, ja sivu kertoo, missä puheesi ei kuulu. Ryhmä ei tule mukaan kesken puheenvuoron. Kutsu sitä uudelleen, kun se on vapaa.
- **Kun lataat sivun uudelleen,** yhdistettynä on vain yksi puheryhmä.

![Puheenvuoro, joka ei kuulu varatussa puheryhmässä](images/dispatcher-connected-busy.png)

*Testiverkko on varattu, joten vain Pelastus 1 kuulee tämän puheenvuoron.*

Android-sovelluksella voi puhua yhteen puheryhmään kerrallaan. Tätä toimintoa ei ole kokeiltu oikean radion kanssa, Macilla eikä kosketusnäytöllä.

### Jos menetät puheryhmän

Klusterin pääkäyttäjä voi poistaa puheryhmän tai poistaa sinut siitä, jopa puheesi aikana. Jos olit yhdistettynä siihen, **et voi puhua, ennen kuin valitset puheryhmän uudelleen**, jottei seuraava puheesi mene väärille ihmisille. Kuulet edelleen muut puheryhmäsi.

- **Selaimessa** puhepainikkeet ovat harmaita, ja paneelien yläpuolella oleva rivi pyytää valitsemaan jossakin niistä **Yhdistä**.
- **Android-sovelluksessa** painikkeessa lukee **Valitse puheryhmä**. Napauta puheryhmäpaneelia.

Jos olit yhdistänyt monta puheryhmää ja menetät yhden, valitse kaikki uudelleen.

Tätä on kokeiltu selaimessa mutta ei vielä Android-sovelluksessa.

### Hyvä tietää

- **Yksi kerrallaan.** Puheryhmässä puhuu vain yksi ihminen kerrallaan. Et voi keskeyttää toista käyttäjää.
- **Radion voit keskeyttää.** Puhepainikkeesi ohittaa radiosta tulevan kutsun. Vältä sitä, sillä tavalliseen radioon puhuva ei kuule sinua lähettäessään.
- **Pysy sivulla.** Jos vaihdat toiseen ikkunaan painike pohjassa, puheenvuorosi päättyy.

### Testaa äänesi papukaijalla

Testipuheryhmässä, jossa lukee **TEST**, voi olla papukaija. Jos sellaista ei näy, kysy klusterin pääkäyttäjältä.

1. Pidä testipuheryhmässä pohjassa painiketta **Pidä pohjassa ja puhu**, sano muutama sana ja vapauta painike.
2. Puolen sekunnin kuluttua papukaija toistaa puheesi, enintään 30 sekuntia. Paneelissa lukee **Vastaanottaa: Papukaija**.
3. Jos kuulostat heikolta tai säröiseltä, muuta mikrofonin tasoa kohdassa **Ääniasetukset** ja yritä uudelleen.

![Testipuheryhmä, kun papukaija puhuu](images/dispatcher-parrot.png)

*Puheryhmän Testiverkko papukaija toistaa puheenvuoroa.*

Voit puhua papukaijan päälle milloin tahansa. Kaikki puheryhmässä kuulevat sen, ja **jokainen puheryhmän radio lähettää sen puheen ilmaan**. Papukaija säilyttää puheenvuorosi vain siihen asti, kun se on toistanut sen.

Jos vain radiot puhuvat, papukaija lopettaa viiden puheenvuoron jälkeen. Se aloittaa uudelleen, kun päivystäjä puhuu tai kun on kulunut 10 minuuttia.

## Mitä näyttö kertoo

| Teksti | Väri | Merkitys |
| --- | --- | --- |
| Vapaa | Ei väriä | Kukaan ei puhu |
| Vastaanottaa ja nimi | Vihreä | Kuulet tämän ihmisen tai radion |
| Sinä puhut | Punainen | Muut kuulevat sinut |
| Varattu ja nimi | Keltainen | Painoit painiketta, mutta tämä ihminen puhuu jo |
| Radio, sen nimi ja ”puheaika ylittyi” | Keltainen | Radio on vastaanottanut puheaikarajaa pidempään, joten se on mykistetty. Katso alta |
| Ei yhteyttä | Ei väriä | Sinulla ei ole yhteyttä. Se palautuu itsestään |

Puhujan nimenä näkyy hänen käyttäjätunnuksensa. Sen perässä suluissa on hänen RHA68-tunnuksensa tai radioamatöörikutsunsa ja lopuksi hänen sijaintinsa tai tehtävänsä.

Jokainen puheryhmäpaneeli näyttää kohdassa **Radiot** radioidensa tilan:

| Teksti | Merkitys |
| --- | --- |
| valmis | Radio toimii ja on hiljaa |
| vastaanottaa | Radio kuulee kutsun |
| lähettää | Radio lähettää |
| puheaika ylittyi, mykistetty kunnes kanava vapautuu | Radio on vastaanottanut liian pitkään ilman taukoa |
| ei yhteyttä | Radiosolmulla ei ole yhteyttä. Kerro radiosolmujen ylläpitäjälle |
| radioliitäntä puuttuu | Radiosolmu toimii mutta ei löydä liitäntäkorttiaan. Kerro radiosolmujen ylläpitäjälle |

**Jos radio on mykistetty,** jonkun puhepainike voi olla jumissa tai jokin häiritsee kanavaa. Et kuule sitä radiota, eikä sen ääni mene muihin radioihin. Puheryhmä on vapaa muille. Radio palaa itsestään, kun sen kanava hiljenee.

![Mykistetty radio](images/radio-timeout.png)

*Radio Mäki on vastaanottanut puheaikarajaa pidempään.*

Kohdassa **Päivystyspäätteet** näet, ketkä ovat juuri nyt yhteydessä puheryhmään, sekä heidän sijaintinsa tai tehtävänsä. Omalla rivilläsi lukee *tämä pääte*. Jos käyttäjä voi vain kuunnella, hänen kohdallaan lukee *vain kuuntelee*. Kahdella laitteella kirjautunut näkyy kahdesti.

## Vaihda radion kanavaa

Puheryhmäpaneeli näyttää kunkin radion kanavan nimen ja taajuuden, jos ylläpitäjä on kirjannut ne. Jos kanavalla on taktinen nimi, se on ensin ja virallinen nimi sen perässä suluissa: **SAR OPS 1 (RHA CH12), 71,625 MHz**. Taktinen nimi koskee vain yhtä radiota, joten **käytä virallista nimeä**, kun puhut toisen radion käyttäjille.

![Radion Mäki kanavaluettelo](images/dispatcher-channel.png)

1. Etsi radio sen puheryhmäpaneelista.
2. Valitse uusi kanava luettelosta.

Paneeli näyttää uuden kanavan, kun radio on vaihtanut sille. Kanavaa ei voi vaihtaa, kun radio lähettää. Luettelossa ovat vain ne kanavat, jotka ylläpitäjä on kirjannut. Jos kanavia ei ole kirjattu, siinä on pelkkiä numeroita.

- **Jos radiolla ei ole luetteloa,** se pysyy kanavalla, joka siihen on käsin valittu, tai sinulla ei ole oikeutta vaihtaa kanavaa. Sivu ei huomaa, jos joku kääntää radion nuppia, joten kysy, jos et ole varma.
- **”Vain kuuntelu”** tarkoittaa, että radio ei lähetä tällä kanavalla. Jos puhut, muut päivystäjät kuulevat sinut, mutta kukaan ei kuule sinua tämän radion kautta. Paneelissa lukee silti **Sinä puhut**.

Muutos vaikuttaa kaikkiin, jotka käyttävät samaa radiota, joten kerro siitä ensin muille.

## Käytä puhelinta tai tablettia

### Puhelimen selaimessa

Sama verkko-osoite toimii minkä tahansa puhelimen tai tabletin selaimessa samoilla painikkeilla. Pidä sivu auki ja näyttö päällä. Jos lukitset puhelimen tai vaihdat toiseen sovellukseen, puheenvuoro päättyy ja ääni saattaa lakata.

![Päivystäjän näkymä puhelimen kokoisessa ikkunassa](images/dispatcher-phone.png)

*Vasemmalla: vastaanotetaan toista käyttäjää. Oikealla: hän puhuu edelleen, joten puhepainike ei toimi.*

Tämä on tarkistettu puhelimen kokoisessa selainikkunassa mutta ei vielä oikeilla puhelimilla.

### Android-sovellus

Sovellus on liikkuva päivystyspääte puhelimille, joissa on Android 8 tai uudempi. Puheryhmäsi kuuluvat, vaikka näyttö on pois päältä.

**Sovellus on varhaisessa testivaiheessa.** Sitä on kokeiltu enimmäkseen simuloidulla Android-puhelimella ja vain lyhyesti oikealla. Lyhyt äänimerkki, joka kertoo, että voit puhua, on kuultu oikeassa puhelimessa. Muita äänimerkkejä ei ole tarkistettu siinä. Äänenvoimakkuus, sijainti tai tehtävä ja kertakoodi ovat sovelluksessa, mutta niitä ei ole kokeiltu sielläkään. Älä luota sovellukseen tositoiminnassa.

**Asenna sovellus**

1. Jos sinulla on sovelluksen vanhempi testiversio, poista se ensin.
2. Avaa puhelimella projektin [julkaisusivu](https://github.com/lfmsoftware/lfmconnect/releases).
3. Lataa uusimman julkaisun kohdalta tiedosto, jonka nimi on `lfmconnect-android_`, sitten versionumero ja lopussa `.apk`. Älä asenna sovellusta mistään muualta.
4. Avaa tiedosto. Android kysyy, saako tästä lähteestä asentaa sovelluksia. Salli se ja valitse asennus.

Päivitä sovellus asentamalla uudempi tiedosto samalla tavalla. Se korvaa vanhan version, ja pysyt kirjautuneena. Näet version valitsemalla **Asetukset** ja sitten **Tietoja**.

**Kirjaudu sisään**

1. Jos sait uuden kutsulinkin, avaa se ensin selaimessa, valitse salasanasi ja ota käyttöön [todennussovellus](#ota-todennussovellus-käyttöön). LFMconnect-sovelluksella se ei onnistu.
2. Avaa sovellus. Kirjoita klusterisi verkko-osoite, esimerkiksi `lfmconnect.example.com`, sähköpostisi tai käyttäjätunnuksesi ja salasanasi. Täytä kertakoodi vain, jos käytät todennussovellusta.
3. Valitse **Kirjaudu sisään**. Salli mikrofoni, jotta voit puhua, ja ilmoitukset, jotta huomaat, jos kuuntelu lakkaa.

Jos sovellus näyttää otsikon **Tuntematon varmenne**, valitse **Peruuta** ja kysy ohjaussolmun ylläpitäjältä. Jatka vain, jos hän vahvistaa näytöllä olevan koodin.

**Kuuntele ja puhu**

![Android-sovellus](images/android-app.png)

*Vasemmalla: vastaanotetaan radiota Satama puheryhmässä Pelastus 2. Oikealla: sinä puhut puheryhmään Pelastus 1, ja aikaa on jäljellä 18 sekuntia. Jos **Lukittuva puhepainike** on käytössä, painikkeessa lukee **Paina ja puhu**. Kuvat ovat vanhemmasta julkaisusta, joten niissä ei ole painiketta **Mykistä**.*

1. Valitse puheryhmä napauttamalla sen paneelia. Ryhmän nimi näkyy suuren painikkeen yläpuolella.
2. Pidä pohjassa painiketta **Pidä pohjassa ja puhu**. Odota lyhyttä ääntä ja tekstiä **Puhu nyt** ja puhu vasta sitten. Painike näyttää jäljellä olevan ajan.
3. Vapauta painike, kun olet lopettanut.

Kaksi lyhyttä ääntä varoittaa 10 sekuntia ennen kuin aika loppuu tai lähempänä loppua, jos raja on alle 30 sekuntia. Kaksi matalaa ääntä tarkoittaa, että kukaan ei kuule sinua. Äänimerkkien voimakkuus on puhelimen median äänenvoimakkuus.

Napauta **Anna sijaintisi tai tehtäväsi**, jos haluat kertoa muille, missä olet tai mitä teet.

Säädä kunkin puheryhmän voimakkuus liukusäätimellä **Äänenvoimakkuus** tai hiljennä ryhmä painikkeella **Mykistä**. Painike muuttuu keltaiseksi ja siinä lukee **Mykistetty**, kunnes napautat sitä uudelleen. Puhelin muistaa tämän myös sovelluksen sulkemisen jälkeen. Paneeli näyttää edelleen, kun joku puhuu mykistetyssä puheryhmässä.

**Voit kääntää puhelimen vaakasuoraan.** Silloin puhepainike on puheryhmien vieressä. Näyttö ei käänny, kun pidät painiketta pohjassa. Kun **Lukittuva puhepainike** on käytössä, puheenvuorosi jatkuu, vaikka käännät puhelimen.

Kunkin radion kanava on omalla rivillään. Siinä on samat nimet, taajuus ja ”vain kuuntelu” kuin selaimessa. **Vaihda kanavaa napauttamalla riviä** ja valitsemalla luettelosta. Jos rivi on harmaa, kanavaa ei voi vaihtaa.

![Kanavan vaihto Android-sovelluksessa](images/android-channel.png)

*Vasemmalla: napauta radion Mäki kanavaa. Oikealla: valitse uusi kanava. Nimet ja taajuudet ovat esimerkkejä. Jos radion kanavia ei ole kirjattu, rivillä näkyy vain kanavan numero.*

**Asetukset**

Valitse oikeasta yläreunasta **Asetukset**.

| Asetus | Mitä se tekee |
| --- | --- |
| **Äänimerkki, kun voin puhua** | Lyhyt korkea ääni, kun vuorosi alkaa. Aluksi käytössä |
| **Lukittuva puhepainike** | Yksi painallus aloittaa puheen ja seuraava lopettaa sen. Aluksi pois käytöstä |
| **Sijainti tai tehtävä** | Mitä muut päivystäjät näkevät nimesi vieressä |
| **English** | Vaihtaa sovelluksen kielen englanniksi. Englanninkielisessä sovelluksessa painikkeessa lukee **Suomi** |
| **Tietoja** | Versio ja lisenssit |
| **Kirjaudu ulos** | Lopettaa kuuntelun tällä puhelimella |

![Android-sovelluksen asetukset ja mykistetty radio](images/android-settings.png)

*Vasemmalla: asetukset. Oikealla: radio Satama on mykistetty.*

Kun **Lukittuva puhepainike** on käytössä, katso painiketta painalluksen jälkeen. Lähetyksesi jatkuu, kunnes painat uudelleen, aikasi loppuu tai poistut sovelluksesta. Kun puheenvuoro on päättynyt itsestään, sovellus ei reagoi painalluksiin 1 sekuntiin.

**Hyvä tietää**

- **Pidä sovellus näytöllä, kun puhut.** Puheenvuorosi päättyy, jos näyttö sammuu, toinen sovellus avautuu tai puhelu alkaa.
- **Puheaikaraja on sama kuin selaimessa.** Jäljellä oleva aika ja ilmoitus radion puheajan ylittymisestä näkyvät vain, jos ohjaussolmun julkaisu on 0.4.0 tai uudempi.
- **Jos puheenvuorosi katkeaa,** painikkeessa lukee **Vapauta painike**. Vapauta se ja paina uudelleen.
- **”Radio Mäki: puheaika ylittyi”** puheryhmässä tarkoittaa, että radio Mäki on mykistetty. Siitä kerrotaan kohdassa [Mitä näyttö kertoo](#mitä-näyttö-kertoo).
- **Pysyt kirjautuneena 30 päivää,** tai 12 tuntia, jos sinulla on hallintaoikeuksia. Ilmoitus varoittaa päivää ennen 30 päivän täyttymistä tai tuntia ennen 12 tunnin täyttymistä. Kirjaudu ulos ja takaisin sisään ennen sitä, tai puhelin lakkaa kuuntelemasta.
- **Jos klusterin pääkäyttäjä lopettaa kirjautumisesi,** puhelin lakkaa heti kuuntelemasta ja näyttää ilmoituksen. Se yhdistää uudelleen vasta, kun kirjaudut sisään.
- **Kun puhelin on käynnistetty uudelleen,** avaa sovellus itse. Se ei käynnisty itsestään.

Sovelluksessa ei vielä voi käyttää kuulokemikrofonin puhepainiketta, puhua näyttö pois päältä eikä hallita käyttäjiä ja radioita.

## Lopeta

Valitse **Kirjaudu ulos**, varsinkin yhteiskäyttöisellä tietokoneella. Android-sovelluksessa se on kohdassa **Asetukset**. Selaimessa sinut kirjataan ulos 12 tunnin kuluttua kirjautumisesta. Android-sovelluksessa pysyt kirjautuneena pidempään, kuten yllä kerrotaan. Myös klusterin pääkäyttäjä voi kirjata sinut ulos. Jos järjestelmä käynnistetään uudelleen tai päivitetään, ääni katkeaa hetkeksi, mutta pysyt kirjautuneena.

Päivityksen jälkeen avoimella sivulla lukee **Ohjaussolmu on päivitetty**. Valitse **Lataa uudelleen**, kun kukaan ei tarvitse sinua, ja sitten **Aloita kuuntelu**. Niiden välillä et kuule mitään.

![Ilmoitus päivityksen jälkeen](images/page-updated.png)

### Jos ohjaussolmu ei vastaa

Jos klusterissasi on useita ohjaussolmuja, verkkosivu ja Android-sovellus siirtyvät itse toiseen, yleensä muutamassa sekunnissa. Sinun ei tarvitse kirjautua uudelleen.

- **Käynnissä oleva puheenvuoro päättyy.** Odota, kunnes yhteys palaa, ja paina uudelleen.
- **Sivulla lukee ”Ohjaussolmu ei vastaa”**, kun se etsii toista. Sen jälkeen yläreunassa lukee **Yhdistetty** ja toisen ohjaussolmun nimi.
- **Et ehkä kuule kaikkia radioita.** Jos ohjaussolmut ovat menettäneet yhteyden myös toisiinsa, tavoitat vain omalla puolellasi olevat käyttäjät ja radiot.
- **Sivu pysyy toisessa ohjaussolmussa**, kunnes lataat sen uudelleen. Sillä ei ole kiire.

Jos et ole kirjautunut sisään, sivu ei ehkä avaudu lainkaan tai siinä on linkit muihin ohjaussolmuihin. Avaa jokin niistä ja kirjaudu sisään tavalliseen tapaan. Kirjaudu Android-sovelluksessa sisään toisen ohjaussolmun osoitteella. **Pyydä nämä osoitteet klusterin pääkäyttäjältä etukäteen** ja säilytä ne paikassa, josta löydät ne ilman LFMconnectia.

Jos sivulla lukee **Klusterissa on uusi ohjaussolmu**, valitse **Lataa uudelleen**, kun kukaan ei tarvitse sinua, ja sitten **Aloita kuuntelu**.

Tätä on kokeiltu selaimessa yhdellä tietokoneella, mutta Android-sovellusta ei ole kokeiltu puhelimessa usean ohjaussolmun kanssa.

### Jos sivu varoittaa GitHub-avaimesta

Joillakin palvelimilla on vielä avain (token), jota ne aiemmin tarvitsivat uusien versioiden hakemiseen. Jos se on siellä vielä 2 päivää ennen vanhenemistaan, verkkosivulla näkyy varoitus puheryhmien yläpuolella. **Kerro klusterin pääkäyttäjälle ja jatka normaalisti.** Kaikki toimii edelleen, myös avaimen vanhenemisen jälkeen. Android-sovellus ei näytä varoitusta.

![GitHub-avaimen varoitus, jonka päivystäjät näkevät](images/token-warning-dispatcher.png)

*Tässä esimerkissä ohjaussolmun nimi on ”test”.*

## Jos jokin menee vikaan

| Ongelma | Mitä tehdä |
| --- | --- |
| Ei ääntä | Tarkista, ettei puheryhmää ole mykistetty, myös Android-sovelluksessa. Avaa sitten selaimessa **Ääniasetukset**, tarkista kaiutin ja äänenvoimakkuus ja valitse **Testaa kaiutin**. Tarkista myös tietokoneen oma äänenvoimakkuus |
| Puhepainike on harmaa tai siinä lukee **Ei mikrofonia**, tai sivulla lukee ”Voit kuunnella mutta et puhua” | Selain ei voi käyttää mikrofonia. Sivu kertoo syyn puheryhmien yläpuolella. Kytke mikrofoni tai salli sen käyttö ja valitse **Yritä uudelleen**. Tarkista Windowsissa myös **Asetukset > Tietosuoja ja suojaus > Mikrofoni**, jossa myös työpöytäsovellukset tarvitsevat luvan. Jos paneelien yläpuolella oleva rivi kertoo, ettet voi enää puhua jossakin puheryhmässä, valitse toisessa **Yhdistä** |
| Välilyönti ei toimi, kun olet valinnut ruudun tai kohdan luettelosta | Napsauta puheryhmäpaneelin tyhjää kohtaa. Julkaisusta 0.6.0 alkaen tätä vikaa ei ole |
| Muut kuulevat sinut huonosti | Avaa **Ääniasetukset**. Tarkista, että oikea mikrofoni on valittu, säädä sen taso ja käytä painiketta **Testaa mikrofoni** |
| ”Valitsemasi mikrofoni ei ole käytettävissä” | Kuulokemikrofonisi on irti, joten käytössä on oletusmikrofoni. Kytke kuulokemikrofoni takaisin tai valitse toinen |
| ”Joku muu puhuu” | Odota, kunnes hän on lopettanut |
| ”Puheesi ei kuulu näissä: …” | Mainittu puheryhmä on varattu. Muut kuulevat sinut. Kutsu ryhmää uudelleen, kun se on vapaa |
| Android-sovelluksen puhepainikkeessa lukee ”Valitse puheryhmä” | Olet menettänyt puheryhmän, jossa puhuit. Napauta toista. Katso [Jos menetät puheryhmän](#jos-menetät-puheryhmän) |
| ”Puheaikasi päättyi” | Puheaikaraja tuli täyteen. Jatka painamalla uudelleen |
| ”Lähetyksesi katkaistiin” | Yhteys katkesi tai radio lopetti puheenvuoron. Vapauta ja paina uudelleen |
| Puheenvuorosi jatkuu, vaikka vapautit painikkeen | **Lukittuva puhepainike** on valittuna tai se on käytössä Android-sovelluksessa. Lopeta painamalla uudelleen |
| Android-sovelluksesta ei kuulu äänimerkkejä | Lisää puhelimen median äänenvoimakkuutta. Tarkista **Äänimerkki, kun voin puhua** kohdasta **Asetukset** |
| ”Ei yhteyttä, yhdistetään uudelleen…” | Tarkista verkkoyhteytesi. LFMconnect yrittää yhdistää itsestään |
| ”Ohjaussolmu ei vastaa” | Odota hetki. Jos se ei auta, avaa jokin viestin linkeistä. Katso [Jos ohjaussolmu ei vastaa](#jos-ohjaussolmu-ei-vastaa) |
| ”Liian moni kirjautuu sisään juuri nyt” | Odota hetki ja yritä uudelleen |
| ”Liian monta yritystä” kirjautuessa | Odota. Odotusaika pitenee jokaisella väärällä yrityksellä, enintään 15 minuuttiin |
| ”Tämä kutsulinkki on käytetty tai vanhentunut” | Pyydä klusterin pääkäyttäjältä uusi kutsulinkki |
| ”Sinulla ei ole vielä puheryhmiä” | Pyydä käyttöoikeudet klusterin pääkäyttäjältä |
| Kadotit puhelimen tai tietokoneen | Kerro heti klusterin pääkäyttäjälle. Hän voi kirjata laitteen heti ulos. Jos joku voi tietää salasanasi, pyydä myös uusi kutsulinkki |
| ”Sinun on käytettävä todennussovellusta” Android-sovelluksessa | Kirjaudu sisään klusterisi verkkosivulla ja ota todennussovellus käyttöön siellä. Kirjaudu sitten Android-sovellukseen koodin kanssa |
| ”Nimi, salasana tai kertakoodi on väärä”, vaikka salasana on oikein | Aseta puhelimen kello automaattiseen aikaan ja odota uutta koodia. Jokainen koodi toimii kerran |
| Kadotit puhelimen, jossa on todennussovelluksesi | Kerro heti klusterin pääkäyttäjälle. Hän lähettää sinulle uuden kutsulinkin, jolla valitset uuden salasanan ja otat sovelluksen uudelleen käyttöön |
| Unohdit salasanan | Ota yhteyttä klusterin pääkäyttäjään. Hän lähettää sinulle uuden kutsulinkin, jolla valitset uuden salasanan |

Jos LFMconnect ei toimi, käytä organisaatiosi tavallista varajärjestelyä, kuten käsillä olevaa radiota tai puhelinta.

Kun ilmoitat viasta, kerro ohjaussolmun nimi ja versio. Ne ovat sivun yläreunassa klusterin nimen perässä.

## Suunnitteilla olevat toiminnot

Nämä ovat suunnitelmassa mutta eivät testiversiossa:

- Toisen käyttäjän yhteystietojen haku käyttäjätunnuksella.
- Puheryhmien liittäminen yhteen määräajaksi (yhteenkytkentä).
- Muun näppäimen tai jalkapolkimen valinta puhepainikkeeksi.
- Tallenteiden kuuntelu niille, jotka saavat siihen oikeuden.
- Ilmoitus näytöllä, kun hätäristikytkentä alkaa ja päättyy.
