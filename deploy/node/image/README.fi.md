[English](README.md) | **Suomi**

# Radiosolmun levykuvat

*Suomennos englanninkielisestä sivusta, tilanne 24.12.2026. [Englanninkielinen sivu](README.md) on ensisijainen.*

[Radiosolmun asennus](../README.fi.md) kertoo, miten levykuvia käytetään. Tämä sivu
kertoo, miten ne toimivat, miten ne tehdään ja miten tehdään avain, jolla päivitykset
allekirjoitetaan.

## Mitä niissä on

PC:lle Debian 13 ja Raspberry Pi:lle Debian 13, jossa on Raspberry Pi:n oma ydin ja
laiteohjelmisto. Molemmissa on saman julkaisun paketti `lfm-node`. Yksi levykuva sopii
kaikkiin solmuihin: siinä ei ole koodia, salasanaa eikä minkään verkon nimeä.

- **Järjestelmä on vain luettava.** Se, minkä on säilyttävä, on osiossa `/data`: solmun
  avain ja päivitysten tila. Loki on vain muistissa, jotta flash-muisti säästyy.
- **Siihen ei voi ottaa yhteyttä.** Palomuuri hylkää kaikki saapuvat yhteydet, SSH:ta ei
  ole, eikä näppäimistölläkään voi kirjautua. Etsi vikaa näin: laita asemaan LFMCONNECT
  tai mille tahansa USB-tikulle tiedosto `admin-password.txt`, jossa on vähintään 12
  merkin salasana, ja käynnistä solmu uudelleen. Paina sitten solmussa Alt+F2 ja kirjaudu
  käyttäjänä `lfmadmin`.
- **Raspberry Pi 4 tarvitsee piirilevylleen käynnistyslataimen, joka on 25.11.2022 tai
  uudempi**, koska vanhemmat eivät osaa valita kahden järjestelmän väliltä. Kaikissa
  Raspberry Pi 5:issä sellainen on.
- **Raspberry Pi Zero 2 W:n piirilevyllä ei ole käynnistysohjelmaa.** Se on aseman
  LFMCONNECT tiedosto `bootcode.bin`.
- **Wi-Fi** toimii vain Raspberry Pi:n omalla piirillä. `setup` lukee tiedoston
  `lfmconnect-wifi.txt` ja säilyttää tiedostossa `/data/system/wifi.conf` salasanasta
  lasketun avaimen, ei itse salasanaa. Piirin virransäästö on pois päältä, koska se
  katkoisi puhetta.
- **Uusi liittämiskoodi** otetaan solmun käynnistyessä asemasta LFMCONNECT tai miltä
  tahansa USB-tikulta tiedostosta, jonka nimessä on `enrol`.

## Miten päivitykset toimivat

Järjestelmäosioita on kaksi, A ja B. Toinen on käytössä, ja päivitys menee toiseen.

1. Ohjaussolmun omassa levykuvassa ovat sen julkaisun päivitystiedostot. Kun yhteydessä
   olevan solmun versio on vanhempi, ohjaussolmu tarjoaa sille päivityksen. Yksi solmu
   kerrallaan saa vuoron.
2. Solmu lataa päivityksen tavallisen yhteytensä kautta hitaasti, jottei se häiritse
   ääntä.
3. Erillinen ohjelma solmussa tarkistaa allekirjoituksen. Vain projektin avaimella
   allekirjoitetut päivitykset hyväksytään, vain oikeanlaiseen tietokoneeseen ja vain
   uudemmat versiot. Ohjaussolmulla ei ole avainta, joten murrettu ohjaussolmu ei voi
   asentaa solmuihin omaa ohjelmistoaan.
4. Päivitys kirjoitetaan käyttämättömään osioon, kun radiot toimivat tavalliseen tapaan.
5. Kun kaikki radiot ovat olleet hiljaa 10 minuuttia, solmu katkaisee PTT:n ja käynnistyy
   uudelleen. Se on poissa minuutin tai kaksi.
6. Uuden version on saatava yhteys ohjaussolmuun 15 minuutissa ja pysyttävä yhteydessä
   puoli minuuttia. Jos se ei onnistu tai versio ei käynnisty lainkaan, solmu palaa
   itsestään edelliseen versioon.
7. Epäonnistumisen jälkeen mikään muu solmu ei saa kyseistä versiota. Epäonnistunut solmu
   yrittää sitä uudelleen vuorokauden kuluttua. Uudempaa versiota tarjotaan heti.

Debianin tietoturvakorjaukset tulevat samaa tietä, joten **niihin tarvitaan uusi
LFMconnect-julkaisu**. Tee sellainen vähintään kerran kuussa.

Kaikki päivitykset voi pysäyttää asettamalla ohjaussolmussa `LFM_NODE_UPDATES` tyhjäksi.

PC:n käynnistyslatainta, Raspberry Pi 5:n piirilevyn laiteohjelmistoa ja Zero 2 W:n
tiedostoa `bootcode.bin` ei päivitetä.

