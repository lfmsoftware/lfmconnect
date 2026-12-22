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

## Build

You need Go, a JDK (17 or newer) and the Android SDK with platform 36, build
tools 36 and an NDK. Set `ANDROID_HOME`, then run this in the top folder:

```sh
make android   # dist/lfmconnect-debug.apk
```

To change only the screen, run `make android-core` once and open `android/` in
Android Studio.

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
- A signed release build, and the licence texts that it must show.
