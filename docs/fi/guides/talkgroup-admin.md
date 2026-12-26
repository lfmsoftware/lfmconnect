[English](../../guides/talkgroup-admin.md) | **Suomi**

# LFMconnect: puheryhmän ylläpitäjän ohje

Versio 0.8 · 26.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai (valintasi mukaan) mikä tahansa uudempi versio (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.8. Englanninkielinen asiakirja on ensisijainen.*

Puheryhmän ylläpitäjä huolehtii yhdestä tai useammasta puheryhmästä: niiden nimistä, niihin kuuluvista radioista ja siitä, kuka saa kuunnella ja puhua.

**Tästä versiosta.** Puheryhmän ylläpitäjän roolia on ehdotettu suunnitelmassa, mutta testiversiossa sitä ei ole. Siihen asti klusterin pääkäyttäjä tekee nämä muutokset. Käytä ohjetta nyt puheryhmiesi suunnitteluun ja oikeiden muutosten pyytämiseen.

**Mikä julkaisu.** Ohje kuvaa julkaisun 0.14.0 jälkeistä ensimmäistä julkaisua. Julkaisussa 0.14.0 ja sitä vanhemmissa ei voi nimetä puheryhmää uudelleen, poistaa sitä eikä poistaa käyttäjää vain yhdestä puheryhmästä. Julkaisussa 0.3.0 ja sitä vanhemmissa ei ole myöskään puheaikarajaa. Julkaisuissa 0.1.0 ja 0.1.1 ei voi muuttaa olemassa olevan käyttäjän oikeuksia, eikä niissä ole verkkotyyppiä TEST eikä papukaijaa.

## Mitä rooliin kuuluu

| Tehtävä | Testiversio | Suunnitteilla |
| --- | --- | --- |
| Puheryhmän luominen | Klusterin pääkäyttäjä | Puheryhmän ylläpitäjä |
| Puheryhmän nimeäminen uudelleen tai poistaminen | Klusterin pääkäyttäjä | Puheryhmän ylläpitäjä |
| Käyttöoikeuksien antaminen uudelle käyttäjälle | Klusterin pääkäyttäjä | Puheryhmän ylläpitäjä |
| Käyttäjän oikeuksien muuttaminen tai poistaminen | Klusterin pääkäyttäjä | Puheryhmän ylläpitäjä |
| Puheaikarajan asettaminen | Klusterin pääkäyttäjä | Ei päätetty |
| Papukaijan lisääminen testipuheryhmään | Klusterin pääkäyttäjä | Ei päätetty |
| Useamman puhujan salliminen yhtä aikaa | Ei mahdollista | Puheryhmän ylläpitäjä |
| Tallennuksen käynnistäminen | Ei mahdollista | Pääsysop |
| Hätäristikytkentä | Ei mahdollista | Pääsysop, jolla on ristikytkentäoikeus |

Rooli koskee vain niitä puheryhmiä tai sitä verkkotyyppiä, jotka sinulle on annettu.

## Miten puheryhmä toimii

Puheryhmä on nimetty joukko ihmisiä ja radioita, jotka kuulevat toisensa.

- Kun yksi jäsen puhuu, kaikki muut ryhmässä kuulevat hänet ja jokainen ryhmän radio lähettää puheen.
- Yksi jäsen puhuu kerrallaan. Käyttäjä voi keskeyttää radiosta tulevan kutsun mutta ei toista käyttäjää.
- Jokaisella puheryhmällä on yksi verkkotyyppi, kuten RHA68, radioamatööri (HAM) tai testiverkot (TEST). Vain sen tyypin radiot ja käyttäjät voivat liittyä ryhmään. Tyyppiä ei voi koskaan muuttaa.

Saman puheryhmän kaksi radiota on siis linkitetty toisiinsa: kun toinen kuulee kutsun, toinen lähettää sen. Laita radiot samaan ryhmään vain, jos haluat juuri sitä.

## Suunnittele puheryhmäsi

Päätä ennen puheryhmän pyytämistä:

1. **Tarkoitus.** Mihin ryhmää käytetään? Liikennettä on helppo seurata, kun ryhmällä on yksi tarkoitus.
2. **Nimi.** Valitse lyhyt nimi, jota ihmiset käyttävät radiossa, esimerkiksi `Pelastus 1` tai `Huolto`.
3. **Verkkotyyppi.** RHA68, HAM, tai TEST testejä ja harjoittelua varten.
4. **Radiot.** Mitkä radiosolmut kuuluvat ryhmään? Testiversiossa jokainen radio kuuluu yhteen puheryhmään, eikä sitä voi siirtää.
5. **Ihmiset.** Kuka vain kuuntelee, kuka puhuu ja kuka saa vaihtaa kanavia?

Pidä ryhmien määrä pienenä. Päivystäjät kuulevat kaikki ryhmänsä yhtä aikaa.

### Mitä lähetät klusterin pääkäyttäjälle

| Tieto | Esimerkki |
| --- | --- |
| Puheryhmän nimi | Pelastus 1 |
| Verkkotyyppi | RHA68 |
| Radiosolmut | Mäki |
| Kuuntelijat | Liisa Esimerkki |
| Operaattorit, jotka kuuntelevat ja puhuvat | Matti Esimerkki |
| Päivystäjät, jotka vaihtavat myös kanavia | Pekka Esimerkki |

Uusi käyttäjä tarvitsee lisäksi sähköpostiosoitteen, puhelinnumeron, käyttäjätunnuksen ja RHA68-verkkoa varten RHA68-tunnuksen. Lähetä nämä yksityisesti, koska ne ovat henkilötietoja.

## Luo puheryhmä ja anna käyttöoikeudet

Klusterin pääkäyttäjä tekee tämän kohdassa **Hallinta**. Jos sinulla on myös se rooli:

1. Etsi **Lisää puheryhmä**, kirjoita nimi, valitse verkkotyyppi ja valitse **Lisää puheryhmä**.
2. Etsi **Lisää käyttäjä** ja täytä henkilön tiedot.
3. Valitse puheryhmän verkkotyyppi.
4. Valitse **Kuuntelija**, **Operaattori** tai **Päivystäjä**.
5. Valitse kohdassa **Missä** vaihtoehto **Vain** ja puheryhmän nimi. Toinen vaihtoehto antaa oikeudet verkkotyypin kaikkiin puheryhmiin.
6. Lähetä kutsulinkki kyseiselle henkilölle.

![Puheryhmän lisäämislomake](images/add-talkgroup.png)

Jos käyttäjä on jo olemassa, valitse sen sijaan taulukosta **Käyttäjät** kohta **Muuta oikeuksia**. Testiversiossa käyttäjällä on yksi rooli, joka on voimassa joko kaikissa hänen verkkotyyppiensä puheryhmissä tai yhdessä puheryhmässä. Käyttäjä, jolla on oikeudet verkkotyypin *kaikkiin* puheryhmiin, saa uuden puheryhmän automaattisesti. Klusterin pääkäyttäjä voi poistaa tällaisen käyttäjän yksittäisistä puheryhmistä.

## Tarkista, että kaikki toimii

1. Pyydä kahta jäsentä kirjautumaan sisään ja valitsemaan **Aloita kuuntelu**.
2. Toinen heistä puhuu. Toisen pitäisi kuulla hänet ja nähdä hänen käyttäjätunnuksensa.
3. Jos ryhmässä on radio, tarkista, että siinä lukee **valmis** ja jonkun puhuessa **lähettää**.
4. Pyydä jotakuta, jolla *ei* pitäisi olla oikeuksia, tarkistamaan, ettei hän näe ryhmää.

### Valitse puheaikaraja

Jokainen puheenvuoro päättyy puheryhmän puheaikarajaan, jotta jumiin jäänyt painike ei voi tukkia ryhmää. Raja on aluksi 1 minuutti. Klusterin pääkäyttäjä voi valita sinulle rajaksi 15 sekunnista 3 minuuttiin. Mieti pisintä tavallista viestiäsi ja kerro raja jäsenille. Radiolla voi olla oma, lyhyempi raja, ja pienin raja koskee kaikkia.

### Käytä testipuheryhmää

TEST-tyyppinen puheryhmä on turvallinen paikka harjoitella. Siinä voi olla papukaija, joka toistaa jokaisen puheenvuoron, jotta ihmiset kuulevat, miltä he kuulostavat. Kaikki puheryhmässä kuulevat papukaijan, ja jokainen ryhmän radio lähettää sen puheen. Jäsenet tarvitsevat verkkotyypin TEST mutta eivät RHA68-tunnusta.

## Muuta puheryhmää tai poista se

Klusterin pääkäyttäjä tekee tämän sivun **Hallinta** taulukossa **Puheryhmät**.

| Mitä haluat | Mitä pyydät | Mitä tapahtuu |
| --- | --- | --- |
| Antaa puheryhmälle uuden nimen | **Nimeä uudelleen** | Käyttäjät, radiot ja asetukset säilyvät |
| Nähdä, kenellä on oikeudet | **Käyttäjät** | Luettelo näyttää, mitä kukin saa tehdä |
| Poistaa yhden henkilön | **Käyttäjät** ja sitten **Poista** | Se vaikuttaa heti, jopa kesken puheenvuoron. Henkilö säilyttää muut puheryhmänsä |
| Ottaa saman henkilön takaisin | **Käyttäjät** ja sitten **Palauta** | Henkilöllä on samat oikeudet kuin ennen |
| Lopettaa puheryhmän | **Poista** | Sen radiot on poistettava ensin. Poistoa ei voi perua |

## Pidä huolta puheryhmistäsi

- Käy jäsenluettelo läpi muutaman kerran vuodessa. Klusterin pääkäyttäjä näkee sen taulukon **Puheryhmät** painikkeella **Käyttäjät**. Pyydä poistamaan oikeudet, kun joku lähtee.
- Sopikaa varajärjestelystä siltä varalta, että LFMconnect ei toimi, esimerkiksi radiokanavasta tai puhelinnumerosta.
- Kerro jäsenille, ennen kuin muutat mitään.

## Suunnitteilla: puheryhmäkohtaiset asetukset

- **Yksi tai monta puhujaa.** Voit valita, puhuuko yksi kerrallaan, kuten nyt, vai sekoitetaanko äänet niin, että monta ihmistä kuuluu yhtä aikaa. Sekoitus sopii linkitetyille toistimille.
- **Jäsenet.** Voit itse lisätä ja poistaa jäseniä ja antaa oikeuksia kuunnella ja puhua.
- **Julkinen kuuntelu.** Joidenkin puheryhmien kuuntelun voi avata kaikille verkkosivulla ilman viivettä. Ei ole päätetty, kuka sen hyväksyy.

## Suunnitteilla: tallennus

Tallennukseen tarvitaan *pääsysopin* oikeus, jonka voi antaa vain klusterin pääkäyttäjä. Puheryhmän ylläpitäjä ei saa sitä automaattisesti.

1. Puheryhmästä vastaava henkilö pyytää tallennusta.
2. Puheryhmän pääsysop hyväksyy pyynnön, määrää tallenteiden säilytysajan ja käynnistää tallennuksen.
3. Tallenteet poistetaan automaattisesti, kun säilytysaika päättyy.

Tallenteiden kuuntelu on erillinen oikeus, ja jokaisesta kuuntelukerrasta jää merkintä lokiin. Äänitallenteet ovat henkilötietoja, ja tietosuojasäännöt on ratkaistava ennen kuin tämä toiminto tehdään.

## Suunnitteilla: hätäristikytkentä

Hätäristikytkentä yhdistää eri verkkotyyppien puheryhmiä, esimerkiksi RHA68 ja HAM, rajoitetuksi ajaksi. Tarvitset pääsysopin oikeuden *molempiin* puheryhmiin ja klusterin pääkäyttäjältä erillisen ristikytkentäoikeuden.

1. Hanki lupa pelastus- tai lainvalvontaviranomaiselta.
2. Kirjaa viranomaisen nimi ja organisaatio LFMconnectiin.
3. Valitse puheryhmät ja kytkennän kesto, enintään 24 tuntia.
4. Käynnistä kytkentä. Kaikki, joita se koskee, näkevät ilmoituksen.
5. Lopeta kytkentä heti, kun sitä ei enää tarvita. Muuten se päättyy itsestään, kun aika loppuu.

Jokainen käyttökerta kirjataan lokiin ja raportoidaan. Klusteri voi jättää toiminnon kokonaan pois.
