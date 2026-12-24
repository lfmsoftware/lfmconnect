[English](CONTRIBUTING.md) | **Suomi**

# LFMconnectin kehittämiseen osallistuminen

*Suomennos englanninkielisestä sivusta, tilanne 24.12.2026. [Englanninkielinen sivu](CONTRIBUTING.md) on ensisijainen.*

## Työtapa

Osallistujat voivat lukea tätä tietovarastoa ja työskennellä omassa kopiossaan
(fork). Vain ylläpitäjä Kauto Huopio (`khuopio`) yhdistää muutokset ja tekee
julkaisut.

1. Jos muutos on pientä korjausta suurempi, avaa ensin aihe (issue), jotta olemme
   samaa mieltä ideasta, ennen kuin käytät siihen aikaa.
2. Valitse GitHubissa **Fork**, kloonaa kopiosi ja tee haara `main`-haarasta.
3. Tee muutos ja sille testit.
4. Suorita `make check`.
5. Työnnä haara omaan kopioosi ja avaa muutosehdotus (pull request) tietovaraston
   `lfmsoftware/lfmconnect` haaraan `main`. Tarkistukset käynnistyvät, kun ylläpitäjä
   on hyväksynyt ne, ja niiden on mentävä läpi, ennen kuin muutos yhdistetään.

Tuo oma kopiosi ajan tasalle valitsemalla sen sivulta **Sync fork**.

Pidä jokainen muutosehdotus yhdessä aiheessa ja kerro, miksi muutos tarvitaan.

Niin kauan kuin tietovarasto on yksityinen, sitä ovat myös kaikki sen kopiot. Älä
anna koodia tai julkaisuja muille kysymättä. Tämä on pyyntö, eikä se rajoita
lisenssin antamia oikeuksiasi.

**Go-moduulin polku** on `github.com/lfmsoftware/lfmconnect`. Android-sovelluksella
on edelleen tunniste `io.github.khuopio.lfmconnect` ajalta ennen projektin muuttoa.
Älä koskaan muuta sitä, koska puhelimet pitäisivät sovellusta silloin eri
sovelluksena.

Jos muutos vaikuttaa johonkin, mitä
[tekninen käsikirja](docs/manual/technical-manual.md) kuvaa, korjaa englanninkielisen
käsikirjan teksti samassa muutosehdotuksessa mutta jätä sen versionumero ennalleen.
Uudet versiot ja niiden PDF-tiedostot tehdään erikseen. `go test ./docs/manual`
löytää asetukset, verkkopyynnöt ja kiinteät rajat, jotka eivät enää täsmää.

## Säännöt, jotka suojaavat radioiden käyttäjiä

Nämä koskevat jokaista muutosta, ja testien on katettava ne:

- **Ei jumiin jäävää lähetintä.** Radio lähettää vain niin kauan kuin tuoreita PTT:n
  elonmerkkejä saapuu, ja radiosolmu valvoo itse omaa lähetysaikarajaansa. PTT:n on
  katkettava, jos mikä tahansa ohjelma, yhteys tai tietokone menetetään.
- **Verkkotyypit pysyvät erillään.** Ääni ei koskaan kulje verkkotyypistä toiseen,
  esimerkiksi RHA68:n ja HAMin välillä. Tarkista tämä asetuksissa ja uudelleen
  mikserissä.
- **Vain tarvittavat oikeudet.** Tarkista käyttäjän oikeudet palvelimella jokaisen
  toiminnon kohdalla. Painikkeen piilottaminen verkkosivulla ei ole tarkistus.

## Koodi

- ESP32-S3:n laiteohjelmisto on C-kieltä. Sen `core/` noudattaa samoja sääntöjä kuin
  Go-kielinen radiosolmu, ja testit vertaavat niitä: muuta molempia yhdessä.
- Go, muotoiltuna komennolla `make fmt`. Tarkistimien asetukset ovat tiedostossa
  `.golangci.yml`.
- Suosi vakiokirjastoa. Ohjelmien on käännyttävä asetuksella `CGO_ENABLED=0`, jotta
  kukin pysyy yhtenä tiedostona sekä x86-64:llä että arm64:llä.
- Radiolaitteisiin päästään vain radioajurin rajapinnan kautta. Testit käyttävät
  simuloitua radiokorttia, joten laitteita ei tarvita.

## Kielet

