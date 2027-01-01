**English** | [Suomi](../fi/design/concept-plan.md)

# LFMconnect: high-level concept plan (draft)

Version 0.34 · Dec 22, 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or later (GPL-2.0-or-later).

## Vision and goals

LFMconnect is a secure, fault-tolerant radio-over-IP network. Small radio nodes sit next to physical radios and repeaters, a redundant control cluster joins them into talkgroups, and people listen, talk and manage from a browser or a phone app.

**First users and scale.** The first users are volunteer organisations in Finland using the RHA68 channel plan. Amateur radio and other networks may follow, kept strictly separate. The very first test setup is one control node and two dispatcher terminals talking to each other; the first radio node follows next. An Android client is developed at the same time and also serves as a mobile dispatcher terminal. The long-term ceiling is under 100 radio nodes and about as many talkgroups, with a handful of authorised users per radio.

**Goals**

- Connect any analog-interfaced radio: Motorola CM360 first, generic FM mobile and base radios, and FM repeaters, with DMR and others later.

- Organise all audio in **talkgroups**: named groups of radios, repeaters and users that hear each other. A radio can be in one talkgroup or several.

- Support full-duplex repeaters as well as ordinary half-duplex radios, so linked repeaters behave like one wide-area system.

- Keep working when parts fail: any control node runs standalone, and a radio node keeps its local radio usable when the network is down.

- Fine-grained access per user, per talkgroup and per radio: listen, transmit (PTT) and change channel.

- Change radio channels and read squelch (carrier) status remotely through the radio’s accessory connector.

- Manage and update every radio node remotely.

- Simple enough for non-technical users: one big PTT button per talkgroup, clear status, no radio jargon on the main screen.

**Out of scope for version 1:** programming radios (codeplug read and write), recording, replay and public listening, emergency cross-connect, linking by DTMF, several people talking at once, CTCSS decoding on receive, full-duplex repeaters, DMR, SIP and telephone interconnect, the iPhone app, some Android features, the ESP32-S3 node, and encrypted digital voice modes. The agreed v1.0.0 requirements are under Phased roadmap. All except radio programming and encrypted voice are planned for after v1.0.0. GPS or location tracking is left out at this stage (decided).

**Guiding principles**

1.  Security by default: zero-trust networking, everything authenticated and encrypted, least privilege.

2.  No single point of failure, and graceful degradation rather than total outage.

3.  One radio abstraction: every radio type plugs in through a driver with the same interface.

4.  Boring, proven technology over novelty.

5.  Hardware-agnostic: different node computers (Raspberry Pi, x86 thin clients, mini PCs) and different radio interface cards (USB cards, Raspberry Pi HATs) are all supported through profiles, not locked to one product.

**Open source under the GPL.** LFMconnect is free software under the GNU General Public License, version 2 or later (GPL-2.0-or-later). The source code, interface designs and documentation are public, and the project is not sold. The design prefers hardware anyone can buy off the shelf. See Licensing.

## Decisions so far

| Decided | Decision |
|---|---|
| 20 Dec 2026 | First users are volunteer organisations on the RHA68 channel plan. Amateur radio and other networks may be added later as separate network types |
| 20 Dec 2026 | Different network types are never connected together. A special emergency cross-connect mode may be designed, with care |
| 20 Dec 2026 | First test: one radio node, one control node and one dispatcher terminal, likely a web application. Phones come later. Long-term target under 100 radio nodes and about 100 talkgroups |
| 20 Dec 2026 | Start with simplex radios. Repeaters come much later, but the audio core and routing are designed for full duplex from day one |
| 20 Dec 2026 | Mixed or single-talker audio is a per-talkgroup option |
| 20 Dec 2026 | No radio programming. CM360 channel switching (up to 7 channels, enough) and squelch go through the accessory connector |
| 20 Dec 2026 | Open source and not sold. Licence changed to the GPL on 22 Dec 2026 (see below) |
| 20 Dec 2026 | Control nodes run as containers, on standalone computers or cloud instances alike |
| 20 Dec 2026 | Recording and replay are wanted, with tight access control. Some talkgroups may be openly monitorable |
| 20 Dec 2026 | Remote operation of RHA68 radios is possible under a fixed base-station licence from Traficom |
| 20 Dec 2026 | Emergency cross-connect: authorised by any fire service or law enforcement official (organisation and person recorded), activated only by master sysops |
| 20 Dec 2026 | Recording is requested by the talkgroup’s or radio node’s authorisation owner and activated only by master sysops |
| 20 Dec 2026 | Kauto owns the copyright and project name for now; a later transfer to a radio club or similar body is possible. Licence decided on 22 Dec 2026: GPL-2.0-or-later |
| 20 Dec 2026 | Future repeaters are assumed to have a controller or link port with COS and audio |
| 20 Dec 2026 | Emergency cross-connect lasts at most 24 hours at a time; all users of affected radio nodes and talkgroups get a UI message |
| 20 Dec 2026 | Public listening on authorised talkgroups has no delay |
| 22 Dec 2026 | Licence: GNU GPL (version decided later the same day: GPL-2.0-or-later; see Licensing). GPL allows commercial use, and the earlier non-commercial requirement is removed |
| 22 Dec 2026 | Control nodes authorised to work together form an LFMconnect cluster. A new control node joins only when a power user with cluster management right authorises it securely |
| 22 Dec 2026 | Power users hold management rights granted individually; first rights: cluster management and radio node management |
| 22 Dec 2026 | Rights form a tree; one user can hold any mix. Master sysop is a right on a talkgroup or network type. Emergency cross-connect needs master sysop on both talkgroups plus a cross-connect right granted by a cluster manager to that master sysop |
| 22 Dec 2026 | Cluster managers have ultimate authority and appoint master sysops. A network-type right covers its talkgroups. Recording activation needs master sysop on that talkgroup |
| 22 Dec 2026 | User IDs are UUIDs tied to the home control node name |
| 22 Dec 2026 | Rights changes made on a disconnected node may need approval from cluster managers elsewhere; fault tolerance matters, but hostile takeovers must be prevented |
| 22 Dec 2026 | Proposal: quorum or two co-signing cluster managers for control changes; management events signed by the person’s own key; offline recovery key |
| 22 Dec 2026 | Master recovery key created and verified before a cluster is activated. MFA for all users with admin rights; cluster managers must use a passkey or security key. Only the owner side can transmit through a radio node in the first version |
| 22 Dec 2026 | User profile: name, email, phone, optional callsign, RHA68 handle, cluster handle. Sign in with email or cluster handle |
| 22 Dec 2026 | Go for control node and radio node software. Development starts in a private GitHub repository; Licence GPL-2.0-or-later (decided 22 Dec 2026). Radio interface hardware stays open: one driver interface supports several card types, plus a simulated card (see radio interface considerations v0.5) |
| 22 Dec 2026 | Installation covers the base OS for both node types. Design documents and the repository contain no deployment details of actual clusters (domains, node names, providers) |
| 22 Dec 2026 | A front proxy such as Cloudflare’s free plan to be considered for the user web address |
| 22 Dec 2026 | Very first test: one control node and two dispatcher terminals. Android client starts now, also as a mobile dispatcher terminal. User guides for five roles: cluster manager, dispatcher, talkgroup admin, control node admin, radio node admin |
| 22 Dec 2026 | Dispatcher UI: each talkgroup is a panel (a dedicated area of the screen) showing its radios and other dispatcher terminals. Dispatcher terminals show a manually entered location or role name to other dispatchers; no GPS position at this stage |
| 22 Dec 2026 | Phone sign-ins last 30 days for ordinary dispatchers, 12 hours with admin rights. Control node admins can end a user’s sign-in and connection at once |
| 22 Dec 2026 | Network type TEST for test nets. Parrot test terminal that plays heard audio back into a talkgroup |
| 22 Dec 2026 | Dispatchers may talk to several talkgroups with one press, also across network types, with the talk right in each. Busy talkgroups are skipped and shown; received sound is silenced while talking to more than one |
| 22 Dec 2026 | Licence GPL-2.0-or-later, copyright Kauto Huopio OH2LFM, for everything in the repository including the documents |
| 24 Dec 2026 | ESP32-S3 radio node: bench prototype started (first recorded as a later idea). GPLv3 allowed for the finished ESP32 firmware only; LFMconnect’s own source stays GPL-2.0-or-later |
| 25 Dec 2026 | One main control node: users and rights change only there, any control node can block a user, and the recovery key moves the main role if it is lost for good. Replaces the quorum and two-manager proposal |
| 25 Dec 2026 | Web and Android terminals know all control nodes and move to another one by themselves |
| 25 Dec 2026 | v1.0.0 requirements and the list of work after v1.0.0 agreed (see Phased roadmap) |
| 31 Dec 2026 | The CM360 gets at most 4 channels, not 7: its accessory connector has only three programmable pins and one carries the squelch, leaving two channel lines |

