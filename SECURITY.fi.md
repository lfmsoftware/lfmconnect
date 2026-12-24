[English](SECURITY.md) | **Suomi**

# Tietoturvaongelmasta ilmoittaminen

*Suomennos englanninkielisestä sivusta, tilanne 24.12.2026. [Englanninkielinen sivu](SECURITY.md) on ensisijainen.*

LFMconnect ohjaa oikeita lähettimiä, joten kerro meille heikkoudesta, ennen kuin
kukaan voi käyttää sitä väärin.

**Älä avaa siitä aihetta (issue) tai muutosehdotusta (pull request).** Muut voivat
lukea ne, ja myös muutosehdotuksessa oleva korjaus paljastaa heikkouden.

## Miten ilmoitat

- **Jos tietovarasto on yksityinen:** lähetä yksityinen viesti ylläpitäjälle, Kauto
  Huopiolle (`khuopio`), samaa tietä, jota sait kutsun projektiin. GitHubissa ei voi
  tehdä yksityisiä ilmoituksia yksityisistä tietovarastoista.
- **Kun se on julkinen:** avaa tietovaraston välilehti **Security** ja valitse
  **Report a vulnerability**. Vain sinä ja ylläpitäjä näette ilmoituksen.

Kerro sen mukaan, mitä tiedät:

- mitä osaa ongelma koskee: ohjaussolmua, radiosolmua, päivystäjän verkkosivua,
  Android-sovellusta vai asennusta
- versio, jonka näyttää valitsin `-version`, sovelluksen kohta **Tietoja** tai
  ohjaussolmun nimen vieressä oleva teksti
- mitä joku voisi sillä tehdä ja mitä hän tarvitsee siihen, esimerkiksi tilin
- vaiheet, joilla ongelman voi toistaa.

Jätä pois salasanat, avaimet sekä oikeiden asennusten nimet ja osoitteet. Kokeile
asioita vain omassa testijärjestelmässäsi, älä koskaan verkossa, jota muut käyttävät.

**Jos lähetin on jäänyt päälle tai joku käyttää verkkoa väärin juuri nyt,** älä odota
vastausta. Sammuta radio ja kerro verkon ylläpitäjille.

## Mitä sitten tapahtuu

Ylläpitäjä varmistaa ongelman, valmistelee korjauksen yksityisesti ja tekee uuden
julkaisun. Sen jälkeen ongelma kuvataan julkisesti, ja sinua kiitetään, jos haluat.
Tämä on vapaaehtoisprojekti, joten aikataulua ei luvata.

## Mitkä versiot saavat korjauksia

Vain uusin julkaisu. Jos voit, päivitä siihen ennen kuin ilmoitat.
