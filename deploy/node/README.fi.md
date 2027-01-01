[English](README.md) | **Suomi**

# Radiosolmun asennus

*Suomennos englanninkielisestä sivusta, tilanne 1.1.2027. [Englanninkielinen sivu](README.md) on ensisijainen.*

Jokaisella julkaisulla on kaksi valmista levykuvaa. Niissä on kaikki, mitä radiosolmu
tarvitsee, ja niistä asennetut solmut pitävät itsensä ajan tasalla:

| Tiedosto | Mihin |
| --- | --- |
| `lfmconnect-node-pc_VERSION.img.xz` | USB-tikku, joka asentaa pienet x86-64-tietokoneet, joissa on UEFI, kuten Dell Wyse 3040, Dell Wyse 5070 ja Fujitsu Futro S740. Levyn on oltava vähintään 8 Gt |
| `lfmconnect-node-rpi_VERSION.img.xz` | Muistikortti malleille Raspberry Pi 4, 5 ja Zero 2 W. Kortin on oltava vähintään 8 Gt |

**Levykuvia on kokeiltu vain virtuaalikoneissa**, eikä niissäkään sitä, mitä Raspberry
Pi tekee ennen Linuxin käynnistymistä. [Miten levykuvat toimivat](image/README.fi.md)
luettelee, mihin tarvitaan vielä oikeita laitteita.

Ensimmäinen tuettu radion liitäntäkortti on Repeater Builder RIM-Lite. Sitä ei ole vielä
kokeiltu oikealla laitteistolla. Tee
[ensimmäinen koe](../../docs/fi/first-radio-test.md) keinokuorman kanssa.

