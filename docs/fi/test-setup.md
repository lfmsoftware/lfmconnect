[English](../test-setup.md) | **Suomi**

# Testiympäristö yhdellä tietokoneella

*Suomennos englanninkielisestä sivusta, tilanne 24.12.2026. [Englanninkielinen sivu](../test-setup.md) on ensisijainen.*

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

## Mitä tämä versio ei vielä tee

- Oikeille radion liitäntäkorteille on ajuri, mutta sitä ei ole kokeiltu oikealla
  laitteistolla. Katso [Ensimmäinen koe oikealla radiolla](first-radio-test.md).
- Pääsyavaimet. Pääkäyttäjät kirjautuvat salasanalla ja kertakoodilla, ja ohjaussolmu
  allekirjoittaa heidän muutoksensa. Pääsyavainten on oltava valmiina, ennen kuin toinen
  ohjaussolmu voi liittyä.
- Useampi kuin yksi ohjaussolmu, tallennus, yhteenkytkennät, hätäristikytkentä ja äänten
  sekoitus. Jokaisessa puheryhmässä puhuu yksi kerrallaan.
- Hallintaoikeuksien muuttaminen, minkään nimen muuttaminen sekä käyttäjien ja
  puheryhmien poistaminen.
- Useampi kuin yksi klusterin pääkäyttäjä. Jos ainoa pääkäyttäjä menettää sekä puhelimen
  että tallentamansa todennussovelluksen avaimen, kukaan ei voi hallita klusteria.
- Palautusavaimen käyttö. Se tehdään ja testataan, mutta sitä ei voi vielä käyttää
  missään.
- Radiosolmun varmenteen uusiminen. Varmenne on voimassa kaksi vuotta.
