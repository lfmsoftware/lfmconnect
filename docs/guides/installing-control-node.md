**English** | [Suomi](../fi/guides/installing-control-node.md)

# Installing LFMconnect Control Node

Version 0.1 · 25 December 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

This document takes a control node from the choice of a computer to a server that is installed, protected and watched. It covers a cloud server, a virtual server of your own and a separate physical computer. You should be comfortable with a Linux command line.

**About this version.** It describes release 0.13.1, in which a cluster has one control node. The part about [a second control node](#add-a-second-control-node) needs the next release, which is not out yet. LFMconnect is a test version, so do not use it for real operations. What has been tried in practice is listed in [What has been tested](#what-has-been-tested).

## In short

**The minimum viable setup** is one small server with a public address that does not change:

| | Minimum | Recommended |
| --- | --- | --- |
| Processor | 1 core, x86-64 or arm64 | 2 cores |
| Memory | 2 GB | 4 GB |
| Disk | 20 GB, SSD | 40 GB, SSD |
| Network | 10 Mbit/s in both directions | 100 Mbit/s |
| Address | One public IPv4 address that stays the same | The same, and IPv6 |
| Operating system | Debian 13 | Debian 13 |

**If you are not sure, start with a cloud server.** It is the quickest to install and to replace, and it has a good network connection. In December 2026, one of the recommended size costs from about 6 euros a month without tax in Europe.

The installation goes in this order:

1. [Choose the platform](#choose-the-platform).
2. [Plan the network](#plan-the-network): address, names and ports.
3. [Fill in the settings file](#fill-in-the-settings-file).
4. Install the server: [cloud](#install-on-a-cloud-server), or [your own virtual server or bare metal](#install-on-your-own-virtual-server-or-on-bare-metal).
5. [Take it into use](#take-the-control-node-into-use) with the cluster manager.
6. [Secure SSH](#secure-ssh).
7. [Set up backups](#set-up-backups) and [monitoring](#set-up-monitoring).
8. Go through the [final checklist](#final-checklist).

A [second control node](#add-a-second-control-node) is installed in the same way, and then joined to the first one.

### Before you start

You need:

- The computer or an account with a provider.
- A domain name whose DNS records you can edit. The examples use `lfmconnect.example.com` for users and `cn1.lfmconnect.example.com` for the control node.
- An SSH key pair with a passphrase, or an SSH key on a security key.
- The file `cloud-init.yaml` from the project's [`deploy/control`](../../deploy/control/cloud-init.yaml) folder.
- The cluster manager, with an authenticator app and a way to write or print the recovery key. The *cluster manager guide* is for them.

## Choose the platform

### How much computer is needed

LFMconnect itself is light. We measured the control node program of release 0.13.1 with simulated web dispatchers, all listening to one call:

| Dispatchers | Memory | Processor, idle | Processor, during the call |
| --- | --- | --- | --- |
| 20 | 175 MB | 6 % of one core | 9 % of one core |
| 100 | 290 MB | 13 % of one core | 23 % of one core |

- **Memory:** the installation lets the program use at most 1 GB. Debian and Docker need their own share, so 2 GB is the least and 4 GB leaves room for updates.
- **Disk:** the system, two or three versions of the program (about 300 MB each), 10 backups and the logs. A small disk works, but it fills up sooner if nobody watches it.
- **Network:** each listener takes about 60 kbit/s from the server for each call they hear. With 20 listeners, one call is a little over 1 Mbit/s of upload. With 100 listeners it is about 6 Mbit/s. A steady connection matters more than a fast one.

A bigger server does not make the system more reliable. Good power, a good connection, backups and monitoring do.

### Compare the platforms

| | Cloud server | Your own virtual server | Bare metal |
| --- | --- | --- | --- |
| What it is | A virtual server rented from a provider | A virtual server on a host that you or your organisation runs | A computer of its own, with nothing else on it |
| Good for | The first control node and tests | An organisation that already runs virtual servers well | A site that must work without a cloud provider, such as a dispatch centre |
| Power, disks and network | The provider's task | The host's owner's task | Your task |
| Public address | Included | Often behind address translation | Often behind address translation |
| Firewall in front | Usually included | Depends on the site | Your router or firewall |
| Who could read the data | The provider | Everyone who manages the host | Everyone who can touch the computer |
| Replacing a broken one | Minutes | Minutes, if the host works | Hours or days, unless you have a spare |

### Cloud server

Check that the provider has:

- **Debian 13** as an image, and a field for user data, often called *cloud config* or *cloud-init*. It must accept the whole file, which is almost 16 KB.
- **A fixed public IPv4 address.** Some providers give a new address when a server is stopped and started, unless you reserve one.
- **UDP traffic**, with no web-only limits.
- **Its own firewall**, set in the control panel. It is the easiest second lock for SSH.
- **A rescue system**, for a server that does not start.
- **Two-step sign-in** for the account.

**Choose the ordinary server with shared processors.** A dedicated processor is not needed. Choose a location near the users, and in a country whose laws suit the organisation.

**Remember who can see what.** The provider can technically reach the disk, where the cluster's private key is. That is fine for tests. For real use, the concept plan recommends at least one control node on hardware that the organisation controls.

### Your own virtual server

- **Use a full virtual machine**, not a system container such as LXC. The installation has its own firewall and Docker, and it has been made for a whole operating system.
- **Give it the size** from the table [above](#in-short), and reserve the memory. Turn off features that take memory back from the virtual machine while it runs.
- **Do not overload the host.** If other machines keep the processors busy, the sound breaks up.
- **Do not pause, suspend or move it while in use.** If the control node is silent for 0.7 seconds, turns end, and radios stop transmitting.
- **Never run a copy.** A second control node is a new installation, not a clone. A clone or an old snapshot has the same private key and the same name. Two of them at once confuse users and radio nodes.
- **Treat its disk and snapshots as secret**, wherever the host stores them.
- **Start it automatically** when the host starts.
- **Know the host's weak points.** Two control nodes on the same host fail together.

### Bare metal

A small office computer or mini PC is enough, if it is reliable and somebody takes care of it.

| Part | Minimum viable | Recommended |
| --- | --- | --- |
| Computer | One that Debian 13 supports, with the size [above](#in-short) | The same, and a tested spare |
| Disk | One SSD. No memory card or USB stick | Two SSDs mirrored (RAID 1) |
| Power | In the BIOS, **start after a power failure** turned on | The same, and an uninterruptible power supply that also feeds the router |
| Network | Cable, not Wi-Fi | Cable, and a second internet connection |
| Place | A locked room, cool and dry | The same, with a log of who has the key |

- **Decide about disk encryption.** The private key is on the disk without encryption, so a stolen computer means a stolen key. An encrypted disk helps, but then somebody must type a passphrase at every start. The automatic restarts after updates, at 03:30, would then leave the control node out of use until morning. For most sites a locked room is the better choice. Write down what you chose.
- **Set a BIOS password** and turn off starting from USB after the installation.
- **Keep other services away.** File sharing, a web site or a printer server on the same computer are extra ways in.

## Plan the network

### Ports to open

Open these **from the internet to the control node**, in every firewall on the way:

| Port | Open to | Used for |
| --- | --- | --- |
| TCP 443 | Everyone | Web pages, sign-in, and the web certificate |
| TCP 8444 | Everyone | Radio nodes |
| UDP 8443 | Everyone | Audio of browsers, phones and radio nodes |
| TCP 22 | Only as you choose in [Secure SSH](#secure-ssh) | Administration |
| UDP 51820 | Everyone, **only if** you use WireGuard for SSH | The private network for administration |

**Keep everything else closed.** In particular:

- TCP 80 is not used, not even for the certificate.
- TCP 8445 is the setup page. It listens only inside the server and is reached through SSH. Never open or forward it.
- Do not block ICMP completely. Networks use it to agree on packet sizes. The server's own firewall limits it to a safe rate.

Radio nodes, browsers and phones need no open ports at their end. They only make outgoing connections.

**There are two firewalls, and both must agree.** The settings file sets up the server's own firewall. The other one is the provider's, or your site's router. If you open or close a port in only one, the result is not what you expect. If you use IPv6, make the same rules for it too, because rules for IPv4 do not cover it.

### Connections that the server makes

The server's own firewall lets all of these out. If your site limits outgoing traffic, allow:

| To | Port | Used for |
| --- | --- | --- |
| `deb.debian.org`, `security.debian.org` | TCP 80 | Debian and its security updates. They are signed, so HTTP is safe |
| `ghcr.io`, `pkg-containers.githubusercontent.com` | TCP 443 | LFMconnect's versions |
| Let's Encrypt, `acme-v02.api.letsencrypt.org` | TCP 443 | The web certificate |
| Your DNS service | UDP and TCP 53 | Names |
| Your time service | UDP 123 | The clock. One-time codes and certificates depend on it |
| The access service, if you use one | Cloudflare: TCP and UDP 7844 | SSH |

Audio goes back to users from UDP port 8443, to whatever port they have.

### If the server has a private address

Your own servers are often behind address translation (NAT): the router has the public address, and the server has one such as `192.168.1.10`. Some cloud providers do the same. If `ip -4 address` on the server does not show your public address, this concerns you.

1. Give the server a fixed address in the local network.
2. In the router, forward TCP 443, TCP 8444 and UDP 8443 to it, **with the same port numbers**.
3. Set `LFM_PUBLIC_IP` to the public address, as shown [below](#fill-in-the-settings-file). Without it, users can sign in but hear nothing.
4. Try from inside the local network too. The names lead to the public address, and some routers cannot send such traffic back in. If yours cannot, users there have no connection, so change the router or give the server a public address.

**Use a fixed public address.** If the provider changes it, users lose their sound until you have corrected the DNS records and `LFM_PUBLIC_IP` and restarted the control node.

**It does not work at all** if the internet provider shares one public IPv4 address among several customers (CGNAT). Compare the address that the router shows with the one that a web page tells you. If they differ, ask the provider for a public address of your own.

### Names and DNS

| Name | Example | Choose it so that |
| --- | --- | --- |
| The users' address | `lfmconnect.example.com` | It can stay the same for years, whatever the servers are |
| The control node's own name | `cn1.lfmconnect.example.com` | It is under the users' address, and has a number for the next ones |

**The control node's name can never change.** It becomes part of every user's identity. In a cluster with several control nodes, the values of `LFM_DOMAINS` and `LFM_NODE_HOST` of the ones that joined cannot change either.

Add an A record for both names, with the public IPv4 address. If the server has IPv6, add AAAA records too. Do not add AAAA records for an address that does not work, because browsers and the certificate service may try it first.

**Turn off the web proxy** if your DNS service has one. In Cloudflare, both records must say **DNS only**. With a proxy, the control node gets no certificate, and radio nodes cannot connect. The [control node admin guide](control-node-admin.md#3-add-the-dns-records) explains why, step by step.

Check from your own computer:

```sh
nslookup lfmconnect.example.com 1.1.1.1
nslookup cn1.lfmconnect.example.com 1.1.1.1
```

Both must give the control node's public address. In the cloud, you know the address only after you have created the server, so add the records then.

## Fill in the settings file

The same file, `cloud-init.yaml`, installs all three platforms. It sets up the account, SSH, the firewall, automatic security updates, Docker and the control node. Copy it and change the values marked `CHANGE`:

| Value | What to put there |
| --- | --- |
| SSH public key | Your own public key. Password sign-in over SSH is turned off |
| `LFM_NAME` | The control node's permanent name |
| `LFM_DOMAINS` | The users' address first, then the control node's own name |
| `LFM_NODE_HOST` | The address and port for radio nodes, for example `cn1.lfmconnect.example.com:8444` |
| `admin4` | The IPv4 addresses that may use SSH. Start with your own current address, for example `{ 192.0.2.10/32 }` |
| `admin6` | The same for IPv6. **It is not marked, and allows every address until you change it.** If you do not use IPv6 for SSH, write `{ ::1/128 }` |

If the server is behind address translation, add one more line under `LFM_NODE_HOST`, at the same indentation, with your public address:

```
      LFM_PUBLIC_IP=203.0.113.20
```

- **Use a name, not a number, in `LFM_NODE_HOST`.** A name can later be pointed to another address.
- **Choose the version.** `LFM_IMAGE` ends with `latest`, the newest release at the time of the installation. To have a certain one, write for example `v0.13.1` in its place.
- **No passwords or tokens in the file.** A cloud provider stores it.
- **Keep your copy private**, and out of the project's repository. You need it again if you must replace the server.

If you have the program `cloud-init` on your own computer, check the file before you use it:

```sh
cloud-init schema --config-file cloud-init.yaml
```

## Install on a cloud server

1. If the provider has its own firewall, make its rules first, from [Ports to open](#ports-to-open). Allow TCP 22 from your own address only.
2. Create a server with the **Debian 13** image, in the size you chose.
3. Paste the filled-in file into the field for user data.
4. Add the [DNS records](#names-and-dns) with the server's address.
5. Wait a few minutes and connect:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com
```

At the first connection, SSH shows the server's key. Compare it with the one in the provider's console, if the console shows it.

Go on to [Take the control node into use](#take-the-control-node-into-use).

## Install on your own virtual server or on bare metal

Here you install Debian yourself, and then give the settings file to the same program, cloud-init, that does the work in the cloud.

### 1. Install Debian 13

1. Download the small installation image (*netinst*) for your processor from [debian.org](https://www.debian.org/distrib/netinst), and check its checksum. For bare metal, write it to a USB stick. For a virtual server, attach it as a CD.
2. Start the computer from it and choose **Install**.
3. **Host name:** the first part of the control node's name, such as `cn1`.
4. **Root password: leave it empty.** The installer then gives your own account the right to use `sudo`.
5. **Your own account:** make one, such as `localadmin`, with a long password. It works only at the computer's own screen and keyboard, and not over SSH. It is your last way in if SSH fails.
6. **Disks:** use the whole disk. With two disks, this is where you set up RAID 1.
7. **Software:** choose only **SSH server** and **standard system utilities**. No desktop.
8. When the computer has restarted, sign in at its screen.

If the server needs a fixed address and your router does not give one, set it now in `/etc/network/interfaces`.

On bare metal, also install a program that watches the disks:

```sh
sudo apt install smartmontools
```

### 2. Give it the settings file

Install cloud-init, and tell it to leave the network settings as they are:

```sh
sudo apt update
sudo apt install cloud-init
echo 'network: {config: disabled}' | sudo tee /etc/cloud/cloud.cfg.d/99-lfmconnect-network.cfg
```

Copy your filled-in `cloud-init.yaml` to the server, for example over SSH in the local network or on a USB stick. Then put it where cloud-init looks for it. The second file gives the installation an ID and sets the host name:

```sh
sudo mkdir -p /var/lib/cloud/seed/nocloud
sudo install -m 600 cloud-init.yaml /var/lib/cloud/seed/nocloud/user-data
printf 'instance-id: cn1-first\nlocal-hostname: cn1\n' | sudo tee /var/lib/cloud/seed/nocloud/meta-data
rm cloud-init.yaml
sudo cloud-init schema --config-file /var/lib/cloud/seed/nocloud/user-data
```

The last command must say that the file is valid. Then restart:

```sh
sudo reboot
```

cloud-init now does the same work as in the cloud. It takes some minutes, and the computer can restart once more by itself.

**Your own account can no longer use SSH**, only `lfmadmin` can, with the key that you put in the file. The server also makes new SSH keys for itself, so your computer warns about a changed key if you connected before. That is expected this one time. At the server's screen, this shows the new one to compare with:

```sh
ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub
```

### 3. Keep the settings in place

cloud-init has done its work. Turn it off, so that nothing in it runs again by accident:

```sh
sudo touch /etc/cloud/cloud-init.disabled
```

If your virtualisation can give user data to a virtual machine by itself, you can use a ready-made cloud image of Debian 13 and the same file, as in the cloud. [Proxmox VE](https://pve.proxmox.com/wiki/Cloud-Init_Support) does this with the setting `cicustom`.

## Take the control node into use

### 1. Check that the installation is ready

```sh
ssh lfmadmin@cn1.lfmconnect.example.com
cloud-init status --wait
systemctl status lfm-control
```

The first download of the program can take some minutes more. `lfm-control` must then be `active (running)`. If it is not, look at its log:

```sh
sudo journalctl -eu lfm-control
```

If you turned cloud-init off, `cloud-init status` says `disabled`. That is right.

### 2. Install the server's newest commands

The backup command is not in the settings file, because some providers limit its size. Fetch it from the program itself:

```sh
sudo docker cp lfm-control:/server/. /root/lfm-server
sudo sh /root/lfm-server/install
```

### 3. Found the cluster

Do this with the cluster manager. The setup page can be reached only from the server itself, so open a tunnel from the computer that the cluster manager will use, and leave it open:

```sh
ssh -L 8445:localhost:8445 lfmadmin@cn1.lfmconnect.example.com
```

In the same window, find the newest one-time link:

```sh
sudo journalctl -u lfm-control | grep -o 'http://localhost:8445/.*' | tail -1
```

The cluster manager opens the link in a browser on that computer and follows the [cluster manager guide](cluster-manager.md). In releases after 0.13.1, the page first asks what you want to set up: choose **A new cluster**. Do not look at or copy the recovery key. When the setup is complete, the page closes for good.

### 4. Check it from outside

From a computer in another network:

```sh
curl https://lfmconnect.example.com/healthz
```

The answer must be `ok`. The first visit can take some seconds, while the server gets its certificate. Then sign in with two devices in different networks and talk in a talkgroup. That is the only real test of the audio port.

## Secure SSH

SSH opens the whole server, because the account `lfmadmin` can become root without a password. This section is a short version of the [control node hardening](../design/control-node-hardening.md) specification.

### What is already done

The settings file turns off passwords and root sign-in, lets in only `lfmadmin`, limits new connections to 10 a minute, and allows tunnels only to the setup page.

### What you must do

1. **Do not leave port 22 open to every address.** Choose a way in from the table below.
2. **Always have two ways in that do not depend on each other**, and test both.
3. **Give every admin their own SSH key**, with a passphrase or on a security key. Put each on its own line in `/home/lfmadmin/.ssh/authorized_keys`, and remove it when the person leaves the task.
4. **Use two-step sign-in** at the cloud provider, the DNS service and the access service. Each of them can open the way to your server.

### Choose the ways in

| Way | How it works | Fits |
| --- | --- | --- |
| Access service, such as Cloudflare | The server connects out to the service, and you sign in there first. No open port for SSH | All platforms. **Recommended first way** |
| WireGuard | Your computer joins a private network with the server | All platforms. Depends on no other company |
| Opened when needed | The provider's firewall keeps port 22 closed, and you open it in the control panel for a moment | Cloud. **Recommended second way** there |
| Fixed address | The firewall lets in only your own address | An office with an address that does not change |
| The computer's own screen and keyboard | You sign in with your own account from the installation | Bare metal and your own virtual server. **A good second way** there |

In the cloud, the provider's console is not a second way in, because the accounts there have no password.

| Platform | A good pair |
| --- | --- |
| Cloud server | An access service, and port 22 opened when needed |
| Your own virtual server | An access service or WireGuard, and the console of the host |
| Bare metal | An access service or WireGuard, and the computer's own keyboard |

### Set up an access service

The [control node admin guide](control-node-admin.md#example-ssh-through-cloudflare) has the whole example with Cloudflare. LFMconnect does not depend on it, and another service will do if it meets the [rules in the hardening specification](../design/control-node-hardening.md#choosing-another-service).

### Set up WireGuard

WireGuard makes a small private network between the server and each admin's computer. The example gives the server the address `10.77.0.1` and the first admin `10.77.0.2`. If your own network uses these addresses, choose others.

**1. On the server,** install the program and make its key:

```sh
sudo apt install wireguard-tools
sudo sh -c 'umask 077; wg genkey > /etc/wireguard/server.key'
sudo sh -c 'wg pubkey < /etc/wireguard/server.key'
```

The last command shows the server's public key. Each admin needs it.

**2. On the admin's computer,** install [WireGuard](https://www.wireguard.com/install/) and add an empty tunnel. The program makes a key pair and shows the public key. Fill in the rest:

```
[Interface]
PrivateKey = (made by the program)
Address = 10.77.0.2/32

[Peer]
PublicKey = SERVER-PUBLIC-KEY
Endpoint = cn1.lfmconnect.example.com:51820
AllowedIPs = 10.77.0.1/32
PersistentKeepalive = 25
```

**3. On the server,** create `/etc/wireguard/wg0.conf`, for example with `sudo nano /etc/wireguard/wg0.conf`. Add one `[Peer]` part for each admin, each with an address of its own:

```
[Interface]
Address = 10.77.0.1/24
ListenPort = 51820
PostUp = wg set %i private-key /etc/wireguard/server.key

[Peer]
# The first admin's name
PublicKey = ADMIN-PUBLIC-KEY
AllowedIPs = 10.77.0.2/32
```

**4. Open the firewall for it.** In `/etc/nftables.conf`, add these two lines before the line for port 443:

```
    iifname "wg0" tcp dport 22 accept
    udp dport 51820 accept
```

Check the rules, take them into use and start WireGuard:

```sh
sudo nft -c -f /etc/nftables.conf && sudo systemctl reload nftables
sudo systemctl enable --now wg-quick@wg0
```

Open UDP port 51820 also in the provider's firewall, or forward it in your router.

**5. Try it.** Turn on the tunnel on the admin's computer, and connect:

```sh
ssh lfmadmin@10.77.0.1
```

A lost computer can open the tunnel, so remove its `[Peer]` part and its SSH key at once.

### Close the direct way

**First test your second way in, and keep one SSH session open.** Then decide what the server's own firewall lets in, in the file `/etc/lfmconnect/admin-addresses.nft`:

| Your choice | `admin4` | `admin6` |
| --- | --- | --- |
| No direct SSH at all | `{ 127.0.0.1/32 }` | `{ ::1/128 }` |
| A fixed address | Your own, such as `{ 192.0.2.10/32 }` | Your own, or `{ ::1/128 }` |
| Opened when needed in the provider's firewall | `{ 0.0.0.0/0 }` | `{ ::/0 }` |

Take the change into use:

```sh
sudo nft -c -f /etc/nftables.conf && sudo systemctl reload nftables
```

Then try from an address that should not get in. This must fail:

```sh
ssh -o ConnectTimeout=5 lfmadmin@cn1.lfmconnect.example.com
```

## Set up backups

The backups contain everything that is needed to build the control node again, including its private key.

1. Make the first backup as soon as the cluster has been founded:

```sh
sudo lfm-backup
```

2. Copy it away from the server, to an encrypted disk. Run this on your own computer, in Linux, macOS or the Windows Command Prompt, but not in PowerShell:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com "sudo tar c -C /var/backups lfmconnect" > lfm-backups.tar
```

3. **Practise the restore** once on another computer that has no connection to the internet, or while the real one is off. The steps are in the [control node admin guide](control-node-admin.md#restore).

**Make the backup every night by itself.** LFMconnect does not do it for you yet. This command adds it to the server's own timetable:

```sh
printf '15 2 * * * root /usr/local/sbin/lfm-backup\n' | sudo tee /etc/cron.d/lfm-backup
```

The newest 10 backups are kept, so this covers 10 nights. Copying them away is still your task.

A snapshot at the cloud provider or on the host is not a replacement. It is lost with the account or the host. It also holds the private key, so protect it in the same way.

## Set up monitoring

**Watch the control node from outside.** A server that has stopped cannot tell about it. LFMconnect has no alarms of its own yet, so use a monitoring service or program that you already know. It must be able to reach you when you are not at a computer.

### What to watch from outside

| What | How | Alarm when |
| --- | --- | --- |
| The web address | `https://lfmconnect.example.com/healthz` must answer `ok` | It has failed for 2 minutes |
| The web certificate | Its end date | Less than 14 days left. The control node renews it well before that |
| The port for radio nodes | A TCP connection to port 8444 | It has failed for 2 minutes |
| The names | They lead to the right address | They change |

`healthz` tells only that the web address works. It says nothing about radios or audio, so also use the system: a short daily call in a talkgroup tells more than any program.

If you have no monitoring program, run this script every few minutes on another computer, in another place. It prints nothing when all is well:

```sh
#!/bin/sh
# Watches an LFMconnect control node from another computer.
web=lfmconnect.example.com
node=cn1.lfmconnect.example.com

[ "$(curl -fsS -m 10 "https://$web/healthz" 2>&1)" = ok ] ||
	echo "$web: the web address does not answer"
openssl s_client -connect "$web:443" -servername "$web" </dev/null 2>/dev/null |
	openssl x509 -noout -checkend 1209600 >/dev/null 2>&1 ||
	echo "$web: the certificate is missing or ends within 14 days"
nc -z -w 5 "$node" 8444 >/dev/null 2>&1 ||
	echo "$node: the port for radio nodes does not answer"
```

Started from cron, it sends its output by email, if the computer can send email.

### What to watch on the server

| What | Command | Act when |
| --- | --- | --- |
| The service | `systemctl is-active lfm-control` | It does not say `active` |
| Restarts of the service | `systemctl show -p NRestarts lfm-control` | The number grows by itself |
| Errors in the log | `sudo journalctl -u lfm-control --since -1d \| grep -E 'level=(WARN\|ERROR)'` | There is something that you do not know |
| Disk space | `df -h /` | Less than 20 % is free |
| Memory | `free -h` | Less than 300 MB is available |
| Backups | `sudo lfm-backup status` | The newest one is too old, or one is damaged |
| Failed services | `systemctl --failed` | The list is not empty |
| The clock | `timedatectl` | It does not say `System clock synchronized: yes` |
| Security updates | `sudo tail /var/log/unattended-upgrades/unattended-upgrades.log` | There are errors |
| The disks, bare metal only | `sudo smartctl -H /dev/sda` | It does not say `PASSED` |

A monitoring program that you install on the server is one more way in. Choose one that only sends data out, or that listens only in the WireGuard network. Do not open a port for it to everyone.

### What to watch in LFMconnect

- **Radio nodes and radios:** the web page shows which are connected. If all radios say **Connected without UDP**, check UDP port 8443.
- **Failed sign-ins:** the cluster manager sees them under **Latest events** in **Management**. They are not in the server's log.
- **New releases:** follow the project's [releases](https://github.com/lfmsoftware/lfmconnect/releases) on GitHub. With **Watch**, **Custom**, **Releases** you get an email about each one.

### Logs

The server keeps the log of the control node and of SSH in its system log, up to a tenth of the disk. It has network addresses and tells who talked and when, so it is personal data. Decide how long you keep it. This example keeps 90 days and at most 1 GB:

```sh
sudo mkdir -p /etc/systemd/journald.conf.d
printf '[Journal]\nSystemMaxUse=1G\nMaxRetentionSec=90day\n' | sudo tee /etc/systemd/journald.conf.d/lfmconnect.conf
sudo systemctl restart systemd-journald
```

Somebody who breaks into the server can change its logs. If you have a log server in another place, send a copy there.

### A routine for the admins

| When | What |
| --- | --- |
| All the time | Alarms from outside reach two people |
| Every day | Somebody makes a test call |
| Every week | Look at the server's table above. Copy the backups away |
| Every month | Install the newest release with `sudo lfm-update`, see the [admin guide](control-node-admin.md#update-lfmconnect) |
| Twice a year | Test both ways in, practise the restore, go through the SSH keys and the accounts, and run the [checks of the hardening specification](../design/control-node-hardening.md#checking-a-server) |
| After every change | Check SSH from outside, and update the server's own notes |

Security updates of Debian install themselves. If one needs a restart, it comes at 03:30 by the server's own clock, and cuts all audio for a few minutes. Tell the dispatchers about this time, and set the alarms so that it does not wake anybody.

### When an alarm comes

1. Does the web page open from another network? If yes, the fault is in the first watcher's own connection.
2. Do the names still lead to the right address?
3. Does the server answer on SSH? If not, look at the provider's control panel, the host, or the computer itself.
4. Look at `systemctl status lfm-control`, `df -h` and the log. The admin guide has a [table of common faults](control-node-admin.md#if-something-goes-wrong).
5. Tell the dispatchers. While the control node is out of use, nothing goes through the system, and they need another way to talk.

If you think that somebody has broken in, stop the server, keep its disk and tell the cluster manager.

## Final checklist

- [ ] The names lead straight to the server, and `healthz` answers `ok` from another network.
- [ ] Two devices in different networks hear each other.
- [ ] From outside, only the [listed ports](#ports-to-open) are open.
- [ ] Direct SSH fails from an address that should not get in, also over IPv6.
- [ ] Two ways in have been tested.
- [ ] Each admin has an own SSH key, and there are at least two admins.
- [ ] A backup is stored encrypted away from the server, and the restore has been practised.
- [ ] An alarm from outside has been tested by stopping the control node for a moment.
- [ ] On bare metal: the computer starts by itself after the power has been cut.
- [ ] The filled-in settings file, the addresses, the names of the admins and the choices made are in the organisation's own private notes.

## Add a second control node

**This needs the release after 0.13.1 on both servers.** That release is not out yet. In 0.13.1, a second installation is a cluster of its own.

With two control nodes, radio traffic goes on when one of them stops. Web pages, phones and radio nodes know both, and move to the other one by themselves. A call that is going on ends, and the user presses again.

**The first one stays the main control node.** Users, rights, talkgroups and radios are changed only there. The other one copies the configuration and carries traffic.

### Plan it

- **Another place.** Choose another provider, city or building than the first one's, so that one fault does not stop both.
- **The same size of server, and the same ports.** There are no new ones. The control nodes talk to each other over TCP port 8444, so that port must be open **in both directions** between them.
- **Protect it as well as the first one.** It gets a copy of everything, also the password hashes and the keys of the authenticator apps.

The settings are its own:

| Value | Example |
| --- | --- |
| `LFM_NAME` | `cn2.lfmconnect.example.com` |
| `LFM_DOMAINS` | `cn2.lfmconnect.example.com` |
| `LFM_NODE_HOST` | `cn2.lfmconnect.example.com:8444` |

**Check these three carefully, because they cannot be changed after the approval.** The web name must be under the first name in `LFM_DOMAINS` of the main control node, here `lfmconnect.example.com`. Otherwise passkeys do not work on the new one.

### Prepare the main control node

1. **Make a backup** with `sudo lfm-backup`, and copy it away from the server. Once the first passkey or join code has been made, the main control node cannot go back to release 0.13.1.
2. **Update it** to the new release, with the release's number in place of `VERSION`:

```sh
sudo lfm-update VERSION
```

3. **The cluster manager adds a passkey** in **Management**, under **Your passkeys**, with **Add a passkey**. It can be in a phone, a computer or a security key. Add two, in case one is lost.
4. The cluster manager signs out, and signs in again with **Sign in with a passkey**. From now on, management opens only with a passkey.

### Install the new server

Install it as in this document, from the settings file up to [Install the server's newest commands](#2-install-the-servers-newest-commands). Both servers must run the same release.

**Do not found a cluster on it.** The new control node must be empty when it joins.

### Join the cluster

1. On the main control node, the cluster manager opens **Management**, **Control nodes**, and chooses **Make a join code**. The code works for 1 hour and for one control node. Keep it secret until it has been used.
2. Open the setup page of the **new** control node through a tunnel, as in [Found the cluster](#3-found-the-cluster), but with its own name:

```sh
ssh -L 8445:localhost:8445 lfmadmin@cn2.lfmconnect.example.com
```

3. On the setup page, choose **Another control node for a cluster**, paste the join code and choose **Ask to join**. The page shows a fingerprint. Keep it open.
4. On the main control node, the page now shows that the new one wants to join, with its addresses and a fingerprint. **Compare the two fingerprints.** If they are exactly the same and the addresses are right, choose **Approve with your passkey**.
5. The new control node copies the configuration and opens its ports.

### Check it

1. Under **Control nodes** in **Management**, both must be **Connected**, with the same version.
2. `https://cn2.lfmconnect.example.com/healthz` must answer `ok` from another network.
3. Sign in on one control node with one device and on the other with another, and talk both ways.
4. Reload the web pages that were open before, so that they know the new control node.
5. **Practise a failure.** Agree on a time, stop one of them with `sudo systemctl stop lfm-control`, and see that pages, phones and radio nodes move to the other. Start it again, and do the same with the other one.

### Look after two control nodes

- **Go through this whole document for both:** two ways in, backups, monitoring and the checklist.
- **Monitor the link.** These lines in the log tell about it: `connected to another control node`, `control node disconnected` and `not connected to the main control node`.
- **Update the other one first and the main one last,** one at a time.
- **If the main one is lost for good,** the other one can take over. It needs a cluster manager's passkey and two of the three parts of the recovery key. Without them, traffic goes on, but nobody can change anything.
- **If the link between them breaks,** both go on by themselves. Only people on the same side as a radio node hear its radios and talk through them.
- **To move one to another name or address in these settings,** remove it in **Management** and join a new, empty one with a new name.

The [technical manual](../manual/technical-manual.md#several-control-nodes) explains how it works inside.

## What has been tested

| Part | State |
| --- | --- |
| Cloud server | Used on a real cloud server with release 0.1.0, and updated since then |
| Memory and processor figures | Measured with simulated dispatchers on one computer, with release 0.13.1 |
| Bare metal and your own virtual server | Debian 13 installed with its own installer in a virtual machine with 2 GB of memory. After that, all steps up to the opened setup page, the backup, the log settings and a restart worked. The program was loaded by hand, because the test network does not reach its download address. Not tried on a real computer, with RAID or on an existing virtual server host |
| WireGuard | Worked on the same virtual machine, with a simulated admin's computer. SSH got through the tunnel, and not past it. Not tried over the internet |
| The script for monitoring | It was silent with a working test server, and warned about a stopped one and about a certificate with 5 days left |
| Address translation and `LFM_PUBLIC_IP` | Not tried with a real router |
| A second control node | Tried only on one computer, with simulated radios and breaks. Not on real servers |
| Cloudflare example | Only in a simulated network, not with a real account |
| Arm64 servers | The program is built for them, but no installation has been tried |

If something in this document does not match what you see, please [tell the project](https://github.com/lfmsoftware/lfmconnect/issues). Leave real names, addresses and keys out of the report.

## Sources

Read on 25 December 2026:

- Debian: [hardware requirements in the installation guide](https://www.debian.org/releases/trixie/arm64/ch03s04.en.html)
- cloud-init: [the NoCloud source](https://docs.cloud-init.io/en/25.1/reference/datasources/nocloud.html), which the installation on your own computer uses
- Let's Encrypt: [rate limits](https://letsencrypt.org/docs/rate-limits/)
- Proxmox VE: [cloud-init support](https://pve.proxmox.com/wiki/Cloud-Init_Support)
- LFMconnect: [control node admin guide](control-node-admin.md), [control node hardening](../design/control-node-hardening.md), [technical manual](../manual/technical-manual.md) and [concept plan](../design/concept-plan.md)