Myöskään RIM-Maxtracia, joka voi vaihtaa myös radion kanavaa, ei ole kokeiltu. Sen
kytkentä ja radion ohjelmointi ovat
[teknisessä käsikirjassa](../../docs/fi/manual/technical-manual.md#kanavan-vaihtaminen-rim-maxtrac-kortilla).

## 1. Hanki liittämiskoodi

Avaa päivystäjän verkkosivulla **Hallinta**, lisää radiosolmu ja tallenna koodi.
Tiedoston nimi on `lfmconnect-enrol.txt`. Koodi toimii kerran 7 päivän ajan. Pidä se
salassa siihen asti.

## 2a. Kirjoita levykuva

1. Asenna tietokoneeseesi [Raspberry Pi Imager](https://www.raspberrypi.com/software/).
   Sillä voi kirjoittaa molemmat levykuvat. Tiedostoa ei tarvitse purkaa.
2. Valitse käyttöjärjestelmäksi **Use custom** ja levykuvatiedosto. Valitse USB-tikku
   tai muistikortti. **Kaikki siltä poistetaan.** Jos Imager tarjoaa asetusten
   muuttamista, vastaa **No**.
3. Irrota tikku tai kortti ja laita se takaisin. Näkyviin tulee pieni levyasema
   **LFMCONNECT**. Jos Windows haluaa alustaa sen toisen osan, vastaa **Peruuta**.
4. Kopioi `lfmconnect-enrol.txt` asemaan LFMCONNECT. Jos Raspberry Pi käyttää Wi-Fiä,
   [täytä myös Wi-Fi-asetukset](#wi-fi). Poista sitten asema turvallisesti.

Tikkua voi käyttää uudelleen seuraavaan solmuun uuden koodin kanssa. Koodi poistetaan
tikulta tai kortilta, kun solmu on ottanut sen käyttöön.

## 2b. Raspberry Pi

Laita kortti paikalleen, kytke verkkokaapeli, jos käytät sellaista, ja sitten virta.
Solmu näkyy yhteydessä olevana muutaman minuutin kuluttua. Näyttö kertoo, miten
käynnistys etenee, mutta sitä ei tarvita.

**Jos Raspberry Pi 4 ei käynnisty**, sen piirilevyn käynnistysohjelma voi olla vanhempi
kuin 25.11.2022. Päivitä se kerran: valitse Raspberry Pi Imagerissa **Misc utility
images**, **Bootloader**, **SD Card Boot** ja kirjoita se kortille. Käynnistä Pi sillä,
odota, kunnes vihreä valo vilkkuu tasaisesti, ja laita radiosolmun kortti takaisin.

### Wi-Fi

Kaapeli on Wi-Fiä luotettavampi, joten käytä sitä, kun voit. Muuten:

1. Avaa aseman LFMCONNECT tiedosto `lfmconnect-wifi.txt` tekstieditorissa, esimerkiksi
   Muistiossa.
2. Täytä kolme riviä ja tallenna tiedosto:

   ```
   name=My network
   password=the password of the network
   country=FI
   ```

   `country` on sen maan kaksikirjaiminen tunnus, jossa solmu on.

Solmu liittyy verkkoihin, joissa on WPA2-salasana, myös silloin, kun verkko sallii sekä
WPA2:n että WPA3:n. Se ei voi liittyä avoimiin verkkoihin, vain WPA3:n salliviin
verkkoihin eikä verkkoihin, jotka kysyvät käyttäjänimeä tai näyttävät kirjautumissivun.

Solmu poistaa tiedoston, kun se on ottanut asetukset käyttöön. Jos haluat muuttaa niitä
myöhemmin, laita kortti tietokoneeseen, kirjoita asemaan LFMCONNECT uusi
`lfmconnect-wifi.txt`, jossa on samat kolme riviä, ja käynnistä solmu kortilta
uudelleen. Kun sekä kaapeli että Wi-Fi toimivat, solmu käyttää kaapelia.

### Raspberry Pi Zero 2 W

Se on pieni ja edullinen ja sopii testisolmuksi tai sisätiloihin, joissa on hyvä Wi-Fi.
Valitse Raspberry Pi 4 tai 5 solmuun, johon muut luottavat. Vanhemmat Zero ja Zero W
eivät toimi, koska niissä on erilainen suoritin.

- Se liittyy vain **2,4 GHz:n** verkkoihin.
- Siinä on yksi USB-portti laitteille, mikro-USB-liitin, jossa lukee **USB**.
  Liitäntäkortti tarvitsee sovittimen mikro-USB:stä (OTG) tavalliseen USB-liittimeen.
  Toinen liitin, **PWR IN**, on virtalähdettä varten.
- Jos haluat käyttää verkkokaapelia, kytke USB-jakaja, jossa on Ethernet-portti, ja
  liitäntäkortti samaan jakajaan.
- Pidä piirilevyn päässä oleva antenni kaukana metallista ja radion antennista.

## 2c. Pieni tietokone

1. Kytke näyttö, näppäimistö ja verkkokaapeli ja laita tikku paikalleen.
2. Aseta tietokoneen asetuksissa (Dellissä paina käynnistyessä F2), että kone käynnistyy
   itsestään, kun virta palaa. Dellissä asetus on *AC Recovery: Power On*.
3. Käynnistä tikulta (Dellissä paina F12 ja valitse tikku). Secure Boot saa olla päällä.
4. Näyttö kertoo, mikä levy tyhjennetään. Tarkista se, kirjoita `ERASE` ja paina Enter.
   Mikään muu vastaus ei muuta mitään.
5. Kun näyttö kehottaa, paina Enter, odota, kunnes tietokone on sammunut, irrota tikku ja
   käynnistä tietokone. Solmu näkyy yhteydessä olevana minuutin tai kahden kuluttua.
   Näyttöä ja näppäimistöä ei enää tarvita.

## 2d. Valmis Debian 13 tai 64-bittinen Raspberry Pi OS

Näin asennettu solmu ei päivitä itseään.

```sh
sudo install -D -m 0600 lfmconnect-enrol.txt /etc/lfmconnect/enrol.txt
sudo apt install ./lfm-node_VERSION_arm64.deb   # or amd64
```

## 3. Lisää radiot

Kun solmu on yhteydessä, kytke liitäntäkortti. Valitse kohdassa **Hallinta** ensin
**Päivitä** ja sitten solmun kohdalta **Lisää radio**. Valitse kortti,
puheryhmä ja tasot. Solmussa voi olla useita radioita, joilla kullakin on oma kortti.
Solmu ei voi lähettää, ennen kuin siihen on lisätty radio.

Jos haluat kokeilla solmua ilman korttia valmiissa Debianissa, aseta tiedostoon
`/etc/lfmconnect/node.env` arvo `LFM_OPTIONS=-sim-parrot` ja käynnistä solmu uudelleen.
Silloin se tarjoaa yhtä simuloitua korttia.

## Solmusta huolehtiminen

- Arkiset asiat ja levykuvasta asennettujen solmujen päivitykset: hallintasivulla.
- Hajonneen solmun vaihto: valitse verkkosivulla **Vaihda solmu** ja asenna uusi
  tietokone uudella koodilla.

Valmiissa Debianissa tai Raspberry Pi OS:ssä:

- Loki: `sudo journalctl -fu lfm-node`
- Asetukset: `/etc/lfmconnect/node.env`. Radiot ja tasot ovat hallintasivulla.
- Löydetyt liitäntäkortit: `lfm-node -cards`
- Päivitys: asenna uudempi paketti samalla tavalla.

[Miten levykuvat toimivat](image/README.fi.md) kertoo, miten levykuvasta asennettuun
solmuun kirjaudutaan vian etsimistä varten.
