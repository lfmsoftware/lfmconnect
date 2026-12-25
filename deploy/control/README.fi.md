[English](README.md) | **Suomi**

# Ohjaussolmun asennus pilvipalvelimelle

*Suomennos englanninkielisestä sivusta, tilanne 25.12.2026. [Englanninkielinen sivu](README.md) on ensisijainen.*

Tämä tekee uudesta Debian 13 -palvelimesta ohjaussolmun: käyttöjärjestelmän
asetukset, palomuurin, automaattiset tietoturvapäivitykset, kontin ja palvelun. Se
toimii kaikilla palveluntarjoajilla, jotka hyväksyvät cloud-init-käyttäjätiedot.

Koko asennus alustan valinnasta alkaen, myös oma virtuaalipalvelin tai fyysinen
tietokone, SSH ja valvonta, on asiakirjassa
[LFMconnectin ohjaussolmun asentaminen](../../docs/fi/guides/installing-control-node.md).

Pidä täytetty kopiosi tiedostosta tämän tietovaraston ulkopuolella. Oikeat nimet ja
osoitteet eivät kuulu tänne.

## Tarvitset

- Tilin pilvipalveluntarjoajalla ja SSH-avainparin.
- Verkkotunnuksen, jonka DNS-tietueita voit muokata. Alla se on
  `lfmconnect.example.com`.
- Todennussovelluksen puhelimeesi sekä tulostimen tai paperia palautusavainta varten.

## 1. Luo palvelin

1. Kopioi `cloud-init.yaml` ja muuta arvot, joiden kohdalla lukee `CHANGE`.
2. Luo palvelin levykuvasta **Debian 13**. Kaksi suoritinydintä ja 4 Gt muistia
   riittävät hyvin.
3. Liitä kopiosi käyttäjätietojen (user data) kenttään, jonka nimi on usein *cloud
   config*.
4. Jos palveluntarjoajalla on oma palomuuri, salli siinä TCP 443, TCP 8444 ja UDP 8443
   kaikkialta ja TCP 22 vain omasta osoitteestasi.

| Portti | Käyttö |
| --- | --- |
| TCP 443 | Päivystäjän verkkosivu ja verkkotunnuksen todistaminen Let's Encryptille |
| TCP 8444 | Radiosolmut |
| UDP 8443 | Selainten, puhelinten ja radiosolmujen ääni |
| TCP 22 | Ylläpito SSH:lla |

## 2. Lisää DNS-tietueet

Lisää jokaiselle asetuksen `LFM_DOMAINS` nimelle tietue, joka osoittaa palvelimen
osoitteeseen:

| Tyyppi | Nimi | Osoite |
| --- | --- | --- |
| A | `lfmconnect.example.com` | Palvelimen IPv4-osoite |
| A | `cn1.lfmconnect.example.com` | Sama osoite |

Jos palvelimella on IPv6, lisää samat kaksi nimeä AAAA-tietueina, joissa on palvelimen
IPv6-osoite.

### Poista verkkoliikenteen välitys käytöstä

Jotkin DNS-palvelut voivat asettaa omat palvelimensa käyttäjien ja sinun palvelimesi
väliin. Tällaista kutsutaan välityspalvelimeksi (proxy). **Sen on oltava pois käytöstä
molemmilla nimillä**, tai ohjaussolmu ei toimi.

Esimerkkinä on Cloudflare. Tee jokaiselle tietueelle näin:

1. Avaa verkkotunnuksesi Cloudflaren hallintanäkymässä ja siirry sen DNS-tietueisiin.
2. Valitse **Add record** tai olemassa olevan tietueen kohdalta **Edit**.
3. Poista **Proxy status** käytöstä niin, että kohdassa lukee **DNS only** ja pilvi on
   harmaa. **Proxied** ja oranssi pilvi on väärin. Tarkista tämä joka kerta, koska
   välitys voi olla valmiiksi päällä, kun lisäät tietueen.
4. Valitse **Save**.

Välityksen on oltava pois käytöstä ja pysyttävä niin, koska:

- **Varmenne:** Let's Encrypt tarkistaa nimen ottamalla yhteyden palvelimesi porttiin 443.
  Jos välitys on päällä, se päätyy Cloudflareen eikä ohjaussolmu saa varmennetta.
  Tarkistus toistuu jokaisella uusimiskerralla.
- **Radiosolmut:** ne ottavat yhteyden porttiin 8444, jota Cloudflare ei välitä. Ne
  myös hyväksyvät vain ohjaussolmun oman varmenteen, eivät koskaan
  välityspalvelimen.
- **SSH:** se ei kulje välityksen läpi, joten et voisi ottaa yhteyttä nimellä.

UDP-portin 8443 ääni kulkee aina suoraan palvelimen osoitteeseen, joten välitys ei
suojaisi eikä piilottaisi sitäkään. Tiedoston `cloud-init.yaml` palomuuri sulkee kaikki
portit, joita ei tarvita.

Tarkista molemmat nimet omalta tietokoneeltasi:

```sh
nslookup lfmconnect.example.com 1.1.1.1
nslookup cn1.lfmconnect.example.com 1.1.1.1
```

Kummankin vastauksessa on oltava oman palvelimesi osoite. Jos näet muita osoitteita,
välitys on edelleen päällä. Kun olet poistanut sen käytöstä, odota viisi minuuttia ja
tarkista uudelleen. Jos olit jo avannut verkkosivun, varmenteen saaminen voi kestää
vielä jopa tunnin, koska Let's Encrypt rajoittaa, kuinka usein sitä voi yrittää.

## 3. Käynnistä ohjaussolmu

