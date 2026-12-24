**English** | [Suomi](README.fi.md)

# Radio node images

[Installing a radio node](../README.md) tells how to use the images. This page
tells how they work, how they are built, and how to make the key that signs updates.

## What is in them

Debian 13 for PCs, and Debian 13 with Raspberry Pi's own kernel and firmware for the
Raspberry Pi, with the `lfm-node` package from the same release. One image fits
every node: it holds no code, password or name of any network.

- **The system is read-only.** What must stay is in the partition `/data`: the node's
  key, and the state of updates. The log is in memory only, to spare the flash.
- **Nobody can connect to it.** The firewall drops all incoming connections, there
  is no SSH, and nobody can sign in at the keyboard either. For finding faults, put
  a file `admin-password.txt` with a password of at least 12 characters on the drive
  LFMCONNECT, or on any USB stick, and restart. Then press Alt+F2 at the node and
  sign in as `lfmadmin`.
- **A Raspberry Pi 4 needs a bootloader from 25 November 2022 or later** on its board,
  because older ones cannot choose between two systems. Every Raspberry Pi 5 has it.
- **A Raspberry Pi Zero 2 W has no start program on its board.** It is the file
  `bootcode.bin` on the drive LFMCONNECT.
- **Wi-Fi** works only with the Raspberry Pi's own chip. `setup` reads
  `lfmconnect-wifi.txt` and keeps in `/data/system/wifi.conf` the key that is made
  from the password, not the password itself. The chip's power saving is off, because
  it would break up speech.
- **A new enrolment code** is taken from the drive LFMCONNECT or any USB stick when
  the node starts, from a file with `enrol` in its name.

## How updates work

There are two system partitions, A and B. One runs, and an update goes to the other.

1. The control node's own image contains the update files of its release. When a
   connected node runs an older version, the control node offers it the update. One
   node at a time gets a turn.
2. The node downloads it over its normal connection, slowly, so that it does not
   disturb the sound.
3. A separate program on the node checks the signature. Only updates signed with the
   project's key are accepted, only for the right kind of computer, and only newer
   versions. The control node does not have the key, so a control node that has been
   broken into cannot put its own software on the nodes.
4. The update is written to the unused partition while the radios work as usual.
5. When every radio has been quiet for 10 minutes, the node releases PTT and restarts.
   It is away for a minute or two.
6. The new version must reach the control node within 15 minutes, and stay connected
   for half a minute. If it does not, or does not start at all, the node goes back to
   the previous version by itself.
7. After a failure, no other node gets that version. The node that failed tries it
   again after a day. A newer version is offered at once.

Debian's security fixes come in the same way, so **a new LFMconnect release is
needed for them**. Make one at least once a month.

Set `LFM_NODE_UPDATES` to nothing on the control node to stop all updates.

The boot loader on a PC, the firmware on the Raspberry Pi 5's board, and
`bootcode.bin` of the Zero 2 W are not updated.

On a Raspberry Pi, `autoboot.txt` names the system that starts, and it changes only
when a new version is kept. The first start of a new version is asked from the
firmware for one time only: with *tryboot* on the Raspberry Pi 4 and 5, and with the
partition's number on the Zero 2 W, where
[tryboot has been seen not to work](https://github.com/symmatree/dotfiles-symm/pull/69).
The number is forgotten in a power cut and in an ordinary restart, but not when the
hardware watchdog restarts a computer that hangs. That is why the updater goes back if
a version starts a second time during its trial.

## The key for updates

The key is made once, by the person who owns the project. **If it is lost, every
radio node must be installed again by hand.** Anyone who has the key and its password
can make software that the nodes accept, so neither may be sent in a message or put
in this repository. Without the key, a release has no radio node images.

### Make the key on Windows

1. Open **Windows PowerShell** from the Start menu. Administrator rights are not
   needed.
2. Copy this whole block, paste it into the window and press Enter:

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

3. Copy the folder `LFMconnect node update key` from your user folder to two USB
   sticks, and keep them in different places.

### Give the key to GitHub

1. In the same window, copy the key:

   ```powershell
   Set-Clipboard ([Convert]::ToBase64String([IO.File]::ReadAllBytes("$HOME\LFMconnect node update key\lfmconnect-node-updates.pfx")))
   ```

2. Open [Environments](https://github.com/lfmsoftware/lfmconnect/settings/environments),
   `release`, and choose **Add environment secret**. Type the name
   `NODE_UPDATE_KEY`, paste into **Value** and choose **Add secret**.
   [The app's page](../../../android/README.md#give-the-key-to-github) tells how the
   environment is made.
3. Copy the password:

   ```powershell
   Set-Clipboard (Get-Content "$HOME\LFMconnect node update key\password.txt")
   ```

4. Open the same page again. Type the name `NODE_UPDATE_KEY_PASSWORD`, paste and
   choose **Add secret**.
5. When both USB sticks have the folder, delete it from the computer and empty the
   Recycle Bin.

The fingerprint is not secret. It is in `update-key.sha256` in this folder, and a
release stops if the key is any other.

## Build them yourself

The release workflow does this. On Debian 13 or Ubuntu 24.04, with a key of your own
in the two variables and its fingerprint in `update-key.sha256`:

```sh
deploy/node/image/install-tools.sh
deploy/node/build-deb.sh amd64 v0.1.4            # arm64 for the Raspberry Pi
deploy/node/image/certificate.sh >updates.crt
sudo deploy/node/image/build.sh pc v0.1.4 updates.crt
deploy/node/image/sign.sh pc v0.1.4 updates.crt
```

`packages.txt` in a release lists every Debian and Raspberry Pi package in an image
with its version. The source code of each is at <https://snapshot.debian.org> and
<https://archive.raspberrypi.com/debian>.

## Not tried yet

Only real hardware can show these:

- starting from the USB stick, and restarting, on a real Dell Wyse 3040, Wyse 5070 or
  Futro S740
- what the Raspberry Pi's own firmware does: the first start, the start of a new
  version, and going back. Linux from the card has been started only in an emulated
  Raspberry Pi 3, which skips the firmware
- on a Raspberry Pi Zero 2 W, all of it: also its Wi-Fi chip, the speed of its
  processor, and sound through its USB port. Joining a Wi-Fi network has been tried
  only with a simulated chip
- the hardware watchdog of each computer, and coming back after a power cut
- sound from a USB card under Linux on these computers