## System architecture

The system has three layers. Users connect to any control node, control nodes replicate state with each other, and each radio node connects outward to two or more control nodes.

![System architecture · clients, control cluster, radio nodes, radios](images/system-architecture.png)

System architecture · clients, control cluster, radio nodes, radios

Because every layer has more than one path, losing a control node or a link moves traffic to another node instead of cutting a radio off. A SIP gateway can later join the cluster as one more audio participant.

## Radio node

A radio node is a small, appliance-like computer wired to one radio or repeater (or a few). It turns the audio and control lines into an authenticated, encrypted network endpoint, and it is managed entirely from the cluster.

**Supported equipment**

Every device connects through the same kinds of lines: receive audio, transmit audio, PTT, a squelch (carrier) signal, and optionally channel-select lines. A per-device profile tells the node which lines exist and how they behave.

| Equipment | Duplex | Control lines used | Notes |
|---|---|---|---|
| Motorola CM360 | Half | Audio in/out, PTT, squelch detect, channel select through the rear accessory connector | First target; pin functions are set once in the radio’s own programming |
| Generic FM mobile or base radio | Half | Audio in/out, PTT, squelch or carrier detect (COS), channel lines where the radio has them | Any radio with a data or accessory port; voice-activity detection as fallback when no COS pin exists |
| FM repeater | Full | Receive audio and COS (and CTCSS decode if available) from the receiver, transmit audio and PTT to the transmitter, through the repeater’s controller or link port | Receives and transmits at the same time, so the node keeps both audio paths open together |
| DMR and other digital radios | Half | Later phase, through their own interfaces | Same driver interface |

**Channel select and squelch via the accessory connector**

The CM360’s rear accessory connector has programmable pins. One or more are set up as a squelch-detect output, so the node knows exactly when the radio is receiving. Others are set up as channel-select inputs, so the node can switch channels by driving those lines through opto-isolators. Motorola’s CM service manual lists only three programmable pins, and one of them carries the squelch, so two binary-coded lines give at most 4 channels (accepted by Kauto on 31 Dec 2026). These lines are inputs to the radio, so they do not report the active channel back. The node tracks the commanded channel and shows it in the UI.

**Radio interface cards.** Radio nodes always connect to the radio through a dedicated interface card, either a CM108/CM119-class USB card or a Raspberry Pi HAT; the node computer’s own GPIO is never wired to the radio. The evaluation of interface options and the CM360 wiring are in a separate document, [LFMconnect: radio interface considerations](radio-interface-considerations.md).

**Hardware (proposed)**

| Part | Proposal | Why |
|---|---|---|
| Compute | Industrial Raspberry Pi Compute Module 4/5 carrier (eMMC, wide-range DC input, DIN rail), or a fanless x86/ARM industrial box | No SD card, survives vehicle and mast-site power |
| Audio | Off-the-shelf CM108/CM119-class USB radio interface (see radio interface considerations), with isolation transformers where the interface lacks them | Clean audio, ground-loop free, works for repeaters |
| Control I/O | Opto-isolated outputs for PTT and channel select; opto-isolated inputs for COS/squelch and CTCSS detect | Electrical isolation from the radio |
| Interface board | Small board per equipment family with the right connector cable and audio levels | One cable per radio type, no hand wiring |
| Power | 12 V supply shared with the radio, supercap or small UPS for clean shutdown | Avoids corrupted storage on power loss |
| Watchdog | Hardware watchdog enabled | Auto-recovery from hangs |
| Network | Ethernet first, optional LTE/5G modem as a backup link | Survives a site network outage |

**Software**

- Immutable, read-only OS image with A/B partitions (for example Mender, RAUC or balenaOS). An update writes the inactive slot, reboots into it, health-checks, and rolls back automatically on failure.

- Updates are signed, staged by the cluster in rings (lab node, canary nodes, then everyone), and can be paused per node.

- The node agent has a **radio driver** layer. Every equipment type implements the same interface: PTT, squelch/COS state, channel select, duplex mode, and status. One radio node can run several radios, each with its own interface card. The software has three layers: a common safety layer, a driver per family of cards, and a profile per card model, chosen and adjusted on the Management page. The first real driver, for the RIM-Lite USB card, is in development; with that card the CM360 stays on one channel, and channel switching needs a card with channel outputs (see radio interface considerations).

- A node never accepts inbound connections from the internet. It dials out to the cluster over mutual-TLS or WireGuard and keeps links to several control nodes at once.

- Local fallback: if every control node is unreachable, the node releases PTT, keeps logging, and resumes when a link returns. A repeater keeps repeating locally on its own.

## Control cluster

The cluster is 1 to N identical control nodes. Each holds a full copy of the configuration and can run the whole network alone. More nodes add capacity and survive failures, but no node is required.

**What a control node does**

- Terminates connections from radio nodes and clients, and authenticates every one.

- Runs the audio core: mixes and routes each talkgroup’s audio between its radios, repeaters and users.

- Decides who may transmit into each talkgroup, with priorities (dispatcher over field radio over DTMF-originated).

- Hosts the web UI and the API, user and permission management, the update server for radio nodes, audit logs and metrics.

**Two kinds of state, two sync strategies (proposed)**

| State | Examples | Sync approach | During a network split |
|---|---|---|---|
| Configuration | Users, roles, node inventory, channel plans, talkgroups and their members | Replicated to every node, change log with version vectors or a CRDT store; small clusters can use Raft (etcd-style) when a majority exists | Each side keeps working read-write; conflicts resolved on rejoin, with admin changes logged and flagged |
| Live session | Who is talking, active talkgroup sessions, which client is on which radio | Owned by the control node a radio is connected to, gossiped to peers | Each side runs the radios it can reach |

The important choice is that **a lone control node never stops serving** because it lacks a quorum. That rules out pure Raft for configuration, since a minority would become read-only. A multi-master, conflict-tolerant store is the better fit for “each node standalone”. This is a design proposal to validate in a prototype.

**Radio ownership.** Each radio node connects to two or more control nodes. One is the active owner of that radio’s audio and PTT, the others are hot standby. If the owner disappears, a standby takes over within a few seconds. A fencing token prevents two owners keying the same radio.

**Deployment.** Every control-node service ships as a container image, so the same release runs on a standalone mini PC at a dispatch site and on a cloud instance. A single Compose file (Docker or Podman) starts one node; no Kubernetes is needed at this scale. At under 100 radio nodes and talkgroups, one control node can carry the whole network, so extra nodes are for resilience, not capacity. A sensible production setup is three nodes: for example one cloud instance and two on-premises machines in different places.

## Management: clusters, power users and node authorisation

A group of control nodes authorised to work together is called an **LFMconnect cluster**. A control node becomes part of a cluster only when a power user with the cluster management right approves it, and every approval is logged.

**Power users and management rights**

Power users hold management rights. Each right is granted individually, so a new power user can get exactly the rights they need.

| Management right | Allows |
|---|---|
| Cluster management | Authorise and remove control nodes, change cluster-wide settings, manage backups |
| Radio node management | Enrol, configure, update and retire radio nodes |

Proposed rules: a power user can grant only rights they hold themselves; every grant and every management action is logged; MFA is required for all management actions. The list of rights is expected to grow. Candidates are user management, talkgroup management, software release management, recording approval and emergency cross-connect activation.

**Authorising a new control node (proposal)**

1.  On first start, the new control node creates its own key pair (in a TPM where available) and shows its key fingerprint, as text and a QR code, on its local console.

2.  A power user with cluster management right creates a single-use join token in the UI of any existing node. The token names the expected node and expires after a short time, for example 15 minutes.

3.  The new node connects to the existing node over TLS and presents the token.

