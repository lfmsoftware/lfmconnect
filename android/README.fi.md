<!-- SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
     SPDX-License-Identifier: GPL-2.0-or-later -->

[English](README.md) | **Suomi**

# Android-sovellus

*Suomennos englanninkielisestä sivusta, tilanne 24.12.2026. [Englanninkielinen sivu](README.md) on ensisijainen.*

Liikkuva päivystyspääte Android 8:lle ja uudemmille. Se kirjautuu ohjaussolmuun,
toistaa kaikkien käyttäjän puheryhmien äänen, myös näyttö pois päältä, ja siinä on
yksi suuri puhepainike valittua puheryhmää varten.

## Miten se on tehty

- Go-kielinen `phone/` tekee työn, jonka on oltava oikein: yhteyden, puhumisen
  säännöt ja äänen. Se noudattaa
  [asiakasrajapintaa](../docs/fi/client-interface.md), ja sitä testataan oikeaa
  ohjaussolmua vasten tiedostossa `internal/control/phone_test.go`. iOS-sovellus voi
  käyttää samaa koodia.
- Java-kielinen `android/` on näyttö, mikrofoni, kaiutin ja ilmoitus. Se käyttää vain
  Androidiin itseensä kuuluvia osia
  [lisenssisääntöjen](../CONTRIBUTING.fi.md#riippuvuudet-ja-lisenssit) vuoksi.

| Tiedosto | Sisältö |
| --- | --- |
| `MainActivity.java` | Näyttö |
| `RadioService.java` | Pitää yhteyden ja äänen toiminnassa taustalla |
| `Vault.java` | Säilyttää kirjautumisen salattuna |
| `Sound.java` | Kaiutin, mikrofoni, äänimerkit ja äänen jakaminen muiden sovellusten kanssa |

Sovellus on englanniksi ja suomeksi. Se noudattaa puhelimen kieltä, kunnes käyttäjä
valitsee kielen kirjautumisnäytössä tai kohdassa **Asetukset**.
Englanninkieliset tekstit ovat tiedostossa `res/values/strings.xml` ja suomenkieliset
tiedostossa `res/values-fi/strings.xml`. Kääntäminen epäonnistuu, jos jokin puuttuu.
Go-koodista tulevat viestit käännetään kansiossa `internal/lang`.

**Tietoja** näyttää tekijänoikeuden, GPL-ilmoituksen, lähdekoodin osoitteen ja
kaiken sovelluksessa olevan lisenssit. `licences.sh` kerää ne, kun sovellus
käännetään.

## Kääntäminen

Tarvitset Go:n, JDK:n (17 tai uudempi) ja Android SDK:n, jossa ovat alusta 36,
käännöstyökalut 36 ja NDK. Aseta `ANDROID_HOME` ja suorita ylimmässä kansiossa:

```sh
make android   # dist/lfmconnect-debug.apk
```

Jos haluat muuttaa vain näyttöä, suorita kerran `make android-core` ja avaa
`android/` Android Studiossa.

## Julkaisut

Työnkulku **Create new LFMconnect version** kääntää sovelluksen samalla
versionumerolla kuin kaiken muun, allekirjoittaa sen komentosarjalla `sign.sh` ja vie
sen [julkaisusivulle](https://github.com/lfmsoftware/lfmconnect/releases) nimellä
`lfmconnect-android_<version>.apk`. Ilman allekirjoitusavainta se varoittaa ja tekee
julkaisun ilman sovellusta. Jos avain on vioittunut tai salasana väärä, työnkulku
pysähtyy, ennen kuin mitään julkaistaan. Se pysähtyy myös kaikilla muilla avaimilla
kuin sillä, jonka sormenjälki on tiedostossa `signing-certificate.sha256`.

Uusi julkaisu asentuu aiemman päälle, ja käyttäjä pysyy kirjautuneena. Testiversiolla
on eri allekirjoitus, joten **poista testiversio, ennen kuin asennat julkaisun**, ja
päinvastoin.

## Allekirjoitusavain

Puhelimet hyväksyvät sovelluksen uuden version vain, jos se on allekirjoitettu samalla
avaimella kuin asennettu versio. Avain tehdään kerran projektin omistajan
tietokoneella. **Jos se katoaa, jokaisen käyttäjän on poistettava sovellus ja
asennettava se uudelleen.** Kuka tahansa, jolla on avain ja sen salasana, voi tehdä
väärennetyn päivityksen, joten kumpaakaan ei saa lähettää viestissä eikä viedä tähän
tietovarastoon.

### Tee avain Windowsissa

1. Avaa Käynnistä-valikosta **Windows PowerShell**. Järjestelmänvalvojan oikeuksia ei
   tarvita.
2. Kopioi koko tämä lohko, liitä se ikkunaan ja paina Enter:

   ```powershell
   & {
     $ErrorActionPreference = 'Stop'
     $folder = "$HOME\LFMconnect signing key"
     New-Item -ItemType Directory $folder | Out-Null
     $random = New-Object byte[] 24
     [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($random)
     $password = [Convert]::ToBase64String($random)
     $cert = New-SelfSignedCertificate -Type Custom -Subject 'CN=LFMconnect' `
       -KeyAlgorithm RSA -KeyLength 4096 -HashAlgorithm SHA256 -KeyUsage DigitalSignature `
       -KeyExportPolicy Exportable -NotAfter (Get-Date).AddYears(50) `
       -CertStoreLocation Cert:\CurrentUser\My
     $secret = ConvertTo-SecureString $password -AsPlainText -Force
     Export-PfxCertificate -Cert $cert -FilePath "$folder\lfmconnect-app.pfx" `
       -Password $secret -CryptoAlgorithmOption AES256_SHA256 | Out-Null
     Set-Content "$folder\password.txt" $password
     $hash = [Security.Cryptography.SHA256]::Create().ComputeHash($cert.RawData)
     $fingerprint = [BitConverter]::ToString($hash).Replace('-', '').ToLower()
     Set-Content "$folder\fingerprint.txt" $fingerprint
     Remove-Item $cert.PSPath -DeleteKey
     "The key is in $folder"
     "Fingerprint: $fingerprint"
   }
   ```

   Se tekee käyttäjäkansioosi kansion `LFMconnect signing key`, jossa ovat avain, sen
   salasana ja sen sormenjälki. Jos kansio on jo olemassa, komento pysähtyy eikä muuta
   mitään.
3. Kopioi kansio kahdelle USB-tikulle ja säilytä ne eri paikoissa.

### Anna avain GitHubille

GitHub säilyttää avaimen ympäristön (environment) `release` salaisuutena. Sen arvon
voi korvata mutta ei lukea uudelleen. Vain julkaisutyönkulun allekirjoitusvaiheet
käyttävät ympäristöä, ja ne odottavat, kunnes omistaja hyväksyy ne ajon sivulla.

Jos ympäristöä ei vielä ole, tee se ensin:

1. Avaa [Environments](https://github.com/lfmsoftware/lfmconnect/settings/environments),
   valitse **New environment** ja kirjoita nimeksi `release`.
2. Valitse **Required reviewers**, lisää itsesi ja tallenna. Jätä **Prevent
   self-review** pois päältä, jos käynnistät julkaisut itse.
3. Valitse kohdassa **Deployment branches and tags** vaihtoehto **Selected branches
   and tags**. Lisää haara `main` ja tunniste `v*`.

GitHubin ilmaisessa palvelussa tämä toimii vain julkisessa tietovarastossa.

Lisää sitten avain:

1. Kopioi avain samassa ikkunassa:

   ```powershell
   Set-Clipboard ([Convert]::ToBase64String([IO.File]::ReadAllBytes("$HOME\LFMconnect signing key\lfmconnect-app.pfx")))
   ```

2. Avaa [Environments](https://github.com/lfmsoftware/lfmconnect/settings/environments),
   `release`, ja valitse **Add environment secret**. Kirjoita nimeksi `ANDROID_KEY`,
   liitä avain kohtaan **Value** ja valitse **Add secret**.
3. Kopioi salasana:

   ```powershell
   Set-Clipboard (Get-Content "$HOME\LFMconnect signing key\password.txt")
   ```

4. Avaa sama sivu uudelleen. Kirjoita nimeksi `ANDROID_KEY_PASSWORD`, liitä salasana
   ja valitse **Add secret**.
5. Jos käytät leikepöydän historiaa, paina **Windows+V** ja valitse **Tyhjennä
   kaikki**.
6. Kun kansio on molemmilla USB-tikuilla, poista se tietokoneelta ja tyhjennä
   roskakori.

Sormenjälki ei ole salainen. Se on tiedostossa `android/signing-certificate.sha256`,
ja `sign.sh` hylkää kaikki muut avaimet. Vain uusi avain tarvitsee sinne uuden
sormenjäljen.

## Asenna testiversio

Kopioi `lfmconnect-debug.apk` puhelimeen ja avaa se. Android pyytää lupaa asentaa
sovelluksia tästä lähteestä. Voit myös käyttää komentoa
`adb install -r dist/lfmconnect-debug.apk`.

Vain testiversio voi hyväksyä ohjaussolmun itse allekirjoittaman varmenteen. Se näyttää
varmenteen sormenjäljen ja kysyy ensin.

## Kirjautuminen

Kirjautuminen kestää 30 päivää tai 12 tuntia, jos käyttäjällä on hallintaoikeuksia.
Sovellus varoittaa päivää (tai tuntia) ennen sen päättymistä. Kun kirjautuminen on
päättynyt tai pääkäyttäjä on lopettanut sen, sovellus lakkaa kuuntelemasta ja kertoo
siitä ilmoituksella.

## Turvallisuussäännöt

- Puheenvuoro päättyy, kun painike vapautetaan, näyttö sammuu, toinen ikkuna avautuu,
  puhelu alkaa tai sovellus tai yhteys lakkaa toimimasta.
- Kun painike on pohjassa, näyttö vahvistaa sen useita kertoja sekunnissa. Jos näyttö
  jäätyy sekunniksi, ydin päättää puheenvuoron.
- Kun puheenvuoro on katkaistu, käyttäjän on vapautettava painike ja painettava
  uudelleen.

## Vielä tekemättä

- Puhuminen kuulokemikrofonin painikkeella tai näyttö pois päältä.
- Hallinta ja kutsulinkin käyttäminen. Käytä niihin selainta.
- Sovelluksen käynnistyminen itsestään, kun puhelin on käynnistetty uudelleen.
