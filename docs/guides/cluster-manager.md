**English** | [Suomi](../fi/guides/cluster-manager.md)

# LFMconnect: cluster manager guide

Version 0.18 · 24 December 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

A cluster manager, also called the cluster master, has the highest authority in LFMconnect. You create the cluster, guard its recovery key, and decide who gets access.

**About this version.** LFMconnect is in early testing. The steps in this guide work in the test version, unless a heading says *planned*. Where the design is still a proposal, the text says so.

**Which release.** The guide describes release 0.10.0. In release 0.9.0 and older ones, only you, the first cluster manager, can have an authenticator app. Otherwise releases 0.6.0 to 0.9.0 work in the same way. Release 0.5.1 and older ones do not say in the events that the password was right but the code wrong. Release 0.5.0 and older ones do not warn about [the GitHub token](#pass-on-the-warning-about-the-github-token). Release 0.3.0 and older ones do not have the talk time limit. Releases 0.1.0 and 0.1.1 do not have the network type TEST, the parrot or **Change access**.

## Who does what

| Role | Main tasks |
| --- | --- |
| Cluster manager | Creates the cluster, gives and removes rights, approves control nodes |
| Dispatcher | Listens, talks and changes channels |
| Talkgroup admin | Creates talkgroups and decides who may use them |
| Control node admin | Installs, updates and backs up the control node computers |
| Radio node admin | Adds, replaces and looks after radio nodes |

One person can hold several roles. **In the test version, the first cluster manager is the only one who can manage anything.** The other admin roles, and further cluster managers, are planned.

## Before you start

You need:

- An authenticator app on your phone.
- A printer, or pen and paper, for the recovery key.
- Three safe places, away from each other, for the parts of the key.
- The one-time setup link from the control node admin, and their help to open it. For safety, the setup page opens only on the control node itself or through a secure tunnel to it.

## Create the cluster

Do all the steps in one sitting. Nothing is saved until the last one succeeds.

### 1. Cluster and first cluster manager

1. Open the setup link.
2. Type a name for the cluster, for example the name of your organisation.
3. Fill in your own details. Other dispatchers will see your **cluster handle** when you talk.
4. Tick the network types you will use yourself. You can change this later with **Change access**.
5. Choose a password of at least 12 characters, then **Continue**.

### 2. Master recovery key

The recovery key is meant to save the cluster if every cluster manager loses access. It comes in three parts, and any two of them make the key. It is shown only once.

![The recovery key page with three example parts](images/setup-recovery-key.png)

*These parts are only an example. They come from a test cluster that no longer exists. Never photograph or email the real ones.*

1. Choose **Print the parts**, or copy them carefully by hand.
2. Choose **I have saved the parts**. They disappear from the screen.

### 3. Test the key and your authenticator app

1. Type any two parts from your saved copy.
2. Scan the QR code with your authenticator app.
3. Also write down the text key shown under the QR code, and store it as safely as the recovery key. **It is your only way back in if you lose the phone**, because the test version cannot yet use the recovery key.
4. Type the one-time code from the app and choose **Activate the cluster**.

Then put the three recovery key parts in three different places. Tell someone you trust where they are.

## Sign in

1. Open your cluster's web address, for example `https://lfmconnect.example.com`.
2. Type your email or cluster handle, your password and the one-time code from your app.
3. Choose **Start listening**, then **Management**.

Each code works once. If you have just used one, wait for the next.

## Add a talkgroup

Add talkgroups first, because users and radio nodes are connected to them.

1. Under **Management**, find **Add a talkgroup**.
2. Type a name that people recognise, for example `Rescue 1`.
3. Choose the network type, and then **Add talkgroup**.

| Network type | For |
| --- | --- |
| RHA68 | Radios on the RHA68 channels |
| HAM | Amateur radio |
| TEST | Test nets and practice |

The types are never mixed. A user hears a talkgroup only if they have its network type.

The test version cannot rename or remove a talkgroup, so check the name before you add it.

### Set the talk time limit

Each talkgroup has a talk time limit, so that a stuck button cannot block it. It is 1 minute at first.

1. Under **Management**, find the **Talkgroups** table.
2. Choose 15 seconds to 3 minutes under **Talk time limit**. It is saved at once and counts from the next call.

![The Talkgroups table](images/parrot-setting.png)

- **A dispatcher's call ends** at the limit. The page warns them 10 seconds before.
- **A radio that receives for longer is muted,** for dispatchers and for the other radios, until its channel is quiet. A stuck button on one radio then does not block the talkgroup.
- **A radio can have a shorter limit of its own,** which a radio node admin sets. The smallest limit in the talkgroup counts for everyone.

Choose a time that is long enough for your longest ordinary message, and tell the dispatchers when you change it.

After somebody has set a limit, the control node cannot go back to release 0.3.0 or older.

### Add a parrot for sound tests

A parrot is a helper that repeats what was said, so that people hear how they sound. Only a TEST talkgroup can have one.

1. In the same **Talkgroups** table, choose **Add** in the **Parrot** column.
2. **Remove** takes the parrot away again.

Half a second after a call ends, the parrot repeats up to 30 seconds of it to everyone in the talkgroup. It keeps the call in memory only until then, so nothing is recorded.

**If the talkgroup has a radio, the radio transmits what the parrot says.** Add a radio to a test talkgroup only when it may transmit without a person at the button. A parrot that hears only radios stops after five calls, until a dispatcher talks or 10 minutes pass.

## Add a user

![The form for adding a user](images/add-user.png)

1. Under **Management**, find **Add a user** and fill in the details. A user of RHA68 also needs an RHA68 handle.
2. Tick the network types the user may use. The user sees no talkgroups of other types.
3. Choose the role:
   - **Listener** can only listen.
   - **Operator** can listen and talk.
   - **Dispatcher** can also change radio channels.
4. Choose where the role applies: all talkgroups of the chosen network types, or one talkgroup.
5. Tick **Must use an authenticator app to sign in**. We recommend it for every role. See [Require an authenticator app](#require-an-authenticator-app).
6. Choose **Add and make an invitation**.
7. Send the invitation link to the user, and only to them. It works once, for 7 days.

![An example of an invitation link](images/invitation.png)

*This link is only an example and does not work. Never show a real one to anyone but the user.*

**Check the name, email, phone number and cluster handle before you add the user.** The test version cannot change them. If they are wrong, disable the user and add them again. The new account needs a different email and cluster handle, because the old ones stay reserved. Everything else in the form can be changed later.

## Change a user's access

1. Under **Management**, find the person in the **Users** table and choose **Change access**.
2. Change the network types, the role, the talkgroups, the RHA68 handle, the callsign, or whether the user must have an authenticator app.
3. Choose **Save access**.

![The form for changing a user's access](images/change-access.png)

If you take something away, it takes effect at once, even in the middle of a call. If you only add something, the user gets it when nobody is talking in their talkgroups. Their page connects again by itself.

You can change your own access in the same way, for example to join test talkgroups. Management rights stay as they are and cannot be changed here.

## Require an authenticator app

An authenticator app on the user's phone makes a new 6-digit code for each sign-in. Then nobody can sign in with only a stolen password. You decide for each user, with **Must use an authenticator app to sign in** in **Add a user** and in **Change access**.

- **With the tick,** the user cannot sign in without the app. They set it up on the web page, after choosing a password or at the next sign-in.
- **Without the tick,** the web page recommends the app at each sign-in, but the user can put it off.
- **Users with management rights** always need it, so you cannot change their tick.

**If you tick it for somebody who has no app yet, they are signed out at once,** even in the middle of a call. Agree on a time with them. Android users must first sign in on the web page, because the Android app cannot set it up.

The **Authenticator app** column in the **Users** table shows the state:

| State | Meaning |
| --- | --- |
| In use, required | The user has the app and must use it |
| In use | The user has chosen to use the app |
| Required, not set up yet | The user can do nothing before setting it up |
| Not in use | The user signs in with a password only |

## Help someone who cannot sign in

Use this when a user has forgotten their password or lost the phone with their authenticator app, or when an invitation was lost or has expired.

1. Make sure that the request really comes from that person, for example by calling the number in the **Users** table.
2. Choose **New invitation** on their row.
3. If the user already has a password, the button asks **End the current password?**, or **End the password and authenticator app?** Choose it again. The old password and the app stop working, and the user is signed out everywhere.
4. Send the new link to the user. It works once, for 7 days. The user chooses a new password and can set up the app again. If you require the app, they must.

![The Users table, with the button asking for confirmation](images/new-invitation.png)

You cannot do this for yourself. If you are the only cluster manager, keep your own password and authenticator key safe.

## Sign someone out at once

Use this when someone has lost a phone or left a shared computer signed in. Under **Management**, **Active sign-ins** shows every sign-in: who, on what device, and when it ends.

![The active sign-ins table](images/active-sign-ins.png)

1. Find the right row and choose **End now**. The connection breaks at once, and so does any transmission.
2. If someone else may know the password, or if the lost phone had the authenticator app, also choose **New invitation** for that user. With only **End now**, anyone who knows the password can sign in again.

Sign-ins in a browser end by themselves after 12 hours. In the Android app, ordinary dispatchers stay signed in for 30 days, and users with management rights for 12 hours. A lost phone can therefore stay signed in for weeks, so end its sign-in as soon as you hear about it.

## Remove someone's access

1. Under **Management**, find the person in the **Users** table.
2. Choose **Disable**.

The person is signed out at once. Do this as soon as someone leaves. **Enable** gives the access back, and the person must sign in again. You cannot disable yourself.

## See what has happened

**Latest events**, at the bottom of the management page, shows the 100 newest events: sign-ins, failed sign-ins, who talked, channel changes and management changes. Choose **Refresh** to update the page. Look at it regularly, and check any failed sign-ins you do not recognise.

**"Right password, wrong one-time code"** can mean that somebody else knows the password. Ask the user. If it was not them, [send them a new invitation](#help-someone-who-cannot-sign-in), so that they choose a new password and set up the app again.

![The latest events table](images/events.png)

## Pass on the warning about the GitHub token

Servers that were installed before 23 December 2026 may have a GitHub token, which they then needed to fetch new versions. The token is no longer needed. From 7 days before it expires, cluster managers see a warning above the talkgroups and under **Management**. From 2 days before that date, all other users see a shorter warning on the web page, which asks them to tell a cluster manager. **Dispatchers may therefore contact you.** The Android app does not show the warning.

![The warning about the GitHub token](images/token-warning.png)

*In this example, the control node is called "test".*

**Tell the control node admin.** They can remove the token instead of replacing it, as their guide tells. If nobody does, everything keeps working after the date, but updates can fail, so the control node misses security fixes.

## Protect people's information

Names, email addresses and phone numbers are personal data. Collect only what LFMconnect asks for, do not copy the user list elsewhere, and disable users who have left.

## If something goes wrong

| Problem | What to do |
| --- | --- |
| The setup link is not valid | The control node makes a new link each time it starts. Ask the control node admin for the newest one |
| "These parts do not make the recovery key" | Check your copy letter by letter. Make sure you typed two different parts |
| "The one-time code is wrong" | Set your phone's clock to automatic time, then wait for a new code |
| You lost both your phone and the saved text key | Nobody can manage the cluster in the test version. It has to be created again |
| You lost your phone | Add the saved text key to an authenticator app on another phone |
| Your account may be in someone else's hands | Ask the control node admin to stop the control node at once |

## Planned: more managers and stronger sign-in

- **Passkeys.** Cluster managers will sign in and approve changes with a passkey or a hardware security key. This must be in place before a second control node can join.
- **Several cluster managers.** At least two are recommended. You will also appoint the other admins and give each right separately.
- **Using the recovery key.** Two parts will let you recover a cluster that has lost its managers.

## Planned: approve a control node

A control node will join only when a cluster manager approves it. The proposed steps are:

1. The control node admin installs the new node and reads its fingerprint, a short code that identifies it, from its own screen.
2. You create a join code in LFMconnect. It works once, for about 15 minutes.
3. The new node uses the code. You compare the fingerprint on your screen with the one the admin reads to you.
4. If they match, you approve with your passkey. If they do not, refuse and find out why.

## Planned: when the control nodes lose contact with each other

If the network breaks in two, both sides will keep working with the radios and users they can reach. The proposed rules for managers are:

- You can always lock out an ordinary user at once.
- New users and rights given on the smaller side are temporary, until a cluster manager on the larger side approves them.
- Changes to cluster managers and control nodes need either more than half of the control nodes, or two cluster managers together.

## Planned: master sysops and emergencies

A master sysop is someone you trust with recording and emergency cross-connects. Only cluster managers can give this right, for one talkgroup or one network type.

An **emergency cross-connect** joins talkgroups of different network types for a limited time. The master sysop needs three things:

1. The master sysop right for both talkgroups.
2. A separate cross-connect right from you.
3. Authorisation from a fire service or law enforcement official. The official's name and organisation are recorded.

It lasts at most 24 hours, and everyone affected sees a message. Whether your cluster allows it at all is your decision.
