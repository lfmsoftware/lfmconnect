<!-- SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
     SPDX-License-Identifier: GPL-2.0-or-later -->

**English** | [Suomi](README.fi.md)

# Android app

A mobile dispatcher terminal for Android 8 and newer. It signs in to a control
node, plays all of the user's talkgroups, also with the screen off, and has one
large talk button for the chosen talkgroup.

## How it is made

- `phone/`, in Go, does the work that must be right: the connection, the talk
  rules and the audio. It follows the
  [client interface](../docs/client-interface.md) and is tested against the real
  control node in `internal/control/phone_test.go`. An iOS app can use the same
  code.
- `android/`, in Java, is the screen, the microphone, the loudspeaker and the
  notification. It uses only what is part of Android, because of the
  [licence rules](../CONTRIBUTING.md#dependencies-and-licences).

| File | Contents |
| --- | --- |
| `MainActivity.java` | The screen |
| `RadioService.java` | Keeps the connection and sound running in the background |
| `Vault.java` | Keeps the sign-in, encrypted |
| `Sound.java` | Loudspeaker, microphone, tones and sharing the sound with other apps |

The app is in English and Finnish. It follows the phone's language until the user
chooses one on the sign-in screen or under **Settings**. The English texts are in
`res/values/strings.xml` and the Finnish ones in `res/values-fi/strings.xml`. The
build fails if one is missing. Messages that come from the Go code are translated in
`internal/lang`.

**About** shows the copyright, the GPL notice and the address of the source code,
and the licences of everything in the app. `licences.sh` collects those when the
app is built.

## Build

You need Go, a JDK (17 or newer) and the Android SDK with platform 36, build
tools 36 and an NDK. Set `ANDROID_HOME`, then run this in the top folder:

```sh
make android   # dist/lfmconnect-debug.apk
```

To change only the screen, run `make android-core` once and open `android/` in
Android Studio.

## Releases

The workflow **Create new LFMconnect version** builds the app with the same
version as everything else, signs it with `sign.sh`, and puts it on the
[releases page](https://github.com/lfmsoftware/lfmconnect/releases) as
`lfmconnect-android_<version>.apk`. Without a signing key it warns, and makes the
release without the app. With a damaged key or a wrong password it stops before
anything is published. It also stops with any key other than the one whose
fingerprint is in `signing-certificate.sha256`.

A new release installs over the earlier one and keeps the user signed in. A test
build has another signature, so **uninstall a test build before you install a
release**, and the other way round.

## The signing key

Phones accept a new version of the app only if it is signed with the same key as
the installed one. The key is made once, on the computer of the person who owns
the project. **If it is lost, every user must uninstall the app and install it
again.** Anyone who has the key and its password can make a false update, so
neither may be sent in a message or put in this repository.

### Make the key on Windows

1. Open **Windows PowerShell** from the Start menu. Administrator rights are not
   needed.
2. Copy this whole block, paste it into the window and press Enter:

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

   It makes the folder `LFMconnect signing key` in your user folder, with the key,
   its password and its fingerprint. If the folder exists already, it stops and
   changes nothing.
3. Copy the folder to two USB sticks, and keep them in different places.

### Give the key to GitHub

GitHub keeps the key as a secret of the environment `release`. Its value can be
replaced but not read again. Only the release workflow's signing jobs use the
environment, and they wait until the owner approves them on the run's page.

If the environment does not exist yet, make it first:

1. Open [Environments](https://github.com/lfmsoftware/lfmconnect/settings/environments),
   choose **New environment** and type the name `release`.
2. Tick **Required reviewers**, add yourself and save. Leave **Prevent
   self-review** off if you start the releases yourself.
3. Under **Deployment branches and tags**, choose **Selected branches and tags**.
   Add the branch `main` and the tag `v*`.

On GitHub's free plan this works only in a public repository.

Then add the key:

1. In the same window, copy the key:

   ```powershell
   Set-Clipboard ([Convert]::ToBase64String([IO.File]::ReadAllBytes("$HOME\LFMconnect signing key\lfmconnect-app.pfx")))
   ```

2. Open [Environments](https://github.com/lfmsoftware/lfmconnect/settings/environments),
   `release`, and choose **Add environment secret**. Type the name `ANDROID_KEY`,
   paste into **Value** and choose **Add secret**.
3. Copy the password:

   ```powershell
   Set-Clipboard (Get-Content "$HOME\LFMconnect signing key\password.txt")
   ```

4. Open the same page again. Type the name `ANDROID_KEY_PASSWORD`, paste and choose
   **Add secret**.
5. If you use the clipboard history, press **Windows+V** and choose **Clear all**.
6. When both USB sticks have the folder, delete it from the computer and empty the
   Recycle Bin.

The fingerprint is not secret. It is in `android/signing-certificate.sha256`, and
`sign.sh` refuses any other key. Only a new key needs a new fingerprint there.

## Install a test build

Copy `lfmconnect-debug.apk` to the phone and open it. Android asks for
permission to install apps from that source. Or use
`adb install -r dist/lfmconnect-debug.apk`.

Only a debug build can accept a control node's self-signed certificate. It shows
the certificate's fingerprint and asks first.

## Signing in

A sign-in lasts 30 days, or 12 hours for a user with management rights. The app
warns a day (or an hour) before it ends. When it has ended, or a manager has
ended it, the app stops listening and says so with a notification.

## Safety rules

- The turn ends when the button is released, the screen turns off, another
  window opens, a phone call starts, or the app or the connection stops.
- While the button is held, the screen confirms it several times a second. If the
  screen freezes for a second, the core ends the turn.
- After a turn is cut off, the user must release the button and press again.

## Not done yet

- Talking with a headset's button or with the screen off.
- Management, and accepting an invitation. Use the web browser for those.
- Starting again by itself after the phone restarts.