Raspberry Pi:ssä `autoboot.txt` määrää käynnistyvän järjestelmän, ja se muuttuu vain, kun
uusi versio otetaan pysyvästi käyttöön. Uuden version ensimmäinen käynnistys pyydetään
laiteohjelmistolta vain yhdeksi kerraksi: Raspberry Pi 4:ssä ja 5:ssä toiminnolla
*tryboot* ja Zero 2 W:ssä osion numerolla, koska siinä
[tryboot ei ole havaintojen mukaan toiminut](https://github.com/symmatree/dotfiles-symm/pull/69).
Numero unohtuu sähkökatkossa ja tavallisessa uudelleenkäynnistyksessä mutta ei silloin,
kun laitteen vahtikoira käynnistää jumiutuneen tietokoneen uudelleen. Siksi päivitysohjelma
palaa edelliseen versioon, jos versio käynnistyy koeaikanaan toisen kerran.

## Päivitysten avain

Projektin omistaja tekee avaimen kerran. **Jos se katoaa, jokainen radiosolmu on
asennettava käsin uudelleen.** Kuka tahansa, jolla on avain ja sen salasana, voi tehdä
ohjelmiston, jonka solmut hyväksyvät, joten kumpaakaan ei saa lähettää viestissä eikä
viedä tähän tietovarastoon. Ilman avainta julkaisussa ei ole radiosolmun levykuvia.

### Tee avain Windowsissa

1. Avaa Käynnistä-valikosta **Windows PowerShell**. Järjestelmänvalvojan oikeuksia ei
   tarvita.
2. Kopioi koko tämä lohko, liitä se ikkunaan ja paina Enter:

   ```powershell
   & {
     $ErrorActionPreference = 'Stop'
     $folder = "$HOME\LFMconnect node update key"
     New-Item -ItemType Directory $folder | Out-Null
     $random = New-Object byte[] 24
     [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($random)
     $password = [Convert]::ToBase64String($random)
     $cert = New-SelfSignedCertificate -Type Custom -Subject 'CN=LFMconnect node updates' `
       -KeyAlgorithm RSA -KeyLength 4096 -HashAlgorithm SHA256 -KeyUsage DigitalSignature `
       -KeyExportPolicy Exportable -NotAfter (Get-Date).AddYears(50) `
       -CertStoreLocation Cert:\CurrentUser\My
     $secret = ConvertTo-SecureString $password -AsPlainText -Force
     Export-PfxCertificate -Cert $cert -FilePath "$folder\lfmconnect-node-updates.pfx" `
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

3. Kopioi käyttäjäkansiostasi kansio `LFMconnect node update key` kahdelle USB-tikulle ja
   säilytä ne eri paikoissa.

### Anna avain GitHubille

1. Kopioi avain samassa ikkunassa:

   ```powershell
   Set-Clipboard ([Convert]::ToBase64String([IO.File]::ReadAllBytes("$HOME\LFMconnect node update key\lfmconnect-node-updates.pfx")))
   ```

2. Avaa [Environments](https://github.com/lfmsoftware/lfmconnect/settings/environments),
   `release`, ja valitse **Add environment secret**. Kirjoita nimeksi
   `NODE_UPDATE_KEY`, liitä avain kohtaan **Value** ja valitse **Add secret**.
   [Sovelluksen sivu](../../../android/README.fi.md#anna-avain-githubille) kertoo, miten
   ympäristö tehdään.
3. Kopioi salasana:

   ```powershell
   Set-Clipboard (Get-Content "$HOME\LFMconnect node update key\password.txt")
   ```

4. Avaa sama sivu uudelleen. Kirjoita nimeksi `NODE_UPDATE_KEY_PASSWORD`, liitä salasana
   ja valitse **Add secret**.
5. Kun kansio on molemmilla USB-tikuilla, poista se tietokoneelta ja tyhjennä roskakori.

Sormenjälki ei ole salainen. Se on tämän kansion tiedostossa `update-key.sha256`, ja
julkaisun teko pysähtyy, jos avain on jokin muu.

## Tee levykuvat itse

Tavallisesti julkaisutyönkulku tekee tämän. Debian 13:ssa tai Ubuntu 24.04:ssä, kun oma
avaimesi on kahdessa muuttujassa ja sen sormenjälki tiedostossa `update-key.sha256`:

```sh
deploy/node/image/install-tools.sh
deploy/node/build-deb.sh amd64 v0.1.4            # arm64 for the Raspberry Pi
deploy/node/image/certificate.sh >updates.crt
sudo deploy/node/image/build.sh pc v0.1.4 updates.crt
deploy/node/image/sign.sh pc v0.1.4 updates.crt
```

Julkaisun `packages.txt` luettelee levykuvan jokaisen Debianin ja Raspberry Pi:n paketin
versioineen. Kunkin lähdekoodi on osoitteessa <https://snapshot.debian.org> tai
<https://archive.raspberrypi.com/debian>.

## Mitä ei ole vielä kokeiltu

Nämä selviävät vain oikealla laitteistolla:

- käynnistys USB-tikulta ja uudelleenkäynnistys oikealla Dell Wyse 3040:llä, Wyse
  5070:llä tai Futro S740:llä
- mitä Raspberry Pi:n oma laiteohjelmisto tekee: ensimmäinen käynnistys, uuden version
  käynnistys ja paluu edelliseen. Linux on käynnistetty kortilta vain emuloidussa
  Raspberry Pi 3:ssa, joka ohittaa laiteohjelmiston
- Raspberry Pi Zero 2 W:ssä kaikki: myös sen Wi-Fi-piiri, suorittimen nopeus ja ääni
  USB-portin kautta. Wi-Fi-verkkoon liittymistä on kokeiltu vain simuloidulla piirillä
- kunkin tietokoneen laitetason vahtikoira ja palautuminen sähkökatkon jälkeen
- USB-kortin ääni Linuxissa näillä tietokoneilla
