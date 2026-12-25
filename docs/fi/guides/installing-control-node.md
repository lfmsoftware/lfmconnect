[English](../../guides/installing-control-node.md) | **Suomi**

# LFMconnectin ohjaussolmun asentaminen

Versio 0.2 · 25.12.2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai (valintasi mukaan) mikä tahansa uudempi versio (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.2. Englanninkielinen asiakirja on ensisijainen.*

Tämä asiakirja vie ohjaussolmun tietokoneen valinnasta palvelimeksi, joka on asennettu, suojattu ja valvottu. Se koskee pilvipalvelinta, omaa virtuaalipalvelinta ja erillistä fyysistä tietokonetta. Linuxin komentorivin käytön pitäisi olla sinulle tuttua.

**Tästä versiosta.** Asiakirja kuvaa julkaisua 0.14.0. Se on ensimmäinen, jossa klusterissa voi olla [toinen ohjaussolmu](#lisää-toinen-ohjaussolmu). LFMconnect on testiversio, joten älä käytä sitä tositoimintaan. Kohdassa [Mitä on testattu](#mitä-on-testattu) kerrotaan, mitä on kokeiltu käytännössä.

## Lyhyesti

**Pienin toimiva kokoonpano** on yksi pieni palvelin, jonka julkinen osoite ei muutu:

| | Vähintään | Suositus |
| --- | --- | --- |
| Suoritin | 1 ydin, x86-64 tai arm64 | 2 ydintä |
| Muisti | 2 Gt | 4 Gt |
| Levy | 20 Gt, SSD | 40 Gt, SSD |
| Verkko | 10 Mbit/s kumpaankin suuntaan | 100 Mbit/s |
| Osoite | Yksi julkinen IPv4-osoite, joka pysyy samana | Sama, ja lisäksi IPv6 |
| Käyttöjärjestelmä | Debian 13 | Debian 13 |

**Jos et ole varma, aloita pilvipalvelimesta.** Se on nopein asentaa ja vaihtaa, ja sillä on hyvä verkkoyhteys. Suosituksen kokoinen maksaa Euroopassa joulukuussa 2026 alkaen noin 6 euroa kuukaudessa ilman veroa.

Asennus etenee tässä järjestyksessä:

1. [Valitse alusta](#valitse-alusta).
2. [Suunnittele verkko](#suunnittele-verkko): osoite, nimet ja portit.
3. [Täytä asetustiedosto](#täytä-asetustiedosto).
4. Asenna palvelin: [pilveen](#asenna-pilvipalvelimelle) tai [omalle virtuaalipalvelimelle tai fyysiselle tietokoneelle](#asenna-omalle-virtuaalipalvelimelle-tai-fyysiselle-tietokoneelle).
5. [Ota se käyttöön](#ota-ohjaussolmu-käyttöön) klusterin pääkäyttäjän kanssa.
6. [Suojaa SSH](#suojaa-ssh).
7. [Järjestä varmuuskopiointi](#järjestä-varmuuskopiointi) ja [valvonta](#järjestä-valvonta).
8. Käy läpi [loppulista](#loppulista).

[Toinen ohjaussolmu](#lisää-toinen-ohjaussolmu) asennetaan samalla tavalla ja liitetään sitten ensimmäiseen.

### Ennen kuin aloitat

Tarvitset:

- Tietokoneen tai tilin palveluntarjoajalla.
- Verkkotunnuksen, jonka DNS-tietueita voit muokata. Esimerkeissä käyttäjien osoite on `lfmconnect.example.com` ja ohjaussolmun `cn1.lfmconnect.example.com`.
- SSH-avainparin, jossa on tunnuslause, tai SSH-avaimen fyysisessä suojausavaimessa.
- Tiedoston `cloud-init.yaml` projektin kansiosta [`deploy/control`](../../../deploy/control/cloud-init.yaml).
- Klusterin pääkäyttäjän, jolla on todennussovellus ja mahdollisuus kirjoittaa palautusavain muistiin tai tulostaa se. *Klusterin pääkäyttäjän ohje* on hänelle.

## Valitse alusta

### Kuinka paljon tehoa tarvitaan

LFMconnect itse on kevyt. Mittasimme julkaisun 0.13.1 ohjaussolmun ohjelmaa simuloiduilla verkkosivun päivystäjillä, jotka kaikki kuuntelivat samaa puheenvuoroa:

| Päivystäjiä | Muisti | Suoritin, hiljaista | Suoritin, puheenvuoron aikana |
| --- | --- | --- | --- |
| 20 | 175 Mt | 6 % yhdestä ytimestä | 9 % yhdestä ytimestä |
| 100 | 290 Mt | 13 % yhdestä ytimestä | 23 % yhdestä ytimestä |

- **Muisti:** asennus antaa ohjelman käyttää enintään 1 Gt. Debian ja Docker tarvitsevat oman osansa, joten 2 Gt on vähimmäismäärä ja 4 Gt jättää tilaa päivityksille.
- **Levy:** järjestelmä, kaksi tai kolme ohjelman versiota (kukin noin 300 Mt), 10 varmuuskopiota ja lokit. Pieni levy toimii, mutta täyttyy nopeammin, jos kukaan ei seuraa sitä.
- **Verkko:** jokaiselle kuuntelijalle lähtee palvelimesta noin 60 kbit/s jokaista kuultavaa puheenvuoroa kohti. Kun kuuntelijoita on 20, yksi puheenvuoro vie lähtevää liikennettä vähän yli 1 Mbit/s. Kun heitä on 100, se vie noin 6 Mbit/s. Tasainen yhteys on tärkeämpi kuin nopea.

Suurempi palvelin ei tee järjestelmästä luotettavampaa. Hyvä virransyöttö, hyvä yhteys, varmuuskopiot ja valvonta tekevät.

### Vertaa alustoja

| | Pilvipalvelin | Oma virtuaalipalvelin | Fyysinen tietokone |
| --- | --- | --- | --- |
| Mikä se on | Palveluntarjoajalta vuokrattu virtuaalipalvelin | Virtuaalipalvelin isäntäkoneessa, jota sinä tai organisaatiosi ylläpitää | Oma tietokone, jossa ei ole mitään muuta |
| Mihin se sopii | Ensimmäiseen ohjaussolmuun ja testeihin | Organisaatiolle, joka jo osaa ylläpitää virtuaalipalvelimia hyvin | Paikkaan, jonka on toimittava ilman pilvipalvelua, kuten päivystyskeskukseen |
| Virta, levyt ja verkko | Palveluntarjoajan tehtävä | Isäntäkoneen omistajan tehtävä | Sinun tehtäväsi |
| Julkinen osoite | Sisältyy | Usein osoitteenmuunnoksen takana | Usein osoitteenmuunnoksen takana |
| Palomuuri edessä | Yleensä sisältyy | Riippuu paikasta | Oma reitittimesi tai palomuurisi |
| Kuka voisi lukea tiedot | Palveluntarjoaja | Kaikki, jotka hallitsevat isäntäkonetta | Kaikki, jotka pääsevät koskemaan tietokoneeseen |
| Rikkoutuneen vaihtaminen | Minuutteja | Minuutteja, jos isäntäkone toimii | Tunteja tai päiviä, ellei varakonetta ole |

### Pilvipalvelin

Tarkista, että palveluntarjoajalla on:

- Levykuvana **Debian 13** ja kenttä käyttäjätiedoille (user data), jonka nimi on usein *cloud config* tai *cloud-init*. Siihen on mahduttava koko tiedosto, joka on lähes 16 kt.
- **Kiinteä julkinen IPv4-osoite.** Jotkin palveluntarjoajat antavat uuden osoitteen, kun palvelin pysäytetään ja käynnistetään, ellet varaa osoitetta.
- **UDP-liikenne** ilman rajausta pelkkiin verkkosivuihin.
- **Oma palomuuri**, joka asetetaan hallintasivulla. Se on helpoin toinen lukko SSH:lle.
- **Pelastusjärjestelmä** palvelimelle, joka ei käynnisty.
- **Kaksivaiheinen kirjautuminen** tilille.

**Valitse tavallinen palvelin, jonka suorittimet ovat jaettuja.** Omaa suoritinta ei tarvita. Valitse sijainti läheltä käyttäjiä ja maasta, jonka lait sopivat organisaatiolle.

**Muista, kuka voi nähdä mitäkin.** Palveluntarjoaja pääsee teknisesti käsiksi levyyn, jolla on klusterin yksityinen avain. Testeihin se sopii. Tositoimintaan yleissuunnitelma suosittelee vähintään yhtä ohjaussolmua laitteistossa, jota organisaatio itse hallitsee.

### Oma virtuaalipalvelin

- **Käytä täyttä virtuaalikonetta**, älä järjestelmäkonttia kuten LXC. Asennuksessa on oma palomuuri ja Docker, ja se on tehty kokonaiselle käyttöjärjestelmälle.
- **Anna sille [yllä olevan taulukon](#lyhyesti) mukainen koko** ja varaa muisti sille. Poista käytöstä toiminnot, jotka ottavat muistia takaisin virtuaalikoneelta sen ollessa käynnissä.
- **Älä kuormita isäntäkonetta liikaa.** Jos muut koneet pitävät suorittimet varattuina, ääni pätkii.
- **Älä pysäytä, keskeytä tai siirrä sitä käytön aikana.** Jos ohjaussolmu on vaiti 0,7 sekuntia, puheenvuorot päättyvät ja radiot lopettavat lähetyksen.
- **Älä koskaan käytä kopiota.** Toinen ohjaussolmu on uusi asennus, ei klooni. Kloonilla ja vanhalla tilannevedoksella on sama yksityinen avain ja sama nimi. Kaksi samanlaista yhtä aikaa sekoittaa käyttäjät ja radiosolmut.
- **Pidä sen levyä ja tilannevedoksia salaisina**, missä isäntäkone sitten säilyttääkin niitä.
- **Käynnistä se automaattisesti**, kun isäntäkone käynnistyy.
- **Tunne isäntäkoneen heikot kohdat.** Kaksi ohjaussolmua samassa isäntäkoneessa vikaantuu yhdessä.

### Fyysinen tietokone

Pieni toimistotietokone tai minitietokone riittää, jos se on luotettava ja joku pitää siitä huolta.

| Osa | Pienin toimiva | Suositus |
| --- | --- | --- |
| Tietokone | Sellainen, jota Debian 13 tukee ja joka on [yllä olevan](#lyhyesti) kokoinen | Sama, ja lisäksi testattu varakone |
| Levy | Yksi SSD. Ei muistikorttia eikä USB-tikkua | Kaksi peilattua SSD-levyä (RAID 1) |
| Virta | BIOSissa on päällä **käynnistyminen sähkökatkon jälkeen** | Sama, ja UPS-varavirtalähde, joka syöttää myös reititintä |
| Verkko | Kaapeli, ei Wi-Fi | Kaapeli ja toinen internetyhteys |
| Paikka | Lukittu huone, viileä ja kuiva | Sama, ja kirjanpito siitä, kenellä on avain |

- **Päätä levyn salauksesta.** Yksityinen avain on levyllä salaamattomana, joten varastetun tietokoneen mukana viedään myös avain. Salattu levy auttaa, mutta silloin jonkun on kirjoitettava tunnuslause jokaisella käynnistyskerralla. Päivitysten jälkeiset automaattiset uudelleenkäynnistykset kello 03.30 jättäisivät ohjaussolmun pois käytöstä aamuun asti. Useimpiin paikkoihin lukittu huone on parempi ratkaisu. Kirjaa valintasi muistiin.
- **Aseta BIOSille salasana** ja estä asennuksen jälkeen käynnistäminen USB:ltä.
- **Pidä muut palvelut poissa.** Tiedostojen jako, verkkosivusto tai tulostinpalvelin samassa tietokoneessa on ylimääräinen tie sisään.

## Suunnittele verkko

### Avattavat portit

Avaa nämä **internetistä ohjaussolmuun** jokaisessa matkan varrella olevassa palomuurissa:

| Portti | Avataan | Käyttö |
| --- | --- | --- |
| TCP 443 | Kaikille | Verkkosivut, kirjautuminen ja verkkosivujen varmenne |
| TCP 8444 | Kaikille | Radiosolmut |
| UDP 8443 | Kaikille | Selainten, puhelinten ja radiosolmujen ääni |
| TCP 22 | Vain sen mukaan, mitä valitset kohdassa [Suojaa SSH](#suojaa-ssh) | Ylläpito |
| UDP 51820 | Kaikille, **vain jos** käytät SSH:lle WireGuardia | Ylläpidon yksityinen verkko |

**Pidä kaikki muu kiinni.** Erityisesti:

- TCP 80 ei ole käytössä, ei edes varmennetta varten.
- TCP 8445 on käyttöönottosivu. Se kuuntelee vain palvelimen sisällä, ja sinne pääsee SSH:lla. Älä koskaan avaa tai ohjaa sitä.
- Älä estä ICMP:tä kokonaan. Verkot sopivat sillä pakettien koosta. Palvelimen oma palomuuri rajoittaa sen turvalliselle tasolle.

Radiosolmut, selaimet ja puhelimet eivät tarvitse omassa päässään avoimia portteja. Ne ottavat vain lähteviä yhteyksiä.

**Palomuureja on kaksi, ja kummankin on sallittava sama liikenne.** Asetustiedosto tekee palvelimen oman palomuurin. Toinen on palveluntarjoajan palomuuri tai paikan reititin. Jos avaat tai suljet portin vain toisessa, tulos ei ole se, mitä odotat. Jos käytät IPv6:ta, tee samat säännöt myös sille, koska IPv4:n säännöt eivät koske sitä.

### Yhteydet, jotka palvelin ottaa

Palvelimen oma palomuuri päästää nämä kaikki ulos. Jos paikan verkko rajoittaa lähtevää liikennettä, salli:

| Mihin | Portti | Käyttö |
| --- | --- | --- |
| `deb.debian.org`, `security.debian.org` | TCP 80 | Debian ja sen tietoturvapäivitykset. Ne on allekirjoitettu, joten HTTP on turvallinen |
| `ghcr.io`, `pkg-containers.githubusercontent.com` | TCP 443 | LFMconnectin versiot |
| Let's Encrypt, `acme-v02.api.letsencrypt.org` | TCP 443 | Verkkosivujen varmenne |
| Käyttämäsi DNS-palvelu | UDP ja TCP 53 | Nimet |
| Käyttämäsi aikapalvelu | UDP 123 | Kello. Kertakoodit ja varmenteet tarvitsevat oikean ajan |
| Pääsypalvelu, jos käytät sellaista | Cloudflare: TCP ja UDP 7844 | SSH |

Ääni palaa käyttäjille UDP-portista 8443 siihen porttiin, joka heillä sattuu olemaan.

### Jos palvelimella on yksityinen osoite

Omat palvelimet ovat usein osoitteenmuunnoksen (NAT) takana: julkinen osoite on reitittimellä, ja palvelimella on esimerkiksi osoite `192.168.1.10`. Jotkin pilvipalvelut toimivat samoin. Jos komento `ip -4 address` ei näytä palvelimella julkista osoitettasi, tämä koskee sinua.

1. Anna palvelimelle kiinteä osoite paikallisverkossa.
2. Ohjaa reitittimessä portit TCP 443, TCP 8444 ja UDP 8443 sille **samoilla porttinumeroilla**.
3. Aseta julkinen osoite asetukseen `LFM_PUBLIC_IP`, kuten [alempana](#täytä-asetustiedosto) näytetään. Ilman sitä käyttäjät voivat kirjautua sisään mutta eivät kuule mitään.
4. Kokeile myös paikallisverkon sisältä. Nimet johtavat julkiseen osoitteeseen, ja jotkin reitittimet eivät osaa palauttaa tällaista liikennettä sisään. Jos sinun reitittimesi ei osaa, siellä olevilla käyttäjillä ei ole yhteyttä. Vaihda silloin reititin tai anna palvelimelle julkinen osoite.

**Käytä kiinteää julkista osoitetta.** Jos palveluntarjoaja muuttaa sen, käyttäjät jäävät ilman ääntä, kunnes olet korjannut DNS-tietueet ja asetuksen `LFM_PUBLIC_IP` ja käynnistänyt ohjaussolmun uudelleen.

**Tämä ei toimi lainkaan**, jos internetoperaattori jakaa yhden julkisen IPv4-osoitteen monelle asiakkaalle (CGNAT). Vertaa reitittimen näyttämää osoitetta siihen, jonka jokin verkkosivu kertoo sinulle. Jos ne eroavat, pyydä operaattorilta oma julkinen osoite.

### Nimet ja DNS

| Nimi | Esimerkki | Valitse se niin, että |
| --- | --- | --- |
| Käyttäjien osoite | `lfmconnect.example.com` | Se voi pysyä samana vuosia, olivatpa palvelimet mitä tahansa |
| Ohjaussolmun oma nimi | `cn1.lfmconnect.example.com` | Se on käyttäjien osoitteen alla ja siinä on numero seuraavia varten |

**Ohjaussolmun nimi ei voi koskaan muuttua.** Siitä tulee osa jokaisen käyttäjän tunnistetta. Klusterissa, jossa on useita ohjaussolmuja, myöskään `LFM_DOMAINS` ja `LFM_NODE_HOST` eivät voi muuttua.

Lisää kummallekin nimelle A-tietue, jossa on julkinen IPv4-osoite. Jos palvelimella on IPv6, lisää myös AAAA-tietueet. Älä lisää AAAA-tietuetta osoitteelle, joka ei toimi, koska selaimet ja varmennepalvelu saattavat kokeilla sitä ensin.

**Poista verkkoliikenteen välitys käytöstä**, jos DNS-palvelussasi on sellainen. Cloudflaressa kummassakin tietueessa on luettava **DNS only**. Jos välitys on päällä, ohjaussolmu ei saa varmennetta eivätkä radiosolmut saa yhteyttä. [Ohjaussolmun ylläpitäjän ohje](control-node-admin.md#3-lisää-dns-tietueet) kertoo syyn ja vaiheet.

Tarkista omalta tietokoneeltasi:

```sh
nslookup lfmconnect.example.com 1.1.1.1
nslookup cn1.lfmconnect.example.com 1.1.1.1
```

Kummankin on annettava ohjaussolmun julkinen osoite. Pilvessä saat osoitteen tietää vasta, kun olet luonut palvelimen, joten lisää tietueet silloin.

## Täytä asetustiedosto

Sama tiedosto `cloud-init.yaml` asentaa kaikki kolme alustaa. Se tekee valmiiksi tilin, SSH:n, palomuurin, automaattiset tietoturvapäivitykset, Dockerin ja ohjaussolmun. Kopioi se ja muuta arvot, joiden kohdalla lukee `CHANGE`:

| Arvo | Mitä siihen kirjoitetaan |
| --- | --- |
| Julkinen SSH-avain | Oma julkinen avaimesi. Salasanalla ei voi kirjautua SSH:lla |
| `LFM_NAME` | Ohjaussolmun pysyvä nimi |
| `LFM_DOMAINS` | Ensin käyttäjien osoite, sitten ohjaussolmun oma nimi |
| `LFM_NODE_HOST` | Radiosolmujen käyttämä osoite ja portti, esimerkiksi `cn1.lfmconnect.example.com:8444` |
| `admin4` | IPv4-osoitteet, joista SSH on sallittu. Aloita omasta nykyisestä osoitteestasi, esimerkiksi `{ 192.0.2.10/32 }` |
| `admin6` | Sama IPv6:lle. **Tätä ei ole merkitty, ja se sallii kaikki osoitteet, kunnes muutat sen.** Jos et käytä SSH:ssa IPv6:ta, kirjoita `{ ::1/128 }` |

Jos palvelin on osoitteenmuunnoksen takana, lisää asetuksen `LFM_NODE_HOST` alle vielä yksi rivi, jossa on julkinen osoitteesi. Sisennä se samoin:

```
      LFM_PUBLIC_IP=203.0.113.20
```

- **Käytä asetuksessa `LFM_NODE_HOST` nimeä, älä numero-osoitetta.** Nimen voi myöhemmin ohjata toiseen osoitteeseen.
- **Valitse versio.** Asetuksen `LFM_IMAGE` lopussa on `latest` eli asennushetken uusin julkaisu. Jos haluat tietyn julkaisun, kirjoita sen tilalle esimerkiksi `v0.14.0`.
- **Ei salasanoja eikä avaimia (token) tiedostoon.** Pilvipalveluntarjoaja säilyttää sen.
- **Pidä kopiosi yksityisenä** ja poissa projektin tietovarastosta. Tarvitset sitä uudelleen, jos palvelin on vaihdettava.

Jos omassa tietokoneessasi on ohjelma `cloud-init`, tarkista tiedosto ennen käyttöä:

```sh
cloud-init schema --config-file cloud-init.yaml
```

## Asenna pilvipalvelimelle

1. Jos palveluntarjoajalla on oma palomuuri, tee sen säännöt ensin kohdan [Avattavat portit](#avattavat-portit) mukaan. Salli TCP 22 vain omasta osoitteestasi.
2. Luo valitsemasi kokoinen palvelin levykuvasta **Debian 13**.
3. Liitä täytetty tiedosto käyttäjätietojen kenttään.
4. Lisää palvelimen osoite [DNS-tietueisiin](#nimet-ja-dns).
5. Odota muutama minuutti ja ota yhteys:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com
```

Ensimmäisellä kerralla SSH näyttää palvelimen avaimen. Vertaa sitä palveluntarjoajan konsolissa näkyvään, jos konsoli näyttää sen.

Jatka kohdasta [Ota ohjaussolmu käyttöön](#ota-ohjaussolmu-käyttöön).

## Asenna omalle virtuaalipalvelimelle tai fyysiselle tietokoneelle

Tässä asennat Debianin itse ja annat sitten asetustiedoston samalle ohjelmalle, cloud-initille, joka tekee työn pilvessä.

### 1. Asenna Debian 13

1. Lataa suorittimellesi sopiva pieni asennuslevykuva (*netinst*) osoitteesta [debian.org](https://www.debian.org/distrib/netinst) ja tarkista sen tarkistussumma. Kirjoita se fyysistä tietokonetta varten USB-tikulle. Liitä se virtuaalikoneeseen CD-levynä.
2. Käynnistä tietokone siitä ja valitse **Install**.
3. **Koneen nimi:** ohjaussolmun nimen ensimmäinen osa, esimerkiksi `cn1`.
4. **Pääkäyttäjän (root) salasana: jätä se tyhjäksi.** Silloin asennusohjelma antaa omalle tilillesi oikeuden käyttää komentoa `sudo`.
5. **Oma tilisi:** tee tili, esimerkiksi `localadmin`, ja sille pitkä salasana. Se toimii vain tietokoneen omalla näytöllä ja näppäimistöllä, ei SSH:lla. Se on viimeinen tiesi sisään, jos SSH pettää.
6. **Levyt:** käytä koko levy. Jos levyjä on kaksi, RAID 1 tehdään tässä.
7. **Ohjelmat:** valitse vain **SSH server** ja **standard system utilities**. Ei työpöytää.
8. Kun tietokone on käynnistynyt uudelleen, kirjaudu sisään sen näytöllä.

Jos palvelin tarvitsee kiinteän osoitteen eikä reititin anna sellaista, aseta se nyt tiedostoon `/etc/network/interfaces`.

Asenna fyysiseen tietokoneeseen myös ohjelma, joka tarkkailee levyjä:

```sh
sudo apt install smartmontools
```

### 2. Anna sille asetustiedosto

Asenna cloud-init ja määrää se jättämään verkkoasetukset ennalleen:

```sh
sudo apt update
sudo apt install cloud-init
echo 'network: {config: disabled}' | sudo tee /etc/cloud/cloud.cfg.d/99-lfmconnect-network.cfg
```

Kopioi täytetty `cloud-init.yaml` palvelimelle, esimerkiksi SSH:lla paikallisverkossa tai USB-tikulla. Siirrä se sitten paikkaan, josta cloud-init etsii sitä. Toinen tiedosto antaa asennukselle tunnisteen ja asettaa koneen nimen:

```sh
sudo mkdir -p /var/lib/cloud/seed/nocloud
sudo install -m 600 cloud-init.yaml /var/lib/cloud/seed/nocloud/user-data
printf 'instance-id: cn1-first\nlocal-hostname: cn1\n' | sudo tee /var/lib/cloud/seed/nocloud/meta-data
rm cloud-init.yaml
sudo cloud-init schema --config-file /var/lib/cloud/seed/nocloud/user-data
```

Viimeisen komennon on ilmoitettava, että tiedosto on kelvollinen (valid). Käynnistä sitten uudelleen:

```sh
sudo reboot
```

Nyt cloud-init tekee saman työn kuin pilvessä. Se kestää muutaman minuutin, ja tietokone voi käynnistyä kerran uudelleen itsestään.

**Oma tilisi ei enää voi käyttää SSH:ta**, vain `lfmadmin` voi, sillä avaimella, jonka kirjoitit tiedostoon. Palvelin tekee itselleen myös uudet SSH-avaimet, joten tietokoneesi varoittaa muuttuneesta avaimesta, jos otit yhteyden jo aiemmin. Tällä yhdellä kerralla se on odotettua. Tämä näyttää palvelimen näytöllä uuden avaimen vertailua varten:

```sh
ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub
```

### 3. Pidä asetukset paikallaan

cloud-init on tehnyt työnsä. Poista se käytöstä, jottei mikään siinä suoritu vahingossa uudelleen:

```sh
sudo touch /etc/cloud/cloud-init.disabled
```

Jos virtualisointialustasi osaa itse antaa virtuaalikoneelle käyttäjätiedot, voit käyttää Debian 13:n valmista pilvilevykuvaa ja samaa tiedostoa kuten pilvessä. [Proxmox VE](https://pve.proxmox.com/wiki/Cloud-Init_Support) tekee tämän asetuksella `cicustom`.

## Ota ohjaussolmu käyttöön

### 1. Tarkista, että asennus on valmis

```sh
ssh lfmadmin@cn1.lfmconnect.example.com
cloud-init status --wait
systemctl status lfm-control
```

Ohjelman ensimmäinen lataus voi kestää vielä muutaman minuutin. Sen jälkeen palvelun `lfm-control` tilan on oltava `active (running)`. Jos se ei ole, katso sen lokia:

```sh
sudo journalctl -eu lfm-control
```

Jos poistit cloud-initin käytöstä, `cloud-init status` vastaa `disabled`. Se on oikein.

### 2. Asenna palvelimen uusimmat komennot

Varmuuskopiointikomento ei ole asetustiedostossa, koska jotkin palveluntarjoajat rajoittavat tiedoston kokoa. Hae komento itse ohjelmasta:

```sh
sudo docker cp lfm-control:/server/. /root/lfm-server
sudo sh /root/lfm-server/install
```

### 3. Perusta klusteri

Tee tämä klusterin pääkäyttäjän kanssa. Käyttöönottosivulle pääsee vain palvelimelta itseltään. Avaa siis tunneli tietokoneelta, jota klusterin pääkäyttäjä käyttää, ja jätä se auki:

```sh
ssh -L 8445:localhost:8445 lfmadmin@cn1.lfmconnect.example.com
```

Etsi samassa ikkunassa uusin kertakäyttöinen linkki:

```sh
sudo journalctl -u lfm-control | grep -o 'http://localhost:8445/.*' | tail -1
```

Klusterin pääkäyttäjä avaa linkin kyseisen tietokoneen selaimessa ja noudattaa [klusterin pääkäyttäjän ohjetta](cluster-manager.md). Sivu kysyy ensin, mitä haluat ottaa käyttöön: valitse **Uusi klusteri**. Julkaisu 0.13.1 ja sitä vanhemmat eivät kysy. Älä katso äläkä kopioi palautusavainta. Kun käyttöönotto on valmis, sivu sulkeutuu lopullisesti.

### 4. Tarkista ulkopuolelta

Tietokoneelta, joka on toisessa verkossa:

```sh
curl https://lfmconnect.example.com/healthz
```

Vastauksen on oltava `ok`. Ensimmäinen käynti voi kestää muutaman sekunnin, kun palvelin hakee varmenteensa. Kirjaudu sitten sisään kahdella laitteella eri verkoista ja puhukaa puheryhmässä. Vain se testaa ääniportin kunnolla.

## Suojaa SSH

SSH avaa koko palvelimen, koska tilistä `lfmadmin` pääsee pääkäyttäjäksi (root) ilman salasanaa. Tämä luku on lyhennelmä vaatimuksista, jotka ovat asiakirjassa [ohjaussolmun koventaminen](../design/control-node-hardening.md).

### Mitä on jo tehty

Asetustiedosto poistaa käytöstä salasanat ja rootin kirjautumisen, päästää sisään vain tilin `lfmadmin`, rajoittaa uudet yhteydet kymmeneen minuutissa ja sallii tunnelin vain käyttöönottosivulle.

### Mitä sinun on tehtävä

1. **Älä jätä porttia 22 auki kaikille osoitteille.** Valitse tapa päästä palvelimelle alla olevasta taulukosta.
2. **Pidä aina kaksi tapaa, jotka eivät riipu toisistaan**, ja testaa molemmat.
3. **Anna jokaiselle ylläpitäjälle oma SSH-avain**, jossa on tunnuslause tai joka on fyysisessä suojausavaimessa. Kirjoita jokainen omalle rivilleen tiedostoon `/home/lfmadmin/.ssh/authorized_keys` ja poista se, kun henkilö jättää tehtävän.
4. **Käytä kaksivaiheista kirjautumista** pilvipalveluntarjoajalla, DNS-palvelussa ja pääsypalvelussa. Jokainen niistä voi avata tien palvelimellesi.

### Valitse tavat päästä palvelimelle

| Tapa | Miten se toimii | Mihin se sopii |
| --- | --- | --- |
| Pääsypalvelu, esimerkiksi Cloudflare | Palvelin ottaa yhteyden palveluun, ja sinä kirjaudut ensin sinne. SSH:lle ei ole avointa porttia | Kaikille alustoille. **Suositeltu ensimmäinen tapa** |
| WireGuard | Tietokoneesi liittyy palvelimen kanssa samaan yksityiseen verkkoon | Kaikille alustoille. Ei riipu mistään muusta yrityksestä |
| Avataan tarvittaessa | Palveluntarjoajan palomuuri pitää portin 22 kiinni, ja avaat sen hetkeksi hallintasivulla | Pilveen. **Suositeltu toinen tapa** siellä |
| Kiinteä osoite | Palomuuri päästää läpi vain oman osoitteesi | Toimistoon, jonka osoite ei muutu |
| Tietokoneen oma näyttö ja näppäimistö | Kirjaudut omalla tililläsi, jonka teit asennuksessa | Fyysiselle tietokoneelle ja omalle virtuaalipalvelimelle. **Hyvä toinen tapa** siellä |

Pilvessä palveluntarjoajan konsoli ei ole toinen tapa, koska siellä tileillä ei ole salasanaa.

| Alusta | Hyvä pari |
| --- | --- |
| Pilvipalvelin | Pääsypalvelu, ja portti 22 avataan tarvittaessa |
| Oma virtuaalipalvelin | Pääsypalvelu tai WireGuard, ja isäntäkoneen konsoli |
| Fyysinen tietokone | Pääsypalvelu tai WireGuard, ja tietokoneen oma näppäimistö |

### Ota pääsypalvelu käyttöön

[Ohjaussolmun ylläpitäjän ohjeessa](control-node-admin.md#esimerkki-ssh-cloudflaren-kautta) on koko esimerkki Cloudflarella. LFMconnect ei ole siitä riippuvainen, ja muukin palvelu käy, jos se täyttää [koventamisen asiakirjan vaatimukset](../design/control-node-hardening.md#muun-palvelun-valitseminen).

### Ota WireGuard käyttöön

WireGuard tekee pienen yksityisen verkon palvelimen ja jokaisen ylläpitäjän tietokoneen välille. Esimerkissä palvelimen osoite on `10.77.0.1` ja ensimmäisen ylläpitäjän `10.77.0.2`. Jos oma verkkosi käyttää näitä osoitteita, valitse toiset.

**1. Palvelimella** asenna ohjelma ja tee sille avain:

```sh
sudo apt install wireguard-tools
sudo sh -c 'umask 077; wg genkey > /etc/wireguard/server.key'
sudo sh -c 'wg pubkey < /etc/wireguard/server.key'
```

Viimeinen komento näyttää palvelimen julkisen avaimen. Jokainen ylläpitäjä tarvitsee sen.

**2. Ylläpitäjän tietokoneella** asenna [WireGuard](https://www.wireguard.com/install/) ja lisää tyhjä tunneli. Ohjelma tekee avainparin ja näyttää julkisen avaimen. Täydennä loput:

```
[Interface]
PrivateKey = (made by the program)
Address = 10.77.0.2/32

[Peer]
PublicKey = SERVER-PUBLIC-KEY
Endpoint = cn1.lfmconnect.example.com:51820
AllowedIPs = 10.77.0.1/32
PersistentKeepalive = 25
```

**3. Palvelimella** luo tiedosto `/etc/wireguard/wg0.conf`, esimerkiksi komennolla `sudo nano /etc/wireguard/wg0.conf`. Lisää jokaiselle ylläpitäjälle oma osa `[Peer]`, jossa on oma osoite:

```
[Interface]
Address = 10.77.0.1/24
ListenPort = 51820
PostUp = wg set %i private-key /etc/wireguard/server.key

[Peer]
# The first admin's name
PublicKey = ADMIN-PUBLIC-KEY
AllowedIPs = 10.77.0.2/32
```

**4. Avaa sille palomuuri.** Lisää tiedostoon `/etc/nftables.conf` nämä kaksi riviä ennen portin 443 riviä:

```
    iifname "wg0" tcp dport 22 accept
    udp dport 51820 accept
```

Tarkista säännöt, ota ne käyttöön ja käynnistä WireGuard:

```sh
sudo nft -c -f /etc/nftables.conf && sudo systemctl reload nftables
sudo systemctl enable --now wg-quick@wg0
```

Avaa UDP-portti 51820 myös palveluntarjoajan palomuurissa tai ohjaa se reitittimessäsi.

**5. Kokeile.** Käynnistä tunneli ylläpitäjän tietokoneella ja ota yhteys:

```sh
ssh lfmadmin@10.77.0.1
```

Kadonneella tietokoneella voi avata tunnelin, joten poista heti sen osa `[Peer]` ja sen SSH-avain.

### Sulje suora yhteys

**Testaa ensin toinen tapa päästä palvelimelle ja pidä yksi SSH-istunto auki.** Päätä sitten, mitä palvelimen oma palomuuri päästää sisään. Se määrätään tiedostossa `/etc/lfmconnect/admin-addresses.nft`:

| Valintasi | `admin4` | `admin6` |
| --- | --- | --- |
| Ei lainkaan suoraa SSH:ta | `{ 127.0.0.1/32 }` | `{ ::1/128 }` |
| Kiinteä osoite | Omasi, esimerkiksi `{ 192.0.2.10/32 }` | Omasi, tai `{ ::1/128 }` |
| Avataan tarvittaessa palveluntarjoajan palomuurissa | `{ 0.0.0.0/0 }` | `{ ::/0 }` |

Ota muutos käyttöön:

```sh
sudo nft -c -f /etc/nftables.conf && sudo systemctl reload nftables
```

Kokeile sitten osoitteesta, josta ei pitäisi päästä sisään. Tämän on epäonnistuttava:

```sh
ssh -o ConnectTimeout=5 lfmadmin@cn1.lfmconnect.example.com
```

## Järjestä varmuuskopiointi

Varmuuskopioissa on kaikki, mitä ohjaussolmun rakentaminen uudelleen vaatii, myös sen yksityinen avain.

1. Tee ensimmäinen varmuuskopio heti, kun klusteri on perustettu:

```sh
sudo lfm-backup
```

2. Kopioi se pois palvelimelta, salatulle levylle. Suorita tämä omalla tietokoneellasi Linuxissa, macOS:ssä tai Windowsin komentokehotteessa, mutta ei PowerShellissä:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com "sudo tar c -C /var/backups lfmconnect" > lfm-backups.tar
```

3. **Harjoittele palautusta** kerran toisella tietokoneella, jolla ei ole yhteyttä internetiin, tai silloin, kun oikea on sammutettu. Vaiheet ovat [ohjaussolmun ylläpitäjän ohjeessa](control-node-admin.md#palauta).

**Tee varmuuskopio joka yö itsestään.** LFMconnect ei vielä tee sitä puolestasi. Tämä komento lisää sen palvelimen omaan ajastukseen:

```sh
printf '15 2 * * * root /usr/local/sbin/lfm-backup\n' | sudo tee /etc/cron.d/lfm-backup
```

10 uusinta varmuuskopiota säilyy, joten ne kattavat 10 yötä. Niiden kopioiminen muualle on edelleen sinun tehtäväsi.

Pilvipalvelun tai isäntäkoneen tilannevedos ei korvaa varmuuskopiota. Se menetetään tilin tai isäntäkoneen mukana. Siinäkin on yksityinen avain, joten suojaa se samalla tavalla.

## Järjestä valvonta

**Valvo ohjaussolmua ulkopuolelta.** Pysähtynyt palvelin ei voi kertoa siitä itse. LFMconnectissa ei vielä ole omia hälytyksiä, joten käytä valvontapalvelua tai -ohjelmaa, jonka jo tunnet. Sen on tavoitettava sinut myös silloin, kun et ole tietokoneen ääressä.

### Mitä valvoa ulkopuolelta

| Mitä | Miten | Hälytys, kun |
| --- | --- | --- |
| Verkko-osoite | Osoitteen `https://lfmconnect.example.com/healthz` on vastattava `ok` | Se ei ole toiminut 2 minuuttiin |
| Verkkosivujen varmenne | Sen päättymispäivä | Jäljellä on alle 14 päivää. Ohjaussolmu uusii sen reilusti ennen sitä |
| Radiosolmujen portti | TCP-yhteys porttiin 8444 | Se ei ole toiminut 2 minuuttiin |
| Nimet | Ne johtavat oikeaan osoitteeseen | Ne muuttuvat |

`healthz` kertoo vain, että verkko-osoite toimii. Se ei kerro mitään radioista eikä äänestä, joten käytä myös järjestelmää: lyhyt päivittäinen kutsu puheryhmässä kertoo enemmän kuin mikään ohjelma.

Jos sinulla ei ole valvontaohjelmaa, suorita tämä komentosarja muutaman minuutin välein toisella tietokoneella toisessa paikassa. Se ei tulosta mitään, kun kaikki on kunnossa:

```sh
#!/bin/sh
# Watches an LFMconnect control node from another computer.
web=lfmconnect.example.com
node=cn1.lfmconnect.example.com

[ "$(curl -fsS -m 10 "https://$web/healthz" 2>&1)" = ok ] ||
	echo "$web: the web address does not answer"
openssl s_client -connect "$web:443" -servername "$web" </dev/null 2>/dev/null |
	openssl x509 -noout -checkend 1209600 >/dev/null 2>&1 ||
	echo "$web: the certificate is missing or ends within 14 days"
nc -z -w 5 "$node" 8444 >/dev/null 2>&1 ||
	echo "$node: the port for radio nodes does not answer"
```

Kun cron käynnistää sen, se lähettää tulosteen sähköpostilla, jos tietokone osaa lähettää sähköpostia.

### Mitä valvoa palvelimella

| Mitä | Komento | Toimi, kun |
| --- | --- | --- |
| Palvelu | `systemctl is-active lfm-control` | Se ei vastaa `active` |
| Palvelun uudelleenkäynnistykset | `systemctl show -p NRestarts lfm-control` | Luku kasvaa itsestään |
| Lokin virheet | `sudo journalctl -u lfm-control --since -1d \| grep -E 'level=(WARN\|ERROR)'` | Siellä on jotakin, mitä et tunne |
| Levytila | `df -h /` | Vapaana on alle 20 % |
| Muisti | `free -h` | Käytettävissä on alle 300 Mt |
| Varmuuskopiot | `sudo lfm-backup status` | Uusin on liian vanha tai jokin on vioittunut |
| Epäonnistuneet palvelut | `systemctl --failed` | Luettelo ei ole tyhjä |
| Kello | `timedatectl` | Siinä ei lue `System clock synchronized: yes` |
| Tietoturvapäivitykset | `sudo tail /var/log/unattended-upgrades/unattended-upgrades.log` | Siellä on virheitä |
| Levyt, vain fyysisessä tietokoneessa | `sudo smartctl -H /dev/sda` | Siinä ei lue `PASSED` |

Palvelimelle asennettava valvontaohjelma on taas yksi tie sisään. Valitse sellainen, joka vain lähettää tietoa ulos tai kuuntelee vain WireGuard-verkossa. Älä avaa sille porttia kaikille.

### Mitä seurata LFMconnectissa

- **Radiosolmut ja radiot:** verkkosivu näyttää, mihin on yhteys. Jos kaikissa radioissa lukee **Yhdistetty ilman UDP:tä**, tarkista UDP-portti 8443.
- **Epäonnistuneet kirjautumiset:** klusterin pääkäyttäjä näkee ne sivun **Hallinta** kohdassa **Viimeisimmät tapahtumat**. Ne eivät ole palvelimen lokissa.
- **Uudet julkaisut:** seuraa projektin [julkaisuja](https://github.com/lfmsoftware/lfmconnect/releases) GitHubissa. Kun valitset **Watch**, **Custom**, **Releases**, saat jokaisesta sähköpostin.

### Lokit

Palvelin säilyttää ohjaussolmun ja SSH:n lokin järjestelmälokissaan, joka vie enintään kymmenesosan levystä. Lokissa on verkko-osoitteita ja tieto siitä, kuka puhui ja milloin, joten se on henkilötietoa. Päätä, kuinka kauan säilytät sitä. Tässä esimerkissä säilytetään 90 päivää ja enintään 1 Gt:

```sh
sudo mkdir -p /etc/systemd/journald.conf.d
printf '[Journal]\nSystemMaxUse=1G\nMaxRetentionSec=90day\n' | sudo tee /etc/systemd/journald.conf.d/lfmconnect.conf
sudo systemctl restart systemd-journald
```

Palvelimelle murtautuja voi muuttaa sen lokeja. Jos sinulla on lokipalvelin toisessa paikassa, lähetä kopio sinne.

### Ylläpitäjien rutiini

| Milloin | Mitä |
| --- | --- |
| Koko ajan | Ulkopuolinen hälytys tavoittaa kaksi ihmistä |
| Joka päivä | Joku tekee testikutsun |
| Joka viikko | Käy läpi yllä oleva palvelimen taulukko. Kopioi varmuuskopiot muualle |
| Joka kuukausi | Asenna uusin julkaisu komennolla `sudo lfm-update`, katso [ylläpitäjän ohje](control-node-admin.md#päivitä-lfmconnect) |
| Kahdesti vuodessa | Testaa molemmat tavat päästä palvelimelle, harjoittele palautusta, käy läpi SSH-avaimet ja tilit ja tee [koventamisen asiakirjan tarkistukset](../design/control-node-hardening.md#palvelimen-tarkistaminen) |
| Jokaisen muutoksen jälkeen | Tarkista SSH ulkopuolelta ja päivitä palvelimen omat muistiinpanot |

Debianin tietoturvapäivitykset asentuvat itsestään. Jos jokin vaatii uudelleenkäynnistyksen, se tapahtuu kello 03.30 palvelimen oman kellon mukaan ja katkaisee kaiken äänen muutamaksi minuutiksi. Kerro tästä ajasta päivystäjille ja aseta hälytykset niin, ettei se herätä ketään.

### Kun hälytys tulee

1. Avautuuko verkkosivu toisesta verkosta? Jos avautuu, vika on valvojan omassa yhteydessä.
2. Johtavatko nimet edelleen oikeaan osoitteeseen?
3. Vastaako palvelin SSH:lla? Jos ei, katso palveluntarjoajan hallintasivua, isäntäkonetta tai itse tietokonetta.
4. Katso `systemctl status lfm-control`, `df -h` ja loki. Ylläpitäjän ohjeessa on [taulukko tavallisista vioista](control-node-admin.md#jos-jokin-menee-vikaan).
5. Kerro päivystäjille. Kun ohjaussolmu on poissa käytöstä, järjestelmän kautta ei kulje mitään, ja he tarvitsevat toisen tavan puhua.

Jos epäilet, että joku on murtautunut palvelimelle, pysäytä se, säilytä sen levy ja kerro klusterin pääkäyttäjälle.

## Loppulista

- [ ] Nimet johtavat suoraan palvelimeen, ja `healthz` vastaa `ok` toisesta verkosta.
- [ ] Kaksi laitetta eri verkoissa kuulee toisensa.
- [ ] Ulkopuolelta ovat auki vain [luetellut portit](#avattavat-portit).
- [ ] Suora SSH epäonnistuu osoitteesta, josta ei pitäisi päästä sisään, myös IPv6:lla.
- [ ] Kaksi tapaa päästä palvelimelle on testattu.
- [ ] Jokaisella ylläpitäjällä on oma SSH-avain, ja ylläpitäjiä on vähintään kaksi.
- [ ] Varmuuskopio on salattuna muualla kuin palvelimella, ja palautusta on harjoiteltu.
- [ ] Ulkopuolinen hälytys on testattu pysäyttämällä ohjaussolmu hetkeksi.
- [ ] Fyysinen tietokone: se käynnistyy itsestään, kun virta on ollut poikki.
- [ ] Täytetty asetustiedosto, osoitteet, ylläpitäjien nimet ja tehdyt valinnat ovat organisaation omissa yksityisissä muistiinpanoissa.

## Lisää toinen ohjaussolmu

**Tämä vaatii julkaisun 0.14.0 tai uudemman molemmille palvelimille.** Vanhemmissa julkaisuissa toinen asennus on oma klusterinsa.

Kun ohjaussolmuja on kaksi, radioliikenne jatkuu, vaikka toinen pysähtyy. Verkkosivut, puhelimet ja radiosolmut tuntevat molemmat ja siirtyvät itse toiseen. Käynnissä oleva puheenvuoro päättyy, ja käyttäjä painaa uudelleen.

**Ensimmäinen pysyy pääohjaussolmuna.** Käyttäjiä, oikeuksia, puheryhmiä ja radioita muutetaan vain siinä. Toinen kopioi asetukset ja välittää liikennettä.

### Suunnittele se

- **Toinen paikka.** Valitse eri palveluntarjoaja, kaupunki tai rakennus kuin ensimmäisellä, jotta yksi vika ei pysäytä molempia.
- **Samankokoinen palvelin ja samat portit.** Uusia portteja ei ole. Ohjaussolmut puhuvat keskenään TCP-portissa 8444, joten sen on oltava auki niiden välillä **kumpaankin suuntaan**.
- **Suojaa se yhtä hyvin kuin ensimmäinen.** Se saa kopion kaikesta, myös salasanojen tiivisteistä ja todennussovellusten avaimista.

Sillä on omat asetukset:

| Arvo | Esimerkki |
| --- | --- |
| `LFM_NAME` | `cn2.lfmconnect.example.com` |
| `LFM_DOMAINS` | `cn2.lfmconnect.example.com` |
| `LFM_NODE_HOST` | `cn2.lfmconnect.example.com:8444` |

**Tarkista nämä kolme huolella, koska niitä ei voi muuttaa hyväksymisen jälkeen.** Verkkonimen on oltava sen nimen alla, joka on ensimmäisenä pääohjaussolmun asetuksessa `LFM_DOMAINS`, tässä `lfmconnect.example.com`. Muuten pääsyavaimet eivät toimi uudessa.

### Valmistele pääohjaussolmu

1. **Tee varmuuskopio** komennolla `sudo lfm-backup` ja kopioi se pois palvelimelta. Kun ensimmäinen pääsyavain tai liittymiskoodi on tehty, pääohjaussolmussa ei voi palata julkaisuun 0.13.1 tai vanhempaan.
2. **Päivitä se** julkaisuun 0.14.0 tai uudempaan:

```sh
sudo lfm-update 0.14.0
```

3. **Tarkista `LFM_DOMAINS` ja `LFM_NODE_HOST`** tiedostosta `/etc/lfmconnect/control.env`. Myöhemmin niitä ei voi muuttaa täälläkään.
4. **Klusterin pääkäyttäjä lisää pääsyavaimen** sivun **Hallinta** kohdassa **Pääsyavaimesi** painikkeella **Lisää pääsyavain**. Se voi olla puhelimessa, tietokoneessa tai fyysisessä suojausavaimessa. Lisätkää kaksi siltä varalta, että toinen katoaa.
5. Klusterin pääkäyttäjä kirjautuu ulos ja uudelleen sisään painikkeella **Kirjaudu pääsyavaimella**. Tästä lähtien hallinta avautuu vain pääsyavaimella.

### Asenna uusi palvelin

Asenna se tämän asiakirjan mukaan asetustiedostosta kohtaan [Asenna palvelimen uusimmat komennot](#2-asenna-palvelimen-uusimmat-komennot) asti. Molemmissa palvelimissa on oltava sama julkaisu.

**Älä perusta sille klusteria.** Uuden ohjaussolmun on oltava tyhjä, kun se liittyy.

### Liity klusteriin

1. Klusterin pääkäyttäjä avaa pääohjaussolmussa sivun **Hallinta** ja sen kohdan **Ohjaussolmut** ja valitsee **Tee liittymiskoodi**. Koodi toimii 1 tunnin ja yhdelle ohjaussolmulle. Pitäkää se salassa, kunnes se on käytetty.
2. Avaa **uuden** ohjaussolmun käyttöönottosivu tunnelin kautta kuten kohdassa [Perusta klusteri](#3-perusta-klusteri), mutta sen omalla nimellä:

```sh
ssh -L 8445:localhost:8445 lfmadmin@cn2.lfmconnect.example.com
```

3. Valitse käyttöönottosivulla **Klusterin uusi ohjaussolmu**, liitä liittymiskoodi ja valitse **Pyydä liittymistä**. Sivulla näkyy sormenjälki. Pidä sivu auki.
4. Pääohjaussolmun sivu näyttää nyt, että uusi solmu haluaa liittyä, sekä sen osoitteet ja sormenjäljen. **Verratkaa sormenjälkiä.** Jos ne ovat täsmälleen samat ja osoitteet ovat oikein, valitkaa **Hyväksy pääsyavaimella**.
5. Uusi ohjaussolmu kopioi asetukset ja avaa porttinsa.

### Tarkista se

1. Sivun **Hallinta** kohdassa **Ohjaussolmut** molempien tilana on oltava **Yhdistetty** ja version sama.
2. Osoitteen `https://cn2.lfmconnect.example.com/healthz` on vastattava `ok` toisesta verkosta.
3. Kirjaudu yhteen ohjaussolmuun yhdellä laitteella ja toiseen toisella, ja puhukaa kumpaankin suuntaan.
4. Lataa aiemmin avatut verkkosivut uudelleen, jotta ne tuntevat uuden ohjaussolmun.
5. **Harjoitelkaa vikaa.** Sopikaa ajankohta, pysäytä toinen komennolla `sudo systemctl stop lfm-control` ja katso, että sivut, puhelimet ja radiosolmut siirtyvät toiseen. Käynnistä se uudelleen ja tee sama toiselle.

### Pidä huolta kahdesta ohjaussolmusta

- **Käy koko tämä asiakirja läpi molemmille:** kaksi tapaa päästä palvelimelle, varmuuskopiot, valvonta ja loppulista.
- **Valvo niiden välistä yhteyttä.** Nämä lokin rivit kertovat siitä: `connected to another control node`, `control node disconnected` ja `not connected to the main control node`.
- **Päivitä ensin toinen ja viimeiseksi pääohjaussolmu**, yksi kerrallaan.
- **Jos pääohjaussolmu menetetään lopullisesti,** toinen voi ottaa pääroolin. Siihen tarvitaan klusterin pääkäyttäjän pääsyavain ja kaksi palautusavaimen kolmesta osasta. Ilman niitä liikenne jatkuu, mutta kukaan ei voi muuttaa mitään.
- **Jos niiden välinen yhteys katkeaa,** molemmat jatkavat yksin. Vain radiosolmun kanssa samalla puolella olevat kuulevat sen radiot ja puhuvat niiden kautta.
- **Jos ohjaussolmu tarvitsee näissä asetuksissa toisen nimen tai osoitteen,** poista se sivulla **Hallinta** ja liitä uusi, tyhjä solmu uudella nimellä.

[Tekninen käsikirja](../manual/technical-manual.md#useita-ohjaussolmuja) kertoo, miten kaikki toimii sisältä.

## Mitä on testattu

| Osa | Tilanne |
| --- | --- |
| Pilvipalvelin | Käytetty oikealla pilvipalvelimella julkaisulla 0.1.0 ja päivitetty sen jälkeen |
| Muistin ja suorittimen luvut | Mitattu simuloiduilla päivystäjillä yhdellä tietokoneella, julkaisulla 0.13.1 |
| Fyysinen tietokone ja oma virtuaalipalvelin | Debian 13 asennettiin omalla asennusohjelmallaan virtuaalikoneeseen, jossa on 2 Gt muistia. Sen jälkeen toimivat kaikki vaiheet avattuun käyttöönottosivuun asti, varmuuskopio, lokin asetukset ja uudelleenkäynnistys. Ohjelma siirrettiin käsin, koska testiverkko ei tavoita sen latausosoitetta. Ei kokeiltu oikealla tietokoneella, RAIDilla eikä valmiilla virtualisointialustalla |
| WireGuard | Toimi samassa virtuaalikoneessa simuloidun ylläpitäjän tietokoneen kanssa. SSH pääsi läpi tunnelissa mutta ei sen ohi. Ei kokeiltu internetin yli |
| Valvonnan komentosarja | Pysyi hiljaa, kun testipalvelin toimi, ja varoitti pysäytetystä palvelimesta ja varmenteesta, jota oli jäljellä 5 päivää |
| Osoitteenmuunnos ja `LFM_PUBLIC_IP` | Ei kokeiltu oikealla reitittimellä |
| Toinen ohjaussolmu | Kokeiltu vain yhdellä tietokoneella simuloiduilla radioilla ja katkoilla. Ei oikeilla palvelimilla |
| Cloudflare-esimerkki | Vain simuloidussa verkossa, ei oikealla tilillä |
| Arm64-palvelimet | Ohjelma käännetään niille, mutta asennusta ei ole kokeiltu |

Jos jokin tässä asiakirjassa ei vastaa näkemääsi, [kerro siitä projektille](https://github.com/lfmsoftware/lfmconnect/issues). Jätä oikeat nimet, osoitteet ja avaimet pois ilmoituksesta.

## Lähteet

Luettu 25.12.2026:

- Debian: [asennusoppaan laitteistovaatimukset](https://www.debian.org/releases/trixie/arm64/ch03s04.en.html)
- cloud-init: [NoCloud-lähde](https://docs.cloud-init.io/en/25.1/reference/datasources/nocloud.html), jota asennus omalle tietokoneelle käyttää
- Let's Encrypt: [määrärajat](https://letsencrypt.org/docs/rate-limits/)
- Proxmox VE: [cloud-init-tuki](https://pve.proxmox.com/wiki/Cloud-Init_Support)
- LFMconnect: [ohjaussolmun ylläpitäjän ohje](control-node-admin.md), [ohjaussolmun koventaminen](../design/control-node-hardening.md), [tekninen käsikirja](../manual/technical-manual.md) ja [yleissuunnitelma](../design/concept-plan.md)
