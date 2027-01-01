[English](../../guides/radio-node-admin.md) | **Suomi**

# LFMconnect: radiosolmujen ylläpitäjän ohje

Versio 0.20 · 1.1.2027 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai (valintasi mukaan) mikä tahansa uudempi versio (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.20. Englanninkielinen asiakirja on ensisijainen.*

Radiosolmu on pieni tietokone yhden tai useamman radion vieressä. Se yhdistää radiot LFMconnectiin internetin kautta. Radiosolmujen ylläpitäjänä lisäät radiosolmuja ja radioita, autat niiden asennuksessa ja vaihdat ne, kun ne hajoavat.

**Tästä versiosta.** LFMconnect tukee kahta oikeaa radion liitäntäkorttia: **Repeater Builder RIM-Lite** ja **Repeater Builder RIM-Maxtrac**. **Yhtään oikeaa korttia tai radiota ei ole vielä kokeiltu**, vain simuloituja kortteja. Valmiita levykuvia on kokeiltu vain virtuaalikoneissa. Raspberry Pi:n ensimmäisiä hetkiä ennen Linuxin käynnistymistä ei ole kokeiltu niissäkään. Raspberry Pi Zero 2 W:tä ja Wi-Fiä on kokeiltu vain emulaattorissa, ei oikealla Zero 2 W:llä eikä oikeassa Wi-Fi-verkossa. Testiversiossa radiosolmujen ylläpitäjän oikeudet ovat vain klusterin ensimmäisellä pääkäyttäjällä.

**Mikä julkaisu.** Ohje kuvaa julkaisun 0.15.2 jälkeistä ensimmäistä julkaisua. Julkaisuissa 0.14.0–0.15.2 ei ole [RIM-Maxtrac-korttia](#kortti-joka-voi-vaihtaa-kanavaa). Julkaisujen 0.13.0 ja 0.13.1 radiosolmut eivät myöskään siirry [toiseen ohjaussolmuun](#useita-ohjaussolmuja). Julkaisuissa 0.11.0 ja 0.12.0 ei ole myöskään [kaikkien lähetysten yhteistä](#miten-radiosolmu-toimii) 20 minuutin rajaa. Julkaisuissa 0.8.0–0.10.0 ei ole myöskään Wi-Fiä eikä tukea Raspberry Pi Zero 2 W:lle. Muuten ne toimivat samalla tavalla. Julkaisut 0.5.1–0.7.2 lähettävät radioiden puheen vain TCP:llä eivätkä näytä tilaa [**Yhdistetty ilman UDP:tä**](#tarkista-yhteys). Julkaisussa 0.5.0 ja sitä vanhemmissa ei ole [radion tietoja](#kirjaa-radion-tiedot). Julkaisussa 0.3.0 ovat radioiden liitäntäkortit mutta ei valmiita levykuvia, itsestään tapahtuvia päivityksiä eikä puheaikarajaa. Asenna sen solmut [Debianiin](#debian-13-tai-64-bittinen-raspberry-pi-os-on-jo-asennettu). Julkaisussa 0.2.0 ja sitä vanhemmissa on vain simuloitu radio, ja jokaisessa solmussa on tasan yksi radio. Jos päivität niistä, lue ensin [Päivitä julkaisusta 0.2.0 tai vanhemmasta](#päivitä-julkaisusta-020-tai-vanhemmasta). Suomenkielinen käyttöliittymä on julkaisusta 0.13.0 alkaen.

## Miten radiosolmu toimii

- Solmu ottaa itse yhteyden ohjaussolmuun. Se toimii kotireitittimen, mobiiliyhteyden tai palveluntarjoajan jaetun osoitteen (CGNAT) takana. Siellä ei tarvitse avata eikä ohjata portteja. Katso [Tarkista yhteys](#tarkista-yhteys).
- Yhdessä solmussa voi olla useita radioita. Jokaisella radiolla on oma **liitäntäkortti**, joka yhdistää radion tietokoneeseen.
- Jokainen radio kuuluu yhteen puheryhmään. Se saa puheryhmältä verkkotyyppinsä, esimerkiksi RHA68.
- Radio lähettää vain, kun solmulla on toimiva yhteys. Jos yhteys katkeaa, lähetys loppuu noin sekunnissa.
- Ohjaussolmu katkaisee jokaisen puheenvuoron [puheaikarajaan](#aseta-puheaikaraja). Solmu itse katkaisee jokaisen lähetyksen viimeistään 2 minuutin kuluttua.
- Solmu laskee myös kaiken ajan, jonka radio lähettää. Aika, jolloin radio ei lähetä, vähentää laskuria yhtä paljon, joten tavallinen liikenne ei koskaan yllä rajaan. Kun laskuri on 20 minuutissa, solmu katkaisee lähetyksen, eikä radio voi lähettää minuuttiin.
- Solmu ei voi lähettää, ennen kuin olet lisännyt siihen radion.

## Lisää radiosolmu

1. Kirjaudu sisään ja valitse **Hallinta**.
2. Etsi **Lisää radiosolmu**. Kirjoita nimi, joka kertoo, missä solmu on, esimerkiksi `Mäki`. Testiversiossa nimeä ei voi muuttaa myöhemmin.
3. Valitse **Lisää ja tee koodi**.
4. Tallenna liittämiskoodi valitsemalla **Tallenna tiedostona**.

![Esimerkki liittämiskoodista](images/enrolment-code.png)

*Tämä koodi on vain esimerkki testiklusterista, jota ei enää ole. QR-koodissa on sama teksti.*

Koodi toimii kerran 7 päivän ajan. Ennen kuin se on käytetty, kuka tahansa sen haltija voisi liittää oman tietokoneensa tänä solmuna, joten lähetä se yksityisesti. Jos koodi vanhenee tai joutuu vääriin käsiin, valitse **Uusi koodi**. Vanha koodi lakkaa silloin toimimasta.

## Asenna solmu

Jokaisella julkaisulla 0.4.0:sta alkaen on kaksi valmista levykuvaa [julkaisusivulla](https://github.com/lfmsoftware/lfmconnect/releases).

| Tiedosto | Mihin |
| --- | --- |
| `lfmconnect-node-pc_VERSION.img.xz` | USB-tikku, joka asentaa pienet tietokoneet, joissa on x86-64-suoritin ja UEFI, kuten Dell Wyse 3040 ja 5070 sekä Fujitsu Futro S740. Levyn on oltava vähintään 8 Gt |
| `lfmconnect-node-rpi_VERSION.img.xz` | Vähintään 8 Gt:n muistikortti malleille Raspberry Pi 4, 5 ja [Zero 2 W](#raspberry-pi-zero-2-w) |

Levykuvasta asennettu solmu [päivittää itsensä](#päivitykset).

### Kirjoita levykuva

Tämä onnistuu Windowsissa, Macissa tai Linuxissa.

1. Asenna [Raspberry Pi Imager](https://www.raspberrypi.com/software/). Sillä voi kirjoittaa molemmat levykuvat. Älä pura tiedostoa.
2. Valitse käyttöjärjestelmäksi **Use custom** ja sitten levykuvatiedosto. Valitse tikku tai kortti. **Kaikki siltä poistetaan.** Jos Imager tarjoaa asetusten muuttamista, vastaa **No**.
3. Irrota tikku tai kortti ja laita se takaisin. Näkyviin tulee pieni levyasema **LFMCONNECT**. Jos Windows haluaa alustaa toisen osan, vastaa **Peruuta**.
4. Kopioi liittämiskoodi `lfmconnect-enrol.txt` asemaan LFMCONNECT.
5. Jos Raspberry Pi käyttää Wi-Fiä, [täytä Wi-Fi-asetukset](#käytä-wi-fiä-raspberry-pissä) samaan asemaan.
6. Poista asema turvallisesti.

Säilytä tikkua tai korttia yhtä huolellisesti kuin koodia, kunnes se on käytetty. Solmu poistaa koodin, kun se on ottanut koodin käyttöön. USB-tikkua voi käyttää uudelleen seuraavaan solmuun uuden koodin kanssa.

### Käytä Wi-Fiä Raspberry Pi:ssä

**Kaapeli on Wi-Fiä luotettavampi,** joten käytä sitä, kun voit. Muuten:

1. Avaa aseman LFMCONNECT tiedosto `lfmconnect-wifi.txt` tekstieditorissa, esimerkiksi Muistiossa.
2. Täytä kolme riviä ja tallenna tiedosto. `country` on sen maan kaksikirjaiminen tunnus, jossa solmu on:

```
name=My network
password=the password of the network
country=FI
```

- Solmu liittyy verkkoihin, joissa on WPA2-salasana, myös silloin, kun verkko sallii sekä WPA2:n että WPA3:n.
- Se ei voi liittyä avoimiin verkkoihin, vain WPA3:n salliviin verkkoihin eikä verkkoihin, jotka kysyvät käyttäjänimeä tai näyttävät kirjautumissivun.
- Kun sekä kaapeli että Wi-Fi toimivat, solmu käyttää kaapelia.

Solmu poistaa tiedoston, kun se on ottanut asetukset käyttöön. Jos haluat muuttaa niitä myöhemmin, laita kortti tietokoneeseen, kirjoita asemaan LFMCONNECT uusi `lfmconnect-wifi.txt`, jossa on samat kolme riviä, ja käynnistä solmu kortilta uudelleen.

### Raspberry Pi Zero 2 W

Se on pieni ja edullinen ja sopii testisolmuksi tai sisätiloihin, joissa on hyvä Wi-Fi. **Valitse Raspberry Pi 4 tai 5 solmuun, johon muut luottavat.** Vanhemmat Zero ja Zero W eivät toimi.

- Se liittyy vain **2,4 GHz:n** Wi-Fi-verkkoihin.
- Kytke liitäntäkortti mikro-USB-liittimeen, jossa lukee **USB**, sovittimella mikro-USB:stä (OTG) tavalliseen USB-liittimeen. Toinen liitin, **PWR IN**, on virtalähdettä varten.
- Jos haluat käyttää verkkokaapelia, kytke USB-jakaja, jossa on Ethernet-portti, ja liitäntäkortti samaan jakajaan.
- Pidä piirilevyn se pää, jossa antenni on, kaukana metallista ja radion antennista.

### Käynnistä Raspberry Pi

Laita kortti paikalleen, kytke verkkokaapeli, jos käytät sellaista, ja sitten virta. Verkon on annettava osoitteet automaattisesti (DHCP). Solmun tilana pitäisi olla **Yhteydessä** muutaman minuutin kuluttua. Näyttö kertoisi, miten käynnistys etenee, mutta et tarvitse sitä.

**Jos Raspberry Pi 4 ei käynnisty**, sen piirilevyn käynnistysohjelma voi olla vanhempi kuin 25.11.2022. Päivitä se kerran: valitse Raspberry Pi Imagerissa **Misc utility images**, **Bootloader**, **SD Card Boot** ja kirjoita se toiselle kortille. Käynnistä Pi sillä ja odota, kunnes vihreä valo vilkkuu tasaisesti. Laita sitten radiosolmun kortti takaisin.

### Asenna pieni tietokone

1. Kytke näyttö, näppäimistö ja verkkokaapeli ja laita tikku paikalleen.
2. Aseta tietokoneen asetuksissa, että kone käynnistyy itsestään, kun virta palaa. Dellissä paina käynnistyessä F2 ja aseta *AC Recovery* arvoon *Power On*.
3. Käynnistä tikulta. Dellissä paina F12 ja valitse tikku. Secure Boot saa olla päällä.
4. Näyttö kertoo, mikä levy tyhjennetään. Tarkista se, kirjoita `ERASE` ja paina Enter. **Tämä tyhjentää tietokoneen.** Mikään muu vastaus ei muuta mitään.
5. Kun näyttö kertoo asennuksen olevan valmis, paina Enter. Odota, kunnes tietokone on sammunut, irrota tikku ja käynnistä tietokone.

Solmun tilana pitäisi olla **Yhteydessä** minuutin tai kahden kuluttua. Se ei enää tarvitse näyttöä eikä näppäimistöä.

### Debian 13 tai 64-bittinen Raspberry Pi OS on jo asennettu

Voit myös asentaa pelkän ohjelman, mutta **sellainen solmu ei päivitä itseään**. Kopioi koodi ja paketti tietokoneeseen. Valitse Raspberry Pihin `arm64` ja tavalliseen tietokoneeseen `amd64`:

```sh
sudo install -D -m 0600 lfmconnect-enrol.txt /etc/lfmconnect/enrol.txt
sudo apt install ./lfm-node_VERSION_arm64.deb
```

## Tarkista solmu

Valitse kohdassa **Hallinta** painike **Päivitä** ja etsi solmu:

| Tila | Merkitys |
| --- | --- |
| Odottaa liittämistä | Koodia ei ole vielä käytetty |
| Yhteydessä | Solmu on yhteydessä |
| Ei yhteyttä | Solmu on ollut yhteydessä mutta ei ole nyt |

Sivu näyttää myös solmun tietokoneen, version ja ne liitäntäkortit, joita mikään radio ei käytä.

## Lisää radio

**Etkö ole koskaan ennen kytkenyt tällaista korttia tai radiota?** Noudata silloin ohjetta [Ensimmäinen koe oikealla radiolla](https://github.com/lfmsoftware/lfmconnect/blob/main/docs/fi/first-radio-test.md) yhdessä paikan päällä olevan henkilön kanssa. Siinä kerrotaan kaapelista, testataan kortti ensin yksinään ja lähetetään ensin keinokuormaan.

Puheryhmän on oltava olemassa ja solmun yhteydessä. Kytke kortti solmuun ja valitse **Päivitä**.

1. Valitse solmun kohdalta **Lisää radio**.
2. Kirjoita radiolle nimi ja valitse sen puheryhmä. Testiversiossa niitä ei voi muuttaa myöhemmin, joten tarkista molemmat.
3. Valitse **Liitäntäkortti** ja sen **Tyyppi**.
4. Jätä muut asetukset toistaiseksi ennalleen. **Pidä lähetystaso 10 prosentissa**, kunnes olet testannut sen.
5. Valitse **Lisää radio**.

![Radion lisäämislomake](images/add-radio.png)

*Tässä solmussa on simuloitu kortti, joka sopii hyvin harjoitteluun.*

Jos kortin kohdalla lukee **tunnistetaan USB-portista**, solmu tuntee sen vain portin perusteella. Pidä kortti samassa portissa tai valitse se uudelleen, jos siirrät sen.

### Kortti, joka voi vaihtaa kanavaa

Useimpien korttien kanssa jonkun on vaihdettava radion kanava käsin paikan päällä. **Repeater Builder RIM-Maxtrac** voi vaihtaa sen LFMconnectista, ja kanavia voi olla enintään 4. Kortti kiinnitetään suoraan monien Motorolan ajoneuvoradioiden lisälaiteliittimeen. **Sitä ei ole koskaan kokeiltu oikealla kortilla tai radiolla.**

1. **Päivitä ensin.** Pyydä ohjaussolmun ylläpitäjää tekemään varmuuskopio ja päivittämään kaikki ohjaussolmut. Myös radiosolmussa on oltava sama julkaisu. Vanhemmat julkaisut eivät tunne tätä korttia, eikä **ohjaussolmussa voi palata niihin** sen jälkeen, kun olet valinnut kortin.
2. **Ohjelmoituta radio korttia varten.** Teknisessä käsikirjassa kerrotaan, [mitä mikin nasta tekee](https://github.com/lfmsoftware/lfmconnect/blob/main/docs/fi/manual/technical-manual.md#kanavan-vaihtaminen-rim-maxtrac-kortilla). LFMconnect ei ohjelmoi radiota. Poista Motorola CM360:ssa nastan 9 hätätoiminto käytöstä, koska tämä kortti voi käynnistää sen.
3. Valitse radiolle tyyppi **Repeater Builder RIM-Maxtrac**.
4. **Käännä radion oma kanavanvalitsin kanavalle 4 ja jätä se siihen.** Jos joku kääntää sitä, LFMconnectin kanava 4 on sen jälkeen jokin muu kanava, eikä sivu näe sitä. Kiinnitä radioon lappu, joka kertoo tästä.
5. Kirjaa kanavat 1–4 kohtaan [**Tiedot**](#kirjaa-radion-tiedot) samoilla numeroilla kuin radiossa.
6. **Tee käsikirjan saman luvun tarkistukset** keinokuorman kanssa, ennen kuin radioon kytketään antenni.

Solmu muistaa kanavan, kun se käynnistyy uudelleen. Kun solmun ohjelma on pysäytetty tai kortissa ei ole virtaa, radio voi olla eri kanavalla kuin sivu näyttää.

### Tarkista yhteys

Radion rivi kohdassa **Hallinta** näyttää, miten sen puhe kulkee:

| Tila | Merkitys |
| --- | --- |
| Yhdistetty | Puhe kulkee UDP:llä. Tämä on paras tapa |
| Yhdistetty ilman UDP:tä | Radio toimii, mutta sen puhe kulkee TCP:llä ja pätkii herkemmin huonolla yhteydellä |
| Ei yhteyttä | Radiota ei voi nyt käyttää |

Jos paikan verkko rajoittaa lähtevää liikennettä, pyydä verkon omistajaa sallimaan nämä klusterin jokaiseen ohjaussolmuun:

| Lähtevä portti | Mihin tarvitaan |
| --- | --- |
| TCP 8444 | Kaikkeen. Ilman sitä solmu ei toimi |
| UDP 8443 | Parhaaseen ääneen |

**Yhdistetty ilman UDP:tä** näkyy myös, jos solmun julkaisu on 0.7.2 tai vanhempi. Tarkista solmun versio, ennen kuin etsit vikaa verkosta.

Tätä on testattu simuloidun reitittimen takana mutta ei vielä oikealla mobiili- tai satelliittiyhteydellä.

### Useita ohjaussolmuja

Jos klusterissa on useita ohjaussolmuja, radiosolmu saa luettelon niistä kaikista. Kun se menettää käyttämänsä ohjaussolmun, se siirtyy itse seuraavaan kaikkien radioidensa kanssa.

- **Se lopettaa ensin lähetyksen.** Käynnissä oleva puheenvuoro päättyy.
- **Se pysyy uudessa**, kunnes sekin vikaantuu.
- **Sivulla Hallinta näkyy, missä se on,** esimerkiksi **Yhteydessä, ohjaussolmu cn2.lfmconnect.example.com**. Lukemat, testilähetys ja **Tallenna raportti** toimivat vain siinä ohjaussolmussa. Käytä niitä avaamalla sen verkko-osoite. Asetuksia muutetaan vain pääohjaussolmussa.
- **Solmu tarvitsee julkaisun 0.14.0 tai uudemman.** Levykuvasta asennetut solmut päivittyvät itse. Päivitä muut käsin.

Tätä on testattu yhdellä tietokoneella mutta ei vielä oikeilla radioilla tai palvelimilla.

## Säädä tasot

Kun olet lisännyt radion, sivu näyttää sen tilan reaaliajassa. Voit palata näkymään painikkeella **Asetukset**. Valitse jokaisen muutoksen jälkeen **Tallenna**, niin voit kokeilla sitä.

![Radion asetukset testilähetyksen aikana](images/radio-setup.png)

*Radio lähettää testiääntä.*

| Asetus | Miten se asetetaan |
| --- | --- |
| Vastaanottotaso | Normaalin puheen huippujen pitäisi olla noin −12 dB |
| Vahvista heikkoa vastaanottosignaalia | Vain jos vastaanottotaso on suurimmillaan ja ääni on silti heikko |
| Lähetystaso | Aloita 10 prosentista. Nosta pienin askelin ja tee jokaisen jälkeen testilähetys |
| Kun radio vastaanottaa, sen kohinasalvan linja on | Valitse toinen arvo, jos sivulla lukee hiljaisuudessa **Kohinasalpa auki** ja kutsun aikana **Kohinasalpa kiinni** |
| Radio voi vastaanottaa lähettäessään, kuten toistin | Jätä pois päältä, jos radio on tavallinen |

**Testilähetys** lähettää ääntä 5 sekuntia. Valitse painike uudelleen, kun se kysyy vahvistusta. **Radio todella lähettää**, joten noudata [turvallisuussääntöjä](#turvallisuus-ja-lupa-lähettää) ja varmista, että ensimmäisellä kerralla joku on radion vieressä. Testilähetys ei käynnisty, jos radio on käytössä.

Testaa radio sitten päivystäjän kanssa:

1. Radion kohdalla pitäisi puheryhmäpaneelissa lukea **valmis**.
2. Puhu puheryhmään. Radion kohdalla pitäisi lukea **lähettää**, ja lähetyksen pitäisi loppua, kun vapautat painikkeen.
3. Pyydä jotakuta kutsumaan toisella radiolla. Paneelissa pitäisi lukea **vastaanottaa**, ja sinun pitäisi kuulla kutsu.

### Kirjaa radion tiedot

Valitse radion vierestä **Tiedot** ja kirjaa, miten radio on ohjelmoitu. Silloin päivystäjät näkevät sen kanavan nimet ja taajuuden. **Tämä ei ohjelmoi radiota** eikä muuta sen taajuutta tai tehoa, joten kopioi arvot radion omasta ohjelmoinnista.

![Radion Mäki tiedot](images/radio-details.png)

*Tämä kortti voi vaihtaa kanavaa. Nimet ja tehot ovat esimerkkejä.*

1. Kirjoita **radion malli** ja valitse, miten sen kanavan voi vaihtaa.
2. Lisää kanavat. Valitse RHA68-radion kanavat kohdasta **Lisää RHA68-kanava**. Se täyttää valmiiksi virallisen nimen, esimerkiksi RHA CH12, ja taajuuden. Valitse muita varten **Lisää kanava**.
3. Tarkista jokainen kanava:

| Kenttä | Mitä siihen kirjoitetaan |
| --- | --- |
| Numero | Kanavan numero radiossa. Kortti, joka voi vaihtaa kanavaa, valitsee kanavan sen perusteella, joten numeron on oltava oikein |
| Virallinen nimi | Kanavan nimi kaikkialla, esimerkiksi RHA CH12 |
| Taktinen nimi, jos on | Miksi tämän radion käyttäjät kutsuvat kanavaa juuri nyt, esimerkiksi SAR OPS 1. Nimi koskee vain tätä radiota. Päivystäjät näkevät molemmat nimet: SAR OPS 1 (RHA CH12) |
| Vastaanotto ja lähetys | Taajuudet megahertseinä. Jätä **Lähetys** tyhjäksi, jos se on sama |
| Modulaatio, teho ja CTCSS | Kuten radioon on ohjelmoitu. Vain ylläpitäjät näkevät ne |
| Vain kuunteluun, ei koskaan lähetä | Valitse tämä, jos kanavalla ei saa lähettää kukaan. Silloin ohjaussolmu ei käynnistä radion lähetystä sillä |

4. Jos kortti ei voi vaihtaa kanavaa, kuten RIM-Lite, valitse **Radio on nyt kanavalla**. Sivu ei näe, mitä radioon on valittu, joten korjaa tämä aina, kun joku kääntää radion nuppia.
5. Valitse **Tallenna**. Radion yhteys säilyy.

- **Kun luettelo on olemassa, päivystäjät voivat valita vain sen kanavia.** Kirjaa jokainen kanava, jota he tarvitsevat.
- **”Vain kuunteluun” on vain niin oikein kuin luettelosi.** Jos radio on eri kanavalla kuin sivu sanoo, se saattaa lähettää siellä. Jos kanavalla ei saa koskaan lähettää kukaan, estä lähetys myös radion omassa ohjelmoinnissa.
- **RHA68-kanavien luettelo** on Traficomin määräyksestä 15 AW/2026 M, kohdasta 11.3. Tarkista sieltä, kuka saa käyttää kanavaa, missä ja millä teholla.
- **Pyydä ohjaussolmun ylläpitäjältä varmuuskopio, ennen kuin tallennat tietoja ensimmäisen kerran.** Sen jälkeen ohjaussolmussa ei voi palata julkaisuun 0.5.0 tai vanhempaan.

### Aseta puheaikaraja

Jokaisella puheenvuorolla on aikaraja, jotta jumiin jäänyt painike ei voi pitää radiota lähettämässä. Klusterin pääkäyttäjä asettaa rajan puheryhmälle, aluksi 1 minuutin. Voit antaa radiolle lyhyemmän rajan, esimerkiksi jos se kuumenee pitkissä lähetyksissä.

1. Etsi kohdasta **Hallinta** radio solmunsa taulukosta.
2. Valitse aika sarakkeesta **Puheaikaraja**. **Ryhmän raja** tarkoittaa, että radiolla ei ole omaa rajaa.

**Muuta rajaa, kun kukaan ei puhu,** koska radio käynnistyy uudelleen ja mahdollinen lähetys päättyy. Pienin raja koskee koko puheryhmää, joten kerro siitä klusterin pääkäyttäjälle ja päivystäjille.

Solmun oma ajastin pysäyttää lähettimen viimeistään 2 sekuntia radion oman rajan jälkeen, vaikka ohjaussolmu ei tekisi sitä.

**Radio, joka vastaanottaa rajaa pidempään, mykistetään**, kunnes sen kanava hiljenee, ja sen paneelissa lukee **puheaika ylittyi**. Jos näin käy usein, etsi jumiin jäänyttä painiketta tai kanavan häiriötä tai tarkista kohinasalpa.

### Harjoittele ilman korttia

Tämä toimii vain solmussa, jossa olet itse asentanut ohjelman Debianiin tai Raspberry Pi OS:ään. Aseta tiedostoon `/etc/lfmconnect/node.env` arvo `LFM_OPTIONS=-sim-parrot` ja käynnistä solmu uudelleen. Silloin se tarjoaa yhtä simuloitua korttia eikä käytä oikeita. Simuloitu radio toistaa jokaisen puheenvuoron, joten kuulet omat sanasi. Siinä on 7 kanavaa, joten voit harjoitella myös niiden vaihtamista ja tietojen kirjaamista. Kun haluat taas käyttää oikeita kortteja, tyhjennä asetus ja käynnistä solmu uudelleen.

## Poista radio tai solmu

![Solmu Mäki, jossa on yksi radio](images/radio-nodes.png)

- **Poista** poistaa radion. Samalla poistuvat vain tätä radiota varten annetut oikeudet.
- **Poista solmu** poistaa solmun. Painike näkyy, kun solmussa ei ole radioita.

Molemmissa painike on valittava uudelleen vahvistukseksi.

## Vaihda solmu

Toimi näin, kun solmu on hajonnut, kadonnut tai varastettu. Radiot säilyttävät nimensä, puheryhmänsä, asetuksensa ja oikeutensa.

1. Etsi solmu kohdasta **Hallinta** ja valitse **Vaihda solmu**.
2. Valitse painike uudelleen, kun se kysyy **Katkaistaanko nykyisen solmun yhteys?**
3. Tallenna uusi koodi ja asenna uusi tietokone sen avulla. Jos pidät levykuvasta asennetun tietokoneen, kopioi koodi sen sijaan USB-tikulle, laita tikku tietokoneeseen ja käynnistä se uudelleen.
4. Kytke kortit ja katso saraketta **Liitäntäkortti**. Jos siinä lukee **Korttia ei löydy**, valitse **Asetukset** ja valitse kortti uudelleen.

Vanhan solmun yhteys katkeaa heti. Jos solmu on varastettu, tee vaiheet 1 ja 2 välittömästi, vaikka uutta tietokonetta ei vielä olisi.

## Pidä huolta solmuista

### Päivitykset

Levykuvasta asennettu solmu saa uudet versiot ohjaussolmulta. **Sinun ei tarvitse tehdä mitään**, ja Debianin tietoturvakorjaukset tulevat samaa tietä.

1. Kun ohjaussolmu on päivitetty, se tarjoaa uutta versiota solmuilleen, yhdelle kerrallaan.
2. Solmu lataa ja asentaa version samalla, kun radiot toimivat tavalliseen tapaan.
3. Kun kaikki radiot ovat olleet hiljaa 10 minuuttia, solmu käynnistyy uudelleen. Sen radiot ovat poissa minuutin tai kaksi.
4. Jos uusi versio ei saa yhteyttä ohjaussolmuun 15 minuutissa, solmu palaa itsestään edelliseen versioon.

Solmun paneeli kohdassa **Hallinta** näyttää, miten päivitys etenee, esimerkiksi ”on asennettu ja käynnistyy, kun kaikki radiot ovat olleet hiljaa 10 minuuttia”. Jos siinä lukee ”ei toiminut, joten käytössä on taas edellinen versio”, solmu toimii edelleen. Muut solmut eivät silloin saa kyseistä versiota, ja solmu yrittää sitä uudelleen vuorokauden kuluttua. Tallenna raportti ja kerro projektille.

Muut solmut odottavat myös silloin, jos solmu ei palaa uudelleenkäynnistyksen jälkeen tai jos sen radio ei ole koskaan hiljaa 10 minuuttia. Jos solmu jää pois, pyydä jotakuta paikan päällä katkaisemaan siitä virta ja kytkemään se takaisin. Jos se ei auta, [vaihda solmu](#vaihda-solmu) ja pyydä ohjaussolmun ylläpitäjää käynnistämään ohjaussolmu uudelleen, jotta muut voivat jatkaa.

Solmu hyväksyy vain projektin avaimella allekirjoitetut versiot.

### Etsi vika

Levykuvasta asennettuun solmuun ei pääse verkon kautta, eikä sen näppäimistölläkään voi kirjautua. Sen näytöltä näkee, saadaanko verkkoon ja ohjaussolmuun yhteys. Jos sinun on kirjauduttava:

1. Tee tekstitiedosto `admin-password.txt`, jossa on yhdellä rivillä vähintään 12 merkin salasana. Kopioi se USB-tikulle.
2. Laita tikku solmuun, katkaise virta ja kytke se takaisin. Solmu poistaa tiedoston.
3. Paina Alt+F2 ja kirjaudu käyttäjänä `lfmadmin`.

| Tehtävä | Miten, solmussa itsessään |
| --- | --- |
| Seuraa lokia | `sudo journalctl -fu lfm-node`. Levykuvasta asennetussa solmussa loki katoaa uudelleenkäynnistyksessä |
| Luettele liitäntäkortit | `lfm-node -cards`. Tämä ei voi lähettää |
| Muuta asetuksia, vain ilman levykuvaa asennetussa | Muokkaa tiedostoa `/etc/lfmconnect/node.env` ja suorita sitten `sudo systemctl restart lfm-node` |
| Päivitä, vain ilman levykuvaa asennetussa | Asenna uudempi paketti samalla tavalla kuin ensimmäinen |

Hallintasivun **Tallenna raportti** tekee tekstitiedoston, joka kertoo solmusta, sen korteista ja viimeaikaisista lukemista. Siinä ei ole nimiä, osoitteita, avaimia eikä sarjanumeroita. Lue se, ennen kuin lähetät sen jollekulle, joka auttaa sinua.

**Kirjoita muistiin päivä, jona liität kunkin solmun.** Solmun varmenne on voimassa kaksi vuotta, eikä testiversio osaa uusia sitä. Vaihda varmenne ennen sitä painikkeella **Vaihda solmu** ja uudella koodilla.

### Päivitä julkaisusta 0.2.0 tai vanhemmasta

1. Pyydä ohjaussolmun ylläpitäjää ensin varmuuskopioimaan ja päivittämään ohjaussolmu. **Ilman varmuuskopiota siinä ei voi palata julkaisuun 0.2.0 tai vanhempaan.**
2. Solmut, joita et ole päivittänyt, toimivat kuten ennenkin.
3. Päivitä solmu uudella paketilla. Jos haluat itsensä päivittävän solmun, asenna se sen sijaan uudelleen levykuvasta painikkeen **Vaihda solmu** avulla. Kummallakin tavalla solmun radio säilyttää nimensä, puheryhmänsä ja oikeutensa, mutta **se ei voi lähettää, ennen kuin valitset sille liitäntäkortin** painikkeella **Asetukset**.
4. Päivitetty solmu ei enää käynnisty simuloidulla radiolla. Jos haluat sellaisen, katso [Harjoittele ilman korttia](#harjoittele-ilman-korttia).

## Jos jokin menee vikaan

| Ongelma | Mitä tehdä |
| --- | --- |
| Solmun tilana on edelleen ”Odottaa liittämistä” | Tarkista verkkokaapeli ja internetyhteys. Levykuvasta asennettuun solmuun kytketty näyttö kertoo, mikä on vialla. Jos koodi on vanhentunut, tee uusi |
| Raspberry Pi ei liity Wi-Fi-verkkoon | Sen näytöllä lukee ”No connection to the Wi-Fi network”. Tarkista, että verkko on [sopivaa tyyppiä](#käytä-wi-fiä-raspberry-pissä) ja Zero 2 W:n kanssa 2,4 GHz:n verkko. Kirjoita sitten kortille uusi `lfmconnect-wifi.txt`, jossa on oikea nimi ja salasana, tai käytä kaapelia |
| Solmuun ei ole yhteyttä | Pyydä jotakuta paikan päällä tarkistamaan virta ja verkko. Solmu yhdistää itsestään uudelleen |
| Puheryhmäpaneelissa lukee ”radioliitäntä puuttuu”, tai tilana on **Korttia ei löydy** | Tarkista USB-kaapeli ja se, että kortti on samassa portissa kuin ennen. Jos se on siirretty, valitse se uudelleen kohdassa **Asetukset** |
| Valittavana ei ole liitäntäkorttia | Kytke kortti ja valitse **Päivitä**. Solmussa komento `lfm-node -cards` näyttää kortit ja syyn, miksi jotakin ei voi käyttää |
| Radion vieressä lukee **Ei määritetty** | Valitse **Asetukset** ja liitäntäkortti |
| ”Radio on käytössä, tai sen liitäntäkortti puuttuu” | Odota, kunnes kukaan ei puhu. Jos se ei auta, tarkista kortti ja kohinasalvan asetus |
| ”Radio on kanavalla, joka on vain kuunteluun” | Vaihda kanavaa tai korjaa sen tiedot kohdassa **Tiedot** |
| ”Ei onnistu: kanava ei ole radion kanavaluettelossa” | Lisää kanava kohdassa **Tiedot** |
| Puheryhmäpaneelissa lukee ”puheaika ylittyi” | Radio on vastaanottanut liian pitkään. Katso [Aseta puheaikaraja](#aseta-puheaikaraja) |
| Radio lähettää, vaikka sen ei pitäisi | Katkaise siitä virta heti ja kerro projektille, mitä tapahtui |
| Radion vieressä lukee **Yhdistetty ilman UDP:tä** | Katso [Tarkista yhteys](#tarkista-yhteys). Jos kaikissa radioissa lukee niin, ota yhteyttä ohjaussolmun ylläpitäjään |
| Mihinkään solmuun ei ole yhteyttä | Ota yhteyttä ohjaussolmun ylläpitäjään |
| ”Radiosolmu on yhteydessä ohjaussolmuun …” | Avaa lukemia ja testejä varten sen hallintasivu. Katso [Useita ohjaussolmuja](#useita-ohjaussolmuja) |
| Tietokone ei käynnisty tikulta | Tarkista, että se on asetettu käynnistymään UEFI-tilassa, ja valitse tikku sen käynnistysvalikosta. Jos se ei auta, kirjoita tikku uudelleen |
| ”There was no enrolment code on the USB stick” | Tikulla ei ollut liittämiskoodia. Kopioi koodi USB-tikulle, laita se tietokoneeseen ja käynnistä tietokone |
| Raspberry Pi 4 ei käynnisty | Katso [Käynnistä Raspberry Pi](#käynnistä-raspberry-pi) |

Solmun oma näyttö on englanninkielinen.

## Turvallisuus ja lupa lähettää

- Etäohjattu radio voi lähettää milloin tahansa. Kukaan ei saa koskea antenniin, kun radio on päällä.
- **Älä jätä radiota päälle ilman valvontaa**, ennen kuin olet testannut, että kortti lopettaa lähetyksen, kun ohjelma pysähtyy. Ensimmäisen kokeen vaihe 7 näyttää, miten se tehdään.
- Aseta radion oma lähetysaikaraja, jos siinä on sellainen. Se toimii, vaikka kaikki muu pettäisi.
- Tarkista, että lupasi sallii etäkäytön. RHA68-radioille se on Suomessa mahdollista Traficomin myöntämällä kiinteän tukiaseman luvalla. Jokaisen organisaation on tarkistettava oma lupansa.
- Pysäytä radio heti katkaisemalla siitä virta paikan päällä.

## Suunnitteilla

- **Lisää kortteja.** Muita USB-kortteja ja Raspberry Pi:n lisäkortteja.
- **Kanavan vaihto oikeassa radiossa.** Ensimmäinen radio on Motorola CM360, jossa voi valita enintään 4 kanavaa. [RIM-Maxtracia](#kortti-joka-voi-vaihtaa-kanavaa) on vielä kokeiltava sen kanssa.