4.  The existing node shows the new node’s key fingerprint. The power user checks that it matches the one on the new node’s console, then approves with MFA.

5.  The cluster issues the new node a certificate and adds a signed membership record to the replicated configuration. Peers accept connections only from nodes on the membership list.

6.  A power user can revoke a node at any time; its certificate is revoked and every peer drops it at once.

Optionally, a cluster can require two power users to approve each new control node. Radio nodes are enrolled the same way, by a power user with radio node management right.

**Rights form a tree**

All rights, management and operational alike, are granted at a point in one tree: the LFMconnect cluster, a network type (such as RHA68 or HAM), or a single talkgroup or radio node. The same user can hold any mix of rights anywhere in the tree.

![Rights tree · cluster, network types, talkgroups and radio nodes](images/rights-tree.png)

Rights tree · cluster, network types, talkgroups and radio nodes

A right granted at network-type level covers every talkgroup and radio node of that type. **Cluster managers hold the ultimate authority** in the system: they appoint master sysops and grant every other right.

**User identities.** Each user ID is a UUID tied to the user’s home control node, written as \<uuid\>@\<control-node-name\>. The home node creates the ID, so IDs are unique without any coordination, even during a network split. The identity record (credentials, passkeys, rights) is replicated to every control node, so the user can sign in anywhere, including when the home node is down. The node name stays part of the ID even if that node is later retired; it identifies where the user was created, not where they must connect.

**User profile.** The uuid@home-node ID stays the internal identity that rights and logs refer to. On top of it, every user has at least this basic information:

| Field | Required | Use |
|---|---|---|
| Name | Yes | Shown to managers and in the audit log |
| Email | Yes | Sign-in name; contact and notifications |
| Contact phone | Yes | Contact by managers, for example during an incident |
| Amateur radio callsign | Optional | Shown with the user on HAM talkgroups |
| RHA68 handle | Required for users with RHA68 rights (assumption to confirm) | Shown with the user on RHA68 talkgroups |
| Cluster handle (cluster user ID) | Yes | Shown on dispatcher workstations when the user talks from another dispatcher workstation; sign-in name |

A user signs in with either their email or their cluster handle, plus their password or passkey and MFA where their rights require it. Both sign-in names must therefore be **unique across the whole cluster**, compared without regard to letter case.

**Sign-in duration (decided).** On phones, an ordinary dispatcher’s sign-in lasts 30 days, so a mobile terminal keeps listening through long duties. Anyone with admin rights signs in again after 12 hours. A control node admin can end any user’s sign-in and drop their connection at once, for example when a phone is lost.

**Personal data.** Name, email and phone are personal data. Cluster dispatchers can look up a user’s details by their cluster handle (decided). As a proposal: dispatcher screens show only the cluster handle and, where relevant, the callsign or RHA68 handle by default, and full details appear only on an explicit lookup. Each lookup is logged. Users without dispatcher or management rights cannot see other users’ contact details. These rules are covered by the GDPR study together with recordings.

**Master sysop is a scoped right.** Master sysop is not a global role. It is granted on a talkgroup or on a network type.

- **Emergency cross-connect** needs two things: master sysop rights on *both* talkgroups to be connected, and a separate cross-connect right that a cluster manager gives to that specific master sysop.

- **Recording activation** needs master sysop rights on the talkgroup concerned.

- Only cluster managers can grant the master sysop right.

**Roles (proposal).** A role is simply a named bundle of rights from the tree, used for user guides and for quick setup in the UI. One person can hold several roles. The five roles that get their own user guide:

| Role | Rights in the tree | Typical tasks |
|---|---|---|
| Cluster manager (“cluster master”) | Cluster management, at cluster level | Approves control nodes, appoints cluster managers, master sysops and other admins, grants the cross-connect right, holds part of the recovery key |
| Dispatcher | Listen, talk and change channel on their talkgroups and radio nodes; look up user details by cluster handle | Runs traffic from a web dispatcher workstation or the Android app as a mobile dispatcher terminal |
| Talkgroup admin | Manage talkgroups, scoped to talkgroups or a network type | Creates and edits talkgroups, sets floor mode, adds members and grants listen and talk on them |
| Control node admin (“core node admin”) | Control node operation (new individually grantable management right) | Has server access (operating system and container) to install, update and back up control nodes, and the in-system right to see their health, start updates, and end any user’s sign-in and connection at once. Cannot approve a node joining or grant rights; those stay with cluster managers |
| Radio node admin | Radio node management, scoped to radio nodes or a network type | Enrols and replaces radio nodes, assigns card and radio profiles, runs on-air tests with site volunteers |

Master sysop stays a separate right that only cluster managers grant; a talkgroup admin does not get it automatically, but often holds it too. Master sysop is not a separate guide in this list. Its tasks (emergency cross-connect and recording activation) are covered in the talkgroup admin and cluster manager guides.

## Network splits and rejoins (proposal)

**Decided (25 Dec 2026): one main control node.** Kauto chose a simpler model than the quorum rules below. One control node is the main node. Radio traffic keeps running on both sides of a break. Users and rights are changed on the main node only, but any control node can still block a user at once. If the main node is lost for good, the cluster recovery key moves the main role to another control node. This replaces the majority, witness and two-cluster-manager proposals in this section, which are kept below only as background for larger clusters later. The implementation and the technical manual hold the details.

The rule of thumb: **radio traffic always keeps working, ordinary users can always be locked out quickly, and nothing that changes who controls the cluster becomes final without either a majority of control nodes or two cluster managers.** Every part of the network stays usable on its own, while a cut-off or stolen control node, or one stolen cluster manager account, cannot take control of the rest. This also covers revocation itself: revoking the legitimate cluster managers is a takeover route, so it gets the same protection as granting power.

**How changes are recorded and signed**

Every change to users, rights, talkgroups or cluster membership is an event that names who made it, on which control node, and a logical timestamp. Wall-clock time is never trusted for security decisions.

Management events are signed **by the acting person’s own key, not by the control node.** Every user with any management or admin right must use MFA (decided); OTP, passkey and security key are all accepted for signing in. Management events are signed at the moment of the action by a key on the person’s own device. An OTP code cannot sign anything, so cluster managers must use a passkey or hardware security key, while other admins may use any form of MFA (decided); an admin who uses only OTP would have their actions signed by the control node instead and treated with less trust. Control nodes hold only public keys. A compromised control node therefore cannot forge a cluster manager’s grant or revocation, cannot reuse an old signature for a new action, and can only act for people who actively sign in through it. In the first test core, managers still use a password plus a one-time code and the control node signs their changes; passkeys for cluster managers must be in place before a second control node can join. Passkeys work only on a domain name with a trusted certificate, not on an IP address. Ordinary users’ everyday actions (talking, listening, channel changes) are authenticated per session and are not part of the signed management log.

**Telling the healthy side apart: quorum**

The signed membership list says which control nodes belong to the cluster. During a split, the side that can reach **more than half of the members** holds quorum; its changes are final at once, exactly as if there were no split. A side without quorum is a **minority side**, and its changes are provisional as described below.

- Equal halves (for example 2 + 2) have no quorum on either side. To avoid this, a cluster should have an odd number of members, or add a **witness**: a very small control-node container (for example in the cloud) that holds only the membership list and casts a vote, with no user data or audio.

- **Two cluster managers co-signing** a change makes it final on any side, with or without quorum. This is the fast path when there is no quorum, for example in a two-node cluster without a witness. One stolen account cannot use it.

**Four classes of change**

| Class | Examples | On a minority side | On rejoin |
|---|---|---|---|
| Live operation | Talking, listening, channel changes, talkgroup sessions, radio node ownership | Works fully with the members it can reach | Talkgroups re-merge automatically; nothing to approve |
| Ordinary restriction | Revoke a user’s right, disable an ordinary user, end a cross-connect, stop recording | Takes effect at once | Applies everywhere; this kind of revocation wins over a conflicting grant |
| Expansion | New user, new right, new talkgroup, new radio node, master sysop appointment | Allowed, but **provisional** and valid only on that side | Becomes final when a cluster manager from the quorum side approves it; otherwise it is rolled back and logged |
| Control change | Revoke or appoint a cluster manager or other power user; revoke, add or remove a control node; grant the cross-connect right | **Held**: recorded as a request, with no effect anywhere, unless two cluster managers co-sign it | Final when the quorum side, or a second cluster manager, confirms it |

