# LFMconnect: control node hardening

Version 0.1 · Dec 24, 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or later (GPL-2.0-or-later).

## Summary

Every control node server should meet the same specification, wherever it runs and however it was installed. This document lists the requirements, and says which of them the setup file `deploy/control/cloud-init.yaml` already meets.

**SSH should not be open to the whole internet.** The recommended way in is an access service such as Cloudflare, which checks who you are before the connection reaches the server. It is a recommendation, not a requirement: WireGuard, a fixed address or another access service is just as acceptable if it meets the same rules. Whichever is chosen, there must be a second way in that does not depend on the first.

This version is a proposal. The section [Open proposals](#open-proposals) lists what is not decided.

## How to read the requirements

- **Must:** a server that does not meet it should not carry real radio traffic.
- **Should:** meet it unless there is a reason not to. Write the reason in the cluster's own private notes, not in the project's repository.
- **Setup file** tells whether a server installed with `cloud-init.yaml` meets the requirement from the start. A server installed by hand with only `compose.yaml` gets just the container's protection (C1 to C3). Everything else must be done by hand.

The requirements cover the server and its operating system. User accounts, rights and the protocols of LFMconnect are described in the concept plan and the technical manual.

## Requirements

### Administrator access

| No. | Requirement | Level | Setup file |
| --- | --- | --- | --- |
| A1 | SSH accepts keys only. Root sign-in and passwords are off | Must | Yes |
| A2 | Port 22 is not open to every address | Must | Only after you set your own addresses |
| A3 | SSH is reached through an access service that requires two-step sign-in, or through WireGuard | Should | No |
| A4 | There are two independent ways in, and both have been tested | Must | No |
| A5 | Every administrator has their own SSH key, protected with a passphrase or kept on a security key. A key is removed when the person leaves the task | Must | One key |
| A6 | SSH tunnels lead only to the setup wizard, `localhost:8445` | Must | Yes |
| A7 | The accounts at the cloud provider, the DNS service and the access service use two-step sign-in | Must | Cannot be set there |

The account `lfmadmin` can become root without a password. An SSH key to it is therefore a key to the whole server, which is why A5 is a must.

### Network

| No. | Requirement | Level | Setup file |
| --- | --- | --- | --- |
| N1 | The server's firewall drops everything that is not listed under [Ports](#ports) | Must | Yes |
| N2 | The provider's own firewall, if there is one, has the same rules | Should | Cannot be set there |
| N3 | The setup wizard listens only on the server's loopback address | Must | Yes |
| N4 | New SSH connections are limited to 10 a minute | Should | Yes |
| N5 | The server runs nothing else that is open to the network | Must | Yes |

### Operating system

| No. | Requirement | Level | Setup file |
| --- | --- | --- | --- |
| S1 | Debian 13, or another system that still gets security updates | Must | Yes |
| S2 | Security updates install themselves, and the server restarts when they need it | Must | Yes, at 03:30 server time |
| S3 | Software from outside Debian, such as an access service's program, is updated too | Must | Nothing extra is installed |
| S4 | The kernel ignores network redirects and hides its addresses and log from ordinary users | Should | Yes |
| S5 | The clock is synchronised, because one-time codes and certificates depend on it | Must | Not set there. Check it |

### LFMconnect container

| No. | Requirement | Level | Setup file |
| --- | --- | --- | --- |
| C1 | The container runs as an ordinary user, with no Linux capabilities and no way to gain more rights | Must | Yes |
| C2 | Its file system is read-only, apart from the data folder | Must | Yes |
| C3 | Its memory and number of processes are limited | Should | Yes |
| C4 | The data folder can be opened only by the container's user and root | Must | Yes |
| C5 | The newest release is installed within a month | Should | By hand with `lfm-update` |

### Backups and logs

| No. | Requirement | Level | Setup file |
| --- | --- | --- | --- |
| B1 | A backup is made before every update and after larger changes | Must | `lfm-update` makes one if you give it a version number |
| B2 | A copy of the backups is kept away from the server, encrypted | Must | By hand |
| B3 | Restoring to a new server has been practised | Should | By hand |
| B4 | Sign-in and system logs are also kept away from the server | Should | No |

## Ports

| Port | Open to | Used for |
| --- | --- | --- |
| TCP 443 | Everyone | Web pages and the web certificate |
| TCP 8444 | Everyone | Radio nodes |
| UDP 8443 | Everyone | Audio and radio node heartbeats |
| TCP 22 | Nobody, or named addresses only | SSH, depending on the way in |
| UDP 51820 | Everyone, only if WireGuard is used | WireGuard |

These ports carry the radio traffic, and an access service for SSH does not change them. The DNS names of LFMconnect must still point straight to the server, with no web proxy in between.

## Ways to reach SSH

| | Cloudflare | WireGuard | Fixed address | Opened when needed |
| --- | --- | --- | --- | --- |
| How it works | A program on the server connects out to Cloudflare. You sign in there first | Your computer joins a private network with the server | The firewall lets in only your own address | The provider's firewall keeps port 22 closed. You open it to your current address in the provider's control panel |
| Open port for SSH | None | UDP 51820 | TCP 22 to that address | TCP 22 for a moment |
| Works from any network | Yes | Yes, if it lets UDP through | No | Yes |
| Two-step sign-in before SSH | Yes, if you require it | No, a key only | No | Yes, at the provider |
| Depends on | Cloudflare, and a domain there | Nothing outside the server | Your internet connection keeping its address | The provider's control panel |
| Extra program on your computer | `cloudflared` | WireGuard | None | None |
| Good as | **Recommended first way** | First or second way | First or second way | **Recommended second way** |

All four work with the setup wizard, because each carries ordinary SSH, tunnels included.

### Choosing another service

Another access service can be used in place of Cloudflare if it meets these rules:

1. It needs no open SSH port on the server.
2. It lets in only named people, with two-step sign-in.
3. The server's own SSH keys stay in use, so that a break-in at the service does not alone open the server.
4. It carries ordinary SSH with tunnels, for the setup wizard and for copying backups.
5. It can be removed without reinstalling the server.

## Recommended: Cloudflare

Cloudflare offers several ways to carry SSH. The one that fits here is **SSH with cloudflared on your own computer**, together with your own SSH keys:

- The connection is encrypted all the way from your computer to the server. Cloudflare carries it but cannot read it, as long as you check the server's key at the first connection.
- Somebody who gets into the Cloudflare account still needs an administrator's SSH key.
- The server's SSH settings stay as the setup file made them.

The other two ways are worth knowing:

- **Access for Infrastructure** replaces SSH keys with short-lived certificates and can record commands. The server must then trust Cloudflare's certificates, and the recorded commands pass through Cloudflare. It needs a larger client program on each computer.
- **The terminal in the browser** needs nothing on your computer, but it cannot open a tunnel, so the setup wizard cannot be reached with it.

### What it needs

- A domain whose DNS is at Cloudflare.
- A separate name for SSH, directly under the domain, such as `ssh-cn1.example.com`. The names used by LFMconnect keep their proxy off.
- The free plan is enough for a small team. In December 2026 it covers 50 users and keeps logs for up to 24 hours. The paid plan costs 7 US dollars a month for each user and keeps them for up to 30 days.

### Setting it up

A new server has no tunnel yet, so the first connection must be made another way.

1. Install the server with your own current address in `admin-addresses.nft`. Compare the server's key with the one shown in the provider's console when you connect for the first time.
2. Install `cloudflared` on the server from Cloudflare's own package repository, and add that repository to the automatic updates. Debian's own updates do not cover it.
3. Create a tunnel whose settings file is on the server, with one service only:

```yaml
ingress:
  - hostname: ssh-cn1.example.com
    service: ssh://localhost:22
  - service: http_status:404
```

4. In Cloudflare Access, add an application for that name **before** you add its DNS record. Allow only the named administrators, and require two-step sign-in, preferably with a security key or passkey.
5. Install `cloudflared` on your own computer, and add this to `~/.ssh/config`. The path of the program can differ:

```
Host cn1-admin
  HostName ssh-cn1.example.com
  User lfmadmin
  ProxyCommand /usr/local/bin/cloudflared access ssh --hostname %h
```

6. Test the way in, and the tunnel to the setup wizard if the cluster has not been founded yet:

```sh
ssh cn1-admin
ssh -L 8445:localhost:8445 cn1-admin
```

7. Set up and test the second way in.
8. Close port 22, but keep the session you are in open until a new one has worked.

### Things to know

- **The tunnel starts from the server**, to TCP and UDP port 7844 at Cloudflare. The setup file does not limit outgoing traffic, so no firewall change is needed.
- **The server's own log shows every connection as local.** Who signed in is in Cloudflare's log, and the server's log shows which SSH key was used.
- **An update of `cloudflared` can cut an open SSH session.** It does not touch the radio traffic.
- **The tunnel's credentials are a secret.** Do not put them in the setup file, because the provider stores it.

## The second way in

An access service can fail. On 18 November 2025, most new sign-ins to Cloudflare Access failed for a part of the day. Radio traffic would go on in such a case, but nobody could administer the server.

**The provider's console is not enough by itself.** The server's accounts have no password, so nobody can sign in there. The provider's rescue system works, but the server is out of use meanwhile. Keep it as the last resort.

| First way | Recommended second way |
| --- | --- |
| Cloudflare or another access service | Opened when needed, in the provider's firewall. WireGuard, if there is no such firewall |
| WireGuard | Opened when needed, or a fixed address |
| Fixed address | WireGuard or an access service, in case the address changes |

Test the second way when you set it up, after every change to the firewall or SSH, and twice a year.

### Settings for each choice

The file `/etc/lfmconnect/admin-addresses.nft` decides who gets through the server's own firewall:

| Choice | Values |
| --- | --- |
| Fixed address | Your own, for example `{ 192.0.2.10/32 }` |
| No direct SSH at all | `{ 127.0.0.1/32 }` for `admin4` and `{ ::1/128 }` for `admin6`. An empty list does not work |
| Opened when needed | `{ 0.0.0.0/0 }` and `{ ::/0 }`. The provider's firewall is then the only one that closes port 22, so check from outside that it does |

WireGuard needs two more lines in the `input` chain of `/etc/nftables.conf`, before the line for port 443:

```
iifname "wg0" tcp dport 22 accept
udp dport 51820 accept
```

After a change, check the rules and take them into use:

```sh
sudo nft -c -f /etc/nftables.conf && sudo systemctl restart nftables
```

## Checking a server

These commands only read. Run them on the server after the installation, after every change, and twice a year.

| Requirement | Command | Right answer |
| --- | --- | --- |
| A1, A6 | `sudo sshd -T \| grep -E '^(permitrootlogin\|passwordauth\|kbdinteractive\|allowusers\|allowtcp\|permitopen)'` | `no` on the first three, `lfmadmin`, `local`, and only port 8445 |
| A2 | `cat /etc/lfmconnect/admin-addresses.nft` | Matches your choice above |
| A5 | `cat ~/.ssh/authorized_keys` | One key for each current administrator |
| N1, N4 | `sudo nft list table inet lfmconnect` | `policy drop`, and only the ports above |
| N3, N5 | `sudo ss -tulpn` | Outside loopback, only the ports above and the system's own address service |
| S2 | `systemctl is-enabled unattended-upgrades` | `enabled` |
| S5 | `timedatectl` | `System clock synchronized: yes` |
| C1, C2, C3 | `sudo docker inspect -f '{{.Config.User}} {{.HostConfig.ReadonlyRootfs}} {{.HostConfig.CapDrop}} {{.HostConfig.SecurityOpt}} {{.HostConfig.Memory}}' lfm-control` | User 10001, `true`, `[ALL]`, `no-new-privileges:true`, and a number other than 0 |
| C4 | `sudo stat -c '%a %u' /var/lib/lfmconnect` | `700 10001` |
| B1 | `sudo lfm-backup status` | A recent backup, and none damaged |

Check A2 from outside too, from an address that should not get in. This must fail:

```sh
ssh -o ConnectTimeout=5 lfmadmin@cn1.lfmconnect.example.com
```

## Open proposals

None of these is decided or built.

| Proposal | What it would change |
| --- | --- |
| A check command, such as `sudo lfm-check` | Makes the checks above with one command. It only reports |
| SSH closed until an address is given | The setup file now lets every address try SSH until you change it, with a key only |
| Signed server images | `lfm-update` would refuse an image that the project has not signed |
| Logs and backups sent off the server | B2 and B4 would no longer depend on somebody remembering them |
| Cloudflare steps in the control node admin guide | The guide would lead through the recommended way during the installation |

## What has been tested

- **Tested in a simulated network:** the setup file's firewall and SSH settings, with a small test program in place of the Cloudflare tunnel. Direct SSH from another address was blocked. Through the tunnel, sign-in, copying files and the setup wizard's address worked, while root sign-in and a tunnel to another port were refused. The firewall program accepted the settings for no direct SSH and the lines for WireGuard.
- **Not tested:** the real Cloudflare service, a real WireGuard connection, any provider's firewall, and the whole specification on a real server.

## Sources

Read on 24 December 2026:

- Cloudflare: [ways to connect with SSH](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/use-cases/ssh/), [SSH with cloudflared on your own computer](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/use-cases/ssh/ssh-cloudflared-authentication/), [Access for Infrastructure](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/use-cases/ssh/ssh-infrastructure-access/), [tunnel and firewall](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/configure-tunnels/tunnel-with-firewall/), [settings file](https://developers.cloudflare.com/tunnel/advanced/local-management/configuration-file/), [two-step sign-in](https://developers.cloudflare.com/cloudflare-one/access-controls/access-settings/independent-mfa/), [plans and prices](https://www.cloudflare.com/plans/sase-zero-trust.md) and [the outage of 18 November 2025](https://blog.cloudflare.com/18-november-2025-outage/)
- LFMconnect: [technical manual](../manual/technical-manual.md), [control node admin guide](../guides/control-node-admin.md), [concept plan](concept-plan.md) and [`cloud-init.yaml`](../../deploy/control/cloud-init.yaml)