Verkkosivu, Android-sovellus ja ohjaussolmun ihmisille tarkoitetut viestit ovat
englanniksi ja suomeksi. Englanti on alkuperäinen kieli: kirjoita teksti koodiin
englanniksi ja lisää suomennos samassa muutosehdotuksessa:

| Teksti | Suomenkielinen versio |
| --- | --- |
| Verkkosivu | `internal/control/web/fi.js` |
| Ohjaussolmun ja kansion `phone/` viestit | `internal/lang/finnish.go` |
| Android-sovellus | `android/app/src/main/res/values-fi/strings.xml` |

Käytä [suomenkielisen termiluettelon](docs/finnish-terms.md) sanoja. Testit löytävät
puuttuvat tekstit. Jos et osaa suomea, kerro siitä muutosehdotuksessa, niin
ylläpitäjä auttaa. Koodi, kommentit, asetukset, lokit ja komentosarjat ovat vain
englanniksi.

## Riippuvuudet ja lisenssit

LFMconnectin lisenssi on [GNU GPL, versio 2 tai mikä tahansa uudempi versio](LICENSE)
(GPL-2.0-or-later). Säilytät tekijänoikeuden siihen, mitä annat projektille, ja
antaessasi sen lisensoit sen samoin ehdoin. Anna vain sellaista, mihin sinulla on
oikeus.

Jokaisen uuden lähdekooditiedoston, komentosarjan ja asetustiedoston alussa on nämä
rivit, joissa on vuosi ja tekijänoikeuden haltijan nimi. Komentosarjoissa ne ovat
`#!`-rivin jälkeen. `go test ./internal/version` löytää tiedostot, joista ne
puuttuvat:

```go
// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later
```

Jokaisen riippuvuuden ja kaiken muualta kopioidun koodin on sovittava yhteen sekä
GPLv2:n että GPLv3:n kanssa. Silloin ohjelmillemme voi valita kumman tahansa version:

- **Sopii:** MIT, BSD (2 tai 3 ehtoa), ISC, public domain, GPL-2.0-or-later,
  LGPL-2.1-or-later.
- **Kysy ensin:** pelkkä GPL-2.0, kuten AllStarLinkin app_rpt ja Asterisk. Lisenssimme
  sallii sen, mutta sitä sisältävää ohjelmaa voi levittää vain GPLv2:n ehdoin eikä
  koskaan yhdessä GPLv3-koodin kanssa.
- **Ei sallittu:** pelkkä Apache-2.0, GPL-3.0, LGPL-3.0 ja AGPL-3.0. Ne ovat
  ristiriidassa GPLv2:n kanssa.

**Yksi poikkeus:** kansion `firmware/esp32-s3` ESP32-S3-laiteohjelmistossa saa olla
Apache-2.0- ja GPLv3-osia, koska piirin valmistajan oma ohjelmisto on Apache-2.0.
Kauto Huopio päätti tästä 24.12.2026. Valmista laiteohjelmistoa voi silloin levittää
vain GPLv3:n ehdoin, joten siinä ei saa koskaan olla mitään, mikä on pelkästään
GPL-2.0. Oma lähdekoodimme siellä pysyy lisenssillä GPL-2.0-or-later, eikä noista
osista saa kopioida mitään muualle LFMconnectiin.

Kirjaa jokainen uusi suora riippuvuus sivulle
[docs/dependencies.md](docs/dependencies.md) ja tarkista myös sen mukanaan tuomien
osien lisenssit.

## Salaisuudet ja tietoturva

Älä koskaan vie tietovarastoon avaimia, salasanoja, tunnisteita (token) tai oikeiden
käyttäjien tietoja. `.gitignore` estää yleisimmät tiedostonimet, mutta se on vain
turvaverkko.

Tähän tietovarastoon ei kuulu myöskään mitään oikeasta asennuksesta: ei oikeita
verkkotunnuksia, solmujen nimiä, osoitteita eikä tilejä koodiin, testeihin,
asiakirjoihin, muutosviesteihin tai muutosehdotuksiin. Tee niistä asetuksia, jotka
täytetään tietovaraston ulkopuolella, ja käytä esimerkeissä `example.com`-nimiä.

Ilmoita tietoturvaongelmasta yksityisesti sivun [SECURITY.fi.md](SECURITY.fi.md)
mukaan. Älä koskaan kirjoita siitä aiheeseen tai muutosehdotukseen.