Odota ensimmäistä käynnistystä muutama minuutti ja ota sitten yhteys:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com
cloud-init status --wait
```

Palvelin hakee sitten ohjelman ja käynnistää ohjaussolmun itse, mikä voi kestää
muutaman minuutin. Se ei tarvitse GitHub-tiliä eikä avainta (token).

## 4. Perusta klusteri

Käyttöönotto-ohjelmaan pääsee vain palvelimelta itseltään, joten avaa tunneli omalta
tietokoneeltasi ja jätä se auki:

```sh
ssh -L 8445:localhost:8445 lfmadmin@cn1.lfmconnect.example.com
```

Etsi samassa yhteydessä kertakäyttöinen linkki ja avaa se selaimessasi:

```sh
sudo journalctl -u lfm-control | grep -o 'http://localhost:8445/.*' | tail -1
```

Käyttöönotto-ohjelman lopussa on osoite, jossa kirjaudut sisään. Ensimmäinen käynti
kestää muutaman sekunnin tavallista kauemmin, kun palvelin hakee varmenteensa.

## Päivitys

```sh
sudo lfm-update 0.10.0
```

Tämä hakee kyseisen version, tekee varmuuskopion komennolla `lfm-backup`, kirjoittaa
version tiedoston `/etc/lfmconnect/control.env` kohtaan `LFM_IMAGE`, käynnistää
uudelleen ja tarkistaa, että ohjaussolmu pysyy käynnissä. Jos lataus tai varmuuskopio
epäonnistuu, mitään ei muuteta. Päivitys katkaisee kaiken äänen hetkeksi, mutta ihmiset
pysyvät kirjautuneina.

Ilman versiota `sudo lfm-update` hakee version, joka kohdassa `LFM_IMAGE` jo on, eikä
tee varmuuskopiota. Julkaisut 0.8.0:aan asti tuntevat vain tämän muodon, joten tee
niissä varmuuskopio ja muuta rivi itse. Kun olet päivittänyt uudempaan julkaisuun,
[asenna sen komennot](#aiemmin-asennetun-palvelimen-komennot), niin saat uuden muodon.

### Vanha GitHub-avain

Ohjelma on ollut julkinen 23.12.2026 alkaen, joten palvelin ei tarvitse avainta (token)
sen hakemiseen. Poista avain, jos vanhemmalla palvelimella on vielä sellainen, koska
vanhentunut avain voi estää lataukset. Toinen komento poistaa siitä kertovan
varoituksen verkkosivulta:

```sh
sudo docker logout ghcr.io
sudo lfm-token-check
```

Jos palvelin pitää avaimensa, se kysyy GitHubilta päättymispäivän joka päivä.
Varoitus näkyy 7 päivää ennen sitä klusterin pääkäyttäjille verkkosivulla, komennossa
`lfm-update` ja komennon `lfm-token-check` lokissa. Jokainen päivystäjä näkee sen
verkkosivulla 2 päivää ennen. Ohjaussolmulle välittyy vain päivämäärä, ei koskaan
avainta.

### Aiemmin asennetun palvelimen komennot

`lfm-update` vaihtaa vain kontin. Uusi versio tuo mukanaan myös palvelimen uusimmat
komennot `lfm-update`, `lfm-token-check` ja `lfm-backup`, jotka ovat kontin kansiossa
`/server`. Asenna ne päivityksen jälkeen näin:

```sh
sudo docker cp "$(sudo docker ps -qf name=control):/server/." /root/lfm-server
sudo sh /root/lfm-server/install
```

## Varmuuskopiointi

```sh
sudo lfm-backup
```

Tämä tallentaa käynnissä olevan ohjelman, sen asetukset kansiosta `/etc/lfmconnect`,
muut palvelimella olevat LFMconnectin tiedostot ja kaiken kansiosta
`/var/lib/lfmconnect`. 10 uusinta varmuuskopiota säilyy kansiossa
`/var/backups/lfmconnect`. Komennon lopuksi näkyy niiden tila: ikä, koko, onko kukin
ehjä, ja vapaa levytila. `sudo lfm-backup status` näyttää vain sen.

Ohjaussolmu pysyy käynnissä. Se pysäytetään noin sekunnin kymmenesosaksi, kun sen
tiedot kopioidaan.

`lfm-backup` ei ole tiedostossa `cloud-init.yaml`, koska jotkin palveluntarjoajat
hyväksyvät vain 16 kt käyttäjätietoja. Asenna se myös uudelle palvelimelle
[yllä](#aiemmin-asennetun-palvelimen-komennot) kerrotulla tavalla.

Varmuuskopioissa on klusterin yksityinen avain, ja ne menetetään, jos palvelin
menetetään. Kopioi ne omalta tietokoneeltasi salatulle levylle muualle:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com 'sudo tar c -C /var/backups lfmconnect' > lfm-backups.tar
```

Palauta varmuuskopio näin: avaa pääkäyttäjän (root) komentotulkki komennolla
`sudo -i`, siirry varmuuskopion kansioon ja tarkista se. Laita se sitten paikalleen:

```sh
sha256sum -c SHA256SUMS
systemctl stop lfm-control
mv /var/lib/lfmconnect /var/lib/lfmconnect.old
tar xzpf files.tar.gz -C / --numeric-owner var/lib/lfmconnect etc/lfmconnect
docker load -i image.tar.gz
systemctl start lfm-control
```

## Ilman cloud-initiä

`compose.yaml` käynnistää saman kontin missä tahansa tietokoneessa, jossa on Docker tai
Podman Compose. Kopioi se kansioon, jossa on samanlainen `control.env` kuin tiedostossa
`cloud-init.yaml`.
