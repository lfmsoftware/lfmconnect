**English** | [Suomi](fi/test-setup.md)

# Test setup on one computer

This runs one control node, one radio node with a simulated radio, and the web
dispatcher. No radio or server is needed.

## 1. Build and start the control node

```sh
make build
./bin/lfm-control -name test-1
```

On first start it logs a one-time setup link. Open it in a browser on the same
computer. The wizard creates the first cluster manager, makes the master
recovery key and tests it. You need an authenticator app on your phone.

If the control node runs on another computer, make an SSH tunnel first with
`ssh -L 8445:localhost:8445 user@server.example.com`, then open the link.

## 2. Sign in

Open <https://localhost:8443>. The browser warns about the certificate, because
a test on one computer has no domain name. Accept it, sign in and choose
**Start listening**.

## 3. Two dispatchers, without a radio

Under **Management**, add a talkgroup and then a user, and open the invitation
link in another browser or a private window. Sign in there and choose **Start
listening**. The two dispatchers can now talk to each other, and each sees the
other's cluster handle while they talk. Each talkgroup has its own panel with its
radios and connected dispatcher terminals. Under **Location or role**, type for
example "Station 2" or "Shift leader", and the other dispatcher sees it. Use headphones, or the two microphones
and speakers on one computer will howl. **Sound settings** has the microphone,
the speaker, the levels and a test of each.

## 4. Add a radio node

Under **Management**, add a radio node. Save the enrolment
code as a file, for example `enrol.txt`, and start the node:

```sh
./bin/lfm-node -enrol enrol.txt -sim-parrot
```

The file is deleted once it has been used. Later, start the node without
`-enrol`.

Choose **Refresh**. The node is now online with one simulated card. Choose **Add a
radio** on it, and give the radio a name, your talkgroup and that card.

## 5. Talk through the radio

Hold the talk button or the space bar. With `-sim-parrot`, the simulated radio
plays back what you said. With `-sim-calls 20s` it also makes a call every 20
seconds.

## 6. A second control node

Start another one with its own folder, name and ports:

```sh
./bin/lfm-control -name test-2 -data data-2 -web :9443 -nodes :9444 \
  -setup 127.0.0.1:9445 -media-port 9443
```

1. In the browser of the first one, open **Management** and add a passkey under
   **Your passkeys**. Sign in with it.
2. Under **Control nodes**, choose **Make a join code**.
3. Open the setup link of the second one, choose **Another control node for a
   cluster**, and paste the code.
4. Compare the fingerprints on both pages, and approve.

Reload the first page, start listening, and stop the first control node. The page
goes on to the second one within a few seconds. Open <https://localhost:9443> once
before that and accept its test certificate, or the browser refuses to connect.

## What this version does not do yet

- Real radio interface cards have a driver, but it has not been tried with real
  hardware. See [First test with a real radio](first-radio-test.md).
- Recording, patches, emergency cross-connect and
  audio mixing. Each talkgroup has a single talker at a time.
- Changing management rights, deleting users, and renaming users, radios or radio nodes.
- More than one cluster manager. If the only manager loses both the phone and
  the saved authenticator key, nobody can manage the cluster.
- Renewing a radio node's certificate, which lasts two years.