Using rights that existed before the split is never limited. A master sysop who already held the needed rights can still start an emergency cross-connect or recording on their side, with the 24-hour limit enforced locally.

On a minority side, a suspect control node can still be **isolated locally** at once: the local nodes stop syncing with it and stop accepting it, without that becoming a cluster-wide revocation. This lets a small site protect itself while the decision is confirmed.

**Other rules**

- **Talkgroups across a split:** each side runs its own part of the talkgroup with the members it can reach, and the UI shows which members are unreachable.

- **Radio nodes decide their own owner:** a radio node takes PTT only from the one control node it currently accepts as owner, and switches only when that owner is gone. Two sides can never key the same radio. A radio node applies a control-node revocation only when it is final (quorum or two cluster managers), so a minority side cannot cut a radio off from the healthy side.

- **Plain data conflicts** (for example a talkgroup renamed on both sides): the later logical change wins, and the conflict is shown to cluster managers.

- **A cluster cannot be activated until its master recovery key has been created and verified** (decided), for example by a test recovery during setup. With that in place a single cluster manager is acceptable; two or more are recommended, because with one cluster manager control changes during a split depend on quorum or the recovery key.

**Permanently lost control nodes and recovery**

Removing a dead control node is a control change like any other. It needs quorum among the current members (the lost node counts against it until removed) or two cluster managers co-signing. Once removed, the quorum is counted from the new, smaller membership list, so a lost node never blocks the cluster for good.

If the cluster can reach neither quorum nor two cluster managers (for example a two-node cluster has lost one node for good and only one cluster manager is left), it uses the **cluster recovery key**. This key is created and verified before the cluster is activated, split into three parts of which any two rebuild it, and kept offline (for example on paper in separate safes). The key is generated in the founder’s browser; the control node stores only its public part. Recovery is logged and shown to every user at next sign-in.

**Scenarios checked**

| Scenario | What happens |
|---|---|
| A control node is stolen or compromised | The quorum side, or two cluster managers, revoke it at once. It cannot forge anyone’s signature, its held requests never become final, and radio nodes drop it when the final revocation reaches them |
| A stolen node or stolen manager account revokes the real cluster managers | Held as a request with no effect; the real managers stay valid everywhere and reject it on rejoin |
| A cluster manager is revoked from the quorum side while a node is cut off | On the cut-off side the manager still appears valid, but their changes there are provisional or held. On rejoin the revocation is final and their changes are rolled back |
| Equal split, or a two-node cluster splits | No quorum on either side; the witness breaks the tie, otherwise two co-signing cluster managers are needed for control changes. Live operation and local isolation work on both sides |
| Both sides change the same user’s rights | Ordinary revocations win; additions from a minority side wait for approval |
| A user’s home control node is down or gone | The user signs in on any other node; the ID keeps the old node name as its namespace |
| One control node is lost for good | It is removed by quorum or two cluster managers, and quorum is then counted without it; recovery key as a last resort |
| Long split of a remote site | The site keeps operating with its existing users and rights. New local users work locally and wait for approval when the link returns |
| The same email or cluster handle is created on both sides of a split | During the split, uniqueness is checked only on each side. On rejoin, the user who is already final (made on the quorum side, or approved first) keeps the name. The other user keeps their UUID and rights but gets a temporary handle and must choose a new one at next sign-in; a cluster manager is notified |

## Radio node behaviour during link faults (proposal)

A radio node normally connects to two or more control nodes. The hardest case is when it can still reach two control nodes that can no longer reach each other. The design keeps one simple principle: **the radio node itself is the only authority over its own transmitter.** Control nodes never have to agree with each other about who may key a radio, so a split can never cause two sides to fight over it.

**Core rules**

- **One owner, many listeners.** Receive audio and squelch status are sent to every authorised control node the radio node can reach, so users on both sides of a split keep hearing the radio. PTT and channel changes are accepted only from the current owner. Letting the other side transmit while the owner is idle is left out of the first version (decided).

- **The radio node chooses its owner.** Ownership is a lease that the radio node grants, using a priority list from its configuration (for example primary and secondary control node). The owner renews the lease with a heartbeat every few seconds. The radio node moves ownership only when the lease runs out, and never while the radio is transmitting.

- **No relaying.** A radio node never forwards control messages, management events or audio between control nodes. It is the most exposed part of the system, often at an unattended site, and relaying would let it fake which control nodes can reach each other and so distort the quorum used against takeovers. It only reports what it can see (“I can also reach node B”), so dispatchers and cluster managers can see where the split is.

- **The transmitter is protected locally.** The radio node enforces a dead-man rule: it sends a numbered tick, the owner echoes it back, and the radio transmits only while the latest echoed tick is less than 0.8 seconds old. This also covers one-way and delayed links. On top of that comes a time-out timer (for example three minutes, configurable), whatever any control node says. A link break can never leave a transmitter stuck on.

- **User apps are dual-homed too.** Dispatcher and mobile apps keep connections to two or more control nodes, with a sign-in that is valid on all of them. When the radio is owned by a control node the app can reach, the app sends PTT there directly. Decided (25 Dec 2026): the web and Android terminals know all control nodes of the cluster and move to another one by themselves when theirs is lost.

**Fault scenarios**

| Fault | Behaviour |
|---|---|
| Radio node reaches two control nodes that cannot reach each other | Both sides hear the radio. The owner keeps PTT; the other side shows the radio as “listen only, controlled from node A” |
| User’s app reaches only side B, radio owned by side A | The user hears the radio but cannot transmit, and the UI says why. If the app can reach A as well, it transmits through A |
| Link breaks while someone is transmitting | The radio unkeys within about one second; the user’s app shows that the transmission was cut |
| One-way link (traffic gets through in one direction only) | A link counts as up only when heartbeats are answered both ways, so a one-way link is treated as down |
| Flapping link | Ownership changes only after the lease runs out, never during traffic, and the radio node waits for a stable period before handing ownership back to a higher-priority node. Repeated flapping raises an alarm |
| Slow or lossy link | Audio uses Opus forward error correction and a jitter buffer. Poor quality alone does not move ownership; a dispatcher or radio node manager can move it by hand when the radio is idle |
| Owner reachable but not working properly (for example its audio mixer has failed) | The heartbeat includes the owner’s own health check. An unhealthy owner stops renewing the lease, and ownership moves on |
| Radio node restarts during a split | It connects to every control node it can reach and grants ownership by its priority list. Its previous lease is not reused |
| Radio node loses every control node | It unkeys, stays on its current channel and keeps trying to reconnect. Nothing is transmitted without a control node |
| Radio node is compromised | It can affect only its own radio. It cannot relay, sign management events or change other nodes, and a radio node manager revokes it from the cluster |

## Installing new nodes (proposal)

Installation follows four rules. Nobody at a radio site needs technical skills. No secret is ever typed by hand. Every node is approved by a person who holds the matching management right. Each node creates its own private key, which never leaves the node.

**Base operating system**

Both node types run on a Debian base, so one set of skills, packages and security updates covers everything.

| | Control node | Radio node |
|---|---|---|
| Typical target | A small cloud server (for example 2 vCPU and 4 GB) in an EU location close to the users, or a server on the organisation’s own hardware | Raspberry Pi, or an x86 thin client such as the Wyse 3040 |
| Base OS | Debian 13 (on a cloud server, the provider’s stock Debian image) | Debian 13 on x86; Raspberry Pi OS Lite (Debian 13 based) on the Pi, for its hardware support |
| How it is installed | A **cloud-init** file from the repository sets up a fresh server. Later the whole server can be described in OpenTofu or Terraform with the cloud provider’s plugin, so a new control node is one command | First test: plain Debian install plus an install script or package for the radio node agent. Pilot onwards: a ready-made LFMconnect image, built in the project, with a read-only root and A/B updates |
| Hardening applied by the installer | Admin user with SSH key only; root and password login off; SSH open only to admin addresses or over WireGuard; the provider’s firewall where offered, plus nftables, opening only the LFMconnect ports; automatic security updates; container runtime with Compose; LFMconnect runs as a systemd-managed service | No inbound ports at all; SSH off by default and enabled only for named managers with keys; hardware watchdog on; automatic updates through the A/B scheme |

