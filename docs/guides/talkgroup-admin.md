**English** | [Suomi](../fi/guides/talkgroup-admin.md)

# LFMconnect: talkgroup admin guide

Version 0.8 · 26 December 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

A talkgroup admin looks after one or more talkgroups: what they are called, which radios belong to them, and who may listen and talk.

**About this version.** The talkgroup admin role is proposed in the design but does not exist in the test version. Until it does, a cluster manager makes these changes. Use this guide today to plan your talkgroups and to ask for the right changes.

**Which release.** The guide describes the first release after 0.14.0. Release 0.14.0 and older ones cannot rename or delete a talkgroup, or remove a user from only one. Release 0.3.0 and older ones also do not have the talk time limit. Releases 0.1.0 and 0.1.1 cannot change the access of an existing user, and do not have the network type TEST or the parrot.

## What the role covers

| Task | Test version | Planned |
| --- | --- | --- |
| Create a talkgroup | Cluster manager | Talkgroup admin |
| Rename or delete a talkgroup | Cluster manager | Talkgroup admin |
| Give a new user access | Cluster manager | Talkgroup admin |
| Change or remove a user's access | Cluster manager | Talkgroup admin |
| Set the talk time limit | Cluster manager | Not decided |
| Add a parrot to a test talkgroup | Cluster manager | Not decided |
| Let several people talk at once | Not possible | Talkgroup admin |
| Turn on recording | Not possible | Master sysop |
| Emergency cross-connect | Not possible | Master sysop with the cross-connect right |

The role will apply only to the talkgroups or the network type you have been given.

## How a talkgroup works

A talkgroup is a named group of people and radios that hear each other.

- When one member talks, everyone else in the group hears it, and every radio in the group transmits it.
- One member talks at a time. A user can interrupt a call from a radio, but not another user.
- Every talkgroup has one network type, such as RHA68, amateur radio (HAM) or test nets (TEST). Only radios and users of that type can join. This can never be changed later.

So two radios in the same talkgroup are linked: a call heard by one is sent out by the other. Put radios in the same group only when you want that.

## Plan your talkgroups

Before you ask for a talkgroup, decide:

1. **Purpose.** What is it for? One purpose for each group keeps traffic easy to follow.
2. **Name.** Choose a short name that people say on the air, for example `Rescue 1` or `Logistics`.
3. **Network type.** RHA68, HAM, or TEST for tests and practice.
4. **Radios.** Which radio nodes belong to it? In the test version, each radio belongs to one talkgroup and cannot be moved.
5. **People.** Who only listens, who talks, and who may change channels?

Keep the number of groups small. Dispatchers hear all their groups at once.

### What to send to the cluster manager

| Information | Example |
| --- | --- |
| Talkgroup name | Rescue 1 |
| Network type | RHA68 |
| Radio nodes | Hilltop |
| Listeners | Liisa Example |
| Operators, who listen and talk | Matti Example |
| Dispatchers, who also change channels | Pekka Example |

A new user also needs an email address, a phone number, a cluster handle and, for RHA68, an RHA68 handle. Send these privately, because they are personal data.

## Create a talkgroup and give access

A cluster manager does this under **Management**. If you have that role too:

1. Find **Add a talkgroup**, type the name, choose the network type and choose **Add talkgroup**.
2. Find **Add a user** and fill in the person's details.
3. Tick the talkgroup's network type.
4. Choose **Listener**, **Operator** or **Dispatcher**.
5. Under **Where**, choose **Only** and the talkgroup's name. The other choice gives access to every talkgroup of the network type.
6. Send the invitation link to that person.

![The form for adding a talkgroup](images/add-talkgroup.png)

For an existing user, choose **Change access** in the **Users** table instead. In the test version a user has one role, either in all talkgroups of their network types or in one talkgroup. A user with access to *all* talkgroups of a network type gets a new talkgroup automatically. A cluster manager can remove such a user from single talkgroups.

## Check that it works

1. Ask two members to sign in and choose **Start listening**.
2. One of them talks. The other should hear it and see the talker's cluster handle.
3. If the group has a radio, check that it shows **ready**, and then **transmitting** while someone talks.
4. Ask someone who should *not* have access to check that they cannot see the group.

### Choose the talk time limit

Each call ends at the talkgroup's talk time limit, so that a stuck button cannot block the group. It is 1 minute at first. A cluster manager can choose 15 seconds to 3 minutes for you. Think of your longest ordinary message, and tell the members the limit. A radio can have a shorter limit of its own, and the smallest one counts for everyone.

### Use a test talkgroup

A talkgroup of the type TEST is a safe place to practise. It can have a parrot, which repeats each call so that people hear how they sound. Everyone in the talkgroup hears the parrot, and every radio in it transmits what the parrot says. Members need the network type TEST, but no RHA68 handle.

## Change or delete a talkgroup

A cluster manager does this in the **Talkgroups** table under **Management**.

| To | Ask for | What happens |
| --- | --- | --- |
| Give the talkgroup a new name | **Rename** | Users, radios and settings stay |
| See who has access | **Users** | The list shows what each person may do |
| Take one person out | **Users**, then **Remove** | It works at once, even in the middle of a call. The person keeps their other talkgroups |
| Take that person back | **Users**, then **Let back in** | The person has the same rights as before |
| End the talkgroup | **Delete** | Its radios must be removed first. It cannot be undone |

## Look after your talkgroups

- Go through the list of people a few times a year. A cluster manager sees it under **Users** in the **Talkgroups** table. Ask for access to be removed when someone leaves.
- Agree on a backup for when LFMconnect does not work, such as a radio channel or phone number.
- Tell the members before you change anything.

## Planned: settings for each talkgroup

- **One or many talkers.** You will choose between one talker at a time, as today, and mixed sound, where several people are heard together. Mixed suits linked repeaters.
- **Members.** You will add and remove members yourself, and give rights to listen and talk.
- **Public listening.** Some talkgroups can be opened for anyone to listen to on a web page, without delay. Who approves this is not decided.

## Planned: recording

Recording needs the *master sysop* right, which only a cluster manager can give. You do not get it automatically as a talkgroup admin.

1. The person responsible for the talkgroup asks for recording.
2. A master sysop of that talkgroup approves it, sets how long recordings are kept, and turns it on.
3. Recordings are deleted automatically when that time ends.

Listening to recordings is a separate right, and each time is logged. Voice recordings are personal data, and the data protection rules must be settled before this feature is built.

## Planned: emergency cross-connect

An emergency cross-connect joins talkgroups of different network types, for example RHA68 and HAM, for a limited time. You need the master sysop right for *both* talkgroups, and a separate cross-connect right from a cluster manager.

1. Get authorisation from a fire service or law enforcement official.
2. Enter the official's name and organisation in LFMconnect.
3. Choose the two talkgroups and how long the connection lasts, at most 24 hours.
4. Turn it on. Everyone affected sees a message.
5. End it as soon as it is no longer needed. Otherwise it ends by itself when the time runs out.

Every use is logged and reported. A cluster may leave this feature out entirely.
