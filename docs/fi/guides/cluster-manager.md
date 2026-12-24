[English](../../guides/cluster-manager.md) | **Suomi**

# LFMconnect: klusterin pääkäyttäjän ohje

Versio 0.18b · 24.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai (valintasi mukaan) mikä tahansa uudempi versio (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.18. Englanninkielinen asiakirja on ensisijainen.*

Klusterin pääkäyttäjällä on LFMconnectin ylin valta. Luot klusterin, vartioit sen palautusavainta ja päätät, kuka saa käyttöoikeudet.

**Tästä versiosta.** LFMconnect on varhaisessa testivaiheessa. Tämän ohjeen vaiheet toimivat testiversiossa, ellei otsikossa lue *suunnitteilla*. Jos ratkaisu on vasta ehdotus, se kerrotaan tekstissä.

**Mikä julkaisu.** Ohje kuvaa julkaisua 0.10.0. Julkaisussa 0.9.0 ja sitä vanhemmissa todennussovellus voi olla vain sinulla, ensimmäisellä pääkäyttäjällä. Muuten julkaisut 0.6.0–0.9.0 toimivat samalla tavalla. Julkaisu 0.5.1 ja sitä vanhemmat eivät kerro tapahtumissa, että salasana oli oikea mutta koodi väärä. Julkaisu 0.5.0 ja sitä vanhemmat eivät varoita [GitHub-avaimesta](#välitä-varoitus-github-avaimesta). Julkaisussa 0.3.0 ja sitä vanhemmissa ei ole puheaikarajaa. Julkaisuissa 0.1.0 ja 0.1.1 ei ole verkkotyyppiä TEST, papukaijaa eikä toimintoa **Muuta oikeuksia**. Suomenkielinen käyttöliittymä on uudempi kuin julkaisu 0.12.0.

## Kuka tekee mitäkin

| Rooli | Päätehtävät |
| --- | --- |
| Klusterin pääkäyttäjä | Luo klusterin, antaa ja poistaa oikeuksia, hyväksyy ohjaussolmut |
| Päivystäjä | Kuuntelee, puhuu ja vaihtaa kanavia |
| Puheryhmän ylläpitäjä | Luo puheryhmiä ja päättää, kuka saa käyttää niitä |
| Ohjaussolmun ylläpitäjä | Asentaa, päivittää ja varmuuskopioi ohjaussolmujen tietokoneet |
| Radiosolmujen ylläpitäjä | Lisää, vaihtaa ja hoitaa radiosolmuja |

Yhdellä henkilöllä voi olla useita rooleja. **Testiversiossa vain ensimmäinen klusterin pääkäyttäjä voi hallita mitään.** Muut ylläpitäjäroolit ja useammat pääkäyttäjät ovat suunnitteilla.

## Ennen kuin aloitat

Tarvitset:

- Todennussovelluksen puhelimeesi.
- Tulostimen, tai kynän ja paperia, palautusavainta varten.
- Kolme turvallista paikkaa eri puolilta avaimen osille.
- Ohjaussolmun ylläpitäjältä kertakäyttöisen käyttöönottolinkin ja apua sen avaamiseen. Turvallisuuden vuoksi käyttöönottosivu avautuu vain itse ohjaussolmussa tai siihen johtavan suojatun tunnelin kautta.

## Luo klusteri

Tee kaikki vaiheet yhdellä kertaa. Mitään ei tallenneta, ennen kuin viimeinen vaihe onnistuu.

### 1. Klusteri ja ensimmäinen pääkäyttäjä

1. Avaa käyttöönottolinkki.
2. Kirjoita klusterille nimi, esimerkiksi organisaatiosi nimi.
3. Täytä omat tietosi. Muut päivystäjät näkevät **käyttäjätunnuksesi**, kun puhut.
4. Valitse verkkotyypit, joita itse käytät. Voit muuttaa tätä myöhemmin kohdassa **Muuta oikeuksia**.
5. Valitse salasana, jossa on vähintään 12 merkkiä, ja sitten **Jatka**.

### 2. Pääpalautusavain

Palautusavaimen tarkoitus on pelastaa klusteri, jos kaikki pääkäyttäjät menettävät pääsynsä. Siinä on kolme osaa, joista mitkä tahansa kaksi muodostavat avaimen. Avain näytetään vain kerran.

![Palautusavainsivu, jossa on kolme esimerkkiosaa](images/setup-recovery-key.png)

*Nämä osat ovat vain esimerkki. Ne ovat testiklusterista, jota ei enää ole. Älä koskaan valokuvaa oikeita osia äläkä lähetä niitä sähköpostilla.*

1. Valitse **Tulosta osat** tai kopioi ne huolellisesti käsin.
2. Valitse **Olen tallentanut osat**. Osat katoavat näytöltä.

### 3. Testaa avain ja todennussovellus

1. Kirjoita tallentamastasi kopiosta mitkä tahansa kaksi osaa.
2. Skannaa QR-koodi todennussovelluksellasi.
3. Kirjoita myös QR-koodin alla oleva tekstiavain muistiin ja säilytä se yhtä turvallisesti kuin palautusavain. **Se on ainoa tiesi takaisin, jos kadotat puhelimen,** koska testiversiossa ei vielä voi käyttää palautusavainta.
4. Kirjoita sovelluksen antama kertakoodi ja valitse **Ota klusteri käyttöön**.

Vie sitten palautusavaimen kolme osaa kolmeen eri paikkaan. Kerro jollekulle, johon luotat, missä ne ovat.

## Kirjaudu sisään

1. Avaa klusterisi verkko-osoite, esimerkiksi `https://lfmconnect.example.com`.
2. Kirjoita sähköpostisi tai käyttäjätunnuksesi, salasanasi ja sovelluksesi antama kertakoodi.
3. Valitse **Aloita kuuntelu** ja sitten **Hallinta**.

Jokainen koodi toimii kerran. Jos käytit koodin juuri äsken, odota seuraavaa.

## Lisää puheryhmä

Lisää ensin puheryhmät, koska käyttäjät ja radiosolmut liitetään niihin.

1. Etsi kohdasta **Hallinta** otsikko **Lisää puheryhmä**.
2. Kirjoita nimi, jonka ihmiset tunnistavat, esimerkiksi `Pelastus 1`.
3. Valitse verkkotyyppi ja sitten **Lisää puheryhmä**.

| Verkkotyyppi | Mihin |
| --- | --- |
| RHA68 | RHA68-kanavien radiot |
| HAM | Radioamatööritoiminta |
| TEST | Testiverkot ja harjoittelu |

Tyyppejä ei koskaan sekoiteta. Käyttäjä kuulee puheryhmän vain, jos hänellä on sen verkkotyyppi.

Testiversiossa puheryhmän nimeä ei voi muuttaa eikä ryhmää poistaa, joten tarkista nimi ennen lisäämistä.

### Aseta puheaikaraja

Jokaisella puheryhmällä on puheaikaraja, jotta jumiin jäänyt painike ei voi tukkia ryhmää. Raja on aluksi 1 minuutti.

1. Etsi kohdasta **Hallinta** taulukko **Puheryhmät**.
2. Valitse sarakkeesta **Puheaikaraja** 15 sekunnista 3 minuuttiin. Valinta tallentuu heti ja on voimassa seuraavasta puheenvuorosta alkaen.

![Puheryhmien taulukko](images/parrot-setting.png)

- **Päivystäjän puheenvuoro päättyy** rajaan. Sivu varoittaa häntä 10 sekuntia aiemmin.
- **Rajaa pidempään vastaanottava radio mykistetään** päivystäjiltä ja muilta radioilta, kunnes sen kanava hiljenee. Näin yhden radion jumiin jäänyt painike ei tuki puheryhmää.
- **Radiolla voi olla oma, lyhyempi raja,** jonka radiosolmujen ylläpitäjä asettaa. Puheryhmän pienin raja koskee kaikkia.

Valitse aika, joka riittää pisimpään tavalliseen viestiinne, ja kerro muutoksesta päivystäjille.

Kun joku on asettanut rajan, ohjaussolmussa ei voi enää palata julkaisuun 0.3.0 tai vanhempaan.

### Lisää papukaija äänitestejä varten

Papukaija on apuri, joka toistaa puheen, jotta ihmiset kuulevat, miltä he kuulostavat. Sen voi lisätä vain TEST-puheryhmään.

1. Valitse saman taulukon **Puheryhmät** sarakkeesta **Papukaija** painike **Lisää**.
2. Papukaijan voi poistaa painikkeella **Poista**.

Puoli sekuntia puheenvuoron päättymisen jälkeen papukaija toistaa siitä enintään 30 sekuntia kaikille puheryhmässä. Se säilyttää puheen muistissa vain siihen asti, joten mitään ei tallenneta.

**Jos puheryhmässä on radio, radio lähettää papukaijan puheen.** Lisää radio testipuheryhmään vain, jos se saa lähettää ilman, että kukaan on painikkeen ääressä. Jos papukaija kuulee vain radioita, se lopettaa viiden puheenvuoron jälkeen, kunnes päivystäjä puhuu tai kuluu 10 minuuttia.

## Lisää käyttäjä

![Käyttäjän lisäämislomake](images/add-user.png)

1. Etsi kohdasta **Hallinta** otsikko **Lisää käyttäjä** ja täytä tiedot. RHA68-käyttäjä tarvitsee myös RHA68-tunnuksen.
2. Valitse verkkotyypit, joita käyttäjä saa käyttää. Muiden tyyppien puheryhmiä hän ei näe.
3. Valitse rooli:
   - **Kuuntelija** voi vain kuunnella.
   - **Operaattori** voi kuunnella ja puhua.
   - **Päivystäjä** voi myös vaihtaa radioiden kanavia.
4. Valitse, missä rooli on voimassa: valittujen verkkotyyppien kaikissa puheryhmissä vai yhdessä puheryhmässä.
5. Valitse **Sisäänkirjautuminen vaatii todennussovelluksen**. Suosittelemme sitä jokaiselle roolille. Katso [Vaadi todennussovellus](#vaadi-todennussovellus).
6. Valitse **Lisää ja tee kutsulinkki**.
7. Lähetä kutsulinkki käyttäjälle, eikä kenellekään muulle. Se toimii kerran 7 päivän ajan.

![Esimerkki kutsulinkistä](images/invitation.png)

*Tämä linkki on vain esimerkki eikä toimi. Älä koskaan näytä oikeaa linkkiä muille kuin käyttäjälle itselleen.*

**Tarkista nimi, sähköposti, puhelinnumero ja käyttäjätunnus ennen lisäämistä.** Testiversiossa niitä ei voi muuttaa. Jos ne ovat väärin, poista käyttäjä käytöstä ja lisää hänet uudelleen. Uusi tili tarvitsee eri sähköpostin ja käyttäjätunnuksen, koska vanhat pysyvät varattuina. Kaikkea muuta lomakkeella voi muuttaa myöhemmin.

## Muuta käyttäjän oikeuksia

1. Etsi kohdasta **Hallinta** henkilö taulukosta **Käyttäjät** ja valitse **Muuta oikeuksia**.
2. Muuta verkkotyyppejä, roolia, puheryhmiä, RHA68-tunnusta, radioamatöörikutsua tai sitä, vaaditaanko käyttäjältä todennussovellus.
3. Valitse **Tallenna oikeudet**.

![Lomake, jolla käyttäjän oikeuksia muutetaan](images/change-access.png)

Jos poistat jotakin, muutos on voimassa heti, jopa kesken puheenvuoron. Jos vain lisäät jotakin, käyttäjä saa sen, kun hänen puheryhmissään ei puhu kukaan. Hänen sivunsa yhdistää itsestään uudelleen.

Voit muuttaa samalla tavalla omia oikeuksiasi, esimerkiksi liittyä testipuheryhmiin. Hallintaoikeudet pysyvät ennallaan, eikä niitä voi muuttaa täällä.

## Vaadi todennussovellus

Käyttäjän puhelimessa oleva todennussovellus tekee jokaista kirjautumista varten uuden 6-numeroisen koodin. Silloin pelkällä varastetulla salasanalla ei voi kirjautua sisään. Päätät asiasta jokaisen käyttäjän kohdalla valinnalla **Sisäänkirjautuminen vaatii todennussovelluksen**, joka on kohdissa **Lisää käyttäjä** ja **Muuta oikeuksia**.

- **Kun valinta on päällä,** käyttäjä ei voi kirjautua sisään ilman sovellusta. Hän ottaa sen käyttöön verkkosivulla valittuaan salasanan tai kirjautuessaan seuraavan kerran.
- **Kun valinta ei ole päällä,** verkkosivu suosittelee sovellusta jokaisella kirjautumisella, mutta käyttäjä voi lykätä asiaa.
- **Käyttäjät, joilla on hallintaoikeuksia,** tarvitsevat sovelluksen aina, joten heidän valintaansa ei voi muuttaa.

**Jos valitset tämän käyttäjälle, jolla ei vielä ole sovellusta, hänet kirjataan heti ulos,** jopa kesken puheenvuoron. Sovi ajankohdasta hänen kanssaan. Android-käyttäjien on ensin kirjauduttava sisään verkkosivulla, koska Android-sovelluksessa todennussovellusta ei voi ottaa käyttöön.

Taulukon **Käyttäjät** sarake **Todennussovellus** näyttää tilanteen:

| Tila | Merkitys |
| --- | --- |
| Käytössä, vaaditaan | Käyttäjällä on sovellus, ja hänen on käytettävä sitä |
| Käytössä | Käyttäjä on itse valinnut käyttää sovellusta |
| Vaaditaan, ei vielä otettu käyttöön | Käyttäjä ei voi tehdä mitään ennen sovelluksen käyttöönottoa |
| Ei käytössä | Käyttäjä kirjautuu pelkällä salasanalla |

## Auta käyttäjää, joka ei pääse kirjautumaan

Toimi näin, kun käyttäjä on unohtanut salasanansa tai kadottanut puhelimen, jossa on hänen todennussovelluksensa, tai kun kutsulinkki on kadonnut tai vanhentunut.

1. Varmista, että pyyntö todella tulee kyseiseltä henkilöltä, esimerkiksi soittamalla taulukossa **Käyttäjät** olevaan numeroon.
2. Valitse hänen riviltään **Uusi kutsulinkki**.
3. Jos käyttäjällä on jo salasana, painike kysyy **Mitätöidäänkö nykyinen salasana?** tai **Mitätöidäänkö salasana ja todennussovellus?** Valitse se uudelleen. Vanha salasana ja sovellus lakkaavat toimimasta, ja käyttäjä kirjataan ulos kaikkialta.
4. Lähetä uusi linkki käyttäjälle. Se toimii kerran 7 päivän ajan. Käyttäjä valitsee uuden salasanan ja voi ottaa sovelluksen uudelleen käyttöön. Jos vaadit sovellusta, hänen on tehtävä niin.

![Käyttäjätaulukko, jossa painike pyytää vahvistusta](images/new-invitation.png)

Et voi tehdä tätä itsellesi. Jos olet ainoa klusterin pääkäyttäjä, pidä oma salasanasi ja todennussovelluksesi avain tallessa.

## Kirjaa joku heti ulos

Toimi näin, kun joku on kadottanut puhelimensa tai jäänyt kirjautuneeksi yhteiskäyttöiselle tietokoneelle. Kohdan **Hallinta** taulukko **Voimassa olevat kirjautumiset** näyttää jokaisen kirjautumisen: kuka, millä laitteella ja milloin se päättyy.

![Voimassa olevien kirjautumisten taulukko](images/active-sign-ins.png)

1. Etsi oikea rivi ja valitse **Lopeta nyt**. Yhteys katkeaa heti, ja samoin mahdollinen lähetys.
2. Jos joku muu voi tietää salasanan tai kadonneessa puhelimessa oli todennussovellus, valitse käyttäjälle myös **Uusi kutsulinkki**. Pelkän painikkeen **Lopeta nyt** jälkeen kuka tahansa salasanan tietävä voi kirjautua uudelleen.

Selaimessa kirjautuminen päättyy itsestään 12 tunnin kuluttua. Android-sovelluksessa tavalliset päivystäjät pysyvät kirjautuneina 30 päivää ja käyttäjät, joilla on hallintaoikeuksia, 12 tuntia. Kadonnut puhelin voi siis olla kirjautuneena viikkoja, joten lopeta sen kirjautuminen heti, kun kuulet asiasta.

## Poista henkilön pääsy

1. Etsi kohdasta **Hallinta** henkilö taulukosta **Käyttäjät**.
2. Valitse **Poista käytöstä**.

Henkilö kirjataan heti ulos. Tee tämä heti, kun joku lähtee. Painike **Ota käyttöön** palauttaa oikeudet, ja henkilön on kirjauduttava uudelleen sisään. Itseäsi et voi poistaa käytöstä.

## Katso, mitä on tapahtunut

Hallintasivun alaosan taulukossa **Viimeisimmät tapahtumat** ovat 100 uusinta tapahtumaa: kirjautumiset, epäonnistuneet kirjautumiset, puhujat, kanavanvaihdot ja hallinnan muutokset. Ajantasaista sivu painikkeella **Päivitä**. Katso tapahtumia säännöllisesti ja selvitä epäonnistuneet kirjautumiset, joita et tunnista.

**”Oikea salasana, väärä kertakoodi”** voi tarkoittaa, että joku muu tietää salasanan. Kysy käyttäjältä. Jos yrittäjä ei ollut hän, [lähetä hänelle uusi kutsulinkki](#auta-käyttäjää-joka-ei-pääse-kirjautumaan), jotta hän valitsee uuden salasanan ja ottaa sovelluksen uudelleen käyttöön.

![Viimeisimpien tapahtumien taulukko](images/events.png)

## Välitä varoitus GitHub-avaimesta

Ennen 23.12.2026 asennetuissa palvelimissa voi olla GitHub-avain (token), jota ne silloin tarvitsivat uusien versioiden hakemiseen. Avainta ei enää tarvita. Klusterin pääkäyttäjät näkevät varoituksen puheryhmien yläpuolella ja kohdassa **Hallinta** 7 päivää ennen avaimen vanhenemista. Kaikki muut käyttäjät näkevät verkkosivulla lyhyemmän varoituksen 2 päivää ennen sitä, ja siinä pyydetään kertomaan asiasta klusterin pääkäyttäjälle. **Päivystäjät voivat siis ottaa sinuun yhteyttä.** Android-sovellus ei näytä varoitusta.

![GitHub-avaimen varoitus](images/token-warning.png)

*Tässä esimerkissä ohjaussolmun nimi on ”test”.*

**Kerro ohjaussolmun ylläpitäjälle.** Hän voi poistaa avaimen vaihtamisen sijasta, kuten hänen ohjeessaan kerrotaan. Jos kukaan ei tee sitä, kaikki toimii edelleen vanhenemisen jälkeen, mutta päivitykset voivat epäonnistua ja ohjaussolmu jää ilman tietoturvakorjauksia.

## Suojaa ihmisten tietoja

Nimet, sähköpostiosoitteet ja puhelinnumerot ovat henkilötietoja. Kerää vain ne tiedot, joita LFMconnect kysyy, älä kopioi käyttäjäluetteloa muualle ja poista käytöstä käyttäjät, jotka ovat lähteneet.

## Jos jokin menee vikaan

| Ongelma | Mitä tehdä |
| --- | --- |
| Käyttöönottolinkki ei kelpaa | Ohjaussolmu tekee uuden linkin aina, kun se käynnistyy. Pyydä ohjaussolmun ylläpitäjältä uusin |
| ”Näistä osista ei synny palautusavainta” | Tarkista kopiosi kirjain kirjaimelta. Varmista, että kirjoitit kaksi eri osaa |
| ”Kertakoodi on väärä” | Aseta puhelimen kello automaattiseen aikaan ja odota uutta koodia |
| Kadotit sekä puhelimesi että muistiin kirjoitetun tekstiavaimen | Testiversiossa kukaan ei voi enää hallita klusteria. Se on luotava uudelleen |
| Kadotit puhelimesi | Lisää muistiin kirjoitettu tekstiavain toisen puhelimen todennussovellukseen |
| Tilisi voi olla jonkun muun hallussa | Pyydä ohjaussolmun ylläpitäjää pysäyttämään ohjaussolmu heti |

## Suunnitteilla: lisää pääkäyttäjiä ja vahvempi kirjautuminen

- **Pääsyavaimet.** Klusterin pääkäyttäjät kirjautuvat ja hyväksyvät muutokset pääsyavaimella tai fyysisellä suojausavaimella. Tämän on oltava valmiina, ennen kuin toinen ohjaussolmu voi liittyä.
- **Useita klusterin pääkäyttäjiä.** Suositus on vähintään kaksi. Nimität myös muut ylläpitäjät ja annat jokaisen oikeuden erikseen.
- **Palautusavaimen käyttö.** Kahdella osalla voi palauttaa klusterin, joka on menettänyt pääkäyttäjänsä.

## Suunnitteilla: hyväksy ohjaussolmu

Ohjaussolmu voi liittyä vain, kun klusterin pääkäyttäjä hyväksyy sen. Ehdotetut vaiheet ovat:

1. Ohjaussolmun ylläpitäjä asentaa uuden solmun ja lukee sen omalta näytöltä sormenjäljen eli lyhyen koodin, josta solmun tunnistaa.
2. Teet LFMconnectissa liittymiskoodin. Se toimii kerran noin 15 minuutin ajan.
3. Uusi solmu käyttää koodin. Vertaat näytölläsi olevaa sormenjälkeä siihen, jonka ylläpitäjä lukee sinulle.
4. Jos ne ovat samat, hyväksyt solmun pääsyavaimellasi. Jos eivät, hylkää solmu ja selvitä syy.

## Suunnitteilla: kun ohjaussolmut menettävät yhteyden toisiinsa

Jos verkko katkeaa kahtia, molemmat puolet jatkavat niillä radioilla ja käyttäjillä, jotka ne tavoittavat. Pääkäyttäjille ehdotetut säännöt ovat:

- Tavallisen käyttäjän voi aina sulkea heti ulos.
- Pienemmällä puolella lisätyt käyttäjät ja annetut oikeudet ovat tilapäisiä, kunnes suuremman puolen klusterin pääkäyttäjä hyväksyy ne.
- Klusterin pääkäyttäjiin ja ohjaussolmuihin tehtävät muutokset vaativat joko yli puolet ohjaussolmuista tai kaksi klusterin pääkäyttäjää yhdessä.

## Suunnitteilla: pääsysopit ja hätätilanteet

Pääsysop on henkilö, jolle uskot tallennuksen ja hätäristikytkennät. Vain klusterin pääkäyttäjät voivat antaa tämän oikeuden, yhteen puheryhmään tai yhteen verkkotyyppiin.

**Hätäristikytkentä** yhdistää eri verkkotyyppien puheryhmiä rajoitetuksi ajaksi. Pääsysop tarvitsee kolme asiaa:

1. Pääsysopin oikeuden molempiin puheryhmiin.
2. Sinulta erillisen ristikytkentäoikeuden.
3. Luvan pelastus- tai lainvalvontaviranomaiselta. Viranomaisen nimi ja organisaatio kirjataan.

Kytkentä kestää enintään 24 tuntia, ja kaikki, joita se koskee, näkevät ilmoituksen. Sinä päätät, sallitaanko se klusterissasi lainkaan.
