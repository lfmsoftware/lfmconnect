**English** | [Suomi](../fi/manual/technical-manual.md)

# LFMconnect: technical manual

Version 0.36 · 1 January 2027 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

LFMconnect is two Go programs, a web page and an Android app. The control node (`lfm-control`) signs people in, decides who may talk and sends the audio on. A radio node (`lfm-node`) sits next to one or more radios and is the only thing that can key their transmitters. This manual explains how they work inside.

**What it describes.** The control node, radio node and Android app as they are in release 0.15.2. Release 0.13.0 is the first with a [limit of 20 minutes](#what-ends-a-transmission) on all time on the air, and with [the Finnish language](#languages). Release 0.13.1 adds the mute buttons and the sideways screen of [the Android app](#the-android-app). Release 0.14.0 adds [several control nodes](#several-control-nodes) and [passkeys](#passkeys). Release 0.15.0 adds renaming talkgroups, deleting them, and [removing a user from one of them](#rights). Release 0.15.2 is the first where the web page says why there is no microphone. [Changing channel with the RIM-Maxtrac card](#changing-channel-with-the-rim-maxtrac) is newer than that release. There is also a prototype of [a radio node on an ESP32-S3](#a-radio-node-on-an-esp32-s3). Everything here is what the code does today. The text points out the most important differences in older releases. Things that are only planned appear in [Limits and plans](#limits-and-plans) and nowhere else.

**Who it is for.** People who develop, install or troubleshoot LFMconnect. For everyday use, read the guide for your role in `docs/guides`. For the reasons behind the design, read the concept plan in `docs/design`.

## The system at a glance

![The parts of LFMconnect and how they connect](images/overview.png)

*The control node is in the middle. Browsers, phones and radio nodes all connect to it, and never to each other. A cluster can have [several control nodes](#several-control-nodes).*

| Part | Runs on | Source code |
| --- | --- | --- |
| Control node, `lfm-control` | A server, as a container | `cmd/lfm-control`, `internal/control`, `internal/core`, `internal/store`, `internal/auth` |
| Radio node, `lfm-node` | A small computer next to one or more radios, as a Debian service | `cmd/lfm-node`, `internal/node`, `internal/radio` |
| Radio node on an ESP32-S3, a prototype | A small board next to one radio | `firmware/esp32-s3` |
| Web dispatcher | The user's browser. The files are built into `lfm-control` | `internal/control/web` |
| Android app | A phone with Android 8 or newer | `phone` (shared core in Go), `android` (screen and sound in Java) |
| Messages between control node and radio node | Both programs | `internal/link` |

`lfm-control` and `lfm-node` are single files with no other libraries, built for x86-64 and arm64. There is no separate database, web server or message broker.

### Network ports

| Port | Default in the program | On a server installed with cloud-init | Used for |
| --- | --- | --- | --- |
| Web address | TCP 8443 | TCP 443 | Pages, sign-in, live connection, Let's Encrypt |
| Radio nodes | TCP 8444 | TCP 8444 | Enrolment and control of radio nodes, and their audio if UDP does not get through. Also everything between control nodes |
| Audio | UDP 8443 | UDP 8443 | All WebRTC audio, for all users, and the audio and heartbeats of radio nodes |
| Setup wizard | TCP 8445, loopback only | The same | Founding a cluster or joining one, once |
| SSH | Not part of LFMconnect | TCP 22 | Administration, and the tunnel to the wizard |

A radio node needs no open ports. It only makes outgoing connections, so it works [behind address translation (NAT)](#behind-nat). Nothing listens on TCP port 80.

### Words used in the code

| Word | Meaning |
| --- | --- |
| Floor | The right to talk in a talkgroup. One member holds it at a time |
| Spurt | One turn of talking. Each has a number, and 0 means nobody |
| Tick | A number that the receiving end of a heartbeat makes up, to see how old an answer is |
| Beat | The answer that repeats the newest tick |
| Hub | The part of the control node that holds the floors and sends audio on |
| Parrot | A member of a TEST talkgroup that repeats the latest call |
| Keyer | The part of the radio node that turns PTT on and off |
| COS | Carrier-operated squelch: the radio's signal that it is receiving |

## Inside the control node

### Starting

1. The program reads its settings and refuses to start without a name.
2. It checks that the setup address is a loopback address, such as `127.0.0.1`.
3. It loads its key and certificate authority from the data folder, or makes them on the first start.
4. It opens the database, checks the whole change log and rebuilds the configuration from it. If a check fails, the program stops.
5. It loads the saved sign-ins and opens the UDP audio port on every network address that the computer has at that moment.
6. If the cluster has not been founded or joined, it runs only the setup wizard and waits. The web address and the radio node port open after that.
7. If the cluster has several control nodes, it connects to the main one.

Because of step 5, restart the control node if the computer gets a new IP address.

### Running

- **Configuration** is held in memory and never changed in place. Each change makes a new copy, so readers need no lock and always see a consistent state.
- **The hub** has one lock for all talkgroups. Whatever it calls must return at once, so a slow client cannot hold up audio for the others.
- **Housekeeping** checks every 50 ms for turns that should end.
- **Each client** has its own reader and writer. When something changes, the client gets the complete new state. Several changes in a row are joined into one message.
- **Stopping.** On SIGTERM the program closes all connections, writes the waiting audit entries and closes the database. Radio nodes release PTT when their connection closes.

### What survives a restart

| Survives | Is lost |
| --- | --- |
| Configuration, audit log, sign-ins, keys, web certificates | Who is talking, each terminal's location or role (clients send it again), counters of failed sign-ins, the list of one-time codes already used, authenticator secrets not yet confirmed, a join code for a control node |

## Keys and certificates

| Key or certificate | Kept in | Lasts | Used for |
| --- | --- | --- | --- |
| Control node key (Ed25519) | `control.key` | No end | Signs the change log and the [passes](#how-pages-and-phones-move), and is the key of the certificate authority |
| Cluster certificate authority (CA) | `ca.pem` | 20 years | Signs radio node certificates and the radio node port's certificate |
| Radio node port certificate (Ed25519) | Memory only | 90 days. Replaced after 45 days and at each start | Shows radio nodes that this is their cluster |
| Radio node key and certificate (Ed25519) | `node.json` on the node | 2 years, no renewal yet | Shows the control node which radio this is |
| Web certificate | `certificates/` | Set by Let's Encrypt | HTTPS for browsers and phones |
| Master recovery key (Ed25519) | On paper, in 3 parts | No end | Moves the role of the main control node. The control node has only the public half |
| Passkeys (usually ECDSA P-256) | In the user's phone, computer or security key | Until removed | Sign in, and approve control nodes. The control node has only the public half |

- **Two separate worlds of trust.** The web address uses a public certificate. The radio node port uses only the cluster's own CA, and its certificate always has the name `control.lfmconnect.internal`. A radio node therefore does not care about the control node's DNS name or address, and no public certificate can stand in for the cluster.
- **Web certificate.** With `LFM_DOMAINS` set, the program gets certificates from Let's Encrypt by itself. The proof runs inside TLS on port 443 (TLS-ALPN-01), so a proxy that ends TLS in front of the server breaks it. With `LFM_TLS_CERT`, your own files are used instead, and they are read only at the start. With neither, the program makes a certificate for `localhost` that browsers warn about.
- **Each control node has its own CA** and key. All of them are in the configuration, so a radio node and a control node can check any member of the cluster. A certificate must come from the authority of the control node that it names, so no control node can pose as another.
- **TLS versions.** The web address needs TLS 1.2 or newer, and the radio node port TLS 1.3.
- **The key is not encrypted on disk.** The files can be read only by the account that runs the program. Anyone who copies `control.key` can pretend to be the cluster.

## Founding the cluster

Until a cluster exists, the control node writes a one-time link such as `http://localhost:8445/#TOKEN` to its log. The token is 24 random bytes and new at each start. The part after `#` is never sent when the page loads. The page puts it in the `X-Setup-Token` header of each request.

The wizard uses plain HTTP. That is safe only because it can be reached from the server itself, so `LFM_SETUP_ADDR` must be a loopback address and the program refuses anything else. From another computer you reach it through an SSH tunnel, which does the encryption. After founding, the wizard closes for good and `LFM_SETUP_ADDR` has no effect. The first page asks whether to found a cluster or to [join one](#adding-a-control-node). This is how founding goes:

1. **First cluster manager.** The founder fills in the details. The control node hashes the password and makes the secret for the authenticator app. The manager gets five rights on the whole cluster: cluster manager, radio node manager, listen, talk and channel.
2. **Recovery key.** The browser makes an Ed25519 key from 32 random bytes and sends only the public half. It splits the private half with Shamir's secret sharing, byte by byte, into 3 parts of which any 2 are enough. Each part is written in groups of four letters and digits, with a checksum that catches typing mistakes.
3. **Test.** The founder types two parts. The browser joins them and signs a random challenge. The control node checks the signature and a one-time code.

Nothing is saved before step 3 has succeeded. Then the cluster and its manager are written as the first entry of the change log.

## Configuration and storage

### Files in the data folder

| File | Contents |
| --- | --- |
| `control.key` | The control node's private key |
| `ca.pem` | The certificate of the cluster's CA |
| `lfmconnect.db` | The database, one bbolt file |
| `certificates/` | Let's Encrypt account and certificates, if `LFM_DOMAINS` is set |
| `download-token.json` | When the server's GitHub token expires, written by `lfm-token-check`. Never the token itself |

The folder has mode 0700 and the files 0600. On a server installed with cloud-init it is `/var/lib/lfmconnect`, which the container sees as `/data`. Only one process can have the database open.

The database has six parts, called buckets: `events` (the change log), `audit` (the audit log), `sessions` (sign-ins), `cluster` (the key that signed the first change), `blocked` (users disabled only on this control node) and `ended` (sign-ins that have ended, which the other control nodes must also end).

### The change log

The configuration is not stored as it is. The database keeps every change, and the program replays them all when it starts. Each entry has a number, the time, the control node's name, who made it, the change, and the SHA-256 of the entry before it. The main control node signs each entry with its key, and the others copy the entries as they are.

At each start the program checks every signature, number and hash. Changing, removing or reordering an entry in the middle is noticed, and the program refuses to start with *the change log cannot be trusted*. Entries cut off **from the end** are not noticed, because nothing after them refers to them. An old backup therefore looks valid.

| Change | What it does |
| --- | --- |
| `founded` | Creates the cluster and its first manager |
| `addUser` | Adds a user with rights and an invitation |
| `acceptInvite` | Saves the password that the user chose |
| `setDisabled` | Disables or enables a user |
| `setAccess` | Replaces a user's network types, RHA68 handle, callsign, and rights to listen, talk and change channel. It can also set whether the user must use an authenticator app. It keeps management rights as they are, and is refused if it tries to give one |
| `setAuthenticator` | Saves the secret of the user's authenticator app. Refused if there is one already |
| `reinvite` | Removes the password and the authenticator app's secret, and makes a new invitation |
| `addTalkgroup` | Adds a talkgroup |
| `renameTalkgroup` | Gives a talkgroup a new name. Its ID, users, radios and settings stay |
| `removeTalkgroup` | Deletes a talkgroup for good, and every right that was given for it alone. Refused while a radio belongs to it |
| `setMembership` | Removes a user from one talkgroup, or lets a removed user back, see [Rights](#rights) |
| `setParrot` | Adds a parrot to a talkgroup or removes it. Refused outside the network type TEST |
| `setTalkgroupLimit` | Sets a talkgroup's talk time limit, 10 to 180 seconds |
| `setRadioLimit` | Sets a radio's own talk time limit, or removes it |
| `addNode` | Adds a radio node, which can run any number of radios |
| `removeNode` | Removes a radio node that has no radios left |
| `addRadio` | Adds a radio to a talkgroup, on a node, with its interface card and settings |
| `setInterface` | Changes a radio's interface card and its settings. Refused if another radio uses the card |
| `setDetails` | Replaces what is written down about a radio and its channels |
| `removeRadio` | Removes a radio, and every right that was given for it alone |
| `offerEnrolment` | Makes an enrolment code, and ends the current computer's access |
| `addPasskey` | Saves a user's new passkey. A user can have 10 |
| `removePasskey` | Removes a passkey |
| `startControlNodes` | Starts the list of control nodes, with this one as the main one. Made with the first join code |
| `addControlNode` | Adds a control node, with its name, addresses and CA. It holds the signature of a cluster manager's passkey |
| `removeControlNode` | Removes a control node for good. It needs the same kind of signature |
| `takeOver` | Makes another control node the main one. It holds the recovery key's signature |
| `enrolRadio` | Ties a node to the key of its computer. The name dates from when each node had one radio |

Users cannot be removed, only disabled. Only talkgroups can be renamed, and a radio cannot be moved to another talkgroup. The number (ID) of a removed talkgroup, node or radio is never used again.

**Radios from older releases.** Up to release 0.2.0, a node had exactly one radio. When the program replays such an `addRadio`, it makes a node with the same ID and name for the radio. The radio has no interface card yet, so it cannot transmit until a manager chooses one.

Releases 0.1.0 and 0.1.1 do not know `setAccess`, `setParrot` or the network type TEST. Once one of them is in the log, those releases cannot start with the database, so going back to them is not possible. In the same way, releases up to 0.2.0 do not know `addNode`, `removeNode`, `setInterface` and `removeRadio`, releases up to 0.3.0 do not know `setTalkgroupLimit` and `setRadioLimit`, releases up to 0.5.0 do not know `setDetails`, releases up to 0.9.0 do not know `setAuthenticator`, releases up to 0.13.1 do not know passkeys and control nodes, and releases up to 0.14.0 do not know `renameTalkgroup`, `removeTalkgroup` and `setMembership`. Releases up to 0.9.0 also ignore the rule that a user must use an authenticator app. **Back up the data folder before the update that brings them.**

Each change is checked again at the moment it is saved, under a lock. A manager who has just lost the right cannot slip a change through.

**The log holds secrets.** It contains password hashes, all users' authenticator secrets and all users' contact details. Old password hashes stay in it for good. Protect the database and its backups like the key.

### The audit log

The audit log answers who did what. It keeps the newest 100,000 entries, and **Management** shows the newest 100. Its entries are not signed. They are saved in English, and the page shows them in the reader's language. It records:

- signing in, sign-ins stopped because the authenticator app is not set up, authenticator apps set up, failed sign-ins with at most 254 characters of the typed name, and sign-ins ended by a manager
- starting and stopping to talk, and refused tries to talk without the right
- channel changes, transmissions cut by a radio node's time-out timer, and radios muted because they received for too long
- management changes, and refused management requests
- passkeys added, removed or refused, and control nodes that joined, left or took over
- sign-ins that moved here from another control node

Each control node has an audit log of its own, about what happened on it. The logs are not joined.

It does not record sign-outs, accepted invitations, enrolments or calls received from radios. Accepted invitations and enrolments are in the change log. Radio calls are in the program's own log.

## Signing in and rights

### Passwords and one-time codes

- **Passwords** have at least 12 characters and are stored as Argon2id hashes, with 64 MB of memory and 3 rounds each. They are checked one at a time, so that sign-ins do not take the processor from the audio. At most 8 sign-ins wait for that, and 8 more from networks where somebody has signed in before. A sign-in with an unknown name takes as long as one with a wrong password, so timing does not reveal who has an account.
- **One-time codes** are ordinary TOTP: 6 digits, 30 seconds. The code before and after the current one also work, to allow for clocks that differ. Each code works once.
- **Who needs one-time codes.** Users with management rights always do. For everyone else, with any role, a cluster manager decides with **Must use an authenticator app to sign in** when adding the user or changing their access. The control node checks this rule at each sign-in and for each request, not only on the page. Users without the rule can still set up an app, and their page recommends it at each sign-in.
- **Setting up the app** happens on the web page: after an invitation, at the next sign-in if the rule applies, or from the recommendation. The page sends the name and password to `POST /api/authenticator`, gets a new 20-byte secret as a QR code and text, and sends the first code from the app. Only then is the secret saved. An unconfirmed secret is kept in memory for 30 minutes, and a new one replaces it. The password is always needed, so an unattended page is not enough.
- **When the rule is set for a user without an app**, their sign-ins are deleted and their connections close at once. Until the app is set up, the password alone allows only that. The Android app cannot set it up, and tells the user to use the web page.
- **Replacing the app** needs a new invitation, which removes both the password and the secret. The rule stays.
- **Guessing** is slowed down per network and name together, and per network alone. A network is one IPv4 address, or the 2^64 IPv6 addresses that share their first 64 bits. The fifth failure in a row locks for 1 second, and each further one doubles the time, up to 15 minutes. A try counts as a failure until it has succeeded, so simultaneous tries count too. A successful sign-in clears both counters. People behind the same address share the second one.
- **Wrong one-time codes after the right password** are also counted per user, from all networks together, with the same waiting times. This count does not apply on a network where the user has a sign-in that has not been ended, so nobody can lock the user out there. The page gives the same answer as for a wrong password. The audit log tells the real reason. Restarting the control node clears all these counters.
- Wrong passwords from other networks never lock a user out.

### Passkeys

A passkey is a key pair in a phone, computer or security key (WebAuthn). The browser uses it only on the right web address, so a false page cannot get a usable answer from it.

- **Who can have one.** Users with management rights add passkeys under **Management**, **Your passkeys**. The first one needs a one-time code too, and later ones a sign-in with a passkey.
- **What it changes.** `POST /api/passkey/login` signs in with the passkey alone, because it asks for a PIN, a fingerprint or the like. After a user has a passkey, their management requests are accepted only from a sign-in that used one. The password and a one-time code still sign them in as a dispatcher.
- **When it is required.** A cluster manager needs a passkey to add or remove control nodes. While there are several control nodes, cluster managers cannot remove their last one.
- **The domain.** The passkeys belong to the first name in `LFM_DOMAINS` of the control node where the first one was made. They work on that name and on names below it. If the first control node is `lfmconnect.example.com`, call the second one `cn2.lfmconnect.example.com`. On a control node with an unrelated name, passkeys do not work.
- **Checks.** The control node checks the challenge, the address of the page, that the user was verified, and the signature. A challenge works for 5 minutes. No attestation is asked for, so the make of the device is not known.
- **All passkeys lost.** Stop the main control node, and run `lfm-control -reset-passkeys HANDLE` once with the same data folder and name. The user can then sign in to management with the password and a one-time code, and add new ones.

### Sign-ins

A sign-in gives the browser the cookie `__Host-lfmconnect` with 32 random bytes. Page scripts cannot read it, and it is sent only over HTTPS to exactly this host. The database keeps only its SHA-256, so a copy of the database does not contain usable cookies.

| Who | Where | How long |
| --- | --- | --- |
| Anyone | Browser | 12 hours |
| A user without management rights | Android app | 30 days |
| A user with management rights | Android app | 12 hours |

The time counts from signing in and is not extended by use. The live connection closes when the time is up.

| Event | Effect on sign-ins |
| --- | --- |
| Sign out, or a manager ends the sign-in | Deleted. Its live connection closes at once, which ends a turn |
| A manager requires an authenticator app, and the user has none | All of the user's sign-ins are deleted and connections close at once |
| The user sets up an authenticator app | They stay |
| New invitation | All of the user's sign-ins are deleted and connections close |
| User disabled | All of the user's sign-ins are deleted and connections close at once. Enabling the user again does not bring them back. In release 0.1.0, a sign-in that had not run out worked again |
| Control node restarts | They stay |
| The control node in use is lost | Another one [continues the sign-in](#how-pages-and-phones-move) |

### Invitations

An invitation link holds 32 random bytes after `#invite=`. The control node keeps only the hash. It works once, for 7 days.

### Rights

A right is always given at one place in a tree:

| Place | Stored as | Covers |
| --- | --- | --- |
| The whole cluster | `cluster` | Everything |
| One network type | `network:RHA68` | Its talkgroups and radios |
| One talkgroup | `talkgroup:ID` | That talkgroup |
| One radio | `radio:ID` | That radio |

| Right | Allows | Checked against |
| --- | --- | --- |
| `listen` | Hearing a talkgroup and seeing its panel | The talkgroup |
| `talk` | Talking in a talkgroup | The talkgroup |
| `channel` | Changing a radio's channel | The radio, or the talkgroup it is in |
| `cluster_manager` | Talkgroups, users, sign-ins and the audit log | The cluster only |
| `radio_node_manager` | Radio nodes, enrolment codes, radios and their interface cards, and test transmissions | The cluster only |

The network types are RHA68, HAM and TEST. TEST is for testing nets, and is kept apart in the same way as the others.

Every check for listening, talking and changing channel also needs the talkgroup's or radio's network type to be ticked for the user. A user without HAM cannot hear a HAM talkgroup, even with a right on the whole cluster.

**Removed from one talkgroup.** A cluster manager can remove a user from a single talkgroup. Rights that were given for that talkgroup alone, or for a radio in it, are taken away. If the user still has a right there through the whole cluster or the network type, the talkgroup also goes on the user's list `notIn`. That list wins over every right, so the user keeps all the other talkgroups and gets new ones as before. **Change access** does not clear the list: the user gets back in when a manager chooses **Let back in**, or gives a right for that very talkgroup.

The management page offers three ready-made sets, for the whole cluster or for one talkgroup:

| Role | Rights |
| --- | --- |
| Listener | `listen` |
| Operator | `listen`, `talk` |
| Dispatcher | `listen`, `talk`, `channel` |

A dispatcher who is limited to one talkgroup can change the channels of the radios in it. In release 0.1.0 this did not work: such a dispatcher could not change any channel.

**Change access** can also leave an existing user with no talkgroups.

A cluster manager can change these rights later, their own included. Management rights cannot be changed, only given to the founder.

All checks happen on the control node. The page hides what a user may not do, but that is only for convenience.

### Protection of the web pages

- Requests that change something are refused if they come from another web site, and so is the live connection.
- A strict content security policy allows only the page's own scripts, and no other site can put the page in a frame.
- Location and camera are switched off for the page. The microphone is allowed.
- Browsers are told to use only HTTPS with this address for a year.
- Request bodies are limited to 64 KB and must arrive within 10 seconds.
- One network can have 200 connections to the web port and 200 to the radio node port. Each port takes 2,000 in all. Above that, only networks that a signed-in user or an accepted radio node has used can connect. Trusted reverse proxies are not limited.
- Fields that the control node does not know are refused.
- `X-Forwarded-For` is believed only from the networks in `LFM_TRUSTED_PROXIES`.

## Several control nodes

A cluster can have several control nodes. **One of them is the main one, and only it changes the configuration.** The others copy its change log and carry traffic. If the connection between them breaks, each side goes on by itself with the users and radios that it can reach.

| | Main control node | The others |
| --- | --- | --- |
| Sign-in, listening, talking, changing channel | Yes | Yes |
| Radio nodes connect | Yes | Yes |
| Users, rights, talkgroups, radios and passkeys | Can be changed | Can be seen |
| Disabling a user | Yes, everywhere | Yes, on that control node at once, and everywhere when the main one hears of it. Cluster managers cannot be disabled this way |
| Ending a sign-in | Yes, everywhere | Yes, everywhere |

### Adding a control node

1. A cluster manager with a passkey makes a join code under **Management**, **Control nodes**. The code is `lfmj1.` followed by the main control node's address, the SHA-256 of its CA certificate, a token and the end time. It works for 1 hour and for one control node.
2. The code is pasted on the setup page of the new control node. It connects to the main one at `/v1/cluster/join`, checks the CA hash before it sends the token, and proves that it has the key of its own CA.
3. Both pages show the fingerprint of the new control node's CA: 5 groups of 4 letters and digits. The manager compares them.
4. The manager approves with the passkey. Its signature covers the new control node's name, CA and addresses, so nobody can change them later, and neither can anyone who has only the manager's open page.
5. The new control node gets the whole change log and checks every signature in it. Then it opens its ports.

The new control node needs a name of its own (`LFM_NAME`), its own `LFM_DOMAINS`, and an address in `LFM_NODE_HOST` that other control nodes and all radio nodes can reach. **These cannot be changed afterwards.** A control node that has moved to another address must be removed, and joined again with an empty data folder and a new name.

**It gets everything in the change log**, also password hashes and the keys of the authenticator apps. Protect every control node as well as the first one.

### The link between control nodes

Each of the others keeps one WebSocket open to the main one, at `/v1/cluster/link` on the port for radio nodes (TCP 8444). Both ends show a certificate from their own CA, and TLS 1.3 encrypts everything. After a takeover the direction changes, so **TCP 8444 must be open to every control node**. The link carries:

- the new entries of the change log
- who has the floor in each talkgroup, every 200 ms, with a number that the other side must repeat
- the speech, as the same Opus packets that came from the talker
- which terminals, radios and radio nodes are connected, and requests to change a channel
- ended sign-ins and blocked users

**The receiving control node checks everything again from its own copy of the configuration:** that the user exists, may talk in that talkgroup and has its network type, or that the radio belongs to it. A control node cannot say that its message is allowed.

**Who talks.** The main control node decides. On another one, a talker starts at once without waiting for it, and is stopped if the main one answers that somebody else has the floor. The loser of such a tie is cut after about the time that a message takes there and back.

**When the link breaks or freezes**, a turn that came over it ends on the other side when the newest message is older than 0.8 seconds. The radios there release PTT. After 5 seconds of silence the link is closed, and it is tried again every 1 to 10 seconds. The links go through TCP, so lost packets between the control nodes delay the speech.

A radio is always keyed by the control node that its radio node is connected to, and by no other. **During a break, only users on the same side as the radio node hear the radio and talk through it.**

### If the main control node is lost

Traffic goes on without it, but nothing can be changed. When it is gone for good, or for longer than you can wait, a cluster manager signs in with a passkey on another control node and chooses **Make this the main control node**. Two parts of the recovery key are needed. The browser joins them and signs the takeover, and the key itself is not sent.

- The change gets a higher number (term) than any takeover before it. Every control node checks the signature by itself.
- The new main one tells the others at `/v1/cluster/takeover`, and tries again every 30 seconds until they follow.
- **If the old one comes back, it follows the new one.** Changes that were made only on it are lost, and its audit log tells how many there were.
- If an old backup is put back on the main control node, it gets the newer changes back from another one.

A control node that has been removed closes its connections when it hears of it, and the others refuse it. Until then it may still serve people who connect to it.

### How pages and phones move

The state that the web page and the app get has the list of all control nodes. It comes over the connection that they are signed in on, so it is as trustworthy as that control node. They use one control node at a time.

1. While there are several control nodes, the client also gets a pass, a new one every 10 minutes. The control node signs it. It names the user and the sign-in, and works for 24 hours.
2. After two failures in a row, the client goes on to the next one on the list, and starts from the beginning after the last.
3. It sends the pass to `POST /api/pass` there. That control node checks the signature, that the sign-in has not been ended, and that the user may still sign in with the same password. The answer is a ticket for one connection, which works for 30 seconds.

- **A turn never moves.** It ends when the connection does, and the user must press again.
- **The page** stays open, but management is hidden while it uses another control node. It goes back only when it is loaded again, or when the other one fails. When a control node is added, an open page asks to be reloaded, because the browser allows it to connect only to the control nodes that it knew when it was opened.
- **A page that is opened while its control node is down** cannot come from there. A service worker shows a page with links to the others. It works only in a browser that has used the page before.
- **The app** keeps the list and the pass with the sign-in, encrypted. It starts from the control node where the user signed in. Only that one can end the sign-in: if the others refuse an old pass, the app says so and keeps trying the first one.

### How radio nodes move

The control node sends the list to every radio node, which saves it in `node.json`. After two failures in a row, the node goes on to the next one with all its radios together. It releases PTT first, so a radio never has two control nodes that tell it what to transmit. It stays on the new one until that fails too. A radio node on an ESP32-S3 does not move yet.

### Updating a cluster

Update the other control nodes first and the main one last. A control node that does not know a new kind of change stops copying and says so on its management page. Until it is updated, it has no connection to the others, and works as [in a break](#the-link-between-control-nodes).

## The live connection

A browser or phone opens a WebSocket at `/ws` after signing in. It carries JSON messages. Audio goes beside it over WebRTC. The full message list is in [the client interface](../client-interface.md).

1. The control node sends the user's complete state: the control node's name and version, talkgroups, radios, terminals and who is talking.
2. It sends a WebRTC offer with one audio section for the microphone and one for each talkgroup that the user may hear.
3. The client answers. The audio connection is then made directly to UDP port 8443, with no STUN or TURN server.
4. From then on, the control node sends a tick every 200 ms, and a new state whenever something changes.

Either side gives up after 5 seconds without a message. The client then connects again by itself.

**Changed access means a new connection.** The audio sections are fixed when the connection starts. If the talkgroups that a user may hear or talk in change, or the user's RHA68 handle or callsign, the control node closes the connection and the client comes back a second or two later. If the user has lost a talkgroup or the right to talk in one, this happens at once. Otherwise the control node waits until nobody is talking in any of the user's talkgroups. In release 0.1.0 it did not wait, so adding a talkgroup could cut a turn.

**A deleted talkgroup** ends its turn first, so that nobody goes on talking into it. Then its users connect again without it. A new name shows at once and does not cut a turn.

**No talking until the user chooses again.** A user who loses the talkgroup they were connected to goes on hearing the others, but the page and the app switch the talk button off until the user chooses a talkgroup. Otherwise the next press would go to people the user did not choose. The page does this also when the user loses only the right to talk there, or one of several connected talkgroups. It is remembered over a reload or a restart of the app. The control node cannot check this, so every client must do it. Up to release 0.14.0, both connected the first remaining talkgroup by themselves.

**Terminals.** Each connection is one dispatcher terminal in the talkgroup panels. The location or role is text that the user types. It is cut to 40 characters, kept only in memory and never written to the logs. LFMconnect does not read a device's position.

## Talking

![What happens when a user talks through a radio](images/talking.png)

*One turn, from pressing the button to releasing PTT.*

### Who gets the floor

Each talkgroup has one floor, and its holder is the only one heard. Users have priority over radios and the parrot.

| Who has the floor | A user presses | A radio receives a call |
| --- | --- | --- |
| Nobody | Gets the floor | Gets the floor |
| A user | Refused: someone else is talking | Not heard until the floor is free |
| A radio | Takes over at once | Not heard until the floor is free |
| The parrot | Takes over at once | Not heard until the floor is free |

- A user takes the floor with a request. A radio takes it by sending audio, because it sends only while its squelch is open.
- Audio goes to every other member, never back to the talker. Every other radio in the talkgroup transmits it.
- When a user takes over from a radio, the radio starts to transmit although someone may still be calling on its channel.
- The same user on two devices counts as two members.

### Talking to several talkgroups

A dispatcher can connect several talkgroups on the page and talk to all of them with one press, also when their network types differ. This needs the right to talk in each of them, and no other right. It came with release 0.1.3. The Android app talks to one talkgroup at a time.

- **It is not a cross-connect.** The control node copies the dispatcher's microphone to each chosen talkgroup. Audio that comes in from a talkgroup still goes only to the members of that talkgroup. The dispatcher hears them all, but they do not hear each other.
- **Each talkgroup has a turn of its own**, with its own number, heartbeat check and time limits. If one is busy, the call goes to the others, and the page shows which one does not get it. A busy one does not join later, even if it becomes free. If one turn is cut, the others go on.
- **The page plays nothing while the user talks to several talkgroups**, so that the microphone cannot carry sound from the speaker into another network. When the user talks to only one, the others can still be heard. The control node cannot check this silence, so every client must keep it.
- **After a reload** only one talkgroup is connected, so that nobody talks to several by mistake.

### The talk time limit

A stuck button or a forgotten microphone must not block a channel, so every call has a time limit. The control node enforces it, whatever the page or the app does.

- **Where it is set.** Each talkgroup has a limit, 1 minute unless a cluster manager changes it. A radio node manager can give a radio a limit of its own. The page offers 15 seconds to 3 minutes.
- **The smallest one wins:** the talkgroup's, those of all its radios, and the time-out timers of the radio nodes connected now. A call to several talkgroups gets the smallest limit of them all, also when one of them is busy, so that the whole call ends at once.
- **A user's turn** ends at the limit. A changed limit counts from the next turn. The page and the app show the time left and beep 10 seconds before the end, or at a third of a limit shorter than 30 seconds.
- **A radio that receives** without a pause for longer than the limit is muted: neither the dispatchers nor the other radios get its audio, and the talkgroup is free for others. The panel shows "Radio (name) PTT timeout" until the radio's channel clears, which means 0.3 seconds without audio from it. The time counts from when the radio began to receive, also while someone else has the floor. The muting is done in the control node, so the radio node still sends the audio.
- **The radio node gets the radio's own limit too**, and its time-out timer then stops the transmitter 2 seconds after it at the latest. The limit can make that timer shorter, never longer. Changing it starts the radio again, which ends a transmission.

### The parrot

A TEST talkgroup can have one parrot, which is part of the control node (`internal/control/parrot.go`). It keeps the packets of the latest call in memory, waits half a second after the call ends, and sends them to every member as a turn of its own. Then it forgets them. Nothing is written to the disk. It appears as `Parrot` among the dispatcher terminals.

- It never interrupts anyone. Radios cannot interrupt it, because a radio may hear the parrot on the air. Users can.
- If someone takes over or starts to talk before the answer, the old call is dropped.
- Calls shorter than 0.3 seconds are ignored, and only the first 30 seconds of a long one are repeated.
- It never answers itself. To keep two parrots from answering each other over the air, it ignores a radio that starts within 1 second after it talked. After 5 radio calls in a row it stops answering radios, until a user talks or 10 minutes have passed since the last answered one.
- Every radio in the talkgroup transmits what the parrot says. That is why it is allowed only in TEST talkgroups.

### Heartbeats

Nothing transmits because of a single "on" message. Transmission continues only while fresh heartbeats arrive, on both halves of the way.

- **Browser or phone to control node.** The control node sends a numbered tick every 200 ms, and the client sends it back at once. A request to talk must also carry a tick. Ticks older than 0.8 seconds do not count. If no fresh one comes back for 0.7 seconds, the turn ends.
- **Control node to radio node.** Here the radio node makes the ticks. Every beat from the control node repeats the newest tick and names the spurt to transmit. The radio node keys only for a tick that it sent less than 0.8 seconds ago.

The end that must be protected makes the ticks and measures their age with its own clock. The clocks need not agree, and delayed or recorded traffic cannot key a radio. A release always counts, however old it is.

### What ends a transmission

| What happens | What ends the turn | How soon |
| --- | --- | --- |
| The user releases the button | The client sends a release after a 120 ms tail | At once after the tail |
| The browser or phone stops, or its connection is lost | The control node misses the heartbeats | About 0.7 s after the last one |
| The screen of the phone app freezes | The app's core misses the button's confirmation | 1 s |
| The page is hidden, or loses focus while the button is held | The page releases | After the tail |
| The control node stops, or its link to the radio node is lost | The radio node misses fresh beats | At most about 0.8 s |
| The radio node loses its connection and notices it | The radio node releases PTT | At once |
| The interface card stops delivering audio | The radio node releases PTT, if the card still obeys | 0.8 s |
| The interface card is unplugged | The card loses its power. An unpowered RIM-Lite still pulls a radio's PTT line down part of the way, so [its cable](../first-radio-test.md) needs a diode. The radio node keeps that turn off the air even if the card returns | At once |
| A user talks for too long | The control node | [The talk time limit](#the-talk-time-limit), 1 minute unless changed |
| A radio receives for too long | The control node mutes it until its channel clears | The same limit |
| A radio transmits for too long | The radio node's time-out timer | 2 minutes, unless changed |
| A radio transmits for too much of the time | The radio node | 20 minutes, less the time that it was off the air |
| The radio's signal disappears | The control node hears no audio from it | 0.3 s |
| The user is disabled, loses the right to talk, or the sign-in is ended | The control node closes the connection | At once |

When the radio node's timer cuts a turn, the turn ends for the whole talkgroup.

The time-out timer protects the transmitter from overheating, so it keeps running if one talker follows another without PTT being released between them. After a cut, the same spurt can never key the radio again, also when the radio's settings change.

A faulty control node, or one that is taken over, could still begin a new spurt after each cut. So, since release 0.13.0, the radio node also counts all the time on the air. Each minute off the air takes one minute away again, down to zero, and ordinary traffic never gets near the limit. When the count reaches 20 minutes, the node cuts the transmission and does not key the radio until the count is back at 19 minutes. For that time nobody can talk through the radio, but it still receives.

A radio whose own call was cut must be quiet for 0.3 seconds before it can take the floor again. Otherwise a stuck squelch would key the other radios again at once.

**When the radio node's program itself fails.** A USB interface card keeps its PTT output as it was when the program stops, so something outside the program must release it:

| What fails | What releases PTT | How soon, measured in a virtual machine |
| --- | --- | --- |
| The program crashes or is killed | systemd runs `lfm-node -release` (`ExecStopPost`) | About 0.1 s |
| The whole program hangs | The program no longer reports to systemd, which kills it and then releases PTT (`WatchdogSec`) | About 5 s |
| Only the card hangs, so that PTT cannot be released | The program notices it after 2 s and stops reporting on purpose. Then the same happens | 6 to 7 s. Calculated from the code, not measured |
| The whole computer hangs | The hardware watchdog restarts the computer, if it has one | Up to about 30 s and the restart |
| Any of these, with a card that has its own missing pulse detector | The card itself | About 1.1 s for the RIM-Lite V2, calculated from its drawing. Not measured yet |

The last row is the one to rely on at a real site, because it needs no software. The RIM-Lite has such a detector, which watches the chip's USB traffic light. A solder bridge on the card, SJ1, turns it off when closed. We have not seen it work yet, so test it before you leave a radio unattended: see [First test with a real radio](../first-radio-test.md).

### Network types stay apart

A talkgroup has one network type for good. It is checked in four places: when a radio is added, when rights are checked, when a member joins the hub, and again for every audio packet to every member.

## The audio path

All audio is Opus at 48 kHz in packets of 20 ms. The control node never decodes it. It only passes packets on, so it uses little processor time and adds no loss of quality.

| Step | From a browser to a radio | From a radio to a browser |
| --- | --- | --- |
| 1 | The browser's echo cancelling, noise reduction and automatic level | The radio driver gives 20 ms frames |
| 2 | The user's microphone level | The radio node drops them while the squelch is closed |
| 3 | The browser encodes Opus | The radio node encodes Opus, mono, 32 kbit/s, tuned for voice |
| 4 | WebRTC to the control node | UDP to the control node, or WebSocket |
| 5 | The hub copies the packet to each member | The hub copies the packet to each member |
| 6 | UDP to the radio node, or WebSocket | WebRTC to the browser |
| 7 | The radio node decodes it and hands it to the driver | The browser evens out the timing, decodes and plays |

- **Encryption.** Browser and phone audio uses SRTP with keys agreed over DTLS. Radio node audio over UDP is encrypted with ChaCha20-Poly1305, and over the WebSocket it travels inside TLS. The control node itself handles the audio unencrypted, so it must be trusted.
- **Bandwidth.** A call needs about 60 kbit/s, see [Network traffic](#network-traffic).
- **Pauses.** The control node, radio nodes and the app send audio only while someone talks. The web page sends silence in between, and the control node throws it away. The control node lets the packets' clock run on through silence, so that a browser does not take the pause for network delay.
- **Lost packets on the radio side.** Each UDP packet to or from a radio node also carries a copy of the speech from 40 ms before. A single lost packet, or two in a row, is therefore replaced. The receiving end waits up to 45 ms for the copy, and only when something is missing. What is lost for good is covered up by the Opus decoder, at most 3 packets in a row.
- **Timing on the radio side.** The interface card's driver evens out the timing only at the start of a transmission and after a gap. The control node keeps at most 50 packets (1 second) waiting for a slow node and drops the rest.

## Network traffic

A call needs about 60 kbit/s in one direction. That is little for any modern connection. How steady the connection is matters more than how fast it is.

### How much each connection carries

The figures count whole IP packets, with TLS, TCP and UDP included. They were measured with release 0.4.0, except the row for a radio node over UDP, which is newer. The speech was synthetic. *Down* is from the control node, and *up* is towards it.

| Connection | Idle, down / up | While the user or radio hears a call | While the user or radio talks |
| --- | --- | --- | --- |
| Radio node with 1 radio, over UDP | 5 / 6 kbit/s | 102 / 13 kbit/s | 5 / 95 kbit/s |
| Radio node with 1 radio, without UDP | 7 / 8 kbit/s | 71 / 17 kbit/s | 15 / 73 kbit/s |
| Radio node with 4 radios, without UDP | 27 / 27 kbit/s | 91 / 35 kbit/s | 35 / 92 kbit/s |
| Android app, 1 talkgroup | 7 / 5 kbit/s | 62 / 5 kbit/s | 8 / 60 kbit/s |
| Web page, 1 talkgroup | 13 / 45 kbit/s | 68 / 45 kbit/s | 14 / 61 kbit/s |

For a radio node, the middle column is a radio that transmits, and the last one a radio that receives.

- **Where it comes from.** Opus takes 32 kbit/s. The rest is the packing of 50 small packets a second. When nobody talks, what remains is mostly the heartbeats, five a second in each direction for every radio and every client.
- **The web page sends all the time.** Its microphone track is silent while nobody talks, but the browser still sends about 40 kbit/s of silence. The app sends no audio while it is quiet.
- **The copies that replace lost speech** add about 30 kbit/s to a call to or from a radio node over UDP.
- **Several calls at once.** Each talkgroup where someone talks adds one stream of about 55 kbit/s to a listener. Each further radio on a node adds about 6 kbit/s in both directions. Nine more talkgroups added 6 kbit/s to the app's upload.
- **The control node** carries the sum of all connections. It sends one stream to every listener: with 20 listeners, one call is a little over 1 Mbit/s of upload.
- **Starting the page** loads about 0.13 MB from the control node.
- **An update of a radio node** is the largest transfer: 188 MB for a PC and 96 MB for a Raspberry Pi in release 0.4.0. At 500 kB/s, or 4 Mbit/s, it takes about 6 or 3 minutes at the least. One node downloads at a time. The download does not wait for a quiet moment, so it can disturb a call on a slow connection.

Data for a month of 30 days, calculated from the measurements, both directions together:

| Connection | Idle for a month | Each hour of calls adds |
| --- | --- | --- |
| Radio node with 1 radio, over UDP | 3 to 4 GB | 0.05 GB |
| Radio node with 1 radio, without UDP | 5 GB | 0.03 GB |
| Android app | 4 GB | 0.03 GB |
| Web page, open all the time | 19 GB | 0.03 GB or less |

### Over a satellite connection such as Starlink

**In short:** Starlink has far more speed than needed. Listening works well, and talking from the app mostly works. A radio node works well when its audio uses UDP: calls are not cut, and the transmitter stays on. This has been tested on a simulated connection only, never on a real Starlink. Try it there before you make it the only connection of an important radio node.

**What is published about Starlink**

| Property | Published value | What it means here |
| --- | --- | --- |
| Delay, there and back | Median 45 ms among the users of one program [1]. From Oulu, 85 ms to Helsinki and 55 ms to Frankfurt, against 15 and 33 ms on a fixed network, in 2024 [2] | Well within the limits, which are 700 to 800 ms |
| Lost packets | About 1.4 %, mostly when the dish changes satellite [3] | The main problem, see the test |
| Changes of satellite | The network is rearranged every 15 seconds [4]. A change can add 80 to 100 ms for a moment [3] | The main problem, see the test |
| Upload | Median above 19.9 Mbit/s in Oulu in 2024 [2] | More than 200 times what one call needs |
| Address | Shared with others (CGNAT). Nothing can connect in from outside. Business plans can have a public address [5] | Radio nodes, pages and phones only connect out, so they need nothing. **A control node cannot be behind it** without a public address |

**What the test showed.** A program between the control node and the other end delayed and dropped packets. Each case had four or six calls of 50 seconds in each direction. The delay was about 48 ms there and back, and for half a second in every 15 it was 90 ms longer in each direction. The published figures do not tell how the losses are spread over time, so the test had two kinds of the same size, a little over 1 % in all:

| | Losses spread evenly | Losses mostly at the changes of satellite |
| --- | --- | --- |
| App, listening | No interruptions | No interruptions |
| App, talking | 4 of 4 calls went through | 5 of 6 calls went through, and 1 was cut |
| Radio node without UDP, transmitting | PTT dropped once in 4 calls | PTT dropped 16 times in 6 calls, for 0.13 seconds at most |
| Radio node without UDP, speech missing on the air | About 0.5 % | About 2 % |
| Radio node without UDP, receiving | 1 of 4 calls broke in two | 5 of 6 calls broke into pieces |

On a connection with the same delay and no losses, nothing of this happened to the radio node. With a longer delay (92 ms) and 1 % lost evenly, 1 of 4 calls from the app was cut, and the radio node's PTT did not drop. On a much worse connection (110 ms, 4 % lost), listening in the app still worked, but only 3 of 4 calls from the app started and all of those were cut, and the radio node's PTT dropped 37 times in 6 calls. The web page was not part of the test. Its audio uses UDP and its heartbeats TCP, as in the app.

**The radio node over UDP** was tested later on the same kinds of connection, behind a Linux router with NAT. Each case had calls of 50 seconds in each direction:

| Connection | Transmitting: times PTT dropped | Short pauses in the transmitted speech, for each call | Receiving: calls that broke in pieces |
| --- | --- | --- | --- |
| No losses | 0 in 3 calls | None | 0 of 3 |
| Losses spread evenly | 0 in 3 calls | About 0.1 s in all | 0 of 3 |
| Losses mostly at the changes of satellite | 0 in 6 calls | About 0.2 s in all | 0 of 6 |
| The same, and the router changes the node's port every 10 seconds | 0 in 3 calls | About 0.2 s in all | 0 of 3 |
| Much worse, 110 ms and 4 % lost | 1 in 3 calls | About 0.2 s in all | 0 of 3 |

The older version, tested again beside it, dropped PTT 4 times in 3 calls at the changes of satellite, had 0.5 to 1 second of pauses in each call, and all 3 received calls broke. The pauses that remain over UDP come from the longer delay at a change of satellite, not from lost packets.

**Why UDP matters.** When a packet is lost, TCP holds back all later ones until it has been sent again, heartbeats and speech alike. If the heartbeats are late by more than 0.8 seconds, the safety rule releases PTT, and the next one keys the radio again. Over UDP only the lost packet is missing, and the copy in a later one replaces it. The app's audio uses UDP, but its heartbeats use TCP, so a long enough delay cuts its call. The limits are part of the protection against a transmitter that stays on, so making them longer is not the right cure.

**When the connection stops for a moment** in the middle of a call (each case tried once or twice, with a delay of about 48 ms, and the radio node over UDP):

| Interruption | Radio node | App |
| --- | --- | --- |
| 0.3 s | PTT stays on when transmitting. A received call breaks in two | Listening goes on. A call from the app is cut |
| 0.6 s | PTT stays on when transmitting. A received call breaks in two | The turn ends after about 0.5 s. The user must press again |
| 1 to 3 s | PTT is released after about 0.7 s and comes back within 0.4 s of the connection. A received call goes on within 0.5 s | The same as after 0.6 s |
| 6 s or more | The connection is closed and made again. This took 1 to 1.5 s after a 6-second interruption, and can take 15 s or more after a long one | The connection is closed and made again. It took about 1 s, but 17 s or more after a 40-second interruption, because the app waits longer between tries |

In every case with an interruption of 1 s or more, the transmitter was released, as it should be.

**What would still help:** heartbeats over WebRTC for the page and the app. That does not exist yet.

Sources, read on 22 December 2026:

1. Speedify, [Starlink updates December 2026](https://speedify.com/blog/satellite-internet/starlink-december-2026/). A maker of connection software, from its own users.
2. VTT, the National Defence University and the University of Oulu, [Starlink in Northern Europe](https://arxiv.org/html/2502.15552v1). Measured in May and June 2024.
3. APNIC Labs, [Starlink presentation at LACNIC, May 2025](https://labs.apnic.net/presentations/store/2025-05-07-starlink-lacnic.pdf).
4. Fries and others, [Looking at Stars, IMC 2026](https://www.nitindermohan.com/documents/2026/pubs/imc26-looking-stars.pdf).
5. NATChecker, [Starlink port forwarding](https://natchecker.com/blog/starlink-port-forwarding), which refers to Starlink's own support pages.

## Inside the radio node

### Enrolment

![How a new radio node joins](images/enrolment.png)

*A radio node joins with a code that works once.*

The enrolment code is `lfm1.` followed by base64url text. It holds JSON with the control node's address (`a`), the SHA-256 of the cluster's CA certificate (`c`), the node's ID (`r`), a token of 32 random bytes (`t`) and the end time (`e`). It is secret until it has been used.

- The node checks the CA hash **before** it sends the token, so the code cannot be given to an impostor.
- The private key is made on the node and never leaves it.
- The control node remembers the hash of the node's public key. That, not only the certificate, decides whether a node is accepted.
- **Replace node** makes a new code and removes the old key hash. The old node is disconnected at once and its certificate is useless.
- The address in the code comes from `LFM_NODE_HOST` and is saved on the node. If you change the setting later, existing nodes still use the old address and must be enrolled again.
- A node enrolled on one control node is accepted by all of them, because each checks the hash of its key.

### Files

| File | Contents |
| --- | --- |
| `/var/lib/lfmconnect/node.json` | Address, node ID, private key, certificate, the cluster's CA, and the addresses and CAs of all control nodes |
| `/var/lib/lfmconnect/cards-in-use.json` | The interface cards that may be keyed. Read by `lfm-node -release` and at the start |
| `/var/lib/lfmconnect/channels.json` | The channel last chosen for each radio, by its ID |
| `/etc/lfmconnect/node.env` | Settings |
| `/etc/lfmconnect/enrol.txt` | A new enrolment code. Moved and deleted when the service starts |
| `/boot/firmware/lfmconnect-enrol.txt` | The same, for a Raspberry Pi memory card prepared on another computer |

### The links to the control node

All connections are made by the node. It opens one WebSocket at `/v1/setup`, and one at `/v1/node?radio=ID` for each of its radios, all with its certificate. The control node accepts only radios that belong to that node. Without `radio`, the radio has the same ID as the node. That is how nodes up to release 0.2.0 connect, and they still work.

**The setup link** carries the list of radios from the control node, with each one's card and settings. The list always replaces the whole earlier list: a radio that is missing from it stops, and a radio whose settings changed starts again. PTT is released first. If the control node is lost, the radios keep their settings but cannot transmit. In the other direction go the node's version and model, its cards and the readings of each radio, every 2 seconds, or 5 times a second while a manager looks at them. The node also sends a report when a manager asks for one. The settings are not saved on the node.

**The radio links** carry speech and transmission. Each has a WebSocket and, beside it, a [UDP path](#speech-and-heartbeats-over-udp). If a connection fails, the node tries again after about 1 second, then doubles the wait up to 15 seconds. The wait is varied at random, so that many nodes do not return at the same moment.

| From the radio node | Meaning |
| --- | --- |
| `hello` | Version and what the radio interface can do. Sent first |
| `tick` | A numbered tick, every 200 ms |
| `status` | Receiving, transmitting, interface present, channel. Sent on every change and every second |
| `timeout` | The spurt that the time-out timer cut |

| From the control node | Meaning |
| --- | --- |
| `beat` | The newest tick, and the spurt to transmit (0 to release) |
| `setChannel` | The channel to change to |
| `media` | The UDP port, an ID and two keys. Sent once, to a node whose `hello` says that it can use UDP |

The radio node plays audio only if it belongs to the spurt that it is transmitting.

A channel change is refused while the radio transmits, both by the control node and by the radio node. The page shows the new channel only when the radio node reports it.

#### Speech and heartbeats over UDP

TCP holds back everything after a lost packet until that packet has been sent again. For speech and heartbeats this is worse than the loss itself, so they use UDP whenever it works. The code is in `internal/link/udp.go`, `internal/node/media.go` and `internal/control/media.go`.

- **Port.** Radio nodes share UDP port 8443 with browsers and phones, so a firewall needs no new opening. The first byte of each packet is 12, which WebRTC never uses, and tells them apart. The node sends to the same IP address as its WebSocket goes to.
- **Keys.** The control node makes two random keys for each connection, one for each direction, and sends them over the WebSocket. There, TLS has already shown both ends who the other one is. Every packet is encrypted and signed with ChaCha20-Poly1305 and has a counter. False, changed and repeated packets are thrown away.
- **Contents.** Packets from the control node all carry the newest tick, the spurt to transmit and a number, so **every packet of speech is also a beat**. While a radio transmits, the node sends a tick every 100 ms. PTT therefore drops only if nothing gets through for about 0.8 seconds. The keyer's rules are the same as before.
- **Order.** Beats still come over the WebSocket too, and can be overtaken. Each beat has a number, and the keyer ignores one that is older than the newest it has seen. A late "release" from before a turn can therefore not interrupt it.
- **Fallback.** Each packet tells whether its sender hears the other end. If nothing has come for 1 second in either direction, speech goes over the WebSocket, and returns to UDP as soon as that works again. While UDP does not work, the node tries it twice a second, and from a new port every 10 seconds. The management page then shows **Connected without UDP**.
- **The WebSocket stays open.** It carries everything else, and heartbeats too: one a second while UDP works and nobody talks, otherwise five. If it is lost, the UDP path ends and PTT is released. While UDP works, the WebSocket may be silent for 15 seconds instead of 5, because TCP needs more time to come back after an interruption.
- **Older versions.** Nodes and control nodes up to release 0.7.2 have no UDP path and use only the WebSocket. There, audio is 8 bytes of spurt number and then the Opus packet.

#### Behind NAT

A radio node can be behind a home router, a mobile connection or a provider's shared address (CGNAT). Nothing has to be set up there, and no port forwarded.

- **The node starts everything.** It sends the first UDP packet, which opens the way back through the router. The control node answers to the address that the packet came from. It does not use an address that the node tells.
- **The way stays open,** because packets go in both directions at least twice a second also when nobody talks. Routers usually close a way only after 30 seconds or more of silence.
- **The address may change** in the middle of a call. The control node follows the newest genuine packet, and the log says `a radio node's UDP address changed`.
- **If a network blocks UDP,** everything goes over TCP port 8444 as in older releases.
- **The control node** is the one that others connect to. It needs a public address, or forwarded ports and `LFM_PUBLIC_IP`.

### Radio details and channels

A radio node manager writes down what each radio is and how it has been programmed: **Details** on the management page. `internal/radio/details.go` holds the fields, the checks and the choices.

| Belongs to | Details |
| --- | --- |
| The radio | Type, how it can change channel (by hand, channel lines or data commands), and the channel it is on now if the card cannot tell |
| Each channel, up to 128 | Number, official name, tactical name, receive and transmit frequency, receive and transmit CTCSS tone, modulation, transmit power |

- **Nothing here programs the radio.** The control node keeps the details and does not send them to the radio node. Changing them does not restart or disconnect the radio.
- **They never decide where audio goes.** Only the talkgroup and its network type do. Two radios with the same frequency are not connected to each other.
- **Names.** The official name, such as RHA CH12, is the same wherever the channel is used. The tactical name, such as SAR OPS 1, is optional and belongs to one radio, so the same channel can have different tactical names on different radio nodes. The page shows both: SAR OPS 1 (RHA CH12).
- **Which channel is in use.** If the card can choose between several channels, it is the one that the radio node reports. Otherwise it is the one that the manager has set under **The radio is now on channel**. If somebody turns the knob on the radio, the page does not notice.
- **A channel only for listening** has no transmit frequency. While the radio is on it, the control node sends beats without a spurt, so the radio node does not key the radio. Test transmissions are refused. The same holds while a radio with several channels has not yet reported which one it is on. This relies on the details being right.
- **Changing channel.** Once a radio has a channel list, a channel that is not in it is refused. Without a list, any channel of the card can be chosen, as before.
- **RHA68 channels** can be added from a list of 26, taken from Traficom regulation 15 AW/2026 M, section 11.3. It is offered only for radios of the network type RHA68. The regulation limits the radiated power (ERP), which depends on the antenna too, so the page leaves the transmit power empty.

Dispatchers see the number, both names and the frequencies of the channel in use, but not its tones, modulation or power.

### The keyer

The keyer (`internal/node/keyer.go`) is the only code that keys the transmitter, and no message, setting or driver can override its four rules: transmit only while fresh beats arrive, only while the interface card delivers audio, never longer than the time-out timer allows, and no more than 20 minutes in all, as [told above](#what-ends-a-transmission). Each radio has its own keyer. It checks the rules every 20 ms. When it should not be transmitting but the PTT line is on, it releases it again.

A radio that cannot receive while it transmits also has its squelch ignored for 150 ms after PTT is released, because the squelch may open for a moment when the radio changes over.

### Several radios on one node

`internal/node/manager.go` runs the radios that the control node lists. Each radio has its own card, connection, keyer and time-out timer, so a card that fails or is missing does not disturb the others. New settings start the radio again with a new keyer, but the manager keeps the count of its time on the air, and the spurt that was cut, for each card. The exception is a card that hangs while its radio may be on the air. Then the whole program is stopped, which releases PTT on every card, and it starts again after 5 seconds.

Two radios can never share a card. The control node refuses it, and so does the node. If the node cannot write `cards-in-use.json`, it starts no new radio.

### Interface cards

The radio interface has three layers, so that a new card needs as little new code as possible:

| Layer | Job | Where |
| --- | --- | --- |
| Common layer | Safety rules, squelch, sound, levels shown, reconnecting, report. The same for every card | `internal/node` |
| Driver | One family of cards: finds them, carries sound, sets PTT, reads the squelch. Offers `Port` | `internal/radio/cmedia` for the C-Media chips, `internal/radio/sim.go` |
| Profile | One model of card: which driver, and which line does what | `internal/radio/settings.go` |

| Profile | Card | State |
| --- | --- | --- |
| `rim-lite` | Repeater Builder RIM-Lite, V2 | Tested only against a simulated USB card |
| `rim-maxtrac` | Repeater Builder RIM-Maxtrac, drawn as RIM-Max v2. It can [change channel](#changing-channel-with-the-rim-maxtrac) | Tested only against a simulated USB card |
| `cm119-allstar` | Other cards with a C-Media CM108 or CM119 chip and the usual AllStarLink wiring | Tested only against a simulated USB card |
| `simulated` | A radio made of software, with 7 channels. It can make calls by itself and play back what was transmitted | For tests |

**Finding a card.** The node looks for C-Media's USB vendor number, `0d8c`. A card with a serial number of its own is known by it, and can be moved to another USB port. Other cards, and cards that share a serial number, are known by their USB port. Move such a card to another port and the radio reports a missing card until a manager chooses it again. A missing or lost card is looked for every second, and the radio works again when it returns.

**The C-Media driver** talks to Linux's own sound and HID drivers directly, without a sound library. It uses 48 kHz sound in frames of 20 ms.

- **PTT** is the chip's output GPIO 3, on when high. It is released when a card is opened and when it is closed.
- **Squelch (COS)** is the chip's volume-down input and tone (CTCSS) its volume-up input. The driver reads them every 40 ms. Usually a low line means that the radio receives. A setting turns that around for the squelch. The tone input is read but not used yet.
- **Received sound** comes from the microphone input. **Transmitted sound** leaves on the left channel, and the right one stays silent. The card's own path from microphone to loudspeaker is muted.
- **The loudspeaker stream runs all the time**, with silence between transmissions. If the program hangs, Linux stops the stream within 0.1 seconds. The USB traffic then ends, which is what the RIM-Lite's missing pulse detector waits for.
- **At the start of a transmission** the driver collects 3 frames before it plays them, so that small network delays are not heard. The sound leaves the card 130 to 140 ms after PTT. At the end, sound that is still waiting is dropped, because PTT is already released.

- **The channel**, on a card with channel lines, is set with more of the chip's outputs. The profile lists the outputs for each channel. The radio cannot change channel while it transmits, and it cannot be keyed for 0.3 seconds after a change, so that it does not transmit on the wrong channel. If the card refuses a change, the driver opens the card again and sets the earlier channel.

**The channel is kept.** The node writes each radio's channel in `channels.json`. The radio returns to it when the card returns, when its settings change and when the node starts again. A radio that has never changed channel starts on channel 1. The radio does not tell which channel it is on, so the pages show the channel that was asked for.

**Levels.** The receive and transmit level, 0 to 100 %, set the card's own volume controls. A new radio starts at 50 % and 10 %. The management page shows the received sound, whether the squelch is open or not. A **test transmission** is a 1 kHz tone at half of full scale for 5 seconds. It uses the same heartbeats and keyer as speech, is refused while the radio is in use, ends if somebody talks, and is written in the audit log.

**Report.** **Save a report** on the management page gives a text file about the node, its cards and the latest events. It has no names, addresses, serial numbers or keys, so it can be sent to somebody who helps.

### Changing channel with the RIM-Maxtrac

The RIM-Maxtrac plugs into the accessory connector of many Motorola mobile radios, without a cable. LFMconnect uses it for up to **4 channels**. **Nothing here has been tried with a real card or radio.** The wiring is from Repeater Builder's drawing RB_RIM_Max_v2 of 29 March 2023.

Two pins choose the channel and one tells the squelch. The person who programs the radio sets them in the radio's programming software (CPS):

| Radio pin | Set in the radio as | On the card |
| --- | --- | --- |
| 3 | External PTT, active low | GPIO 3 |
| 8 | Channel Select 1, active low | GPIO 6 |
| 12 | Output that shows a busy channel or a detected carrier, active low | Volume-down input |
| 14 | Channel Select 2, active low | GPIO 7 |

The drawing's own notes use other numbers for the channel lines, and an active high squelch. Use the table above, or choose **high** for the squelch line on the management page.

The card's input for the tone squelch is also on pin 8, so LFMconnect does not use it with this card.

The pins that are pulled low make a binary number:

| Channel | Pin 8 | Pin 14 |
| --- | --- | --- |
| 1 | Low | Open |
| 2 | Open | Low |
| 3 | Low | Low |
| 4 | Open | Open |

**Leave the radio's own channel selector on channel 4.** With both pins open, the radio is on the channel of its front panel. If somebody turns it, LFMconnect's channel 4 becomes that channel, and the page cannot know it. While the node's program is stopped or the card has no power, do not trust the radio's channel either.

This coding is [described for the Motorola GM300](https://repeater-builder.com/motorola/maxtrac/remote-channel-select.html). We expect the same from the CM360, but have not confirmed that its programming software offers Channel Select on these pins. Before the first use with any radio, check these with a dummy load:

- **Each of the four channels**, with a second receiver.
- **Pin 9.** The card connects it to ground. On the CM360 it is the emergency input, and Motorola's manual says that grounding it turns the radio on in emergency mode. Turn that function off in the radio's programming. If that is not possible, do not use the card with this radio before pin 9 has been disconnected.
- **PTT without USB power.** Like the RIM-Lite, a card without power pulls pin 3 down part of the way, by our calculation to about 0.75 V, and the CM360 transmits below 0.66 V. There is no cable here for a diode. Measure pin 3 with the USB cable unplugged, as in step 10 of [the first test](../first-radio-test.md).
- **Solder bridge SJ1.** On this card it joins pins 15 and 16, for the internal loudspeaker of older radios. The drawing says that it must be open with a CDM radio. It has nothing to do with the missing pulse detector, which is always on.

Update all control nodes and the radio node to a release that has this profile before you choose the kind for a radio. Older programs refuse it, and a control node cannot go back to an older release afterwards.

### A radio node on an ESP32-S3

`firmware/esp32-s3` is a second kind of radio node: a program in C for a small ESP32-S3 board that serves one radio. **It is a prototype for the workbench and has not yet run on a real board.** Its network side has been tested in Espressif's emulator, with a simulated radio. The [firmware's README](../../firmware/esp32-s3/README.md) has the parts, wiring, installation and bench test.

The control node needs no changes and sees an ordinary radio node. Enrolment, the links, UDP and the levels work in the same way. These things differ:

- **The keyer** (`core/keyer.c`) has the same four rules. A test gives it and the Go keyer the same input, and both must do the same. The time-out timer is 2 minutes, set when the firmware is built.
- **Three tasks share the work.** The audio loop follows the codec's sound clock. The guard applies the keyer's rules every 10 ms and never waits for the network or the codec. The link task does the network and the speech coding.
- **PTT is a row of pulses, not a steady level.** A timer interrupt makes them, and stops 60 ms after the guard last allowed them. A guard circuit outside the chip keys the radio only while they come. A program that hangs or stops therefore releases PTT, whatever level it leaves on the pin.
- **Time.** The board has no clock that runs without power, and certificates need the time. It asks the control node at each start, and when it reconnects after more than a day. It checks the certificate, except its dates, and takes the time from the answer. It refuses a time that is more than a day before the firmware was built, or more than a day before the one that it last stored. It stores a time only after a normal sign-in.
- **Identity.** The key, the certificates and the control node's address are in the chip's flash memory, which is not encrypted yet. The key can be read from a stolen board, so remove the node on the management page if a board is lost. The command `forget` on the board's USB console erases them.
- **Sound** is handled at 16 kHz.
- **Not there yet:** updates through the control node, channel lines and the tone squelch line. The board is updated over USB. On the management page, choose the kind **Other CM108/CM119 card** for it.

GitHub builds the firmware for every change. It is not among the files of a release.

## The web dispatcher

The page is plain HTML, CSS and JavaScript without a framework or outside code.

| File | Job |
| --- | --- |
| `app.js` | Sign-in, live connection, talk buttons, talkgroup panels |
| `sound.js` | Microphone, speaker, levels, tones and tests |
| `admin.js`, `cluster.js`, `keys.js` | Management, control nodes and passkeys |
| `nodes.js` | The list of control nodes, and going on to another one |
| `sw.js`, `offline.html`, `offline.js` | The page for when the control node does not answer |
| `setup.js`, `shamir.js` | The setup wizard and the recovery key |
| `lang.js`, `fi.js` | The choice of language, and the Finnish texts |

- **The microphone is open while the page listens**, but its track is switched off except while the user talks. Browsers show it as in use all the time.
- **If there is no microphone, the page says why** and offers to try again: the browser or the computer refuses it, none is connected, or it does not start. The talk buttons then say **No microphone**. The page tries again by itself when the browser reports that the user has allowed it, or when a device is connected.
- **One track for the whole session.** The microphone passes through a level control into one lasting track, so a headset can be changed without a new connection.
- **The page never shows a turn before the control node has confirmed it.** The permit tone sounds then.
- **It releases by itself** when the window loses focus while a button is held, the page is hidden, the microphone disappears, or no tick has come for 1.5 seconds.
- **After a cut**, the user must release and press again.
- **The sticky talk button** is a choice kept in each browser, off at first. One press starts to talk and the next one stops. Every safety rule stays the same: the page still answers the ticks, and the talk time limit still ends the turn. A sticky call goes on while the user works in another window, but ends when the page is hidden. For 1 second after a cut the page ignores presses, so that somebody who meant to stop does not start again.
- **It can be installed as an app.** `app.webmanifest` gives the name, the icons and a window of its own. The page always comes from the control node, so an installed app cannot keep an old copy. The service worker keeps only the page that is shown when the control node does not answer.
- **After an update of the control node**, an open page sees another version in the state than when it first connected. It then offers to reload. It does not reload by itself, because the sound stops until the user starts it again.
- **Kept in the browser:** chosen microphone and speaker, levels, volumes, the sticky talk button, the talkgroup connected last by itself or that the user must choose one, the location or role, and the language if the user has chosen one. Not the password.

## The Android app

The app has two halves. The core in Go (`phone/`) holds the connection, the talk rules and the audio decoding. The Java half has the screen, the loudspeaker, the microphone and the notifications. An iOS app could use the same core.

- **Background.** While signed in, a foreground service with a lasting notification keeps the connection, and the processor is kept awake. Listening continues with the screen off. Talking does not.
- **Talking.** While the button is held, the screen confirms it every 150 ms. If that stops for 1 second, the core ends the turn. The microphone is open only while the user talks, and for 120 ms after it.
- **Sticky PTT**, called **Press once to talk** under **Settings**, is a choice kept on each phone, off at first. One press starts to talk and the next one stops. The screen still confirms the turn every 150 ms, and the talk time limit still ends it. It also ends when the app is no longer on the screen. The phone keeps its screen on during the turn, and ignores presses for 1 second after a cut.
- **Time left.** During a turn, the talk button shows the time left. When the limit ends the turn, the app says that the talk time ended.
- **Channels.** The app shows the names and frequencies of each radio's channel. The tactical name comes first, if the channel has one, and the official name follows it. If nobody has described the channel, the app shows only its number, or nothing if the interface card cannot change channel.
- **Loudspeaker.** The core keeps 3 packets (60 ms) waiting for each talkgroup to even out the network, and up to 12 (240 ms) on a bad network. It covers up to two missing packets in a row and mixes the talkgroups. The loudspeaker is silent while the user talks.
- **Turning the phone.** Sideways, the talk button is beside the talkgroups instead of below them. Turning does not make the screen again, so a sticky turn goes on, and an open dialog and typed text stay. While a finger is on the talk button, the screen does not turn, because that would end the turn.
- **Volume and mute.** Each talkgroup has a volume and a **Mute** button, kept on the phone. The core drops the packets of a talkgroup that is muted or at volume 0, so its calls do not pause other apps. The control node still sends them.
- **Tones.** They have the same pitch and length as in the web page: one of 880 Hz when the turn starts, two of 660 Hz when the talk time is about to end, and two of 330 Hz when nobody hears the user. Phones can swallow the start of a sound when the loudspeaker has been asleep, so the app plays silence from the press on. The first tone can be turned off under **Settings**, the others cannot. They follow the phone's media volume.
- **Other apps.** The app asks Android for the sound when radio traffic starts, so music pauses. During a phone call, radio audio is dropped and talking is refused.
- **Sign-in.** The secret is stored encrypted (AES-GCM) with a key in Android's key store, and is left out of backups. The app warns 1 day before a 30-day sign-in ends, or 1 hour before a 12-hour one.
- **Signed out by a manager.** The app stops the sound and the service, forgets the sign-in and shows a notification.
- **Certificates.** Only a debug build can accept a control node's own test certificate, and it shows the fingerprint first.
- **Connecting again** starts after 1 to 2 seconds and backs off to 15 to 30 seconds. With several control nodes, the app [goes on to another one](#how-pages-and-phones-move) after two failures.
- **About**, on the sign-in screen and under the talkgroups, shows the version, the copyright, the licence notice, the address of the source code and the licences of everything in the app.
- **Version.** Since release 0.2.0, the app has the same version number as the release.

## Languages

The web page, with **Management** and the setup wizard, and the Android app are in English and Finnish. Releases before 0.13.0 are in English only. They follow the language of the browser or phone, and use English if it is neither. A button changes the language: on every web page, on the app's sign-in screen, and under **Settings** in the app. The choice is kept in that browser or phone, and the sound goes on while the language changes.

- **English is the original.** The code, the settings, the logs, the change log, the audit log as it is saved, the command line programs and the installers are in English only.
- **The web page** has its English texts in the code. `fi.js` has the Finnish text for each. `lang.js` puts them in place.
- **The control node** writes its messages in English inside. When it answers a client, `internal/lang` picks the language from the `Accept-Language` header and translates the message. A live connection keeps its own language, which the client can change with a `language` message. Texts typed by people, such as names of talkgroups and radios, are never translated.
- **The Android app** has its Finnish texts in `android/app/src/main/res/values-fi/strings.xml`. The Go core uses the same texts from `internal/lang` for its own messages.
- **A missing Finnish text** is shown in English. Tests fail if a text of the web page or a message of the control node has no Finnish text, and Android's own check does the same for the app.
- The words to use are in [the list of Finnish terms](../finnish-terms.md).

## Installation: what is set up

### Control node server

`deploy/control/cloud-init.yaml` turns a new Debian 13 server into a control node. It sets up:

| Part | What it does |
| --- | --- |
| Account | `lfmadmin` with your SSH key and no password. Root and password sign-in are off |
| SSH | Tunnels are allowed only to `localhost:8445`, for the wizard |
| Firewall | nftables drops everything except the ports above, loopback, ICMP and replies. SSH is limited to the addresses in `admin-addresses.nft` and to 10 new connections a minute |
| Kernel setting | Port 443 may be used without root |
| Updates | Debian's security updates install themselves, with a restart at 03:30 server time when needed |
| Service | `lfm-control` runs the container, also named `lfm-control`, with `docker compose run` and restarts it after 5 seconds if it stops. The service file is written when the server is installed, and `lfm-update` does not change it |
| Command | `lfm-update 0.8.0` changes to that version, see [below](#updating-the-control-node). Without a version, `lfm-update` fetches the one named in `LFM_IMAGE` and restarts |
| Token check | `lfm-token-check` runs every day and asks GitHub when the server's download token expires, see [below](#the-download-token) |
| Backup | `lfm-backup` saves the program, the settings and the data, see [below](#backups). It is not in `cloud-init.yaml`, because some providers accept only 16 KB, and must be installed from the container |

The container holds only the program, the licences and the public CA list. There is no shell in it. It runs as user 10001 with a read-only file system, no Linux capabilities, at most 1 GB of memory and 200 processes. It uses the server's network directly, so that audio sees real addresses and the wizard stays on the server's own loopback address.

The firewall's port numbers are fixed in `/etc/nftables.conf`. If you change a port in `control.env`, change it there too.

#### Updating the control node

`sudo lfm-update 0.8.0` runs on the server, outside the container. The number may start with `v`, and `latest` works too. Releases up to 0.8.0 ignore the number.

1. It downloads the image with `docker pull`, from the address that `LFM_IMAGE` already has.
2. If there is a database, it runs `lfm-backup`. A new server has nothing to back up.
3. It writes the new version in `LFM_IMAGE` in `control.env`, and restarts the service. If an earlier step fails, or `lfm-backup` finds a damaged backup, the script stops before this and nothing is changed.
4. It waits until the same container has run for 10 seconds, for at most about 40 seconds. If that does not happen, it ends with an error. **It does not go back by itself**, because the new version may already have changed the data in a way that the old one cannot read.

Without a version, the script makes no backup and does not change `control.env`.

#### The download token

The project is public since 23 December 2026, so a server needs no GitHub token to fetch new versions. A server that was given one earlier uses it until `sudo docker logout ghcr.io && sudo lfm-token-check` removes it. When such a token expires, everything keeps running, but updates stop. This is how the warning works:

1. `lfm-token-check` runs on the server, outside the container: once a day from a systemd timer, and at the end of `lfm-update`. It reads the token that `docker login` saved in `/root/.docker/config.json`, and then gives up root.
2. It sends `GET https://api.github.com/rate_limit` with the token, and reads the header `GitHub-Authentication-Token-Expiration`. Status 401 means that the token has expired or was removed.
3. It writes only the answer to `/var/lib/lfmconnect/download-token.json`: `{"expires": ...}`, `{"refused": true}`, or `{}` for a token without an end date. If the server has no token, it deletes the file. If GitHub cannot be reached, the earlier answer stays. **The token itself never reaches the control node.**
4. The control node reads the file every minute. From 7 days before the date, and after it, it writes a warning in its log and sends `downloadToken` in the state to cluster managers, with `replace` set so that the page shows the steps. From 2 days before the date, everybody else gets it too, and is asked to tell a cluster manager. The web page shows it above the talkgroups and on **Management**. The Android app does not show it.

The commands on the server are not part of the container, so `lfm-update` does not renew them. The container carries the newest ones in `/server`, and its script `install` puts them in place, see `deploy/control/README.md`.

#### Backups

`sudo lfm-backup` runs on the server, outside the container. It makes one backup, deletes the oldest ones so that 10 are left, and shows the state of them all. `sudo lfm-backup status` shows only the state. Each backup is a folder in `/var/backups/lfmconnect`, named after its time in UTC and the version. Only root can open it.

| File | Contents |
| --- | --- |
| `files.tar.gz` | `/var/lib/lfmconnect`, `/etc/lfmconnect`, and LFMconnect's firewall, SSH, kernel, update and systemd files and commands. Not the GitHub token |
| `image.tar.gz` | The container image that is running, for `docker load`. Backups of the same version share it as a hard link, so it takes disk space only once |
| `info.json` | Time, version, image name and image ID |
| `SHA256SUMS` | Checksums of the three files |

- **The copy fits together.** The script pauses the container with `docker pause`, copies the data folder and lets it go on, which takes about 0.1 seconds. The database is then as after a sudden power cut, which it is built to survive. If the script is interrupted, it first lets the control node go on.
- **The running program is saved**, even if `LFM_IMAGE` in `control.env` already names another version. The script then warns about it.
- **Old backups are deleted last**, when the new one is complete. A backup that fails deletes nothing. Before it starts, the script checks that at least 500 MB of disk space will be left.
- **The report reads every file again** and compares it with its checksum. The exit status is 1 if a backup is damaged, if there is none, or if no backup could be made.

### Radio node computer

The Debian package `lfm-node` installs the program, the service and its settings. It is in the ready-made images, and works on Debian 13 and 64-bit Raspberry Pi OS. A node where only the package is installed does not update itself.

- The service runs as its own user, `lfm-node`, with only the `audio` group added. systemd shuts it out of almost everything else on the computer.
- A udev rule, `70-lfm-node.rules`, gives this user the control lines of C-Media cards.
- When the program has stopped for any reason, `ExecStopPost` runs it again with `-release`. **Never remove that line**, because it is what releases PTT after a crash. systemd also kills the program if it has not reported for 5 seconds.
- It restarts 5 seconds after stopping, for as long as it takes.
- If the computer has a hardware watchdog, systemd uses it to restart a computer that hangs for 30 seconds.

**The ready-made images** are the usual way to install a node. One is for a USB stick that installs small x86-64 computers with UEFI, and one is a memory card for the Raspberry Pi 4, 5 and Zero 2 W. One image fits every node, and it holds no code, password or name of any network.

- The system is Debian 13 with the `lfm-node` package, in a read-only file system. The Raspberry Pi image uses Raspberry Pi's own kernel and firmware.
- There are two system partitions, A and B, so that a new version never overwrites the one that runs. What must stay is in the partition `/data`: the node's key in `/data/node`, and the state of updates in `/data/system`. The log is in memory only.
- The enrolment code is taken from the drive LFMCONNECT, or from any USB stick, at the start, and deleted from there.
- A Raspberry Pi can also use Wi-Fi. The file `lfmconnect-wifi.txt` on the drive LFMCONNECT gives the network's name, password and country, and it is deleted from there in the same way. Only the key made from the password is kept, in `/data/system/wifi.conf`. `wpa_supplicant` joins the network, with WPA2 only. The Wi-Fi chip's power saving is off, because it would break up speech. The cable is used first when both work.
- The firewall lets nothing in, there is no SSH, and nobody can sign in at the keyboard. A file `admin-password.txt` on a USB stick at the start sets a password for the local account `lfmadmin`, on the second console (Alt+F2). A password shorter than 12 characters is ignored.
- The USB stick's installer shows the internal disks and writes nothing before somebody types `ERASE`.
- On a Dell Wyse 3040, the image turns off a driver that can hang the restart. Other models are not affected.

### Updates of radio nodes

This concerns nodes installed from an image. The control node's container has the update files of its own release in `/node-updates`.

1. A node tells its version and platform (`pc` or `rpi`) on the setup link. If the control node has a newer version for that platform, it offers it in the node's settings. One node at a time gets a turn, and the turn ends when the node runs the new version, when the update failed, or after 10 minutes without connection. **A node that does not come back after its restart keeps the turn**, so that a bad version cannot take down one node after another. The others wait until it is back or the control node is restarted. They also wait while a node with a very busy radio finds no quiet time.
2. The node fetches the file with `GET /v1/update`, at 500 kB/s at most, and goes on from where it was if the connection breaks. The program has no rights to change the system: it leaves the file in `/data/node/update`.
3. `/usr/lib/lfmconnect/updater`, which runs as root, moves the file out of the program's reach and gives it to RAUC. RAUC checks the signature against the certificate in the image, and that the file is for this platform. The updater refuses everything but newer versions. RAUC then writes the partition that is not in use.
4. When every radio has been quiet for 10 minutes, the updater stops the program, which releases PTT, and restarts the computer into the new version.
5. The new version is on trial. It must reach the control node within 15 minutes and stay connected for half a minute. Only then is it kept. Otherwise the computer restarts into the previous version. It also does so if the new version does not start at all, or the power is cut during the trial.
6. After a failure, no node is offered that version for 24 hours. The control node remembers this also when the failed node is not connected, but not after its own restart. A newer version is offered at once.

On a PC, the boot loader GRUB counts the tries. The Raspberry Pi's firmware starts the new version once, and the updater changes the lasting choice, in `autoboot.txt`, only when the version is kept. The Raspberry Pi 4 and 5 do it with *tryboot*, which a Raspberry Pi 4 has only with a bootloader from 25 November 2022 or later. The Zero 2 W is asked for the partition by its number. Its hardware watchdog would start the same version again after a hang, so the updater goes back when a version starts a second time during its trial.

**The control node cannot make its own updates for nodes**, because it does not have the key that signs them. The key belongs to the project and is used only when a release is built. [The images' own page](../../deploy/node/image/README.md) tells how the images are built, and how the key is made and kept.

## Settings reference

### Control node

Every setting works as an environment variable or as a flag. A flag wins over the variable. On a server, set the variables in `/etc/lfmconnect/control.env` and run `sudo systemctl restart lfm-control`. A variable that is present but empty counts as empty, not as the default, so remove the line to get the default back.

| Variable | Flag | Default | What it does |
| --- | --- | --- | --- |
| `LFM_NAME` | `-name` | Required | The control node's name. It becomes part of new user IDs and of each change log entry. Never change it. The program does not notice if you do. Each control node of a cluster needs its own. It cannot have spaces or the characters `/`, `"`, `:` and `@` |
| `LFM_DATA` | `-data` | `data` | Folder for the database and keys. `/data` in the container |
| `LFM_DOMAINS` | `-domains` | Empty | Names of the web address, separated by commas. Turns on Let's Encrypt, which needs port 443. The first name is the one shown to users |
| `LFM_WEB_ADDR` | `-web` | `:8443` | Address and port of the web pages |
| `LFM_NODE_ADDR` | `-nodes` | `:8444` | Address and port that the control node opens for radio nodes |
| `LFM_NODE_HOST` | `-node-host` | See right | Host and port written into enrolment codes. If it is not set, it is the first name in `LFM_DOMAINS`, or `localhost`, with the port of `LFM_NODE_ADDR`. Existing nodes keep the old value |
| `LFM_MEDIA_PORT` | `-media-port` | `8443` | UDP port for the audio of browsers, phones and radio nodes |
| `LFM_PUBLIC_IP` | `-public-ip` | Empty | The public address, if the server is behind address translation. Without it, clients are told an address that they usually cannot reach, and there is no sound |
| `LFM_SETUP_ADDR` | `-setup` | `127.0.0.1:8445` | Where the setup wizard listens until the cluster is founded. It must be a loopback IP address. `localhost`, `0.0.0.0` and public addresses stop the program. Change only the port, and only if it is taken |
| `LFM_TLS_CERT` | `-tls-cert` | Empty | Certificate file for the web address, instead of Let's Encrypt. Restart after replacing the file |
| `LFM_TLS_KEY` | `-tls-key` | Empty | Key file for `LFM_TLS_CERT` |
| `LFM_TRUSTED_PROXIES` | `-trusted-proxies` | Empty | Networks, such as `192.0.2.0/24`, whose `X-Forwarded-For` header is believed. Leave it empty without a proxy of your own |
| `LFM_NODE_UPDATES` | `-node-updates` | Empty | Folder with the update files for radio nodes, `/node-updates` in the container. Without it, the nodes are not updated |
| None | `-debug` | Off | Logs more |
| None | `-reset-passkeys` | | Removes all [passkeys](#passkeys) of the user with this cluster handle, and stops. Only on the main control node, while it is stopped |
| None | `-version` | | Prints the version, copyright and licence, and stops |

`LFM_IMAGE` in `control.env` is not read by the program. Docker Compose uses it to choose the version, for example `ghcr.io/lfmsoftware/lfm-control:v0.15.2`. The value `latest` means the newest release at the time you run `lfm-update`.

### Radio node

On an installed node, set these in `/etc/lfmconnect/node.env` and run `sudo systemctl restart lfm-node`.

| Variable | Flag | Default | What it does |
| --- | --- | --- | --- |
| `LFM_DATA` | `-data` | `data-node` | Folder for `node.json`. The service uses `/var/lib/lfmconnect` |
| `LFM_ENROL_FILE` | `-enrol` | Empty | File with an enrolment code. Deleted after use. If the code does not work, a node that is already enrolled stays as it was |
| `LFM_PLATFORM` | `-platform` | Empty | The kind of image that the node runs from, `pc` or `rpi`. The node then updates itself. Only the images set it |
| None | `-max-tx` | `2m` | Time-out timer of every radio. It can be set only here, not from the control node |
| None | `-cards` | | Lists the interface cards of this computer and stops. It cannot transmit |
| None | `-release` | | Releases PTT on the cards that were in use and stops. For systemd |
| None | `-sim` | Off | One simulated radio instead of the real cards |
| None | `-sim-calls` | Off | The same, and it makes a call this often, for example `20s` |
| None | `-sim-parrot` | Off | The same, and it plays each transmission back |
| None | `-version` | | Prints the version, copyright and licence, and stops |

`LFM_OPTIONS` in `node.env` holds flags that have no variable, for example `LFM_OPTIONS=-max-tx 90s`. The package leaves it empty. Up to release 0.2.0 the package set it to `-sim-parrot`, and `LFM_DRIVER` chose the driver. That variable no longer does anything. Radios and cards are set up on the management page. A node never uses simulated and real cards at the same time.

## Web requests

Clients use the first group. The management page uses the second. Bodies are JSON.

| Request | Who | Does |
| --- | --- | --- |
| `GET /` | Anyone | The pages |
| `GET /healthz` | Anyone | Answers `ok` while the web address works. It says nothing about radios or audio |
| `GET /api/session` | Anyone | Whether the client is signed in, and until when |
| `POST /api/login` | Anyone | Signs in |
| `POST /api/logout` | Signed in | Signs out |
| `POST /api/invite` | Holder of an invitation | Sets the password |
| `POST /api/authenticator` | Holder of a password, without an authenticator app | Makes a secret for the app, then saves it when the code is right |
| `POST /api/passkey/options` | Anyone | What a passkey has to sign |
| `POST /api/passkey/login` | Holder of a passkey | Signs in |
| `POST /api/pass` | Holder of a pass from any control node of the cluster | Continues a sign-in here, and gives a ticket for one connection |
| `GET /ws` | Signed in, or with a ticket | The live connection |
| `GET /api/admin` | Either manager | Everything that the management page shows. Users, sign-ins and the audit log only for a cluster manager |
| `POST /api/admin/talkgroups` | Cluster manager | Adds a talkgroup |
| `POST /api/admin/talkgroups/rename` | Cluster manager | Renames a talkgroup |
| `POST /api/admin/talkgroups/remove` | Cluster manager | Deletes a talkgroup without radios |
| `POST /api/admin/talkgroups/member` | Cluster manager | Removes a user from one talkgroup, or lets them back |
| `POST /api/admin/talkgroups/parrot` | Cluster manager | Adds or removes a talkgroup's parrot |
| `POST /api/admin/talkgroups/limit` | Cluster manager | Sets a talkgroup's talk time limit |
| `POST /api/admin/radios/limit` | Radio node manager | Sets a radio's own talk time limit |
| `POST /api/admin/users` | Cluster manager | Adds a user |
| `POST /api/admin/users/access` | Cluster manager | Changes what a user may use |
| `POST /api/admin/users/disable` | Cluster manager | Disables or enables a user |
| `POST /api/admin/users/invite` | Cluster manager | Makes a new invitation |
| `POST /api/admin/sessions/end` | Cluster manager | Ends a sign-in |
| `POST /api/admin/nodes` | Radio node manager | Adds a radio node and makes its enrolment code |
| `POST /api/admin/nodes/enrol` | Radio node manager | Makes a new enrolment code |
| `POST /api/admin/nodes/remove` | Radio node manager | Removes a node without radios |
| `GET /api/admin/nodes/live` | Radio node manager | A node's cards and readings now |
| `GET /api/admin/nodes/report` | Radio node manager | A report for finding faults |
| `POST /api/admin/radios` | Radio node manager | Adds a radio to a node |
| `POST /api/admin/radios/interface` | Radio node manager | Changes a radio's card and settings |
| `POST /api/admin/radios/details` | Radio node manager | Changes what is written down about a radio and its channels |
| `POST /api/admin/radios/remove` | Radio node manager | Removes a radio |
| `POST /api/admin/radios/test` | Radio node manager | Transmits a tone for 5 seconds |
| `POST /api/admin/passkeys/options` | Either manager | What a new passkey needs |
| `POST /api/admin/passkeys` | Either manager | Adds a passkey for the manager |
| `POST /api/admin/passkeys/remove` | Either manager | Removes one of the manager's own passkeys |
| `POST /api/admin/control/invite` | Cluster manager with a passkey | Makes a join code for a control node |
| `POST /api/admin/control/cancel` | Cluster manager | Ends the join code |
| `POST /api/admin/control/challenge` | Cluster manager | What the passkey or the recovery key has to sign |
| `POST /api/admin/control/approve` | Cluster manager with a passkey | Adds the control node that waits |
| `POST /api/admin/control/remove` | Cluster manager with a passkey | Removes a control node |
| `POST /api/admin/control/takeover` | Cluster manager with two parts of the recovery key | Makes this the main control node |

On a control node that is not the main one, requests that change the configuration are refused, except disabling a user and taking over.

The setup wizard has its own address and four requests: `POST /api/setup/manager`, `POST /api/setup/recovery`, `POST /api/setup/finish` and `POST /api/setup/join`. The radio node port has four for radio nodes: `POST /v1/enrol`, `GET /v1/setup`, `GET /v1/node` and `GET /v1/update`, which sends an update file. It has three for control nodes: `POST /v1/cluster/join`, `GET /v1/cluster/link` and `POST /v1/cluster/takeover`.

## Times and limits

These values are part of the code and cannot be set. The last column is the exact code, so that you can find it. A test compares it with the source.

| What | Value | File | Code |
| --- | --- | --- | --- |
| Time between ticks | 200 ms | `internal/link/link.go` | `BeatInterval = 200 * time.Millisecond` |
| Oldest tick that counts | 0.8 s | `internal/link/link.go` | `MaxAge = 800 * time.Millisecond` |
| Silence that closes a connection. For a radio, both UDP and WebSocket are silent | 5 s | `internal/link/link.go` | `DeadAfter = 5 * time.Second` |
| Missing heartbeats that end a user's turn | 0.7 s | `internal/core/hub.go` | `userSilence = 700 * time.Millisecond` |
| Missing audio that ends a radio's turn | 0.3 s | `internal/core/hub.go` | `radioHang = 300 * time.Millisecond` |
| Longest talk time limit | 3 min | `internal/core/hub.go` | `MaxTalk = 3 * time.Minute` |
| Talk time limit, if not set | 60 s | `internal/store/state.go` | `DefaultTalkLimit = 60` |
| Shortest talk time limit | 10 s | `internal/store/state.go` | `MinTalkLimit     = 10` |
| Margin of the radio node's timer over a radio's limit | 2 s | `internal/node/manager.go` | `limitMargin = 2 * time.Second` |
| Parrot: pause before the answer | 0.5 s | `internal/control/parrot.go` | `parrotWait = 500 * time.Millisecond` |
| Parrot: longest answer | 30 s | `internal/control/parrot.go` | `parrotMax = 30 * time.Second` |
| Parrot: shortest call it answers | 0.3 s | `internal/control/parrot.go` | `parrotMin = 300 * time.Millisecond` |
| Parrot: ignores radios after its own turn | 1 s | `internal/control/parrot.go` | `parrotDeaf = time.Second` |
| Parrot: radio calls answered in a row | 5 | `internal/control/parrot.go` | `parrotRadioCalls = 5` |
| Parrot: rest after them | 10 min | `internal/control/parrot.go` | `parrotRest = 10 * time.Minute` |
| Time-out timer, if not set | 2 min | `cmd/lfm-node/main.go` | `defaultMaxTX = 2 * time.Minute` |
| Most time on the air in all | 20 min | `internal/node/keyer.go` | `maxAir  = 20 * time.Minute` |
| Rest after that, at least | 1 min | `internal/node/keyer.go` | `airRest = time.Minute` |
| Missing sound from a card that releases PTT | 0.8 s | `internal/node/keyer.go` | `maxSilence = 800 * time.Millisecond` |
| Squelch ignored after a transmission | 150 ms | `internal/node/agent.go` | `afterTX = 150 * time.Millisecond` |
| A radio on the air that counts as hanging | 2 s | `internal/node/agent.go` | `stuckAfter = 2 * time.Second` |
| Time between looks for a missing card | 1 s | `internal/radio/cmedia/port.go` | `retryEvery = time.Second` |
| Time between looks at the squelch | 40 ms | `internal/radio/cmedia/port.go` | `pollEvery = 40 * time.Millisecond` |
| Time for a radio to change channel before it may be keyed | 0.3 s | `internal/radio/cmedia/port.go` | `settle = 300 * time.Millisecond` |
| Test transmission | 5 s | `internal/control/interfaces.go` | `testLength = 5 * time.Second` |
| Voice bit rate, radio node | 32 kbit/s | `internal/node/agent.go` | `voiceBitrate = 32000` |
| Quiet time before a radio node restarts into an update | 10 min | `internal/node/update.go` | `updateQuiet = 10 * time.Minute` |
| Connection lost during a download, until the turn ends | 10 min | `internal/control/updates.go` | `updateGiveUp = 10 * time.Minute` |
| Time before a failed update is tried again | 24 h | `internal/link/update.go` | `RetryUpdateAfter = 24 * time.Hour` |
| Time between heartbeats on the WebSocket while UDP works | 1 s | `internal/link/link.go` | `RelaxedInterval = time.Second` |
| Time between ticks over UDP while transmitting | 100 ms | `internal/node/media.go` | `keyedInterval = 100 * time.Millisecond` |
| Time between tries of UDP while it does not work | 0.5 s | `internal/node/media.go` | `probeInterval = 500 * time.Millisecond` |
| Silence before UDP is tried from a new port | 10 s | `internal/node/media.go` | `newSocketAfter = 10 * time.Second` |
| Silence before speech leaves UDP | 1 s | `internal/link/udp.go` | `PathTimeout = time.Second` |
| Silence of a radio's WebSocket that closes it although UDP works | 15 s | `internal/link/udp.go` | `DeadBesideUDP = 15 * time.Second` |
| Longest wait for missing speech | 45 ms | `internal/link/udp.go` | `sortWait = 45 * time.Millisecond` |
| Missing packets that are covered up in a row | 3 | `internal/link/udp.go` | `maxLost = 3` |
| Longest wait before a radio node tries again | 15 s | `internal/node/agent.go` | `maxBackoff = 15 * time.Second` |
| Sign-in | 12 h | `internal/auth/session.go` | `SessionLife = 12 * time.Hour` |
| Sign-in on a phone | 30 days | `internal/auth/session.go` | `PhoneSessionLife = 30 * 24 * time.Hour` |
| Tries before a lock starts | 5 | `internal/auth/session.go` | `freeTries = 5` |
| Longest lock | 15 min | `internal/auth/session.go` | `maxLockout = 15 * time.Minute` |
| Sign-ins that wait at once | 8 | `internal/control/limits.go` | `maxSignIns = 8` |
| Saved part of a name in a failed sign-in | 254 characters | `internal/control/limits.go` | `maxSignInName = 254` |
| Time for a request's body | 10 s | `internal/control/limits.go` | `bodyTime = 10 * time.Second` |
| Connections from one network, per port | 200 | `internal/control/limits.go` | `maxNetworkConns = 200` |
| Connections per port | 2,000 | `internal/control/limits.go` | `maxConns = 2000` |
| Shortest password | 12 characters | `internal/auth/auth.go` | `MinPassword = 12` |
| Time to confirm a new authenticator secret | 30 min | `internal/control/authenticator.go` | `authenticatorSetupLife = 30 * time.Minute` |
| Life of a join code for a control node | 1 h | `internal/control/join.go` | `joinLife = time.Hour` |
| First wait before a control node tries again | 1 s | `internal/control/cluster.go` | `retryLink    = time.Second` |
| Longest wait before a control node tries again | 10 s | `internal/control/cluster.go` | `maxRetryLink = 10 * time.Second` |
| Time between tries to tell others of a takeover | 30 s | `internal/control/cluster.go` | `announceEvery = 30 * time.Second` |
| Longer turn allowed to a radio on another control node | 2 s | `internal/control/bridge.go` | `remoteLimit = 2 * time.Second` |
| Life of a pass | 24 h | `internal/control/pass.go` | `passLife = 24 * time.Hour` |
| Time between new passes | 10 min | `internal/control/pass.go` | `passEvery = 10 * time.Minute` |
| Life of a ticket | 30 s | `internal/control/pass.go` | `ticketLife = 30 * time.Second` |
| Time to answer with a passkey | 5 min | `internal/auth/passkey.go` | `ChallengeLife = 5 * time.Minute` |
| Radio node: failures before it goes on to another control node | 2 | `internal/node/uplink.go` | `triesBeforeMoving = 2` |
| Phone: the same | 2 | `phone/nodes.go` | `triesBeforeMoving = 2` |
| Phone: wait for an answer, when there are several control nodes | 6 s | `phone/nodes.go` | `dialTime = 6 * time.Second` |
| Life of an invitation | 7 days | `internal/control/admin.go` | `inviteLife = 7 * 24 * time.Hour` |
| Warning before the download token expires | 7 days | `internal/control/token.go` | `tokenWarning = 7 * 24 * time.Hour` |
| Before it expires, when every dispatcher is warned | 2 days | `internal/control/token.go` | `tokenWarnAll = 2 * 24 * time.Hour` |
| Time between looks at the token's date | 1 min | `internal/control/token.go` | `tokenRecheck = time.Minute` |
| Life of an enrolment code | 7 days | `internal/control/admin.go` | `enrolLife = 7 * 24 * time.Hour` |
| Life of the cluster's CA | 20 years | `internal/control/pki.go` | `caLife = 20 * 365 * 24 * time.Hour` |
| Life of a radio node's certificate | 2 years | `internal/control/pki.go` | `nodeLife = 2 * 365 * 24 * time.Hour` |
| Life of the radio node port's certificate | 90 days | `internal/control/pki.go` | `serverLife = 90 * 24 * time.Hour` |
| Audit entries kept | 100,000 | `internal/store/store.go` | `auditKeep = 100_000` |
| Longest location or role | 40 characters | `internal/control/browser.go` | `maxText = 40` |
| Phone: tail after release | 120 ms | `phone/session.go` | `tail = 120 * time.Millisecond` |
| Phone: button not confirmed | 1 s | `phone/session.go` | `holdLost = time.Second` |
| Phone and page: no tick, connection problem | 1.5 s | `phone/session.go` | `tickLost = 1500 * time.Millisecond` |

## Reading the logs

Both programs write one line for each event to the system's log: `sudo journalctl -fu lfm-control` and `sudo journalctl -fu lfm-node`.

The container keeps no log of its own, so `docker logs` shows nothing. On a server installed with release 0.1.0, add `-a` to the first command. Without it, the text shows only as `blob data`.

| Message | Program | Meaning |
| --- | --- | --- |
| `this control node is not set up yet` | Control | The setup link follows. Use the newest one |
| `control node running` | Control | All ports are open |
| `the change log cannot be trusted` | Control | The database does not match the key, or it was changed. Restore a backup of the whole folder |
| `the database is in use by another control node process` | Control | Two copies are running |
| `no domain is set` | Control | `LFM_DOMAINS` is empty, so browsers will warn |
| `talk started`, `talk ended` | Control | Every turn, with the talkgroup's ID and the talker |
| `browser disconnected` | Control | `why` gives the reason. Phones are called browsers here too |
| `not repeating more radio calls for now` | Control | The parrot answered 5 radio calls in a row. A radio may be hearing a parrot |
| `radio node connected`, `radio node disconnected` | Control | With the address, or the reason |
| `radio's speech and heartbeats over UDP` | Control | `working` tells whether UDP gets through. The radio node writes a similar line |
| `a radio node's UDP address changed` | Control | Its router gave it another address or port. The call goes on |
| `found an update for radio nodes` | Control | The container has an update file for this platform |
| `offering an update`, `update of the radio node` | Control | A node's update, with its state: downloading, installing, ready, restarting, trial or failed |
| `refused an enrolment` | Control | The code was used, replaced or too old |
| `refused to connect network types` | Control | A member of the wrong network type was kept out |
| `connected to another control node`, `control node disconnected`, `not connected to the main control node` | Control | The link between control nodes, with the reason |
| `this is the main control node now` | Control | After a takeover |
| `not connected to the control node` | Radio | With the error, and when it tries again |
| `the control node does not accept this node` | Radio | It was replaced. It needs a new code |
| `radio started`, `this radio cannot run` | Radio | With the card, or the reason |
| `the radio interface card cannot be used`, `the radio interface card failed` | Radio | With the reason. The node keeps looking for the card |
| `a radio may be stuck on the air; waiting to be stopped` | Radio | A card hangs. systemd is about to kill the program, which releases PTT |
| `transmitting`, `stopped transmitting` | Radio | PTT on and off. `why` tells whether it was released, timed out, or lost its heartbeats or its card |

## Build and release

`make build` builds both programs, and `make check` runs the linters and all tests. Every pull request runs eight jobs on GitHub:

| Job | Checks |
| --- | --- |
| `test` | Tests with the race detector, and builds for both processor types |
| `android` | Builds the app, runs Android's checks and signs a release build with a throwaway key |
| `lint` | golangci-lint |
| `vulnerabilities` | Known security problems in our code and dependencies |
| `usb-cards` | The driver for interface cards, with Debian's real kernel in a virtual machine and a simulated USB card |
| `esp32-s3` | Builds the ESP32-S3 firmware, and runs it in Espressif's emulator against the control node |
| `esp32-s3-memory` | Runs the same firmware as a program with checks for memory errors, against the control node and false ones, and feeds it with damaged messages |
| `installers` | The scripts, the firewall rules, the container, and installing the package on Debian 13 |

When the images' files change, two more jobs (`node-images.yml`) build both images and sign an update with a throwaway key.

New versions are made on GitHub: **Actions**, **Create new LFMconnect version**, **Run workflow**. The workflow (`.github/workflows/new-version.yml`) counts up from the newest tag: `fix` raises the last number, `feature` the middle one and `major` the first one. It lists the pull requests that are new and those that are still open, and waits until the checks of `main` have passed. It stops if they failed or if nothing is new. Then it builds everything, and makes the tag and the release last. With **Only show what the version would contain**, it stops before building. Servers are not updated by this; that is done with `lfm-update`.

A release that is published by hand on GitHub still works, but nothing checks it first.

Either way builds the container for `ghcr.io/lfmsoftware/lfm-control` and the `lfm-node` packages with their checksums. The Android app is built first and signed with a key that GitHub keeps as the secrets `ANDROID_KEY` and `ANDROID_KEY_PASSWORD`. With a damaged key or a wrong password, the run stops before anything is published. The same happens with a key whose fingerprint is not the one in `android/signing-certificate.sha256`, because phones accept an update only if it is signed with the same key. Without a key, the release is made without the app. [The app's own page](../../android/README.md#the-signing-key) tells how the key is made. The radio node images are built for both platforms in the same way, and their updates are signed with the secrets `NODE_UPDATE_KEY` and `NODE_UPDATE_KEY_PASSWORD`. Without them, the release has no images, and the container has no updates. A key whose fingerprint is not the one in `deploy/node/image/update-key.sha256` stops the run. All four secrets belong to the environment `release`: the jobs that sign wait until the owner approves them, and only `main` and version tags can use it. The version number is written into the programs when they are built, and `-version` shows it with the commit.

Most tests use the simulated radio. They cover the safety rules from end to end: a stopped control node, a client that stops answering, the time-out timer, old heartbeats and mixing of network types. `deploy/node/test-usb.sh` tests the C-Media driver: it starts a virtual machine with a CM119 made of software, and checks sound in both directions, PTT, squelch, unplugging, and that PTT is released after a crash. It also runs for arm64, slowly. **No test replaces a real card and a real radio.**

## Licence

All of LFMconnect, this manual included, is under the GNU General Public License, version 2 or any later version, unless a file says otherwise. The Gradle start scripts in `android/` are the work of others, under Apache-2.0. Release 0.2.0 is the first one with this licence.

- `LICENSE` in the repository holds the full text. The files name the copyright holder and the licence in two lines at their start, and a test (`internal/version/notice_test.go`) fails if they are missing. It does not check documents and pictures.
- Every web page has a line at the bottom with the copyright and the licence. It opens to show the full notice and the address of the source code. `-version` prints the same facts.
- The container has the text in `/LICENSE`. The `lfm-node` package has a notice in `/usr/share/doc/lfm-node/copyright`.
- `docs/dependencies.md` lists the libraries of others that the programs use. `deploy/licences.sh` collects their licence texts during the build, and a missing text stops it. They are in `/licences` in the container and in `/usr/share/doc/lfm-node/libraries.txt` in the package. The app shows them under About, Licences.
- The finished ESP32-S3 firmware also contains wolfSSL (GPLv3) and ESP-IDF (Apache-2.0), so it can only be passed on under GPLv3. Our source code for it has the same licence as the rest.

## Limits and plans

These things do not exist in this version. The concept plan describes the intended design, and parts of it are still proposals.

| Not there yet | What it means today |
| --- | --- |
| A test with real radio hardware | The RIM-Lite driver has been tested only against a simulated card. Do [the first test](../first-radio-test.md) with a dummy load |
| Changing channel on a real radio | The RIM-Lite has no lines for it, so the radio stays on the channel it is set to. The driver for the [RIM-Maxtrac](#changing-channel-with-the-rim-maxtrac) can change between 4 channels, but has not been tried with a real card |
| Tone squelch (CTCSS) | The tone input is read, but not used |
| A test of several control nodes on real servers | They have been tried only on one computer, with simulated radios and breaks |
| Changes while the main control node is away | Nothing can be changed until it is back or another one takes over, except that a user can be disabled |
| Radios and users on both sides of a break | A side that has no connection to the radio node cannot hear the radio or talk through it |
| Going back by itself | Radio nodes, pages and apps stay on the other control node until it fails, or until they are started or loaded again |
| Changing a control node's name or addresses | Remove it and join it again |
| Speech between control nodes over UDP | It uses TCP, so a bad connection delays it |
| Passkeys in the Android app, and for users without management rights | They sign in with a password, and a one-time code if they use one |
| A passkey's signature on every change | It is needed for control nodes only. The main control node signs the other changes, so it must be trusted |
| More than one manager | If the only manager loses all passkeys, the phone and the saved authenticator key, nobody can manage the cluster |
| Changing management rights, removing users, and renaming users, radios or radio nodes | A user can be disabled, and their other rights changed. Talkgroups can be renamed and deleted, and radio nodes and radios can be removed |
| Moving a radio to another talkgroup | Remove the radio and add it again |
| Renewing a radio node's certificate | After 2 years the node must be enrolled again |
| Updating radio nodes that were not installed from an image | Install the new package by hand |
| A test of the ESP32-S3 radio node on a real board | It has run only in an emulator, with a simulated radio. Use it on the workbench only, with a dummy load |
| A test of the images on real computers | They have been tried only in virtual machines, and Wi-Fi only with a simulated chip. The start, speed and USB sound of a real Raspberry Pi Zero 2 W are untested |
| Recording, patches, emergency cross-connect, mixing several talkers | Not available |
| Repeaters and full duplex | The driver interface allows for them. The talk rules do not |
| Heartbeats of the page and the app over UDP | They use TCP, so a call from them can be cut on a connection that loses packets, see [the satellite test](#over-a-satellite-connection-such-as-starlink) |
| A test over a real satellite connection | Only a simulated one has been tried |

## Keeping this manual correct

- **A change to the code and the matching change to this manual belong in the same pull request.** Edit the Markdown file, and leave the version number alone.
- **A test compares the manual with the code** (`docs/manual/manual_test.go`). It fails if a setting, a web request or a kind of change is missing here, or if a value in [Times and limits](#times-and-limits) no longer matches. It cannot check explanations, so read the section that you touch.
- **A new version of the manual** gets a new number and date, a new A4 PDF and an updated online copy.
- The diagrams are SVG files in `docs/manual/images`, with PNG copies that the documents use.
- Nothing about a real installation belongs here. Use `example.com` names.
