**English** | [Suomi](fi/client-interface.md)

# Client interface

How a client, such as the web dispatcher or a phone app, signs in, listens and
talks. This is version 1. New fields and message kinds may be added within a
version, so clients must ignore what they do not know.
`internal/control/dispatcher_test.go` holds a complete small client in Go.

Everything uses HTTPS on the web address. Request and response bodies are JSON.
A failed request returns a 4xx or 5xx status and `{"error": "..."}` with a
message that can be shown to the user. Requests with unknown fields are refused.

### Language

Send `Accept-Language` with every request, and with the one that opens the
WebSocket, for example `Accept-Language: fi`. The control node then writes the
texts meant for people in that language: `error`, the `reason` of `denied`, and
the parrot's name. It knows English and Finnish, and uses English for all others.
If the user changes the language while connected, send `language` over the
WebSocket. Names typed by people are never translated. Decide what to do from the
status and the other fields, never from the text.

## Signing in

| Request | Body | Notes |
| --- | --- | --- |
| `GET /api/session` | | `{"signedIn": true, "api": 1, "expires": "2027-01-21T10:00:00Z"}`. `api` is the interface version. `expires` is missing when not signed in |
| `POST /api/login` | `{"name", "password", "code", "device", "phone"}` | `name` is the email or cluster handle. `code` is the one-time code, or empty for a user without one. `device` (optional, 40 characters) names the device in the list of sign-ins, for example `"Pixel 8"`. `phone` (optional) is `true` in a phone app. Sets the session cookie and answers `{"expires"}` |
| `POST /api/logout` | `{}` | |
| `POST /api/invite` | `{"token", "password"}` | Uses an invitation. The link is `https://HOST/#invite=TOKEN`. Answers `{"handle", "mustUseAuthenticator"}` |
| `POST /api/authenticator` | `{"name", "password", "code", "device"}` | Sets up an authenticator app for a user without one. Without `code` it answers `{"qr", "secret"}`: a picture as a data address, and the same key as text. With the first code from the app it saves the key, and signs in like `/api/login` unless the request came with a sign-in of the same user |

- The session is the cookie `__Host-lfmconnect`. It lasts 12 hours, or 30 days
  with `"phone": true` for a user without management rights. It survives a
  restart of the control node. Send it with every request, including the
  WebSocket.
- A cluster manager can end a sign-in at any time. The WebSocket then closes at
  once, and `GET /api/session` answers `"signedIn": false`. The client must then
  stop its sound and microphone, forget the cookie, tell the user clearly that
  they have been signed out, and not connect again until the user signs in. A
  request that fails for another reason, such as no network, does not mean that
  the user is signed out.
- Status 401 from `/api/login` means wrong details, 429 means too many
  tries, and 503 means that too many people are signing in right now.
- Status 403 from `/api/login`, with `"setUpAuthenticator": true`, means that the
  password is right, but the user must set up an authenticator app first. Do that
  with `/api/authenticator`, or show the message, which sends the user to the web
  page.
- `POST /api/passkey/options` and `POST /api/passkey/login` are for passkeys on the
  web page. A manager who has a passkey can sign in without it, but not use the
  management requests.
- A client that is not a web page should not send an `Origin` header.

## The live connection

Open a WebSocket at `wss://HOST/ws`. Status 401 means that the session has
ended. All messages are JSON text with exactly one of the fields below.

From the control node:

| Field | Meaning |
| --- | --- |
| `state` | The complete current state. It replaces the one before |
| `offer` | A WebRTC offer (SDP), sent once after the first `state` |
| `tick` | A number, sent every 200 ms |
| `pass` | Text that continues the sign-in on another control node, see [below](#several-control-nodes). Sent now and then while there are several. Keep the newest one as secret as the cookie |
| `denied` | `{"talkgroup", "reason"}`: a request was refused. `talkgroup` is missing if the request was not about talking |

From the client:

| Field | Meaning |
| --- | --- |
| `answer` | The WebRTC answer (SDP) with all ICE candidates in it |
| `beat` | The newest `tick`. Send it at once for every tick, always |
| `ptt` | `{"talkgroup", "on", "tick"}`: press (`on: true`, with the newest tick) or release. `talkgroups`, a list, can be used instead of `talkgroup` |
| `channel` | `{"radio", "channel"}`: change a radio's channel, counted from 1 |
| `language` | `"en"` or `"fi"`: the language for the texts from now on, if the user changes it while connected |
| `signOut` | `true`: end the sign-in. For a client that came with a ticket. Others use `/api/logout` |
| `place` | Text: this terminal's location or role, for example `"Station 2"` or `"Shift leader"` |

The control node closes the connection after 5 seconds without a message. It
also closes it when the user's access changes: at once when something is taken
away, and when nobody is talking if something is added. Connect again after a second
or two in both cases, and check `/api/session` first.

### State

```json
{
  "cluster": "Example", "node": "cn1", "version": "v0.1.1", "handle": "anna", "manager": false,
  "talkgroups": [{
    "id": "f3df6defedd9", "name": "Rescue 1", "network": "RHA68", "canTalk": true,
    "talker": "boss (Alfa 1)", "mine": false, "byRadio": false, "talkLimit": 60,
    "radios": [{
      "id": "0a1b2c3d4e5f", "name": "Hilltop", "online": true,
      "receiving": false, "transmitting": true, "deviceOk": true,
      "channel": 1, "channels": 7, "canChannel": false,
      "current": {"number": 1, "name": "RHA CH3", "tacticalName": "SAR OPS 1", "rx": 68425000, "tx": 68425000},
      "channelList": [
        {"number": 1, "name": "RHA CH3", "tacticalName": "SAR OPS 1", "rx": 68425000, "tx": 68425000},
        {"number": 2, "name": "RHA CH1", "rx": 68100000}
      ]
    }],
    "terminals": [
      {"id": "7a6b5c4d3e2f", "name": "anna (Bravo 2)", "place": "Station 2", "canTalk": true, "self": true},
      {"id": "1f2e3d4c5b6a", "name": "boss (Alfa 1)", "place": "Shift leader", "canTalk": true, "talking": true}
    ]
  }]
}
```

- `node` and `version` are the control node's name and its software version.
- `noAuthenticator` is true while the user signs in with a password only. Recommend
  an authenticator app to them. It is missing otherwise.
- `downloadToken` is sent when the server's GitHub token for downloading updates
  must be replaced: to cluster managers from 7 days before `expires`, and to
  everyone from 2 days before it. `replace` is true for a cluster manager, who can
  be shown what to do. Ask others to tell one. `expired` is false until the date. `expires` is missing if
  GitHub refuses the token without a known date.
- `talker` is the talker's cluster handle, with their RHA68 handle or callsign
  if they have one. It is missing when nobody talks.
- `mine` is true when this connection is talking. The same user on another
  device counts as someone else.
- `talkLimit` is how long a call to the talkgroup may last now, in seconds. It
  already is the smallest limit of the talkgroup and its radios. While `mine` is
  true, it is the limit of the user's turn.
- `talkLeftMs` is sent only while `mine` is true: how many milliseconds of the
  turn were left when the state was sent.
- `limitReached` is true when the time limit ended this connection's latest turn
  in the talkgroup, until the next press. After any other cut it is missing.
- `timedOut` of a radio is true while the radio is muted, because it received for
  longer than `talkLimit`. It goes away when the radio's channel clears. Show
  "Radio NAME PTT timeout" in the talkgroup while nobody talks there. `receiving`
  stays true and `talker` is missing.
- `current` of a radio is the channel in use, if a manager has described it.
  `rx` and `tx` are in hertz. `tx` is missing on a channel that is only for
  listening, where the radio does not transmit. When `channels` is 1, the radio
  stays on the channel set on it by hand: show `current`, not `channel`, and offer
  no choice.
- `name` of a channel is its official name. `tacticalName` is what it is called on
  this radio for now, and is missing when it has none. Show the tactical name
  first and always the official one too: "SAR OPS 1 (RHA CH3)".
- `channelList` holds the described channels that can be chosen. If it is there,
  offer only these, because the control node refuses others. It is missing when
  nothing has been described or the card cannot change channel. Then offer 1 to
  `channels`.
- `terminals` lists the dispatcher terminals connected to the talkgroup now,
  phone apps included. `self` marks this connection. `place`, `talking` and
  `self` are missing when they are empty or false.
- `network` is `RHA68`, `HAM` or `TEST`. More types may come.
- A talkgroup of the type `TEST` can have a parrot, which repeats each call after
  half a second, up to 30 seconds of it. It is listed in `terminals` with the ID
  `parrot`, and needs nothing special from a client.

### Several control nodes

`controlNodes` in the state lists the control nodes of the cluster, the main one
first. It is missing while there is only one.

```json
"controlNodes": [
  {"name": "cn1", "web": "https://lfmconnect.example.com", "main": true, "self": true, "online": true},
  {"name": "cn2", "web": "https://cn2.lfmconnect.example.com", "online": true}
]
```

Keep the newest list, and use one control node at a time. When the one in use has
failed twice in a row, go on to the next one:

1. Send `POST /api/pass` with `{"pass": "..."}` to its `web` address, without the
   cookie. It answers `{"ticket"}`.
2. Open `wss://HOST/ws?ticket=TICKET` within 30 seconds. A ticket works once.
3. If that fails too, go on. After the last one, start again from the control node
   where the user signed in, with the cookie.

Status 401 from `/api/pass` means that the pass is not accepted. It works for 24
hours after it was sent. A phone app must then not forget the sign-in, because it
may still be good where it was made. Never send the cookie to another control node,
and never press the talk button again for the user after a move.

### Location or role

The user types this text for the terminal, and everyone in the same talkgroups
sees it. Label the field "Location or role". Keep the text on the device, and
send `place` after every new connection and when the user changes it, because
the control node forgets it when the connection ends. Empty text clears it. Text
over 40 characters is cut. Do not fill it in from the device's position.

## Audio

- The offer has one audio section to send the microphone, which comes first,
  and then one to receive each talkgroup. The WebRTC stream ID of a received
  track is the talkgroup's `id`.
- Audio is Opus at 48 kHz in packets of 20 ms. Send mono.
- Gather all ICE candidates before sending the answer. There is no later
  exchange of candidates, and no STUN or TURN server is needed.
- The control node ignores the microphone unless the client is talking. A client
  must still keep the microphone silent except while the user talks.

## Talking

1. When the user presses the button, send `ptt` with `on: true` and the newest
   tick. A tick older than 0.8 seconds is refused.
2. Wait for a `state` where the talkgroup has `mine: true`. Play the permit tone
   and show that the user is talking. On `denied`, play the refusal tone.
3. Keep answering ticks. If answers stop for 0.7 seconds, the turn ends.
4. When the user releases the button, send `ptt` with `on: false`. Wait about
   120 ms first, so that the last syllable is not cut.
5. If `mine` becomes false while the button is held, the turn was cut. Tell the
   user, and say so if `limitReached` shows that the time ran out. The user must
   release and press again. Do not press for them.

### The time limit and a sticky button

The control node ends every turn at its time limit. Count down from `talkLeftMs`
with the device's own clock, show the time left, and warn with two short tones
(660 Hz, 80 ms, 80 ms apart) 10 seconds before the end, or when a third is left
of a limit shorter than 30 seconds. In a call to several talkgroups all turns
have the same limit.

A client may offer a sticky button: one press starts to talk and the next one
stops. It is off until the user turns it on. Nothing changes in the messages:
the client sends `on: false` at the second press and keeps answering ticks until
then. A sticky call must end when the app or page is no longer visible. Ignore
presses for 1 second after a cut, because a user who meant to stop would
otherwise start a new turn.

### Several talkgroups at once

A user may talk to several talkgroups with one press, also of different network
types. Name them all in `talkgroups`. Each one is a turn of its own:

- The control node sends one `denied` for each talkgroup that the user cannot
  talk in now. The call goes to the others. Show which ones do not get it.
- One turn can be cut while the others go on.
- A release ends them all.

The control node sends only the microphone's audio to them, and never passes
audio from one talkgroup to another. The client must do its part: play no
received audio while the user talks to several talkgroups. Otherwise the
microphone could carry one network into another.

Rules that every client must follow:

- Release when the app loses the button, for example when a call comes in, a
  headset disconnects or the screen changes.
- If no tick has arrived for 1.5 seconds, stop talking and show that the
  connection has a problem.
- Never show the user as talking without `mine: true`.
- When the user loses the talkgroup they talk in, because it was deleted or their
  access changed, never choose another one for them. Keep playing the others, and
  do not talk until the user has chosen a talkgroup.