On the Wyse 3040, the radio node computer considerations document lists the BIOS settings the installer guide must cover, such as AC recovery set to power on.

**Founding the cluster on a cloud server.** A cloud server has no local console in the usual sense, so the setup steps go through channels only the founder can reach:

- The setup wizard listens only on the server’s localhost until the cluster is activated. The founder reaches it through an SSH tunnel with their own SSH key, so nobody on the internet can open the founding wizard first.

- The node’s key fingerprint and the one-time setup link are read over the same SSH session, or from the provider’s web console as a second check.

- The recovery key parts are shown only in the founder’s browser, to print or write down. The server keeps only what it needs to verify a recovery, never the key itself, so the provider’s backups and snapshots do not contain it.

- Joining further cloud control nodes works the same way: the fingerprint is read over SSH, and the join token is passed in the cloud-init file or pasted over SSH.

**Cloud trust.** A cloud provider can technically access the server and its disk. This is acceptable for tests. Before production, at least one control node should run on hardware the organisation controls, and the provider’s backups should be switched on together with regular exports of the event log.

**Deployment details stay out of the design (decided).** The design documents and the repository describe LFMconnect in general. Anything that belongs to an actual cluster, such as its domain names, node names, chosen providers or addresses, is kept in that cluster’s own deployment configuration. Examples here use the dummy domain `example.com`.

**Names.** Each cluster chooses its own domain, for example lfmconnect.example.com for users, with numbered control node names under it such as cn1.lfmconnect.example.com. Passkeys are registered with the user domain as the relying party, so the same passkey works on the main address and on every control node’s own name.

**A front proxy such as Cloudflare’s free plan (option to consider, not decided).** A proxy in front of the user web address can absorb attacks, but the free plan has limits that shape how it can be used:

| Limit on the free plan | Effect on LFMconnect |
|---|---|
| Proxied records carry only HTTP and HTTPS | The web UI and its WebSocket signalling can be proxied. WebRTC audio (UDP), radio node links and links between control nodes cannot, and go direct |
| UDP proxying needs Spectrum, which is not on the free plan | Audio always goes straight to the control nodes |
| The free edge certificate covers only first-level subdomains | lfmconnect.example.com is covered when proxied. cn1.lfmconnect.example.com is not, so control node names stay DNS-only with their own certificates |
| The proxy decrypts the traffic it carries | Sign-in and management traffic would be visible to the proxy operator. Management actions stay safe because they are signed by the person’s own key, but the privacy and GDPR review must cover it |
| The server’s address is still visible through the direct links | The proxy does not hide the control nodes, so their own firewalls and rate limits stay essential |
| The proxy itself can fail | The apps know every control node’s own name and fall back to them directly, so a proxy outage never stops radio traffic |

Proposal: start tests without a front proxy, and add one later in front of the main web address only if attacks on the web UI become a real problem.

**First control node: founding a cluster**

1.  Install the control node container (a Compose file and image) on a server or cloud VM, or the LFMconnect control node image on an x86 machine.

2.  On first start the node prints a one-time setup link to its own console or log. The setup wizard behind it asks for the cluster name and creates the first cluster manager account. Because passkeys are tied to the web domain, a passkey made on the localhost wizard would not work at the real address: the founder therefore signs in with a password and a one-time code during setup, and registers their passkey at the cluster’s web address (with a trusted certificate) right after activation, before any other control change is allowed.

3.  The wizard generates the master recovery key, splits it into parts and prints them. The founder then proves the key works by entering the parts back in a test recovery.

4.  Only then is the cluster activated. Adding a witness node is offered as the next step.

**Additional control nodes**

1.  Install the same container or image. On first start the node shows its key fingerprint on its own console.

2.  A cluster manager creates a single-use join token in the UI (valid for about 15 minutes) and gives it to the new node, by pasting it in the node’s setup page or as a setting in its Compose file.

3.  The cluster manager compares the fingerprint and approves with their passkey. With one main control node (decided 25 Dec 2026), it is approved on the main node.

4.  The cluster issues the node’s certificate and a signed membership record. The new node first copies the whole event log and shows itself as “syncing”. It accepts users and radio nodes only once it is up to date.

**Radio nodes**

There is one ready-made radio node image per platform (Raspberry Pi and x86-64, for example the Wyse 3040). It is written to an SD card or USB stick with a standard tool such as Raspberry Pi Imager. On x86 machines, a USB installer copies it to the internal flash. The image uses the A/B update scheme and updates itself after enrolment.

Enrolment has two paths:

- **Pre-enrolment (recommended for volunteer sites).** A radio node manager creates the radio node in the UI first: name, site, network type and radio profile. The UI produces an enrolment file to put on the image’s boot partition, plus the same code as a QR code. The volunteer only connects the radio cable, network and power. The enrolment code is single-use, bound to that radio node record, valid for a limited time (for example 7 days, to allow for shipping), and signed by the manager who created it. Using it counts as that manager’s approval, and the manager is notified when the node comes online.

- **On-site claim.** If no enrolment file is present, the node opens a local setup page on its wired network, for example at lfmconnect-setup.local, which shows a short claim code and the node’s key fingerprint. A radio node manager enters the code in the UI and approves with MFA.

After enrolment, the node does the rest itself:

1.  It dials out to its control nodes. Only outbound connections are used, so it works behind NAT and 4G routers with no open ports.

2.  It fetches its configuration.

3.  It detects the interface card by USB ID or HAT EEPROM and picks the matching card profile.

4.  It runs a self-test of the card, checking that the card is present, the squelch line reads and PTT is idle.

5.  It reports itself ready.

The final check is an on-air test, done by the radio node manager with the volunteer on the phone. Network settings default to DHCP, and a static address can be set in the same file on the boot partition.

**Replacing a radio node.** The manager marks the old unit as replaced and creates a new enrolment code for the same radio node record. The old unit’s certificate is revoked at once, while the site’s configuration, rights and talkgroup memberships carry over unchanged.

## Audio core and talkgroups

All audio flows through **talkgroups**. A talkgroup is a named conference of members: radios, repeaters, app and browser users, and later SIP calls. Whatever one member sends, the others in the group hear. Crosslinking two radios is simply a talkgroup with both radios in it. The first deployments use simplex radios only, but the core is built for full-duplex members from day one, so repeaters can be added later without redesign.

![Talkgroup audio · two linked repeaters, a radio and a dispatcher](images/talkgroup-audio.png)

Talkgroup audio · two linked repeaters, a radio and a dispatcher

**Members and duplex**

| Member type | Duplex | Behaviour in a talkgroup |
|---|---|---|
| Half-duplex radio (CM360, generic FM) | Half | Sends audio while its squelch is open; transmits group audio when nobody is talking on its channel. Cannot hear and talk at once, so it takes turns |
| Full-duplex repeater | Full | Receive and transmit paths are open together. The repeater keeps transmitting group audio while its own users talk, so linked repeaters behave like one wide-area repeater |
| App or browser user | Half by default | Press-to-talk into a selected talkgroup; can monitor several talkgroups at once |
| SIP call (later) | Full | Joins like a repeater, with the same permissions |
| Parrot (test terminal) | Half | Plays each call it hears back into the talkgroup, for testing coverage and audio. Holds one call of up to 30 seconds in memory and drops it after playback, so it is not a recording. Proposal: allowed only in TEST talkgroups, because it makes radios transmit by themselves |

**How the audio core works (proposed)**

- **One mixer per active talkgroup**, running on the control node that owns it, with a standby on another node.

- **Mix-minus:** each member gets the mix of every *other* active source, never its own audio. This is what stops echo and feedback when full-duplex repeaters are linked.

- **Floor mode is set per talkgroup:** *single talker* (classic radio: first or highest-priority source wins, others wait) and *mixed* (several sources heard together, natural for linked full-duplex repeaters). Half-duplex members always get turn-taking, whichever mode is set.

- **Keying rules:** a radio or repeater transmitter keys when any other source in the group is active, holds for a short hang time, and releases. Optional courtesy tone and time-out timer per member.

- **Audio cleanup:** strip CTCSS tones (below 300 Hz) from received audio, cut the squelch tail, and mute DTMF digits so they are not relayed.

- **Loop protection:** a member can only be in one mixed talkgroup at a time, and repeaters with overlapping RF coverage are flagged in config so they are not linked into a loop.

