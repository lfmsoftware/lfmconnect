**English** | [Suomi](../fi/guides/dispatcher.md)

# LFMconnect: dispatcher guide

Version 0.32 · 31 December 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

As a dispatcher you listen to talkgroups, talk to them and change radio channels. You need only a computer with a web browser and a headset. You can also use an Android phone as a mobile dispatcher terminal.

**About this version.** LFMconnect is in early testing. The steps in this guide work in the test version, unless a heading says *planned*. No real radio has been tried with it yet, so do not rely on it for real operations.

**Which release.** The guide describes the first release after 0.15.1. Release 0.15.1 and older ones do not tell why the microphone does not work, and have no **Try again** button. In release 0.14.0 and older ones, you can talk at once in another talkgroup when you [lose the one you were connected to](#if-you-lose-a-talkgroup). Release 0.13.1 and older ones also do not go on to [another control node](#if-the-control-node-does-not-answer). In release 0.13.0 and older ones, the Android app does not have **Mute**, its talk button stays below the talkgroups when the phone is on its side, and turning the phone ends your call. Releases 0.10.0 to 0.12.0 are only in English, but otherwise they work in the same way. In release 0.9.0 and older ones, dispatchers also cannot set up an authenticator app. In release 0.5.1 and older ones, the Android app shows only the numbers of the channels. Release 0.5.0 and older ones show only the numbers of the radios' channels, without names or frequencies, and do not warn about the GitHub token. In release 0.4.0, the Android app also does not have **Press once to talk**, the time left or the radio timeout. Release 0.3.0 and older ones do not have the sticky talk button, the time left or the radio timeout on the web page either, and one turn can last 3 minutes, or 2 with a radio. Their Android app has no **Settings**: **Sign out** is at the top of its screen, and the short tone when you can talk may not be heard. Talking to several talkgroups at once is not in release 0.1.2 or older ones. Releases 0.1.0 and 0.1.1 also lack the parrot, the installation of the page as an app, and the control node's version at the top of the page. From release 0.1.2 on, that version is shown after the cluster's name.

## Words you will meet

| Word | Meaning |
| --- | --- |
| Talkgroup | A named group of people and radios that hear each other |
| Talkgroup panel | The area of the screen that belongs to one talkgroup |
| Cluster handle | Your short name in LFMconnect. Other dispatchers see it when you talk |
| Parrot | A helper in a test talkgroup that repeats what you said, so that you hear how you sound |
| Control node | The server that connects everyone. A cluster can have several |
| Radio node | The small computer next to a radio that connects it to LFMconnect |
| Network type | The kind of radio network, such as RHA68, amateur radio (HAM) or test nets (TEST). Different types are never connected in normal use |

## Prepare your computer

**Use an up-to-date Chrome or Edge.** LFMconnect has been tested in Chromium, the browser that both are built on.

| Browser | Choosing the speaker on the page | Tested with LFMconnect |
| --- | --- | --- |
| Chrome or Edge | Yes | In Chromium |
| Firefox | Yes, from version 116 | Not yet |
| Safari on a Mac | Yes, from version 18.4 | Not yet |

On a computer that you use for dispatching:

- **Allow the microphone for good.** When the browser asks, choose to allow it on every visit, not only this time.
- **Give LFMconnect its own window.** Then other tabs do not hide it. The easiest way is to install it as an app, as described below.
- **Keep the page awake.** In the settings of Chrome or Edge, search for **Always keep these sites active** and add your cluster's web address.
- **Turn off sleep mode** in the computer's power settings. A sleeping computer cannot receive calls.

### Install the page as an app

In Chrome and Edge you can install the page as an app. It then has its own window and icon.

1. Open the web address of your cluster.
2. Choose **Install as an app** at the top of the page. If you do not see the button, look for the installation in the browser's own menu or address bar.
3. Confirm in the browser's question.

The app is the same page and needs a network connection in the same way. The browser accepts the page as installable, but the installation itself has not been tried yet.

### Choose English or Finnish

The web page and the Android app follow the language of your browser or phone. To change it, press the button that names the other language:

- **On the web page,** it is at the top right. It says **Suomi** when the page is in English, and **English** when the page is in Finnish.
- **In the Android app,** it is on the sign-in screen under **Sign in**, and later under **Settings**.

Your choice is kept on that computer or phone. It does not change what others see, and names, such as those of talkgroups, stay as they were written.

## First time: choose your password

A cluster manager sends you an invitation link. It works once, for 7 days.

1. Open the link on your computer.
2. Choose a password of at least 12 characters and type it twice.
3. Choose **Save password**.

Do not write the password where others could find it. A password manager is the best place for the password.

### Set up an authenticator app

After you have saved the password, the page helps you to set up an authenticator app on your phone. The app makes a new 6-digit code for each sign-in, so nobody can sign in as you with only your password. **We strongly recommend it.** Your cluster manager can also require it.

![The page for setting up an authenticator app](images/authenticator-setup.png)

*This QR code and key are only examples. Never show your own to anyone.*

1. Install an authenticator app on your phone, if you have none. Any app that makes 6-digit codes works, for example Google Authenticator or Microsoft Authenticator.
2. In the app, add an account and scan the QR code on the page. If you opened the page on the same phone, type the key under the QR code in the app instead.
3. Type the code that the app shows, and choose **Finish**.

If the app is not required, you can choose **Not now**. The page then reminds you above the talkgroups each time you sign in. Choose **Set it up** there when you have time, and type your password again.

If the app is required later, you are signed out, and the page asks you to set it up at your next sign-in.

## Start listening

1. Open the web address of your cluster, for example `https://lfmconnect.example.com`.
2. Sign in with your email or cluster handle and your password. If you use an authenticator app, also type the code that it shows. Otherwise leave the one-time code empty.
3. Choose **Start listening**.
4. When the browser asks to use the microphone, allow it. The microphone is sent only while you talk. If it does not work, the page tells why, and you can choose **Try again** when you have put it right.
5. In **Location or role**, type where you are or what you do, for example `Station 2, desk 1` or `Shift leader`. Other dispatchers in your talkgroups see it.

The browser remembers your location or role on this computer. Change it when you move or hand over, and leave it empty if you do not want to show anything. LFMconnect never reads your position from the device.

You now hear all your talkgroups at the same time. Set how loud each one is with its **Volume** slider, or silence one with **Mute**. The button turns yellow and says **Muted** until you press it again. Use a headset, because sound from a loudspeaker can get back into your microphone.

![The dispatcher screen while the radio Hilltop is receiving](images/dispatcher-receiving.png)

*Each talkgroup has its own panel on the screen, with its radios and dispatcher terminals. Here the radio Hilltop is receiving a call in Rescue 1.*

## Set up your sound

Do this before your first turn, and whenever you change headsets. Choose **Sound settings** above the talkgroup panels to open them.

![The sound settings](images/sound-settings.png)

1. Under **Microphone** and **Speaker**, choose your headset.
2. Choose **Test speaker**. You should hear two low tones. Set **Volume of everything** to suit you.
3. Speak normally and look at **Your voice**. Move **Microphone level** until the bar stays green while you speak.
4. Choose **Test microphone** and speak for 3 seconds. You then hear your own voice. Nobody else hears the test.

The browser remembers these choices on this computer.

- **Firefox** may show only the default speaker at first. Choose **Other speakers…** to pick another.
- **Some browsers cannot choose the speaker,** for example on Android phones. The page then says so. Choose the speaker in the computer's own sound settings.
- **If your headset is unplugged while you talk,** your turn ends, so that you do not talk without being heard. LFMconnect changes to the default microphone and tells you. When you plug the headset in again, it is used again.

## Talk

1. Check that nobody is talking in the talkgroup.
2. Hold down **Hold to talk**.
3. Wait for the short high tone and the text **You are talking**. Then speak.
4. Release the button when you have finished, or before the time runs out.

![The dispatcher screen while you are talking](images/dispatcher-talking.png)

*The talkgroup panel is red while others hear you. The time left is on its right side.*

You can also hold the **space bar**. It talks to the talkgroup marked **CONNECTED**, whose panel has a blue frame. Click a talkgroup panel to connect to it. You hear all your talkgroups, whichever one is connected.

Two low tones mean that you are not being heard. Release the button, read the message on the screen and try again.

### Know your time limit

Each call has a time limit, so that a stuck button cannot block a channel. It is 1 minute, unless a manager has chosen another limit for the talkgroup or for one of its radios. In a call to several talkgroups, the smallest limit counts.

- The panel shows the **time left** while you talk. Two short tones and a yellow background warn you 10 seconds before the end.
- At the end the page says **Your talk time ended**. Release the button and press again if you have more to say.

### Talk without holding the button

Tick **Sticky talk button** above the panels. Now one press starts to talk, and the next one stops. It works with the space bar too, and the browser remembers your choice.

![A sticky call with 4 seconds left](images/dispatcher-sticky.png)

*The sticky talk button is on, and the time is about to end.*

- **Look at the panel after you press.** You stay on the air until you press again or the time ends.
- **You can work in another window** beside the page, and the call goes on. It ends if the page is hidden, for example when you change the browser tab or minimise the window.
- **After a call has ended by itself,** the page ignores presses for 1 second, so that you do not start again by mistake.

### Talk to several talkgroups at once

You can send one call to several talkgroups, also of different network types. You need the right to talk in each of them.

1. Hold **Ctrl** and click the panel of each talkgroup you want to add. On a Mac, use **Cmd**. You can also choose **Connect** in the panel, for example on a touch screen.
2. Check that every talkgroup you want is marked **CONNECTED**, and no others. The page lists them above the panels.
3. Hold the space bar, or the talk button of any connected talkgroup, and talk. The button says how many talkgroups you talk to.

![Two connected talkgroups](images/dispatcher-connected.png)

*Rescue 1 and Test net are connected. One call reaches both.*

To remove one, Ctrl+click it again or choose **CONNECTED**. To go back to a single talkgroup, click its panel without Ctrl. The talk button of a talkgroup that is not connected also goes back to that one only.

- **Only your voice goes to all of them.** The talkgroups do not hear each other, so someone may answer in one without the others knowing. Say who you are calling.
- **You hear nothing while you talk to several.** This keeps sound from one network out of the others. You hear everyone again when you release.
- **A busy talkgroup is left out.** Its panel says **Busy**, and the page says **Your call does not reach** and its name. It does not join later in the same call. Call it again when it is free.
- **After you reload the page,** only one talkgroup is connected.

![A call that does not reach a busy talkgroup](images/dispatcher-connected-busy.png)

*Test net is busy, so only Rescue 1 hears this call.*

The Android app talks to one talkgroup at a time. This function has not been tried with a real radio, on a Mac or on a touch screen.

### If you lose a talkgroup

A cluster manager can delete a talkgroup or remove you from it, even while you talk. If you were connected to it, **you cannot talk until you choose a talkgroup again**, so that your next call does not go to the wrong people. You still hear your other talkgroups.

- **In a browser,** the talk buttons are grey, and a line above the panels tells you to choose **Connect** in one of them.
- **In the Android app,** the button says **Choose a talkgroup**. Tap a talkgroup panel.

If you had connected several talkgroups and lose one, choose all of them again.

This has been tried in a browser, but not yet in the Android app.

### Good to know

- **One at a time.** Only one person talks in a talkgroup at a time. You cannot interrupt another user.
- **You can interrupt a radio.** Your talk button takes priority over a call from a radio. Avoid it: someone who is transmitting on an ordinary radio cannot hear you.
- **Stay on the page.** If you switch to another window while you hold the button, your turn ends.

### Test your sound with the parrot

A test talkgroup, marked **TEST**, can have a parrot. If you do not see one, ask a cluster manager.

1. Hold **Hold to talk** in the test talkgroup, say a few words and release.
2. Half a second later the parrot repeats what you said, up to 30 seconds. The panel shows **Receiving: Parrot**.
3. If you sound weak or distorted, change the microphone level under **Sound settings** and try again.

![A test talkgroup while the parrot is talking](images/dispatcher-parrot.png)

*The parrot in the talkgroup Test net is repeating a call.*

You can talk over the parrot at any time. Everyone in the talkgroup hears it, and **every radio in the talkgroup transmits it on the air**. The parrot keeps your call only until it has repeated it.

If only radios talk, the parrot stops after five calls. It starts again when a dispatcher talks, or after 10 minutes.

## What the screen tells you

| Text | Colour | Meaning |
| --- | --- | --- |
| Idle | None | Nobody is talking |
| Receiving, and a name | Green | You hear this person or radio |
| You are talking | Red | Others hear you |
| Busy, and a name | Yellow | You pressed the button, but this person is already talking |
| Radio, its name and PTT timeout | Yellow | This radio has received for longer than the time limit, so it is muted. See below |
| Offline | None | You have no connection. It comes back by itself |

A talker's name is their cluster handle. Their RHA68 handle or callsign follows in brackets, and then their location or role.

Under **Radios**, each talkgroup panel shows the state of its radios:

| Text | Meaning |
| --- | --- |
| ready | The radio is working and quiet |
| receiving | The radio hears a call |
| transmitting | The radio is sending |
| PTT timeout, muted until the channel clears | The radio has received for too long without a pause |
| offline | The radio node has no connection. Tell the radio node admin |
| radio interface missing | The radio node works but cannot find its radio card. Tell the radio node admin |

**If a radio is muted,** somebody's talk button may be stuck, or something disturbs the channel. You do not hear that radio, and its call does not go to the other radios. The talkgroup is free for others. The radio comes back by itself when its channel is quiet.

![A radio that is muted](images/radio-timeout.png)

*The radio Hilltop has received for longer than the limit.*

Under **Dispatcher terminals** you see who is connected to the talkgroup right now, with their location or role. Your own row says *this terminal*. A user who can only listen is marked *listens only*. Someone signed in on two devices appears twice.

## Change a radio's channel

The talkgroup panel shows the name and frequency of the channel that each radio is on, if a manager has written them down. If the channel has a tactical name, it comes first and the official name follows in brackets: **SAR OPS 1 (RHA CH12), 71.625 MHz**. A tactical name belongs to one radio, so **use the official name** when you talk to people who use another radio.

![The channel list of the radio Hilltop](images/dispatcher-channel.png)

1. Find the radio in its talkgroup panel.
2. Choose the new channel from the list.

The panel shows the new channel once the radio has changed. You cannot change the channel while the radio is transmitting. The list has only the channels that a manager has written down. If nobody has written any, it shows plain numbers.

- **A radio without a list** stays on the channel that somebody has set on it by hand, or you do not have the right to change it. The page does not notice if somebody turns the knob on the radio, so ask if you are not sure.
- **"Listening only"** means that the radio does not transmit on this channel. If you talk, the other dispatchers hear you, but nobody hears you over that radio. The panel still says **You are talking**.

The change affects everyone who uses that radio, so tell the others first.

## Use a phone or tablet

### In the phone's browser

The same web address works in the browser of any phone or tablet, with the same buttons. Keep the page open and the screen on. If you lock the phone or switch to another app, talking ends and the sound may stop.

![The dispatcher screen in a phone-sized window](images/dispatcher-phone.png)

*Left: receiving another user. Right: that user is still talking, so the talk button does not work.*

This has been checked in a phone-sized browser window, but not yet on real phones.

### The Android app

The app is a mobile dispatcher terminal for phones with Android 8 or newer. It keeps playing your talkgroups when the screen is off.

**The app is in early testing.** It has been tried mostly on a simulated Android phone, and only briefly on a real one. The short tone when you can talk has been heard on a real phone. The other tones have not been checked there. Volume, location or role, and the one-time code are in the app but have not been tried even there. Do not rely on it for real operations.

**Install the app**

1. If you have an earlier test build of the app, uninstall it first.
2. On the phone, open the project's [releases page](https://github.com/lfmsoftware/lfmconnect/releases).
3. Under the newest release, download `lfmconnect-android_` with the version number and `.apk` at the end. Do not install the app from anywhere else.
4. Open the file. Android asks if it may install apps from this source. Allow it, and choose to install.

To update, install the newer file in the same way. It replaces the old version, and you stay signed in. To see the version, choose **Settings** and then **About**.

**Sign in**

1. If you have a new invitation, first open its link in a web browser, choose your password and set up [an authenticator app](#set-up-an-authenticator-app). The LFMconnect app cannot do this.
2. Open the app. Type the web address of your cluster, for example `lfmconnect.example.com`, your email or cluster handle, and your password. Fill in the one-time code only if you use an authenticator app.
3. Choose **Sign in**. Allow the microphone, so that you can talk, and notifications, so that you see if listening stops.

If the app shows **Unknown certificate**, choose **Cancel** and ask the control node admin. Continue only if they confirm the code on the screen.

**Listen and talk**

![The Android app](images/android-app.png)

*Left: receiving the radio Hilltop, but Rescue 1 is muted on this phone. Top right: you are talking, with 24 seconds left, and **Press once to talk** is on. This picture is from an older release, so it does not have **Mute**. Bottom right: the phone on its side, just after the talk button was pressed.*

1. Tap a talkgroup panel to choose it. Its name appears above the large button.
2. Hold **Hold to talk**. Wait for the short tone and the text **Talk now**, then speak. The button shows the time left.
3. Release the button when you have finished.

Two short tones warn you 10 seconds before the time runs out, or closer to the end if the limit is under 30 seconds. Two low tones mean that nobody hears you. The tones follow the phone's media volume.

Set how loud each talkgroup is with its **Volume** slider, or silence one with **Mute**. The button turns yellow and says **Muted** until you tap it again. The phone remembers this, also after the app has been closed. The panel still shows when somebody talks in a muted talkgroup.

**You can turn the phone on its side.** The talk button is then beside the talkgroups. While you hold the button, the screen does not turn. With **Press once to talk**, your call goes on when you turn the phone.

Tap **Set your location or role** to tell others where you are or what you do.

Each radio's channel is on a line of its own, with the same names, frequency and "listening only" as in the browser. **To change the channel, tap that line** and choose from the list. You cannot change it if the line is grey.

![Changing a channel in the Android app](images/android-channel.png)

*Left: tap the channel of the radio Hilltop. Right: choose the new one. Nobody has written down the channels of Harbour, so it shows a number. The names and the frequency are examples.*

**Settings**

Choose **Settings** at the top right.

| Setting | What it does |
| --- | --- |
| **Beep when I can talk** | A short high tone when your turn starts. On at first |
| **Press once to talk** | One press starts to talk, and the next one stops. Off at first |
| **Location or role** | What other dispatchers see next to your name |
| **Suomi** | Changes the app to Finnish. In Finnish, the button says **English** |
| **About** | The version and the licences |
| **Sign out** | Stops listening on this phone |

![The settings of the Android app, and a muted radio](images/android-settings.png)

*Left: the settings. Right: the radio Hilltop is muted.*

With **Press once to talk**, look at the button after you press. You stay on the air until you press again, your time runs out or you leave the app. After a turn has ended by itself, the app ignores presses for 1 second.

**Good to know**

- **Keep the app on the screen while you talk.** Your turn ends if the screen turns off, another app opens or a phone call starts.
- **The time limit is the same as in the browser.** The time left and the timeout of a radio are shown only if the control node has release 0.4.0 or newer.
- **If your turn is cut off,** the button says **Release the button**. Release it and press again.
- **"Radio Hilltop PTT timeout"** on a talkgroup means that the radio Hilltop is muted, as described under [What the screen tells you](#what-the-screen-tells-you).
- **You stay signed in for 30 days,** or for 12 hours if you have management rights. A notification warns you one day before the 30 days end, or one hour before the 12 hours end. Sign out and in again before that, or the phone stops listening.
- **If a cluster manager ends your sign-in,** the phone stops listening at once and shows a notification. It does not connect again until you sign in.
- **After the phone restarts,** open the app again. It does not start by itself.

The app cannot yet use a headset's talk button, talk with the screen off, or manage users and radios.

## Finish

Choose **Sign out**, especially on a shared computer. In the Android app it is under **Settings**. In a browser you are signed out automatically 12 hours after signing in. The Android app keeps you signed in longer, as described above. A cluster manager can also sign you out. If the system is restarted or updated, the sound breaks for a moment, but you stay signed in.

After an update, an open page says **The control node has been updated**. Choose **Reload** when nobody needs you, and then **Start listening**. You hear nothing between the two.

![The message after an update](images/page-updated.png)

### If the control node does not answer

If your cluster has several control nodes, the web page and the Android app go on to another one by themselves, usually within seconds. You do not need to sign in again.

- **A call that is going on ends.** Wait until you are connected, and press again.
- **The page says "The control node does not answer"** while it looks for another one. At the top it then says **Connected to** and the name of the other one.
- **You may not hear every radio.** If the control nodes have also lost each other, you reach only the users and radios on your side.
- **The page stays on the other control node** until you load it again. This is not urgent.

If you are not signed in, the page may not open at all, or it shows links to the other control nodes. Open one of them and sign in as usual. In the Android app, sign in with the address of another control node. **Ask your cluster manager for these addresses beforehand,** and keep them where you find them without LFMconnect.

If the page says **The cluster has a new control node**, choose **Reload** when nobody needs you, and then **Start listening**.

This has been tried in a browser on one computer, but the Android app has not been tried with several control nodes on a phone.

### If the page warns about a GitHub token

Some servers still have a token that they once needed to get new versions. If it is still there 2 days before it expires, the web page shows a warning above the talkgroups. **Tell a cluster manager, and carry on as usual.** Everything keeps working, also after the date. The Android app does not show the warning.

![The warning that dispatchers see about the GitHub token](images/token-warning-dispatcher.png)

*In this example, the control node is called "test".*

## If something goes wrong

| Problem | What to do |
| --- | --- |
| No sound | Check that the talkgroup is not muted, also in the Android app. Then, in a browser, open **Sound settings**, check the speaker and the volume, and choose **Test speaker**. Check the computer's own volume too |
| The talk button is grey or says **No microphone**, or the page says "You can listen but not talk" | The browser cannot use a microphone. The page tells why above the talkgroups. Connect or allow the microphone, and choose **Try again**. On Windows, also check **Settings > Privacy & security > Microphone**, where desktop apps need permission too. If a line above the panels says that you can no longer talk in a talkgroup, choose **Connect** in another one |
| The space bar does not talk after you ticked a box or chose from a list | Click an empty part of the talkgroup panel. Releases from 0.6.0 on do not have this fault |
| Others hear you badly | Open **Sound settings**. Check that the right microphone is chosen, set its level and use **Test microphone** |
| "The microphone you chose is not available" | Your headset is disconnected, so the default microphone is used. Connect the headset again or choose another |
| "Someone else is talking" | Wait until they have finished |
| "Your call does not reach …" | That talkgroup is busy. The others hear you. Call it again when it is free |
| "Choose a talkgroup" on the talk button of the Android app | You have lost the talkgroup you talked in. Tap another one. See [If you lose a talkgroup](#if-you-lose-a-talkgroup) |
| "Your talk time ended" | You reached the time limit. Press again to go on |
| "Your transmission was cut off" | The connection broke, or a radio ended the call. Release and press again |
| Your call stays on after you release the button | **Sticky talk button** is ticked, or **Press once to talk** is on in the Android app. Press again to stop |
| No tones in the Android app | Turn up the phone's media volume. Check **Beep when I can talk** under **Settings** |
| "Offline, reconnecting…" | Check your internet connection. LFMconnect keeps trying by itself |
| "The control node does not answer" | Wait a moment. If it does not help, open one of the links in the message. See [If the control node does not answer](#if-the-control-node-does-not-answer) |
| "Too many people are signing in right now" | Wait a moment and try again |
| "Too many tries" when signing in | Wait. The wait gets longer with each wrong try, up to 15 minutes |
| "This invitation has been used or has expired" | Ask a cluster manager for a new invitation |
| "You have no talkgroups yet" | Ask a cluster manager for access |
| You lost your phone or computer | Tell a cluster manager at once. They can sign it out at once. If someone may know your password, ask for a new invitation too |
| "You must use an authenticator app" in the Android app | Sign in on the web page of your cluster and set it up there. Then sign in to the Android app with a code |
| "The name, password or one-time code is wrong", although the password is right | Set your phone's clock to automatic time, and wait for a new code. Each code works once |
| You lost the phone with your authenticator app | Tell a cluster manager at once. They send you a new invitation, and you choose a new password and set up the app again |
| Forgotten password | Contact a cluster manager. They send you a new invitation link, and you choose a new password |

If LFMconnect does not work, use your organisation's normal backup, such as a radio at hand or the phone.

When you report a fault, tell the name and version of the control node. They are at the top of the page, after the cluster's name.

## Planned features

These are in the design but not in the test version:

- Looking up another user's contact details by their cluster handle.
- Joining talkgroups together for a time, called a patch.
- Choosing another key or a foot pedal for talking.
- Listening to recordings, for those who get that right.
- A message on your screen when an emergency cross-connect starts and ends.
