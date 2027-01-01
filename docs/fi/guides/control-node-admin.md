[English](../../guides/control-node-admin.md) | **Suomi**

# LFMconnect: ohjaussolmun ylläpitäjän ohje

Versio 0.28 · 1.1.2027 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Lisenssi: GNU General Public License, versio 2 tai (valintasi mukaan) mikä tahansa uudempi versio (GPL-2.0-or-later).

*Suomennos englanninkielisen asiakirjan versiosta 0.28. Englanninkielinen asiakirja on ensisijainen.*

Ohjaussolmun ylläpitäjä asentaa tietokoneet, joissa LFMconnectin ohjaussolmut toimivat, ja pitää niistä huolta. Linuxin komentorivin käytön pitäisi olla sinulle tuttua.

**Tästä versiosta.** Ohjaussolmun ohjelma toimii testiversiossa. Pilvipalvelimen asennusta on käytetty **vain kerran** oikealla pilvipalvelimella, julkaisulla 0.1.0. Se hakee ohjelman uusimman julkaistun version. Useita ohjaussolmuja on kokeiltu yhdessä vain yhdellä tietokoneella. Älä käytä sitä tositoimintaan.

## Mitä rooliin kuuluu

Ohjaussolmu kirjaa käyttäjät sisään, välittää puheryhmien äänen ja yhdistää radiosolmut. Klusterissa voi olla [useita ohjaussolmuja](#lisää-toinen-ohjaussolmu), jotta liikenne jatkuu, kun yksi vikaantuu. Ne tulivat julkaisussa 0.14.0.

| Sinä teet | Sinä et tee |
| --- | --- |
| Asennat käyttöjärjestelmän ja ohjaussolmun | Anna käyttäjille oikeuksia |
| Asennat päivitykset | Hyväksy uusia ohjaussolmuja |
| Teet ja testaat varmuuskopiot | Säilytä palautusavainta, ellei sinulle ole myös uskottu sen osaa |

Oikeanpuoleiset tehtävät kuuluvat klusterin pääkäyttäjälle. Testiversiossa roolisi on pääsy palvelimelle. Sitä vastaava oikeus LFMconnectissa on suunnitteilla. Sen avulla näet solmun kunnon, käynnistät päivityksiä ja kirjaat käyttäjiä ulos.

## Ennen kuin aloitat

Tarvitset:

- Tilin pilvipalveluntarjoajalla tai oman palvelimen. Kaksi suoritinydintä ja 4 Gt muistia riittävät hyvin.
- SSH-avainparin.
- Verkkotunnuksen, jonka DNS-tietueita voit muokata. Esimerkeissä käyttäjien osoite on `lfmconnect.example.com` ja ohjaussolmun `cn1.lfmconnect.example.com`.
- Tiedoston `cloud-init.yaml` projektin kansiosta `deploy/control`.
- Klusterin pääkäyttäjän tavoitettavissa viimeistä vaihetta varten.

**Valitse ohjaussolmun nimi huolella.** Siitä tulee osa jokaisen käyttäjän tunnistetta, eikä se saa koskaan muuttua.

## Asenna pilvipalvelimelle

### 1. Valmistele asetustiedosto

Kopioi `cloud-init.yaml` ja muuta arvot, joiden kohdalla lukee `CHANGE`:

| Arvo | Mitä siihen kirjoitetaan |
| --- | --- |
| Julkinen SSH-avain | Oma julkinen avaimesi. Salasanalla kirjautuminen on poistettu käytöstä |
| `LFM_NAME` | Ohjaussolmun pysyvä nimi |
| `LFM_DOMAINS` | Ensin käyttäjien osoite, sitten ohjaussolmun oma nimi. Pääsyavaimet kuuluvat ensimmäiseen nimeen |
| `LFM_NODE_HOST` | Radiosolmujen käyttämä osoite ja portti, esimerkiksi `cn1.lfmconnect.example.com:8444` |
| `admin4` | Verkko-osoitteet, joista SSH on sallittu. Aloita omasta nykyisestä osoitteestasi ja katso [Suojaa SSH](#suojaa-ssh) |

**Valitse `LFM_DOMAINS` ja `LFM_NODE_HOST` huolella.** Ne eivät saa muuttua ensimmäisen pääsyavaimen tai liittymiskoodin jälkeen. Käytä asetuksessa `LFM_NODE_HOST` nimeä, älä numero-osoitetta.

Älä kirjoita tiedostoon salasanoja, koska palveluntarjoaja säilyttää sen. Pidä kopiosi yksityisenä ja poissa projektin tietovarastosta.

Jos käytät IPv6:ta, rajaa myös `admin6`. Se sallii kaikki osoitteet, ellet muuta sitä.

### 2. Luo palvelin

1. Valitse levykuvaksi **Debian 13**.
2. Liitä tiedostosi käyttäjätietojen (user data) kenttään, jonka nimi on usein *cloud config*.
3. Jos palveluntarjoajalla on oma palomuuri, avaa nämä portit:

| Portti | Avataan | Käyttö |
| --- | --- | --- |
| TCP 443 | Kaikille | Verkkosivut ja verkkosivujen varmenne |
| TCP 8444 | Kaikille | Radiosolmut ja muut ohjaussolmut |
| UDP 8443 | Kaikille | Selainten, puhelinten ja radiosolmujen ääni |
| TCP 22 | Vain omalle osoitteellesi | Ylläpito |

### 3. Lisää DNS-tietueet

Lisää kummallekin nimelle tietue, joka osoittaa palvelimen osoitteeseen:

| Tyyppi | Nimi | Osoite |
| --- | --- | --- |
| A | `lfmconnect.example.com` | Palvelimen IPv4-osoite |
| A | `cn1.lfmconnect.example.com` | Sama osoite |

Jos palvelimella on IPv6, lisää samat kaksi nimeä AAAA-tietueina, joissa on palvelimen IPv6-osoite.

**Poista verkkoliikenteen välitys käytöstä.** Jotkin DNS-palvelut voivat asettaa omat palvelimensa käyttäjien ja sinun palvelimesi väliin. Tällaista kutsutaan välityspalvelimeksi (proxy). Sen on oltava pois käytöstä molemmilla nimillä, tai ohjaussolmu ei toimi.

Esimerkkinä on Cloudflare. Tee jokaiselle tietueelle näin:

1. Avaa verkkotunnuksesi Cloudflaren hallintanäkymässä ja siirry sen DNS-tietueisiin.
2. Valitse **Add record** tai olemassa olevan tietueen kohdalta **Edit**.
3. Poista **Proxy status** käytöstä niin, että kohdassa lukee **DNS only** ja pilvi on harmaa. **Proxied** ja oranssi pilvi on väärin. Tarkista tämä joka kerta, koska välitys voi olla valmiiksi päällä, kun lisäät tietueen.
4. Valitse **Save**.

Saman verkkotunnuksen muut nimet voivat pitää välityksensä, koska jokaisella tietueella on oma asetus.

Välityksen on oltava pois käytöstä ja pysyttävä niin, koska:

- **Varmenne:** varmennepalvelu Let's Encrypt tarkistaa nimen ottamalla yhteyden palvelimesi porttiin 443. Jos välitys on päällä, se päätyy Cloudflareen eikä ohjaussolmu saa varmennetta. Tarkistus toistuu jokaisella uusimiskerralla.
- **Radiosolmut:** ne ottavat yhteyden porttiin 8444, jota Cloudflare ei välitä. Ne myös hyväksyvät vain ohjaussolmun oman varmenteen.
- **SSH:** se ei kulje välityksen läpi, joten et voisi ottaa yhteyttä nimellä.

Ääni kulkee aina suoraan palvelimen osoitteeseen, joten välitys ei suojaisi eikä piilottaisi sitäkään.

**Tarkista molemmat nimet** omalta tietokoneeltasi:

```sh
nslookup lfmconnect.example.com 1.1.1.1
nslookup cn1.lfmconnect.example.com 1.1.1.1
```

Kummankin vastauksessa on oltava oman palvelimesi osoite. Jos näet muita osoitteita, välitys on edelleen päällä. Kun olet poistanut sen käytöstä, odota viisi minuuttia ja tarkista uudelleen. Jos olit jo avannut verkkosivun, varmenteen saaminen voi kestää vielä jopa tunnin, koska Let's Encrypt rajoittaa, kuinka usein sitä voi yrittää.

### 4. Käynnistä ohjaussolmu

Odota muutama minuutti ja ota sitten yhteys:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com
cloud-init status --wait
```

Palvelin hakee sitten ohjelman ja käynnistää ohjaussolmun itse. Lataus voi kestää muutaman minuutin. Et tarvitse GitHub-tiliä etkä avainta.

### 5. Avaa käyttöönottosivu klusterin pääkäyttäjän kanssa

Käyttöönottosivulle pääsee vain palvelimelta itseltään. Avaa tunneli tietokoneelta, jota klusterin pääkäyttäjä käyttää, ja jätä se auki:

```sh
ssh -L 8445:localhost:8445 lfmadmin@cn1.lfmconnect.example.com
```

Etsi samassa ikkunassa uusin kertakäyttöinen linkki:

```sh
sudo journalctl -u lfm-control | grep -o 'http://localhost:8445/.*' | tail -1
```

Jos mitään ei tulostu, palvelin on ehkä asennettu version 0.1.0 asetustiedostolla. Käytä silloin tätä komentoa:

```sh
sudo journalctl -a -u lfm-control |
  grep -ao 'http://localhost:8445/[^[:cntrl:][:space:]]*' | tail -1
```

Klusterin pääkäyttäjä avaa linkin kyseisen tietokoneen selaimessa ja noudattaa *klusterin pääkäyttäjän ohjetta*. Älä katso äläkä kopioi palautusavainta.

Kun käyttöönotto on valmis, sivu sulkeutuu lopullisesti. Tarkista, että käyttäjät voivat avata verkko-osoitteen. Ensimmäinen käynti voi kestää muutaman sekunnin, kun palvelin hakee varmenteensa.

## Lisää toinen ohjaussolmu

Toinen ohjaussolmu pitää liikenteen käynnissä, kun ensimmäinen vikaantuu. Sijoita se eri paikkaan, mieluiten eri palveluntarjoajalle. Vähintään yhden pitäisi toimia laitteistossa, jota organisaatiosi hallitsee.

**Yksi ohjaussolmu on pääohjaussolmu,** ja muutokset tehdään vain siinä. Muut kopioivat ne. Klusterin pääkäyttäjä voi siirtää pääroolin palautusavaimella, kuten *klusterin pääkäyttäjän ohjeessa* kerrotaan.

**Ennen kuin aloitat:**

- Päivitä ensimmäinen ohjaussolmu julkaisuun 0.14.0 tai uudempaan ja tarkista siinä `LFM_DOMAINS` ja `LFM_NODE_HOST`. Myöhemmin niitä ei voi muuttaa.
- Tee siitä varmuuskopio ja kopioi se pois palvelimelta. **Ensimmäisen pääsyavaimen tai liittymiskoodin jälkeen et voi palata julkaisuun 0.13.1 tai vanhempaan.**
- Pyydä klusterin pääkäyttäjää lisäämään kaksi pääsyavainta.

**Asenna uusi palvelin** samalla tavalla kuin ensimmäinen, käyttöönottosivuun asti, ja käytä samaa julkaisua. Anna sille omat asetukset:

| Arvo | Esimerkki |
| --- | --- |
| `LFM_NAME` | Uuden ohjaussolmun oma pysyvä nimi |
| `LFM_DOMAINS` | `cn2.lfmconnect.example.com` |
| `LFM_NODE_HOST` | `cn2.lfmconnect.example.com:8444` |

- **Verkkonimen on oltava ensimmäisen ohjaussolmun verkko-osoitteen alla** kuten esimerkissä. Muuten klusterin pääkäyttäjän pääsyavaimet eivät toimi siellä.
- **Avaa samat portit kuin ensimmäisessä.** TCP 8444:n on oltava auki molemmissa, koska ohjaussolmut käyttävät sitä keskenään kumpaankin suuntaan.
- **Käytä kiinteää osoitetta.** Jos palvelimen osoite muuttuu, verkkosivujen ja puhelinten ääni voi loppua.

**Liity klusteriin** yhdessä klusterin pääkäyttäjän kanssa:

1. Avaa käyttöönottosivu tunnelin kautta kuten [vaiheessa 5](#5-avaa-käyttöönottosivu-klusterin-pääkäyttäjän-kanssa). Uudella palvelimella voit tehdä sen itse.
2. Valitse **Klusterin uusi ohjaussolmu**.
3. Liitä klusterin pääkäyttäjältä saamasi liittymiskoodi ja valitse **Pyydä liittymistä**. Koodi toimii 1 tunnin.
4. Lue sivulla näkyvä sormenjälki ääneen klusterin pääkäyttäjälle, joka vertaa sitä omaan sivuunsa ja hyväksyy.
5. Odota, kunnes sivulla lukee **Tämä ohjaussolmu on nyt klusterissa**. Avaa sitten sen verkko-osoite ja tarkista, että pääset kirjautumaan sisään.

**Uudella palvelimella on nyt kaikki,** myös salasanojen tiivisteet ja todennussovellusten avaimet. Suojaa ja varmuuskopioi se yhtä hyvin kuin ensimmäinen.

Jos ohjaussolmu tarvitsee toisen nimen tai osoitteen, klusterin pääkäyttäjä poistaa sen ja sinä asennat sen uudelleen uutena, tyhjällä datakansiolla ja uudella nimellä.

## Suojaa SSH

SSH avaa koko palvelimen, joten älä jätä sitä auki kaikille osoitteille. Voit itse valita, miten rajaat sen. Tavallisia tapoja ovat nämä:

| Tapa | Miten se toimii | Hyvä tietää |
| --- | --- | --- |
| Pääsypalvelu, esimerkiksi Cloudflare | Palvelin ottaa yhteyden palveluun, ja sinä kirjaudut ensin sinne | Avointa SSH-porttia ei ole. Toimii mistä tahansa verkosta |
| WireGuard | Tietokoneesi liittyy palvelimen kanssa samaan yksityiseen verkkoon | Ei riipu mistään muusta yrityksestä |
| Kiinteä osoite | Palomuuri päästää läpi vain oman osoitteesi | Toimii vain, jos osoitteesi ei koskaan muutu |
| Avataan tarvittaessa | Palveluntarjoajan palomuuri pitää portin 22 kiinni, ja avaat sen hetkeksi palveluntarjoajan hallintasivulla | Hyvä toiseksi tavaksi |

**Pidä aina kaksi tapaa päästä palvelimelle ja testaa molemmat.** Jos ainoa tapa pettää, et pääse palvelimelle. Palveluntarjoajan konsolista ei ole apua, koska palvelimen tunnuksilla ei ole salasanaa. Kansion `docs/fi/design` asiakirja *ohjaussolmun koventaminen* vertaa tapoja ja kertoo kunkin palomuuriasetukset.

### Esimerkki: SSH Cloudflaren kautta

Tämä on yksi esimerkki. LFMconnect ei tarvitse Cloudflarea, ja voit poistaa sen myöhemmin asentamatta palvelinta uudelleen.

Palvelimella oleva pieni ohjelma `cloudflared` ottaa yhteyden Cloudflareen. Kirjaudut ensin Cloudflareen ja sitten palvelimelle omalla SSH-avaimellasi kuten ennenkin. Cloudflare välittää yhteyden mutta ei voi lukea sitä.

Tarvitset:

- Toimivan SSH-yhteyden palvelimelle [vaiheen 4](#4-käynnistä-ohjaussolmu) mukaan.
- Verkkotunnuksen, jonka DNS on Cloudflaressa, ja tilin, jossa on otettu käyttöön Cloudflaren Zero Trust. Ilmainen taso riittää pienelle ryhmälle.
- Kaksivaiheisen kirjautumisen itse Cloudflaren tilille.
- Uuden nimen SSH:lle suoraan verkkotunnuksen alle. Esimerkissä se on `ssh-cn1.example.com`. **Älä käytä LFMconnectin nimiä.** Niiden välityksen on pysyttävä pois käytöstä.

Cloudflare muuttaa sivujaan silloin tällöin, joten painikkeen nimi voi olla toinen kuin tässä.

**1. Määritä, kuka saa ottaa yhteyden.** Tee tämä ensin, jotta uusi nimi ei ole hetkeäkään auki muille. Tee Cloudflaren hallintanäkymässä näin:

1. Avaa **Zero Trust**, **Access controls**, **Access settings**. Valitse kohdassa **Allow multi-factor authentication (MFA)** hyväksymäsi tavat, esimerkiksi fyysinen suojausavain, ja tallenna.
2. Avaa **Access controls**, **Applications** ja valitse **Create new application**.
3. Valitse **Self-hosted and private** ja sitten **Add public hostname**, ja anna nimi `ssh-cn1.example.com`.
4. Lisää pääsysääntö (access policy), jonka toiminto on **Allow** ja jossa on jokaisen ohjaussolmun ylläpitäjän sähköpostiosoite. Kaikki muut torjutaan.
5. Aseta sovellus vaatimaan MFA. Jos et näe valintaa, luo sovellus, avaa se uudelleen painikkeella **Edit** ja etsi kohdasta **Authentication** välilehti **MFA**.
6. Sen jälkeen jokainen ylläpitäjä avaa osoitteen `https://YOUR-TEAM.cloudflareaccess.com/AddMfaDevice` ja lisää oman laitteensa. `YOUR-TEAM` on ryhmäsi nimi Zero Trustissa.

**2. Luo tunneli omalla tietokoneellasi.** Asenna `cloudflared` [Cloudflaren lataussivulta](https://developers.cloudflare.com/tunnel/downloads/). Aja sitten:

```sh
cloudflared tunnel login
cloudflared tunnel create lfm-cn1
cloudflared tunnel route dns lfm-cn1 ssh-cn1.example.com
```

Ensimmäinen komento avaa selaimen, jossa valitset verkkotunnuksen. Toinen näyttää tunnelin tunnisteen ja sen avaintiedoston nimen, jonka lopussa on `.json`. Kopioi tiedosto palvelimelle ja kirjoita tunniste kohtaan `TUNNEL-ID`:

```sh
scp ~/.cloudflared/TUNNEL-ID.json lfmadmin@cn1.lfmconnect.example.com:tunnel.json
```

**Pidä nämä tiedostot salassa.** Tiedostolla `.json` voi käyttää tunneliasi, ja saman kansion tiedostolla `cert.pem` voi hallita kaikkia tilin tunneleita. Poista molemmat tietokoneeltasi, kun kaikki toimii. Saat uuden tiedoston `cert.pem` kirjautumalla uudelleen.

**3. Asenna ohjelma palvelimelle.** Nämä komennot ovat [Cloudflaren pakettisivulta](https://pkg.cloudflare.com/). Viimeinen lisää ohjelman automaattisiin päivityksiin, koska Debianin omat päivitykset eivät kata sitä:

```sh
sudo mkdir -p --mode=0755 /usr/share/keyrings
curl -fsSL https://pkg.cloudflare.com/cloudflare-main.gpg | sudo tee /usr/share/keyrings/cloudflare-main.gpg >/dev/null
echo 'deb [signed-by=/usr/share/keyrings/cloudflare-main.gpg] https://pkg.cloudflare.com/cloudflared any main' | sudo tee /etc/apt/sources.list.d/cloudflared.list
sudo apt-get update && sudo apt-get install cloudflared
echo 'Unattended-Upgrade::Origins-Pattern:: "site=pkg.cloudflare.com";' | sudo tee /etc/apt/apt.conf.d/53cloudflared
```

**4. Käynnistä tunneli.** Siirrä avaintiedosto paikalleen:

```sh
sudo install -d -m 700 /etc/cloudflared
sudo install -m 600 tunnel.json /etc/cloudflared/tunnel.json
rm tunnel.json
```

Luo tiedosto `/etc/cloudflared/config.yml`, esimerkiksi komennolla `sudo nano /etc/cloudflared/config.yml`. Sen ansiosta tunneli pääsee vain SSH:hon:

```yaml
tunnel: TUNNEL-ID
credentials-file: /etc/cloudflared/tunnel.json
ingress:
  - hostname: ssh-cn1.example.com
    service: ssh://localhost:22
  - service: http_status:404
```

Tarkista tiedosto ja käynnistä palvelu. Ensimmäisen komennon on vastattava `OK`:

```sh
sudo cloudflared tunnel --config /etc/cloudflared/config.yml ingress validate
sudo cloudflared --config /etc/cloudflared/config.yml service install
systemctl status cloudflared
```

**5. Ota yhteys sen kautta.** Lisää omalla tietokoneellasi tämä tiedostoon `~/.ssh/config`:

```
Host cn1-admin
  HostName ssh-cn1.example.com
  HostKeyAlias cn1.lfmconnect.example.com
  User lfmadmin
  ProxyCommand cloudflared access ssh --hostname %h
```

Jos tietokoneesi ei löydä ohjelmaa `cloudflared`, kirjoita siihen sen koko polku. Rivin `HostKeyAlias` ansiosta tietokoneesi odottaa palvelimelta samaa avainta kuin ennenkin. Jos se varoittaa muuttuneesta avaimesta, keskeytä ja selvitä syy.

```sh
ssh cn1-admin
```

Selain avautuu Cloudflareen kirjautumista varten, ja sitten palvelin vastaa. Käytä tästä lähtien tämän ohjeen komennoissa nimeä `cn1-admin` osoitteen `lfmadmin@cn1.lfmconnect.example.com` tilalla. Myös tunneli käyttöönottosivulle toimii:

```sh
ssh -L 8445:localhost:8445 cn1-admin
```

**6. Sulje suora yhteys.** Valitse ja testaa ensin toinen tapa päästä palvelimelle. Jos se on kiinteä osoite, pidä osoite alla olevassa tiedostossa. Jos se on WireGuard, lisää ensin sen rivit koventamisen asiakirjasta. Jos avaat portin 22 vain tarvittaessa, sulje se palveluntarjoajan palomuurissa ja jätä tämä tiedosto auki kaikille osoitteille, koska muuten palvelin itse torjuisi sinut silti.

Kun haluat sulkea suoran SSH:n palvelimen omassa palomuurissa, aseta nämä arvot tiedostoon `/etc/lfmconnect/admin-addresses.nft`:

```
define admin4 = { 127.0.0.1/32 }
define admin6 = { ::1/128 }
```

Pidä SSH-istuntosi auki ja ota muutos käyttöön:

```sh
sudo nft -c -f /etc/nftables.conf && sudo systemctl reload nftables
```

Kokeile sitten molempia tapoja toisessa ikkunassa. Komennon `ssh cn1-admin` on toimittava, ja tämän on epäonnistuttava:

```sh
ssh -o ConnectTimeout=5 lfmadmin@cn1.lfmconnect.example.com
```

**Jälkeenpäin:**

- **Kun ylläpitäjä jättää tehtävän,** poista hänet Cloudflaren pääsysäännöstä ja hänen avaimensa palvelimen tiedostosta `~/.ssh/authorized_keys`.
- **Jos Cloudflare on epäkunnossa,** radioliikenne jatkuu. Käytä toista tapaa päästä palvelimelle.
- **`lfm-backup` ei tallenna kansiota `/etc/cloudflared`.** Tee esimerkki uudella palvelimella alusta asti uudella tunnelilla.

Nämä vaiheet noudattavat Cloudflaren ohjeita joulukuulta 2026. Asetustiedosto, SSH-asetukset ja palomuuri on testattu simuloidussa verkossa, mutta koko esimerkkiä **ei ole vielä testattu oikealla Cloudflare-tilillä**.

## Asenna ilman cloud-initiä

Saman kansion `compose.yaml` käynnistää ohjaussolmun missä tahansa tietokoneessa, jossa on Docker tai Podman Compose. Tee sen viereen tiedosto `control.env`, jossa ovat tiedostossa `cloud-init.yaml` näytetyt asetukset. Silloin palomuuri, SSH ja automaattiset päivitykset on asetettava itse.

Jos haluat kokeilla LFMconnectia yhdellä tietokoneella ilman palvelinta, noudata projektin ohjetta `docs/test-setup.md`.

## Päivittäinen ylläpito

| Tehtävä | Komento |
| --- | --- |
| Katso, onko ohjelma käynnissä | `systemctl status lfm-control` |
| Seuraa lokia | `sudo journalctl -fu lfm-control` |
| Käynnistä uudelleen | `sudo systemctl restart lfm-control` |
| Tarkista levytila | `df -h` |
| Tee varmuuskopio | `sudo lfm-backup` |
| Katso varmuuskopioiden tila | `sudo lfm-backup status` |

Uudelleenkäynnistys katkaisee kaiken äänen hetkeksi. Ihmiset pysyvät kirjautuneina, ja heidän sivunsa yhdistävät itsestään uudelleen. Sovi ajankohdasta päivystäjien kanssa.

Debian asentaa tietoturvapäivityksensä itse. Jos jokin niistä vaatii uudelleenkäynnistyksen, palvelin käynnistyy uudelleen kello 03.30 oman kellonsa mukaan.

## Päivitä LFMconnect

1. Kerro päivystäjille.
2. Käynnistä päivitys antamalla haluamasi version numero:

```sh
sudo lfm-update 0.10.0
```

3. Odota, kunnes se ilmoittaa `Running`. Komento lataa ensin version ja tekee varmuuskopion ja vasta sitten vaihtaa version ja käynnistää ohjelman uudelleen. Jos lataus tai varmuuskopio epäonnistuu, mitään ei muuteta.
4. Avaa verkkosivu tai pyydä päivystäjää avaamaan se ja tarkista, että puheryhmät ja radiosolmut ovat palanneet. Sivun yläreunassa näkyvät ohjaussolmun nimi ja versio.

**Julkaisuissa 0.8.0:aan asti komennosta ei ole tätä muotoa.** Ne eivät välitä numerosta vaan pysyvät vanhassa versiossa. Päivitä niistä näin:

1. Tee varmuuskopio komennolla `sudo lfm-backup`. Julkaisussa 0.5.1 ja sitä vanhemmissa [tee se käsin](#tee-varmuuskopio-julkaisussa-051-tai-vanhemmassa).
2. Aseta haluamasi versio tiedoston `/etc/lfmconnect/control.env` riville `LFM_IMAGE`.
3. Suorita `sudo lfm-update` ilman numeroa.
4. [Asenna palvelimen uusimmat komennot](#asenna-palvelimen-uusimmat-komennot). Siitä lähtien yksi komento riittää.

**Ohjelmalla on uusi osoite.** Julkaisun 0.4.0 jälkeiset julkaisut ovat vain osoitteessa `ghcr.io/lfmsoftware/lfm-control`. Jos rivillä `LFM_IMAGE` on vielä `ghcr.io/khuopio/lfm-control`, muuta se kohta käsin. Muuten ohjaussolmu pysyy julkaisussa 0.4.0, vaikka rivin lopussa olisi `latest`. Julkaisut 0.4.0:aan asti pysyvät vanhassa osoitteessa, joten käytä sitä, jos sinun on palattava niihin.

Päivitys katkaisee kaiken äänen hetkeksi samalla tavalla kuin uudelleenkäynnistys. Ihmiset pysyvät kirjautuneina. Avoimet sivut kertovat, että ohjaussolmu on päivitetty, ja tarjoavat sivun lataamista uudelleen.

**Jos ohjaussolmuja on useita,** päivitä ensin muut ja viimeiseksi pääohjaussolmu, yksi kerrallaan. Tarkista aina sivun **Hallinta** kohdasta **Ohjaussolmut**, että jokainen on taas yhdistetty, ennen kuin jatkat. Jos ohjaussolmu on liian vanha ymmärtämään uutta muutoslajia, se lopettaa muutosten kopioinnin mutta välittää edelleen liikennettä.

**Radiosolmut seuraavat perässä.** Julkaisusta 0.4.0 alkaen ohjaussolmu tuo päivitykset myös niille radiosolmuille, jotka on asennettu levykuvasta. Se päivittää solmut yksi kerrallaan, kunkin silloin, kun sen radiot ovat olleet hiljaa 10 minuuttia. Solmut eivät palaa vanhaan versioon, vaikka sinä palaisit vanhempaan julkaisuun.

- Kerro radiosolmujen ylläpitäjille ennen päivitystä.
- Lataus on noin 280 Mt aiempaa suurempi, koska siinä ovat mukana nämä päivitykset. Tarkista ensin levytila.
- Jos haluat pysäyttää nämä päivitykset, lisää rivi `LFM_NODE_UPDATES=` tiedostoon `/etc/lfmconnect/control.env` ja käynnistä ohjaussolmu uudelleen. Käynnistä päivitykset taas poistamalla rivi. Ilman niitä radiosolmut jäävät myös ilman tietoturvakorjauksia, joten älä jätä riviä paikalleen.
- Päivitä vähintään kerran kuussa, jos uusi julkaisu on saatavilla, koska näiden radiosolmujen tietoturvakorjaukset tulevat vain tätä kautta.

**Vanhempaan julkaisuun ei aina voi palata.** Silloin paluutie on ennen päivitystä tehty varmuuskopio.

- **Ensimmäinen julkaisu julkaisun 0.15.2 jälkeen** tuntee liitäntäkortin, joka voi vaihtaa kanavaa: RIM-Maxtracin. Kun joku on valinnut sen radiolle, ohjaussolmussa ei voi palata julkaisuun 0.15.2 tai vanhempaan. Päivitä kaikki ohjaussolmut ja radiosolmu, ennen kuin kukaan valitsee sen.
- **Julkaisu 0.15.0** antaa klusterin pääkäyttäjän nimetä puheryhmiä uudelleen, poistaa niitä ja poistaa käyttäjän yhdestä niistä. Ensimmäisen tällaisen muutoksen jälkeen ohjaussolmussa ei voi palata julkaisuun 0.14.0 tai vanhempaan.
- **Julkaisu 0.14.0** tuo pääsyavaimet ja useat ohjaussolmut. Ensimmäisen pääsyavaimen tai liittymiskoodin jälkeen ohjaussolmussa ei voi palata julkaisuun 0.13.1 tai vanhempaan.
- **Julkaisussa 0.10.0** jokaisella käyttäjällä voi olla todennussovellus. Kun joku muu kuin ensimmäinen klusterin pääkäyttäjä on ottanut sen käyttöön, ohjaussolmussa ei voi palata julkaisuun 0.9.0 tai vanhempaan. Ne eivät myöskään tunne sääntöä, että käyttäjältä vaaditaan sovellus.
- **Julkaisu 0.5.1** tuo radioiden ja niiden kanavien tiedot. Kun joku on tallentanut niitä, ohjaussolmussa ei voi palata julkaisuun 0.5.0 tai vanhempaan.
- **Julkaisu 0.4.0** tuo puheaikarajat. Kun joku on asettanut sellaisen, ohjaussolmussa ei voi palata julkaisuun 0.3.0 tai vanhempaan. Puheenvuorot päättyvät silloin 1 minuuttiin, ellei pääkäyttäjä muuta rajaa, joten kerro päivystäjille ennen päivitystä.
- **Julkaisu 0.3.0** tuo oikeat radioiden liitäntäkortit. Kun joku on lisännyt radiosolmun tai muuttanut radiota siinä, ohjaussolmussa ei voi palata julkaisuun 0.2.0 tai vanhempaan. Sen jälkeen jokainen radio tarvitsee liitäntäkortin, joten kerro radiosolmujen ylläpitäjälle ennen päivitystä.
- **Julkaisu 0.1.2.** Kun joku on lisännyt TEST-puheryhmän tai papukaijan tai muuttanut käyttäjän oikeuksia, ohjaussolmussa ei voi enää palata julkaisuun 0.1.0 tai 0.1.1, koska ne eivät tunne näitä muutoksia. Niiden sivut eivät näytä versiota eivätkä ilmoitusta päivityksestä, joten pyydä päivystäjiä lataamaan sivu uudelleen, kun olet päivittänyt niistä.

### Poista vanha GitHub-avain

Ohjelma on ollut julkinen 23.12.2026 alkaen, joten palvelin ei tarvitse avainta (token) sen hakemiseen. Aiemmin asennetulla palvelimella voi vielä olla sellainen. **Poista se**, koska vanhentunut avain voi estää lataukset, ja verkkosivu varoittaa siitä 7 päivää ennen vanhenemista:

```sh
sudo docker logout ghcr.io
sudo lfm-token-check
```

Toinen komento poistaa varoituksen. Poista sitten avain myös GitHubista, jos mikään muu ei käytä sitä.

Vain vanhassa osoitteessa olevat julkaisut 0.4.0:aan asti tarvitsevat vielä avaimen. Säilytä se, jos sinun on ehkä palattava niihin.

### Asenna palvelimen uusimmat komennot

`lfm-update` vaihtaa vain ohjaussolmun ohjelman. Julkaisu 0.5.1 tuo komennon `lfm-token-check`, julkaisu 0.6.0 komennon `lfm-backup` ja julkaisu 0.9.0 komennon `lfm-update` versionumeron kanssa. Asenna palvelimen uusimmat komennot aina, kun olet päivittänyt johonkin näistä. Tee se myös uudella palvelimella:

```sh
sudo docker cp "$(sudo docker ps -qf name=control):/server/." /root/lfm-server
sudo sh /root/lfm-server/install
```

## Varmuuskopioi

Yksi komento tekee varmuuskopion ja näyttää kaikkien varmuuskopioiden tilan:

```sh
sudo lfm-backup
```

**Julkaisussa 0.5.1 ja sitä vanhemmissa komentoa ei ole.** Jos julkaisu on 0.6.0 tai uudempi mutta palvelin ei tunne komentoa, [asenna ensin palvelimen uusimmat komennot](#asenna-palvelimen-uusimmat-komennot).

- **Mitä tallennetaan:** käynnissä oleva LFMconnect-ohjelma, sen asetukset ja kaikki tiedot, kuten käyttäjät, radiot ja klusterin yksityinen avain. Palvelimen GitHub-avainta ei tallenneta.
- **10 uusinta varmuuskopiota säilyy** kansiossa `/var/backups/lfmconnect`. Kun yhdestoista on valmis, vanhin poistetaan.
- **Ääni pysähtyy noin kymmenesosasekunniksi.** Kenenkään yhteys ei katkea, joten voit tehdä varmuuskopion milloin tahansa.
- **Tilasta** näkyy, milloin kukin varmuuskopio on tehty, sen kansio, sen koko ja onko se ehjä vai vioittunut, ja lopuksi vapaa levytila. `sudo lfm-backup status` näyttää saman tekemättä varmuuskopiota.

Jos ohjaussolmuja on useita, varmuuskopioi niistä jokainen. Tee varmuuskopio ennen jokaista päivitystä sekä käyttäjiin tai radiosolmuihin tehtyjen suurten muutosten jälkeen.

**Kopioi varmuuskopiot pois palvelimelta.** Jos palvelin menetetään, nekin menetetään. Suorita tämä omalla tietokoneellasi Linuxissa, macOS:ssä tai Windowsin komentokehotteessa (ei PowerShellissä, joka voi vioittaa tiedoston) ja tallenna tiedosto salatulle levylle:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com "sudo tar c -C /var/backups lfmconnect" > lfm-backups.tar
```

**Kuka tahansa, jolla on kopio, voisi esiintyä klusterinasi**, joten älä koskaan säilytä sitä salaamattomana. Säilytä myös täytetty asetustiedostosi.

### Tee varmuuskopio julkaisussa 0.5.1 tai vanhemmassa

Tämä pysäyttää ohjaussolmun hetkeksi, joten kerro ensin päivystäjille:

```sh
sudo systemctl stop lfm-control
sudo sh -c 'umask 077; tar czf /root/lfm-backup.tar.gz -C /var/lib lfmconnect'
sudo systemctl start lfm-control
```

Siirrä tiedosto salatulle levylle pois palvelimelta. Palauta se näin: pysäytä ohjaussolmu, siirrä `/var/lib/lfmconnect` sivuun, suorita tiedoston kansiossa `sudo tar xzpf lfm-backup.tar.gz -C /var/lib` ja käynnistä ohjaussolmu uudelleen samalla julkaisulla, jolla varmuuskopio tehtiin.

## Palauta

Nämä vaiheet koskevat komennolla `lfm-backup` tehtyjä varmuuskopioita. Jos palaat vanhaan tilaan samalla palvelimella, aloita vaiheesta 3. Varmuuskopiot ovat siellä jo.

1. Asenna uusi palvelin samalla asetustiedostolla, jotta ohjaussolmun nimi säilyy. Varmista, että vanha palvelin on sammutettu. Älä koskaan käytä kahta kopiota samasta ohjaussolmusta.
2. Kopioi `lfm-backups.tar` uudelle palvelimelle ja pura se:

```sh
scp lfm-backups.tar lfmadmin@cn1.lfmconnect.example.com:
ssh lfmadmin@cn1.lfmconnect.example.com
sudo tar xpf lfm-backups.tar -C /var/backups
rm lfm-backups.tar
```

3. Siirry pääkäyttäjäksi (root), luettele varmuuskopiot ja siirry haluamasi varmuuskopion kansioon. Tässä nimi on esimerkki:

```sh
sudo -i
ls /var/backups/lfmconnect
cd /var/backups/lfmconnect/20261223-064833-v0.5.0
```

4. Tarkista varmuuskopio. Jatka vain, jos jokaisella rivillä lukee `OK`:

```sh
sha256sum -c SHA256SUMS
```

5. Pysäytä ohjaussolmu, laita varmuuskopio paikalleen ja käynnistä uudelleen:

```sh
systemctl stop lfm-control
mv /var/lib/lfmconnect /var/lib/lfmconnect.old
tar xzpf files.tar.gz -C / --numeric-owner var/lib/lfmconnect etc/lfmconnect
docker load -i image.tar.gz
systemctl start lfm-control
```

6. Jos palvelin on uusi, ohjaa DNS-tietueet siihen.
7. Kun kaikki toimii, poista `/var/lib/lfmconnect.old`. Myös siinä on yksityinen avain.

Varmuuskopion jälkeen tehdyt muutokset menetetään. Se koskee myös käytöstä poistettuja käyttäjiä, joten tarkista klusterin pääkäyttäjän kanssa, ettei kukaan ole saanut oikeuksiaan takaisin.

**Jos ohjaussolmuja on useita,** vanhasta varmuuskopiosta palautettu pääohjaussolmu saa uudemmat muutokset takaisin muilta. Jos se on poissa lopullisesti, klusterin pääkäyttäjä voi sen sijaan tehdä toisesta pääohjaussolmun.

Ohjelman, asetusten ja tietojen palauttaminen kopioidusta varmuuskopiosta on testattu testiympäristössä. Koko palautusta uudelle pilvipalvelimelle ei ole testattu, joten harjoittele sitä ennen kuin tarvitset sitä.

## Poista pääkäyttäjän kadonneet pääsyavaimet

Käytä tätä, kun klusterin pääkäyttäjä on kadottanut kaikki pääsyavaimensa eikä pääse sivulle **Hallinta**. **Varmista, että pyyntö todella tulee häneltä.** Tee tämä pääohjaussolmussa ja kirjoita hänen käyttäjätunnuksensa kohtaan `HANDLE`. Kaikki ääni siinä ohjaussolmussa pysähtyy hetkeksi.

```sh
sudo systemctl stop lfm-control
cd /etc/lfmconnect
sudo docker compose --env-file control.env run --rm control -reset-passkeys HANDLE
sudo systemctl start lfm-control
```

Komento kertoo, montako pääsyavainta se poisti. Pääkäyttäjä avaa sitten sivun **Hallinta** salasanalla ja kertakoodilla ja lisää uudet pääsyavaimet.

## Jos jokin menee vikaan

| Ongelma | Mitä tehdä |
| --- | --- |
| Verkkosivu ei avaudu, tai se näyttää varmennevirheen tai Cloudflaren virheen | Tarkista ensin molemmat nimet komennolla `nslookup` kuten vaiheessa 3. Vastauksena on oltava palvelimen oma osoite. Tarkista sitten TCP-portti 443 ja loki |
| Varmennetta ei myönnetä | Verkkotunnuksen on osoitettava suoraan tähän palvelimeen eikä välityspalvelimeen, ja TCP-portin 443 on oltava auki kaikille |
| Käyttäjät pääsevät sisään mutta eivät kuule mitään | Tarkista, että UDP-portti 8443 on auki. Jos palvelin on osoitteenmuunnoksen takana, aseta `LFM_PUBLIC_IP` |
| Kaikissa radioissa lukee **Yhdistetty ilman UDP:tä** | Ne toimivat, mutta ääni pätkii herkemmin. Tarkista, että UDP-portti 8443 on auki myös palveluntarjoajan palomuurissa. Radiosolmut, joiden julkaisu on 0.7.2 tai vanhempi, näyttävät tämän aina |
| Mihinkään radiosolmuun ei ole yhteyttä | Tarkista TCP-portti 8444 ja `LFM_NODE_HOST` ja se, ettei ohjaussolmun nimi ole välityspalvelimen takana |
| Lokissa lukee tekstin sijasta `blob data` | Lisää komentoon `-a`: `sudo journalctl -a -u lfm-control`. Näin käy palvelimilla, jotka on asennettu version 0.1.0 asetustiedostolla |
| Lokissa toistuu `unauthorized` tai `denied` | Tarkista rivin `LFM_IMAGE` osoite. Jos palvelimella on vanha GitHub-avain, [poista se](#poista-vanha-github-avain) |
| Ohjaussolmun tilana on **Ei yhteyttä** kohdassa **Ohjaussolmut** | Tarkista, että se on käynnissä ja että TCP-portti 8444 on auki molemmissa palvelimissa. Loki kertoo syyn: `sudo journalctl -u lfm-control -n 50` |
| Uusi ohjaussolmu ei voi liittyä | Liittymiskoodi voi olla käytetty tai yli 1 tunnin vanha. Pyydä uusi. Tarkista, että uusi palvelin tavoittaa pääohjaussolmun TCP-portin 8444 |
| Käyttöönottolinkki ei toimi | Jokaisella käynnistyksellä tehdään uusi linkki. Käytä uusinta ja tarkista, että tunneli on auki. Jos komento ei tulosta linkkiä, katso vaihe 5 |
| Palvelimelle on ehkä murtauduttu | Pysäytä se, säilytä levy tutkimista varten ja kerro klusterin pääkäyttäjälle |

## Suunnitteilla: kirjaa käyttäjä heti ulos

Voit lopettaa kenen tahansa käyttäjän kirjautumisen ja katkaista hänen yhteytensä heti, esimerkiksi kun puhelin on kadonnut. Testiversiossa sen voi tehdä vain klusterin pääkäyttäjä kohdassa **Voimassa olevat kirjautumiset** sivulla **Hallinta**. Jos käyttäjä kertoo sinulle kadonneesta puhelimesta, ota heti yhteyttä klusterin pääkäyttäjään.