- **Codec and transport:** Opus at 16 kHz over WebRTC (DTLS-SRTP) to clients and inside the mTLS/WireGuard tunnel to radio nodes. While a talkgroup has a single talker, the control node forwards the Opus audio without decoding it. Decoding, mixing and re-encoding per member is needed only in mixed mode, which is affordable for hundreds of members per control node (to confirm by load test). The first test core carries radio node audio over a WebSocket with mutual TLS (TCP); lossy mobile links will probably need a UDP transport later.

- **Latency budget:** full-duplex repeater links need low delay, so the target is under 150 ms one-way between repeaters on a good network and under 300 ms to a phone app. Both figures are estimates to confirm in a prototype.

- **PTT safety:** a user’s PTT is applied only while a heartbeat keeps arriving, and every transmitter has a hard time-out on the node, so no radio is left stuck transmitting.

**Radio membership.** A half-duplex radio usually has one *home* talkgroup that it transmits. It can also scan a few others at lower priority; when two of its groups are active, the higher-priority one wins.

**Patches.** A dispatcher can temporarily join two or more talkgroups into one patch, for an incident, and drop it afterwards.

**DTMF from the field (optional).** A field user sends a PIN plus a short command to join or leave a predefined talkgroup, or to bring up a patch. Commands come from an admin-defined list, PINs rotate, and every use is logged.

**SIP (later).** A SIP gateway on the cluster joins talkgroups as a full-duplex member.

## Radio network types and separation

Every radio node and every talkgroup belongs to exactly one **network type**, such as RHA68, amateur radio (HAM) or TEST for test nets (decided). TEST has the same permission bits and separation as the others. The system never mixes audio between network types, so an amateur radio can never be patched into an RHA68 radio by mistake.

- **Tagging:** an admin sets a radio node’s network type when it is enrolled. A talkgroup has one network type and accepts only members of that type.

- **User permission bits:** each user account holds a bit per network type (RHA68, HAM, TEST, others later). Cluster managers can change these and other rights of existing users at any time. A user sees and joins only talkgroups of the types they hold.

- **Talking to several talkgroups at once (decided):** a dispatcher may talk to several talkgroups with one press, also of different network types. It needs only the talk right in each talkgroup. This is not a cross-connect: only the dispatcher’s own voice goes to all of them, and audio from one talkgroup never reaches another. A busy talkgroup is left out and shown as such. While the dispatcher talks to more than one talkgroup, received sound on their terminal is silenced, so their microphone cannot carry one network into another.

- **Dispatcher consoles:** a dispatcher with several bits can watch several networks side by side, and each PTT goes into the talkgroups the dispatcher has selected. That is usually one, or several as described above, but no audio ever passes from one talkgroup to another.

- **Enforced in three places:** config validation refuses a mixed talkgroup or patch; the mixer checks the type of every member at runtime and drops anything that does not match; and every refusal is logged. A bug in one layer does not open a path.

**Emergency cross-connect mode.** In an emergency, a patch across network types can be allowed for a limited time.

1.  **Who authorises:** any fire service or law enforcement official. The system records the authorising organisation and the individual’s name.

2.  **Who activates:** a master sysop who holds master sysop rights on both talkgroups and the cross-connect right (granted by a cluster manager) switches it on, after entering that authorisation.

3.  **Limits:** it lasts at most 24 hours at a time and expires by itself. Every user of the affected radio nodes and talkgroups gets a message in their UI when it starts and when it ends, and a banner stays visible meanwhile. A master sysop can end it at any time.

4.  **Record:** every activation is fully logged and reported to admins afterwards.

5.  **Off by default:** each deployment decides whether the mode exists at all. Amateur radio rules generally restrict third-party traffic, so cross-connects that involve HAM need legal checking before that combination is enabled.

