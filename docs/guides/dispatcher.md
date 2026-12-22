# LFMconnect: dispatcher guide

Version 0.2 · 22 December 2026 · Kauto Huopio OH2LFM

As a dispatcher you listen to talkgroups, talk to them and change radio channels. You need only a web browser and a headset. This guide also covers using a phone as a mobile dispatcher terminal.

**About this version.** LFMconnect is in early testing. The steps in this guide work in the test version, unless a heading says *planned*. The test version has only simulated radios, so do not rely on it for real operations.

## Words you will meet

| Word | Meaning |
| --- | --- |
| Talkgroup | A named group of people and radios that hear each other |
| Talkgroup panel | The area of the screen that belongs to one talkgroup |
| Cluster handle | Your short name in LFMconnect. Other dispatchers see it when you talk |
| Radio node | The small computer next to a radio that connects it to LFMconnect |
| Network type | The kind of radio network, such as RHA68 or amateur radio (HAM). Different types are never connected in normal use |

## First time: choose your password

A cluster manager sends you an invitation link. It works once, for 7 days.

1. Open the link on your computer.
2. Choose a password of at least 12 characters and type it twice.
3. Choose **Save password**.

Do not write the password where others could find it. A password manager is the best place for the password.

## Start listening

1. Open the web address of your cluster, for example `https://lfmconnect.example.org`.
2. Sign in with your email or cluster handle and your password. Leave the one-time code empty, unless you use an authenticator app.
3. Choose **Start listening**.
4. When the browser asks to use the microphone, allow it. The microphone is sent only while you hold a talk button.

5. In **Location or role**, type where you are or what you do, for example `Station 2, desk 1` or `Shift leader`. Other dispatchers in your talkgroups see it.

The browser remembers your location or role on this computer. Change it when you move or hand over, and leave it empty if you do not want to show anything. LFMconnect never reads your position from the device.

You now hear all your talkgroups at the same time. Set how loud each one is with its **Volume** slider. Use a headset, because sound from a loudspeaker can get back into your microphone.

![The dispatcher screen while the radio Hilltop is receiving](images/dispatcher-receiving.png)

*Each talkgroup has its own panel on the screen, with its radios and dispatcher terminals. Here the radio Hilltop is receiving a call in Rescue 1.*

## Talk

1. Check that nobody is talking in the talkgroup.
2. Hold down **Hold to talk**.
3. Wait for the short high tone and the text **You are talking**. Then speak.
4. Release the button when you have finished.

![The dispatcher screen while you are talking](images/dispatcher-talking.png)

*The talkgroup panel is red while others hear you.*

You can also hold the **space bar**. It talks to the selected talkgroup, whose panel has a blue outline. Click a talkgroup panel to select it.

Two low tones mean that you are not being heard. Release the button, read the message on the screen and try again.

### Good to know

- **One at a time.** Only one person talks in a talkgroup at a time. You cannot interrupt another user.
- **You can interrupt a radio.** Your talk button takes priority over a call from a radio. Avoid it: someone who is transmitting on an ordinary radio cannot hear you.
- **There is a time limit.** One turn can last 3 minutes, or 2 minutes when the talkgroup has a radio. After that you must release and press again.
- **Stay on the page.** If you switch to another window while talking, your turn ends.

## What the screen tells you

| Text | Colour | Meaning |
| --- | --- | --- |
| Idle | None | Nobody is talking |
| Receiving, and a name | Green | You hear this person or radio |
| You are talking | Red | Others hear you |
| Busy, and a name | Yellow | You pressed the button, but this person is already talking |
| Offline | None | You have no connection. It comes back by itself |

A talker's name is their cluster handle. Their RHA68 handle or callsign follows in brackets, and then their location or role.

Under **Radios**, each talkgroup panel shows the state of its radios:

| Text | Meaning |
| --- | --- |
| ready | The radio is working and quiet |
| receiving | The radio hears a call |
| transmitting | The radio is sending |
| offline | The radio node has no connection. Tell the radio node admin |
| radio interface missing | The radio node works but cannot find its radio card. Tell the radio node admin |

Under **Dispatcher terminals** you see who is connected to the talkgroup right now, with their location or role. Your own row says *this terminal*. A user who can only listen is marked *listens only*. Someone signed in on two devices appears twice.

## Change a radio's channel

1. Find the radio in its talkgroup panel.
2. Choose the new channel from the list.

The list shows the new channel once the radio has changed. You cannot change the channel while the radio is transmitting. If you see the channel number but no list, you do not have the right to change it.

The change affects everyone who uses that radio, so tell the others first.

## Use a phone or tablet

### Today: the phone's browser

The same web address works in a phone's browser, with the same buttons. Keep the page open and the screen on. If you lock the phone or switch to another app, talking ends and the sound may stop.

![The dispatcher screen in a phone-sized window](images/dispatcher-phone.png)

*Left: receiving another user. Right: that user is still talking, so the talk button does not work.*

This has been checked in a phone-sized browser window, but not yet on real phones.

### Planned: the Android app

An Android app is being built. It will be a mobile dispatcher terminal: sign in, listen, talk and change channels. The aim is that it also keeps the sound on with the screen off, and works with a Bluetooth headset's talk button. This guide will get step-by-step instructions when the app is ready to install.

## Finish

Choose **Sign out**, especially on a shared computer. You are signed out automatically 12 hours after signing in. You may also have to sign in again after the system has been updated.

## If something goes wrong

| Problem | What to do |
| --- | --- |
| No sound | Check the talkgroup's volume, the computer's volume and that the right headset is chosen. Then click anywhere on the page |
| The talk button is grey | The browser cannot use the microphone. Allow it in the browser's settings for this page, then reload |
| "Someone else is talking" | Wait until they have finished |
| "Your transmission was cut off" | You reached the time limit or the connection broke. Release and press again |
| "Offline, reconnecting…" | Check your internet connection. LFMconnect keeps trying by itself |
| "Too many tries" when signing in | Wait. The wait gets longer with each wrong try, up to 15 minutes |
| "This invitation has been used or has expired" | Ask a cluster manager for a new invitation |
| "You have no talkgroups yet" | Ask a cluster manager for access |
| Forgotten password | Contact a cluster manager. They send you a new invitation link, and you choose a new password |

If LFMconnect does not work, use your organisation's normal backup, such as a radio at hand or the phone.

## Planned features

These are in the design but not in the test version:

- Looking up another user's contact details by their cluster handle.
- Joining talkgroups together for a time, called a patch.
- Choosing another key or a foot pedal for talking.
- Listening to recordings, for those who get that right.
- A message on your screen when an emergency cross-connect starts and ends.
