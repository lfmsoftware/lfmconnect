**English** | [Suomi](../fi/design/roip-platforms-analysis.md)

# LFMconnect: open-source RoIP platforms, build or reuse?

Version 0.3 · Dec 22, 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or later (GPL-2.0-or-later).

## Summary

Building the core from a clean table is the right call. No existing open-source RoIP platform covers more than about half of the requirements, and the missing half is the hard part: per-user permissions, network-type separation, a dispatcher UI for non-technical users, and control nodes that each run standalone.

The established platforms are strong at the **radio edge**: squelch handling, repeater logic, DTMF and simplex or full-duplex timing. Nothing in their software stops use on RHA68. The limits are in their design and licences: they assume licensed amateur operators, trust nodes rather than users, run around a single hub, and sit on older codebases. Like LFMconnect, they are GPL-licensed, so their code can be studied and, where GPL versions are compatible, reused.

**Recommendation:** build the control plane, audio core, permissions and UIs fresh on modern components (WebRTC, Opus, containers). For the radio edge, reuse SvxLink code where it fits (GPL-2.0-or-later, compatible with LFMconnect’s GPL) and use AllStarLink as a reference design (GPL-2.0 only, LFMconnect is GPL-2.0-or-later, so it could be combined, but only after asking first, because the result can only be passed on under GPLv2).

## Platforms compared

The table rates each platform against this project’s main requirements. Licence and language details marked (to verify) come from general knowledge and were not confirmed on the project pages during this review.

| Platform | What it is | Licence | Talkgroups | Full-duplex repeaters | Per-user rights | Web dispatcher UI | Standalone redundant core |
|---|---|---|---|---|---|---|---|
| [SvxLink](https://github.com/sm0svx/svxlink) with SvxReflector | C++ voice services system: simplex and repeater logic on the node, a central reflector that routes talkgroups | GPL-2.0-or-later (checked) | Yes, numbered talkgroups on the reflector | Yes, mature repeater logic | No; nodes authenticate, users do not | No; Qtel is a desktop EchoLink client, third-party dashboards only show status | No; one reflector is a single hub |
| [AllStarLink 3](https://github.com/AllStarLink/ASL3) (app_rpt on Asterisk) | Repeater controller and linking system built on Asterisk; mature USB interface drivers | GPL-2.0 only (app_rpt and Asterisk, checked) | No; nodes link to nodes or hubs | Yes, its core strength | No; node-level access and DTMF codes | Status and node-control pages (Allmon3), not an operator console | No; nodes and hubs, public network depends on the central node registry |
| Mumble server with [talkkonnect](https://www.github.com/talkkonnect) | General voice chat (Opus, channels, access lists) plus a headless Go client acting as a radio gateway | Mumble BSD-3 (to verify); talkkonnect MPL-2.0 | Channels work like talkgroups | No radio logic: no squelch tail, hang time or floor control | Yes, channel access lists and certificates | No; desktop and mobile Mumble clients | No; one server per network |
| OpenRepeater | Web admin front end that configures SvxLink on a Raspberry Pi | GPL (to verify) | Through SvxLink | Through SvxLink | Admin login only | Admin pages, not dispatch | No |
| DVSwitch | Bridges digital amateur modes (DMR, D-STAR, YSF, P25, NXDN) | Mixed open source (to verify) | Uses the digital networks’ talkgroups | n/a | No | No | No |
| EchoLink, FRN, Zello | Popular RoIP services | Proprietary | Varies | Varies | Varies | Varies | No |

**Reading the table:** each open platform covers the radio side or the user side, never both. None offers a dispatcher console, network-type separation or a core where every node can run alone.

## Limits for non-ham networks like RHA68

None of the open platforms technically refuses to run an RHA68 radio. A CM360 on a USB interface works with SvxLink or AllStarLink just as a ham radio would. The limits are in what they assume.

| Limit | Where it shows up | Why it matters for RHA68 |
|---|---|---|
| Built for licensed amateur operators | Callsign-based node IDs, Morse/voice IDs, public networks (AllStarLink, EchoLink) that require a verified amateur licence | Private deployments avoid this: AllStarLink [private nodes](https://allstarlink.github.io/adv-topics/privatenodes) run without the public network. But the ham-first defaults must be switched off everywhere |
| Nodes are trusted, users are not modelled | Access is per node or by DTMF code, not per named person | The required listen, PTT, channel-change and replay rights per user and talkgroup would have to be built on top |
| No idea of network types | Any node can link to any node | Stopping amateur radio audio from reaching an RHA68 radio would rely on manual configuration, not on the system |
| Single hub | One SvxReflector, one Mumble server, or one AllStarLink hub per network | Conflicts with the rule that every control node must run standalone |
| No operator console | Interfaces are for technicians: config files, DTMF, status pages | Volunteer dispatchers need a simple web screen with PTT |
| No channel-change control | Platforms switch audio, not radio channels | CM360 channel select through the accessory connector is a custom feature anyway |
| GPL version mismatch | SvxLink and AllStarLink (to verify) | SvxLink code can go into a GPLv3 project; AllStarLink and Asterisk code (GPL-2.0 only) can be combined because LFMconnect is GPL-2.0-or-later, but the combined program can only be passed on under GPLv2, so the project asks first |
| Older codebases | Asterisk channel drivers in C, TCL event scripts in SvxLink | Harder to harden, test and update over the air than a small modern node agent |

## What to reuse and what to build fresh

Build fresh where the project is different; reuse proven, permissively licensed components where it is not.

| Area | Approach | Reason |
|---|---|---|
| Control plane, permissions, network-type separation | Build | No platform has them; they are the project’s core value |
| Audio core (talkgroup mixer, mix-minus, floor control) | Build on permissive media libraries (for example Pion or LiveKit for WebRTC, libopus for audio) | Must enforce network types and permissions inside the mixer |
| Dispatcher web UI and later mobile apps | Build with WebRTC | Nothing usable exists for non-technical dispatchers |
| Radio-edge logic (COS debounce, squelch-tail cut, hang time, time-out timer, DTMF decode, CTCSS filtering) | Build, reusing SvxLink code where it fits and using AllStarLink as a reference | Decades of field-tested behaviour; licence compatibility decides what can be copied directly |
| USB radio interface support | Standard Linux sound plus CM108/CM119 HID GPIO for PTT and COS | Same interfaces AllStarLink uses, documented and widely available |
| Node OS and updates | Reuse (RAUC or Mender, immutable image) | Solved problem |
| Interoperability with ham networks | Later, as an optional separate gateway (for example to a SvxReflector) on HAM-type talkgroups only | Keeps ham-network traffic separate from RHA68 networks |

**Cost of a clean start.** The radio edge is where most of the hidden difficulty lives: audio levels, squelch timing and repeater behaviour take field testing to get right. Planning a few weeks of bench and field tests with a CM360 in the prototype phase, and reading SvxLink’s and AllStarLink’s handling of the same problems, keeps that risk small.

## Sources

- [SvxLink project on GitHub](https://github.com/sm0svx/svxlink) and [releases](https://github.com/sm0svx/svxlink/releases)

- [AllStarLink 3 on GitHub](https://github.com/AllStarLink/ASL3)

- [AllStarLink: private nodes](https://allstarlink.github.io/adv-topics/privatenodes)

- [AllStarLink: radio connections and USB interfaces](https://allstarlink.github.io/adv-topics/radio-connections)

- [talkkonnect on GitHub](https://www.github.com/talkkonnect)

Licence details marked “to verify” in the tables are from general knowledge and should be checked on each project’s licence file before relying on them.
