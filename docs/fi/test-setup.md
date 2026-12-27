[English](../test-setup.md) | **Suomi**

# Testiympäristö yhdellä tietokoneella

*Suomennos englanninkielisestä sivusta, tilanne 26.12.2026. [Englanninkielinen sivu](../test-setup.md) on ensisijainen.*

Tässä ovat käynnissä yksi ohjaussolmu, yksi radiosolmu, jossa on simuloitu radio, ja
päivystäjän verkkosivu. Radiota tai palvelinta ei tarvita.

## 1. Käännä ja käynnistä ohjaussolmu

```sh
make build
./bin/lfm-control -name test-1
```

Ensimmäisellä käynnistyksellä se kirjoittaa lokiin kertakäyttöisen käyttöönottolinkin.
Avaa linkki saman tietokoneen selaimessa. Käyttöönotto-ohjelma luo ensimmäisen klusterin
pääkäyttäjän, tekee pääpalautusavaimen ja testaa sen. Tarvitset puhelimeesi
todennussovelluksen.

Jos ohjaussolmu on toisessa tietokoneessa, tee ensin SSH-tunneli komennolla
`ssh -L 8445:localhost:8445 user@server.example.com` ja avaa sitten linkki.

## 2. Kirjaudu sisään

Avaa <https://localhost:8443>. Selain varoittaa varmenteesta, koska yhden tietokoneen
testissä ei ole verkkotunnusta. Hyväksy se, kirjaudu sisään ja valitse
**Aloita kuuntelu**.

## 3. Kaksi päivystäjää ilman radiota

Lisää kohdassa **Hallinta** puheryhmä ja sitten käyttäjä ja avaa kutsulinkki
toisessa selaimessa tai yksityisessä ikkunassa. Kirjaudu siellä sisään ja valitse
**Aloita kuuntelu**. Nyt päivystäjät voivat puhua keskenään, ja kumpikin näkee toisen
käyttäjätunnuksen tämän puhuessa. Jokaisella puheryhmällä on oma paneeli, jossa ovat sen
radiot ja yhteydessä olevat päivystyspäätteet. Kirjoita kohtaan **Sijainti tai tehtävä**
esimerkiksi ”Asema 2” tai ”Vuoroesimies”, niin toinen päivystäjä näkee sen. Käytä
kuulokkeita, tai saman tietokoneen kaksi mikrofonia ja kaiutinta alkavat ulvoa. Kohdassa
**Ääniasetukset** ovat mikrofoni, kaiutin, tasot ja kummankin testi.

## 4. Lisää radiosolmu

Lisää kohdassa **Hallinta** radiosolmu. Tallenna liittämiskoodi tiedostoksi,
esimerkiksi `enrol.txt`, ja käynnistä solmu:

```sh
./bin/lfm-node -enrol enrol.txt -sim-parrot
```

Tiedosto poistetaan, kun se on käytetty. Käynnistä solmu myöhemmin ilman valitsinta
`-enrol`.

Valitse **Päivitä**. Solmu on nyt yhteydessä, ja siinä on yksi simuloitu kortti.
Valitse sen kohdalta **Lisää radio** ja anna radiolle nimi, puheryhmäsi ja kyseinen
kortti.

## 5. Puhu radion kautta

Pidä pohjassa puhepainiketta tai välilyöntiä. Valitsimella `-sim-parrot` simuloitu radio
toistaa, mitä sanoit. Valitsimella `-sim-calls 20s` siitä tulee myös kutsu 20 sekunnin
välein.

## 6. Toinen ohjaussolmu

Käynnistä toinen, jolla on oma kansio, nimi ja portit:

```sh
./bin/lfm-control -name test-2 -data data-2 -web :9443 -nodes :9444 \
  -setup 127.0.0.1:9445 -media-port 9443
```

1. Avaa ensimmäisen selaimessa **Hallinta** ja lisää pääsyavain kohdassa
   **Pääsyavaimesi**. Kirjaudu sisään sillä.
2. Valitse kohdasta **Ohjaussolmut** painike **Tee liittymiskoodi**.
3. Avaa toisen käyttöönottolinkki, valitse **Klusterin uusi ohjaussolmu** ja liitä koodi.
4. Vertaa kummankin sivun sormenjälkiä ja hyväksy.

Lataa ensimmäinen sivu uudelleen, aloita kuuntelu ja pysäytä ensimmäinen ohjaussolmu.
Sivu siirtyy toiseen muutamassa sekunnissa. Avaa sitä ennen kerran
<https://localhost:9443> ja hyväksy sen testivarmenne, tai selain kieltäytyy yhteydestä.

## Mitä tämä versio ei vielä tee

- Oikeille radion liitäntäkorteille on ajuri, mutta sitä ei ole kokeiltu oikealla
  laitteistolla. Katso [Ensimmäinen koe oikealla radiolla](first-radio-test.md).
- Tallennus, yhteenkytkennät, hätäristikytkentä ja äänten sekoitus. Jokaisessa puheryhmässä puhuu yksi kerrallaan.
- Hallintaoikeuksien muuttaminen, käyttäjien poistaminen sekä käyttäjien, radioiden ja
  radiosolmujen nimeäminen uudelleen.
- Useampi kuin yksi klusterin pääkäyttäjä. Jos ainoa pääkäyttäjä menettää sekä puhelimen
  että tallentamansa todennussovelluksen avaimen, kukaan ei voi hallita klusteria.
- Radiosolmun varmenteen uusiminen. Varmenne on voimassa kaksi vuotta.