**Licensing of remote operation.** Traficom allows RHA68 radios to be operated remotely under a specific fixed base-station licence. The rules are not spelled out in detail, so each organisation should confirm its licence covers the radio nodes it runs. Background: Traficom [regulation 15AV](https://www.traficom.fi/sites/default/files/media/regulation/M%C3%A4%C3%A4r%C3%A4ys%2015AV2025M.pdf) covers licence-exempt equipment.

## Recording, replay and public listening

Recording is a per-talkgroup setting, and listening to recordings is a separate right from live listening.

- **Recording policy per talkgroup:** off by default. The authorisation owner of the talkgroup or radio node asks for recording, and only a master sysop of that talkgroup can approve and activate it. A retention period (for example 30 days) is set at the same time, after which recordings are deleted automatically.

- **Storage:** recordings are stored on the control nodes, encrypted at rest, with talker, time and talkgroup metadata.

- **Replay right:** a new right, granted per talkgroup, separate from Listen. Every replay and download is logged.

- **Data protection:** voice recordings are personal data under the GDPR. The GDPR handling (legal basis, who is the data controller, retention, privacy notice, and people’s right to access recordings) must be worked out carefully before recording is built.

- **Public listening:** a talkgroup can be flagged as openly monitorable. Anyone can then listen, without logging in, on a public web page. It is listen-only, has no delay, runs on a separate rate-limited path so public load never affects operations, and an admin can switch it off instantly.

## User interfaces

There is one responsive web app for everything, plus native mobile apps for the operator role. The operator screen shows only what that user may use: each of their talkgroups as its own panel, a dedicated rectangular area on the screen rather than a separate window (decided), with a PTT button, who is talking, and a volume slider. Each talkgroup panel also shows what is attached to it: the radios, with their channel and squelch state, and the other dispatcher terminals currently in the talkgroup. Radios the user may retune also show and change their current channel.

**Dispatcher terminal location.** Each dispatcher terminal has a short, manually entered location or role name, such as “Station 2, desk 1” or “Incident commander”, that other dispatchers can see. It is shown next to the terminal’s cluster handle in every talkgroup panel. The text is set when the terminal is set up, and the dispatcher can edit it. No GPS position is collected or shown at this stage (decided).

| Interface | Users | Notes |
|---|---|---|
| Web app (desktop browser) | Operators, dispatchers, admins | PTT by mouse hold or a configurable keyboard key (default Space or a foot-pedal/USB key); multiple radios on one screen; talkgroup and patch board for dispatchers |
| Web app (mobile browser) | Admins, occasional operators | Management screens laid out for phones; PTT works, but background audio is limited by the browser |
| Android and iOS apps | Field and mobile operators | Android development starts alongside the first test, and the Android app also works as a mobile dispatcher terminal. Native apps keep audio running in the background, support Bluetooth headset PTT buttons and lock-screen controls; likely built with one cross-platform codebase (Flutter or React Native) |

**Usability rules**

- The main screen is press-and-hold to talk, release to listen. No settings on it.

- Clear states with colour and text: idle, receiving (who), transmitting, busy (someone else is talking), offline.

- A short talk-permit tone when PTT is granted, and a distinct tone when it is denied.

- Audio goes to the device’s normal output: speakers, headset, or Bluetooth.

- Admin tasks (add a user, give access to a radio, approve an update) are wizards with plain language.

Push-to-talk in browsers needs one user click before audio can start (an autoplay rule). The UI handles that with a single “Start listening” step at login.

## Security and access control

Every connection is authenticated and encrypted, every device has its own identity, and every user gets only the rights they need on the radios they need.

**Access model**

Permissions are granted per user (or user group) on talkgroups and on individual radios. Listen and talk are usually granted on a talkgroup; channel change and configuration on a radio. Each grant is a set of rights:

| Right | Allows |
|---|---|
| Listen | Hear received audio and see activity |
| Talk (PTT) | Transmit into the talkgroup or on the radio |
| Change channel | Select another channel on the radio |
| Manage talkgroups | Create talkgroups and patches, add or remove members |
| Configure | Edit the radio node’s settings, channel names and duplex profile |
| Administer | Manage users, grants and updates |
| Replay | Listen to and download recordings of the talkgroup |

Roles (Listener, Operator, Dispatcher, Radio admin, System admin) are presets of these rights, so admins rarely pick rights one by one. Grants can be time-limited, for an event or a shift.

On top of these rights, each account carries **network-type permission bits** (RHA68, HAM, others later). A grant on a talkgroup or radio only works if the user also holds that network type’s bit. See Radio network types and separation.

**Owners and master sysops.** Every talkgroup and radio node has an **authorisation owner**: the organisation and person responsible for it, who decides who gets access. **Master sysop** is a right granted on a talkgroup or a network type; it is needed to activate recording and, together with the cross-connect right, emergency cross-connects. All rights sit in one tree (see Management), and every master sysop action is logged with the person’s name.

**Hardening baseline (proposed)**

- **Device identity:** each radio node has a unique key, ideally in a TPM or secure element, enrolled once and revocable from the cluster.

- **Transport:** TLS 1.3 / mutual TLS or WireGuard everywhere; no plain-text protocols; no inbound ports on radio nodes.

- **User authentication:** passwords with MFA (TOTP or passkeys), optional SSO via OIDC/SAML; short-lived tokens; per-device sessions that admins can revoke.

- **Supply chain:** signed OS images and packages, reproducible builds, software bill of materials, dependency scanning.

- **Node OS:** read-only root, minimal packages, firewall default-deny, secure boot where the hardware supports it, SSH off by default (break-glass access via the cluster only).

- **Audit:** an append-only log of logins, PTT events, channel changes, talkgroup and patch changes, config changes and updates.

- **Reference frameworks:** OWASP ASVS for the web app and API, CIS benchmarks for the OS, and IEC 62443 thinking for the field devices. Check whether the EU Cyber Resilience Act applies if this becomes a product.

## Reliability and operations

The system is designed so that any single failure costs at most a few seconds of one radio’s audio, and nothing needs a person on site to recover.

| Failure | What happens |
|---|---|
| A control node dies | Radio nodes and clients reconnect to another control node; standby takes ownership of its radios and talkgroup mixers |
| Network split between control nodes | Each side keeps working with the radios and users it can reach; config merges on rejoin |
| A radio node loses its network | Falls back to the backup link if fitted; otherwise PTT released, radio usable locally, node reconnects automatically |
| A radio node hangs | Hardware watchdog reboots it; cluster alerts if it stays down |
| A bad update | Health check fails, node rolls back to the previous image |
| A client app drops mid-transmission | PTT heartbeat stops, node unkeys the radio within about a second |

**Operations**

- A fleet dashboard: every node’s online state, link quality, software version, radio status, temperature and supply voltage.

- Metrics and alerts (Prometheus-style) with notifications by email, push, or SMS.

- Remote diagnostics from the cluster: logs, audio loopback test, PTT test into a dummy load.

- Configuration and talkgroup definitions are versioned, so any change can be rolled back.

- Regular backups of the cluster state, and a documented restore of a single control node from scratch.

## Technology choices (proposed)

These are starting suggestions to discuss, not decisions.

| Area | Suggestion | Alternatives |
|---|---|---|
| Radio node agent | Go, single static binary (decided) | C++ |
| Control node services | Go (decided) | Elixir/Erlang (strong for distributed, fault-tolerant systems) |
| Media / audio routing | Pion (Go WebRTC) or a selective forwarding unit such as mediasoup or LiveKit, plus a custom mix-minus talkgroup mixer | Janus, FreeSWITCH (also covers SIP later) |
| Replicated config store | CRDT or multi-master store (for example a change log over NATS JetStream, or CockroachDB-style replication) | etcd/Raft if quorum-only writes are acceptable |
| Messaging between nodes | NATS (clustering, leaf nodes for sites) | MQTT |
| Node OS and updates | Yocto or Debian-based immutable image with RAUC or Mender | balenaOS |
| Web UI | TypeScript with React or Svelte, as a PWA | Vue |
| Mobile apps | Flutter or React Native with native audio and background modes | Native Swift/Kotlin |
| Identity | Built-in users with MFA and passkeys, optional OIDC via Keycloak | Authentik |
| Monitoring | Prometheus, Grafana, Loki | OpenTelemetry stack |
| Control node packaging | OCI container images run with Docker or Podman Compose, same images on-premises and in the cloud | k3s (lightweight Kubernetes) if the fleet grows |

It is also worth reviewing existing open-source radio-over-IP work (for example SvxLink, AllStarLink, and DVSwitch) for lessons and possible reuse, before building every part from scratch.

## Phased roadmap

Start with the agreed test setup: one control node and two dispatcher terminals, then one CM360 radio node. An Android client track runs in parallel from the start. Then grow slowly. Each phase ends at a gate that must pass before the next starts. Durations are not set yet; they depend on team size and the answers to the open questions below.

![Roadmap · 4 phases, 3 gates](images/roadmap.png)

Roadmap · 4 phases, 3 gates

The talkgroup mixer and network-type separation arrive in the pilot, because everything later builds on them. Repeaters wait until the expansion phase, and the full-duplex-ready core means they need no redesign then.

### v1.0.0 requirements (agreed 25 Dec 2026)

LFMconnect becomes version 1.0.0 only when all of these hold:

1. **More than one working radio node in the cluster.**
2. **A true multinode cluster** that has been tested in various failure modes.
3. **Real radio tests:** at least two radio nodes with real radios, on the air for some weeks. Until now the radio cards and node images have been tried mainly in simulation.
4. **A safe transmitter:** cutting the power, the network or the control node in the middle of a call stops the radio transmitting, every time.
5. **No single person to lose:** a second cluster manager, and a recovery key that has been shown to work.
6. **Backups off the server,** made automatically, with a full restore practised on a new server.
7. **Alerts** when a control node or a radio node goes silent.
8. **Certificates that renew themselves,** so radio nodes no longer need to be enrolled again after two years.

**Wanted in v1.0.0, but not required** (not started yet):

- Renaming and removing users and talkgroups.
- Changing someone’s management rights, and the talkgroup admin and control node admin roles.
- Changing channel on a real radio, which needs a card with channel lines, since the RIM-Lite has none. A driver for the RIM-Maxtrac card (4 channels on the CM360) is in development.
- A command that checks a server against the hardening specification, and signed server images.

**After v1.0.0** (agreed):

- Recording and public listening, together with the GDPR study.
- Emergency cross-connect, linking by DTMF, and several people talking at once.
- CTCSS tones on receive.
- Repeaters and full duplex, DMR and SIP.
- The iPhone app.
- On Android: a headset talk button, talking with the screen off, and talking to several talkgroups with one press.
- The ESP32-S3 node, which has so far run only in an emulator.

### ESP32-S3 radio node: bench prototype (started 24 Dec 2026)

Kauto first asked for this as a later idea, then decided on 24 Dec 2026 to start a bench prototype. An LFMconnect node built around an ESP32-S3 microcontroller could become a low-cost node for a single radio, for example at a solar-powered site. The Raspberry Pi and small PCs stay the main radio nodes. The details are in the separate document LFMconnect ESP32-S3 radio node feasibility study.

- **Stages:** 1. bench prototype on a ready-made board (Waveshare ESP32-S3-ETH, wired Ethernet, about 17 to 28 USD) with an audio codec module, a PTT guard and a dummy load; 2. tests with a real radio; 3. an open LFMconnect board, designed only after the bench test passes.
- **Licence exception (decided):** the bench firmware is built on ESP-IDF (Apache-2.0) and wolfSSL (GPLv3), which do not fit GPLv2. Kauto allowed GPLv3 for the finished ESP32 firmware only. LFMconnect’s own source stays GPL-2.0-or-later, so it can still be combined either way; nothing changes for the Go software. Before boards are handed out, the project must settle how recipients can install their own changed firmware, as GPLv3 can require.
- **Why it is attractive:** low cost and power, fast start-up, and no Linux or memory card to fail. The chip offers signed firmware, encrypted storage and safe updates ([ESP-IDF security](https://docs.espressif.com/projects/esp-idf/en/v5.3.6/esp32s3/security/security.html)). On paper it is fast enough: in [one benchmark](https://components.espressif.com/components/esphome/micro-opus/versions/0.4.1/examples/encode_benchmark), Opus encoding of 16 kHz speech at 32 kbit/s used 26 to 68% of real time, depending on quality. No figures were found for 48 kHz, so such a node would probably use 16 kHz, which is plenty for FM radio.
- **Why it is a big job:** the Go node software does not run on it, so the connection, encryption, audio, PTT safety rules and updates must be written again in C or C++ and kept in step with the Go version. It needs its own board, with an audio codec, isolated PTT and squelch lines and wired Ethernet, in place of a USB radio card. Plan on one radio per board, with little room for later features.
- **Control node impact:** probably small, because the board would speak the same radio node protocol.

## Licensing

LFMconnect is licensed under the **GNU General Public License**. The version was decided on 22 Dec 2026: GPL-2.0-or-later, copyright Kauto Huopio OH2LFM, for everything in the repository, the documents included. Changing it later would need every contributor’s agreement unless a contributor licence agreement is in place. The comparison below is kept as the background to that choice. Under any version, anyone may use, study, change and share the software, and anyone who distributes a changed version must publish its source under the same licence.

The GPL allows commercial use. It does not stop a company from running or selling LFMconnect, but it does stop anyone from making a closed version of it. Kauto owns the copyright and project name, so the project name and the official update service remain under Kauto’s control.

**Which GPL version**

| Topic | GPL-2.0-or-later | GPL-3.0-or-later | AGPL-3.0-or-later |
|---|---|---|---|
| Reuse SvxLink code (GPL-2.0-or-later) | Yes | Yes | Yes |
| Reuse AllStarLink app_rpt and Asterisk code (GPL-2.0 only) | Yes; the combined work is distributed under GPL-2.0 | No | No |
| Use Apache-2.0 libraries (common in WebRTC and cloud tooling) | No, Apache-2.0 is incompatible with GPLv2 | Yes | Yes |
| Patent protection | Implied only | Explicit patent licence from every contributor, and a ban on patent deals that single out some users | Same as GPLv3 |
| Locked-down devices (“tivoization”) | Allowed: a vendor may ship radio nodes that refuse modified software | Not allowed for consumer devices: a vendor must give the keys or installation information needed to run modified software | Same as GPLv3 |
| Hosted services | No obligation to share changes when software only runs on a server | Same as GPLv2 | Anyone running a changed version for users over a network must publish its source |
| Licence violations | Rights end at once | 30-day cure period for a first violation | Same as GPLv3 |
| “Or later” clause | Lets users pick GPLv3 too | Lets users pick a future GPLv4 | Same for AGPL |

**What this means for LFMconnect.** GPL-2.0-or-later keeps the AllStarLink route open but rules out Apache-2.0 libraries, which matters for a WebRTC-based audio core. GPL-3.0-or-later fits modern dependencies and protects users of radio-node appliances. AGPL-3.0-or-later also covers control nodes run as a cloud service, which is relevant because control nodes can be cloud-hosted. GPL-2.0-or-later was chosen. Its “or later” clause lets anyone also use the code under GPLv3, so code in the repository must fit both GPLv2 and GPLv3.

Licence headers checked 22 Dec 2026: SvxLink source files say “version 2 of the License, or (at your option) any later version”; [app_rpt](https://raw.githubusercontent.com/AllStarLink/app_rpt/master/apps/app_rpt.c) and [Asterisk](https://raw.githubusercontent.com/asterisk/asterisk/master/LICENSE) say GPL version 2.

**Other licence models considered**

**Licence models compared**

| Model | Stops commercial use? | OSI open source? | Pros | Cons |
|---|---|---|---|---|
| Permissive (MIT, Apache-2.0) | No | Yes | Simplest; widest adoption; compatible with almost everything; Apache-2.0 adds a patent grant | Anyone may sell it or build closed products on it |
| Copyleft (GPL-3.0) | No | Yes | Distributed changes must stay open; can combine with other GPL code | Commercial use allowed; a company can run it as a hosted service without sharing changes |
| Network copyleft (AGPL-3.0) | No, but discourages it | Yes | Also covers hosted services: anyone running a modified version for users must publish the changes; many companies avoid AGPL code by policy | Commercial use still legal if they share their changes |
| AGPL-3.0 + trademark policy | Partly | Yes | Code stays fully open; only approved users may use the project name and the official update service | A renamed commercial fork is still allowed |
| Dual licence (AGPL-3.0 public, owner grants other terms) | Owner decides case by case | Yes, for the public licence | The owner can say yes or no to each organisation that wants other terms | Needs one copyright owner, so every contributor must sign a contributor licence agreement |
| PolyForm Noncommercial 1.0.0 | Yes | No (source-available) | Written for software; explicitly allows charities, public safety bodies and government institutions, and personal hobby use | Not “open source” by the official definition; some contributors and distributions avoid it; cannot include GPL code; grey zones (see below) |
| Business Source License 1.1 | Yes, for a period | No at first, then yes | Restrictions for up to 4 years, then the code automatically becomes open source (for example Apache-2.0) | After the change date, commercial use is allowed |
| Creative Commons BY-NC-SA 4.0 | Yes | No | Good for documentation and hardware drawings | Not designed for software; do not use for code |

**Points that apply whichever model is chosen**

- **Contributions.** Contributors either sign off each commit (Developer Certificate of Origin) or sign a contributor licence agreement. An agreement is only needed if Kauto, or a club he transfers the project to, may want to change the licence later.

- **Dependencies.** only licences that fit both GPLv2 and GPLv3, such as MIT, BSD, LGPL and GPL-2.0-or-later. Apache-2.0 is not allowed, because it does not fit GPLv2. The rule is in CONTRIBUTING.md. One exception (decided 24 Dec 2026): the finished ESP32-S3 firmware may be distributed under GPLv3, because ESP-IDF and wolfSSL need it; LFMconnect’s own source in it stays GPL-2.0-or-later.

- **Reuse of radio-edge code.** SvxLink code can be reused directly. AllStarLink and Asterisk code is GPL-2.0 only: ask first, because a program that contains it can only be passed on under GPLv2.

- **Name and update service.** Controlling the LFMconnect name and the official update server gives leverage over how the project is presented, whatever forks exist.

- **Hardware and documentation:** CERN-OHL-S for interface-board designs (a GPL-like hardware licence) (proposal). The documents are under GPL-2.0-or-later like the rest of the repository; CC BY-SA 4.0 remains a possible later choice for them.

This is a technical summary, not legal advice. A short review by a lawyer familiar with open-source licensing is worth it before the first public release.

## Risks and open questions

**Main risks**

| Risk | Impact | Mitigation |
|---|---|---|
| CM360 accessory pins allow only a few channels, or give no channel readback | Remote channel change limited or not verifiable | Check the service documentation early; track commanded channel in the node; choose channel-capable radios for sites that need many channels |
| Delay and feedback on linked full-duplex repeaters | Echo, howl, or awkward talk-over between sites | Mix-minus, low jitter buffers, CTCSS stripping, loop flags for overlapping coverage; test with two real repeaters early |
| Licensing and regulation of remotely controlled transmitters and linked repeaters | Some uses may need licence conditions or national approval (e.g. Traficom in Finland) | Check rules for the target frequencies and users before field trials |
| Multi-master state conflicts | Confusing results after a network split | Keep conflicting data small, make live talkgroup state owner-based, log and show conflicts to admins |
| Mobile background audio limits | iOS or Android may stop audio or PTT in the background | Native apps with proper audio sessions; test early on real devices |
| Server load of per-member mixing | Fewer talkgroups per control node than expected | Load test the mixer in the pilot; forward unmixed audio where a group has a single talker |
| Scope growth (many radio types, SIP, apps) | Slow delivery | Driver interface from day one; strict phase gates |
| Audio leaks between network types (e.g. amateur radio into RHA68) | Regulatory breach, loss of trust | Network type checked in config, in the mixer at runtime, and in the audit log; automated tests that try to cross networks |
| Recordings misused or kept too long | GDPR breach for the organisation | Separate Replay right, encryption at rest, automatic deletion, every replay logged |

**Open questions**

- [ ] GPL version: decided 22 Dec 2026, GPL-2.0-or-later (see Licensing).

- [ ] GDPR for recordings: legal basis, data controller, retention time and privacy notice. Needs careful study, possibly with a data protection expert.

- [ ] Which talkgroups are authorised for public listening, and who approves that?

- [ ] Should parrot terminals be limited to TEST talkgroups (proposed)? Should low-risk grants made during a split (for example listen rights) be confirmed automatically on rejoin? Which UDP transport should replace TCP for radio node audio (WebRTC or QUIC datagrams)?

- [ ] Which further management rights are needed, and should joining a control node require two power users?
