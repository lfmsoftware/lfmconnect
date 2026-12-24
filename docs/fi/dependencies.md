[English](../dependencies.md) | **Suomi**

# Riippuvuudet ja lisenssit

*Suomennos englanninkielisestä sivusta, tilanne 24.12.2026. [Englanninkielinen sivu](../dependencies.md) on ensisijainen.*

LFMconnectin lisenssi on GPL-2.0-or-later, ja kaikki alla oleva sopii siihen. Ainoa
poikkeus on [ESP32-S3-laiteohjelmisto](#esp32-s3-laiteohjelmisto).

Tässä ovat kaikki suorat riippuvuudet, jotka päätyvät ohjelmiimme, ja niiden lisenssit.
Säännöt ovat sivulla [CONTRIBUTING.fi.md](../../CONTRIBUTING.fi.md#riippuvuudet-ja-lisenssit).

| Riippuvuus | Käyttö | Lisenssi |
| --- | --- | --- |
| Go:n vakiokirjasto | Kaikki | BSD-3-Clause |
| github.com/pion/webrtc, ice, rtp, transport | Selainten ja puhelinsovellusten ääni | MIT |
| github.com/pion/opus | Opus-koodaus ja -purku radiosolmussa ja puhelinsovelluksissa | MIT |
| github.com/coder/websocket | Yhteydet selaimiin, puhelinsovelluksiin ja radiosolmuihin | ISC |
| go.etcd.io/bbolt | Tietokantatiedosto | MIT |
| golang.org/x/crypto | Salasanojen tiivisteet, Let's Encrypt -varmenteet ja radiosolmujen äänen salaus | BSD-3-Clause |
| rsc.io/qr | QR-koodit | BSD-3-Clause |

Myös näiden mukanaan tuomat paketit ovat MIT- tai BSD-lisensoituja. Tarkistettu
22.12.2026 kaikesta, mikä käännetään kahteen ohjelmaan ja Android-sovellukseen.

Lisenssitekstit ovat ohjaussolmun levykuvassa kansiossa `/licences` ja radiosolmun
paketissa kansiossa `/usr/share/doc/lfm-node`. `deploy/licences.sh` kerää ne.

Android-sovellus lisää gomobilen liitoskoodin (golang.org/x/mobile, BSD-3-Clause) eikä
mitään muuta. Se käyttää vain Androidiin itseensä kuuluvia osia: ei AndroidX:ää, Jetpack
Composea, Kotlinia eikä Google Play -palveluja, koska ne ovat Apache-2.0-lisensoituja tai
suljettuja. Androidin käännöstyökalut lisäävät joskus kirjastoja itsestään, joten
`android/app/build.gradle.kts` pysäyttää kääntämisen, jos niitä on.

## Radiosolmun levykuvat

USB-tikun ja Raspberry Pi:n muistikortin levykuvat ovat Debian 13, jossa on pakettimme
`lfm-node`. Debianin paketit, kuten Linux, GRUB, systemd ja RAUC, ovat erillisiä ohjelmia
omilla lisensseillään, jotka ovat solmussa kansiossa `/usr/share/doc`. Jotkin osat eivät
ole vapaita ohjelmistoja, mutta niitä saa levittää muuttamattomina: Realtekin
verkkopiirien laiteohjelmistot ja suorittimien päivitykset (Debianin
`non-free-firmware`), Raspberry Pi:n käynnistysohjelmisto ja sen Wi-Fi-piirien
laiteohjelmisto. Jokaisen julkaisun `packages.txt` luettelee kaikki paketit.
[Levykuvien sivu](../../deploy/node/image/README.fi.md#tee-levykuvat-itse) kertoo, missä
niiden lähdekoodi on.

## ESP32-S3-laiteohjelmisto

Kansion `firmware/esp32-s3` lähdekoodi on omaamme, lisenssinä GPL-2.0-or-later. **Valmista
laiteohjelmistoa voi levittää vain GPLv3:n ehdoin** alla olevien osien vuoksi. Tämä on
vain tätä laiteohjelmistoa koskeva
[poikkeus](../../CONTRIBUTING.fi.md#riippuvuudet-ja-lisenssit). Kansion `get-deps.sh` hakee
kolme ensimmäistä, kunkin kiinnitettynä tiettyyn muutokseen (commit).

| Osa | Käyttö | Lisenssi |
| --- | --- | --- |
| wolfSSL 5.9.6 | Salatut yhteydet Ed25519-varmenteilla | GPL-3.0 |
| libopus 1.6.1 | Opus-koodaus ja -purku | BSD-3-Clause |
| esp-eth-drivers | Verkkopiirin W5500 ajuri | Apache-2.0 |
| ESP-IDF 6.1.1 | Kaikki piirin ympärillä | Apache-2.0 |
| ESP-IDF:n FreeRTOS, lwIP, newlib ja Xtensa HAL | Tehtävät, verkko ja C-kirjasto | MIT ja BSD |

Xtensa HAL (`libxt_hal.a`) tulee suorittimen valmistajalta valmiiksi käännettynä.
ESP-IDF:n lisenssiluettelon mukaan sen lisenssi on MIT. Vain yksi sen funktio, joka
tallentaa suorittimen rekistereitä, päätyy laiteohjelmistoon. Wi-Fi- tai Bluetooth-koodia
ei ole mukana. Kääntäminen vie lisenssitekstit laiteohjelmiston viereen.

## Logo

Logon kirjaimet ovat ääriviivoja kirjasintyypistä Inter (SIL Open Font License). Lisenssi
koskee kirjasintiedostoa, ei sillä tehtyjä kuvia, eikä mukana ole kirjasintiedostoa.

## Kehitystyökalut

Nämä ovat käytössä kehitystyössä eivätkä kuulu ohjelmiimme, joten niiden lisenssit eivät
rajoita omaamme: golangci-lint, govulncheck, GitHub Actions, gomobile, Gradle, Androidin
Gradle-liitännäinen sekä Android SDK ja NDK. Gradlen käynnistyskomennot ja
`gradle-wrapper.jar` (Apache-2.0) ovat kansiossa `android/` mutta eivät sovelluksessa.
