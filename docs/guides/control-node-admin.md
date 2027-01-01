**English** | [Suomi](../fi/guides/control-node-admin.md)

# LFMconnect: control node admin guide

Version 0.28 · 1 January 2027 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

A control node admin, also called the core node admin, installs and looks after the computers that run LFMconnect's control nodes. You should be comfortable with a Linux command line.

**About this version.** The control node program works in the test version. The cloud server installer has been used **only once** on a real cloud server, with release 0.1.0. It fetches the newest released version of the program. Several control nodes have been tried together only on one computer. Do not use it for real operations.

## What the role covers

A control node signs users in, connects the talkgroups' audio and links the radio nodes. A cluster can have [several control nodes](#add-another-control-node), so that traffic goes on when one fails. They came in release 0.14.0.

| You do | You do not |
| --- | --- |
| Install the operating system and the control node | Give rights to users |
| Install updates | Approve new control nodes |
| Make and test backups | Hold the recovery key, unless you are also trusted with a part |

Those tasks belong to the cluster manager. In the test version your role is access to the server. A matching right inside LFMconnect is planned. With it you will see a node's health, start updates and sign users out.

## Before you start

You need:

- An account with a cloud provider, or your own server. Two processor cores and 4 GB of memory are plenty.
- An SSH key pair.
- A domain name whose DNS records you can edit. The examples use `lfmconnect.example.com` for users and `cn1.lfmconnect.example.com` for the control node.
- The file `cloud-init.yaml` from the project's `deploy/control` folder.
- The cluster manager at hand, for the last step.

**Choose the control node's name carefully.** It becomes part of every user's identity and must never change.

## Install on a cloud server

### 1. Prepare the settings file

Copy `cloud-init.yaml` and change the values marked `CHANGE`:

| Value | What to put there |
| --- | --- |
| SSH public key | Your own public key. Password sign-in is turned off |
| `LFM_NAME` | The control node's permanent name |
| `LFM_DOMAINS` | The users' address first, then the control node's own name. Passkeys belong to the first name |
| `LFM_NODE_HOST` | The address and port for radio nodes, for example `cn1.lfmconnect.example.com:8444` |
| `admin4` | The network addresses that may use SSH. Start with your own current address, and see [Protect SSH](#protect-ssh) |

**Choose `LFM_DOMAINS` and `LFM_NODE_HOST` with care.** They must not change after the first passkey or join code. For `LFM_NODE_HOST`, use a name and not a number address.

Do not put passwords in the file, because the provider stores it. Keep your copy private and out of the project's repository.

If you use IPv6, also limit `admin6`. It allows every address unless you change it.

### 2. Create the server

1. Choose the **Debian 13** image.
2. Paste your file into the field for user data, often called *cloud config*.
3. If the provider has its own firewall, open these ports:

| Port | Open to | Used for |
| --- | --- | --- |
| TCP 443 | Everyone | Web pages and the web certificate |
| TCP 8444 | Everyone | Radio nodes and other control nodes |
| UDP 8443 | Everyone | Audio to and from browsers, phones and radio nodes |
| TCP 22 | Your address only | Administration |

### 3. Add the DNS records

Add a record for each name, pointing to the server's address:

| Type | Name | Address |
| --- | --- | --- |
| A | `lfmconnect.example.com` | The server's IPv4 address |
| A | `cn1.lfmconnect.example.com` | The same address |

If the server has IPv6, add the same two names as AAAA records with its IPv6 address.

**Turn off the web proxy.** Some DNS providers can put their own servers between users and yours. This is called a proxy. It must be off for both names, or the control node will not work.

With Cloudflare as the example, for each record:

1. Open your domain in the Cloudflare dashboard and go to its DNS records.
2. Choose **Add record**, or **Edit** on a record that exists already.
3. Switch **Proxy status** off, so that it says **DNS only** with a grey cloud. **Proxied** with an orange cloud is wrong. Look at this every time, because the proxy can be on when you add a record.
4. Choose **Save**.

Other names in the same domain can keep their proxy, because each record has its own setting.

The proxy must be off, and stay off, because:

- **Certificate:** the certificate service, Let's Encrypt, checks the name by connecting to your server on port 443. With the proxy on, it reaches Cloudflare instead, and the control node gets no certificate. The check is repeated at every renewal.
- **Radio nodes:** they connect to port 8444, which Cloudflare's proxy does not pass on. They also accept only the control node's own certificate.
- **SSH:** it does not pass through the proxy, so you could not connect by name.

Audio always goes straight to the server's address, so a proxy would not protect or hide it either.

**Check both names** from your own computer:

```sh
nslookup lfmconnect.example.com 1.1.1.1
nslookup cn1.lfmconnect.example.com 1.1.1.1
```

Both must answer with your server's own address. If you see other addresses, the proxy is still on. After switching it off, wait five minutes and check again. If you had already opened the web page, the certificate can take up to an hour more, because Let's Encrypt limits how often it can be tried.

### 4. Start the control node

Wait a few minutes, then connect:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com
cloud-init status --wait
```

The server then fetches the program and starts the control node by itself. The download can take a few minutes. You need no GitHub account or token.

### 5. Open the setup page with the cluster manager

The setup page can be reached only from the server itself. Open a tunnel from the computer that the cluster manager will use, and leave it open:

```sh
ssh -L 8445:localhost:8445 lfmadmin@cn1.lfmconnect.example.com
```

In the same window, find the newest one-time link:

```sh
sudo journalctl -u lfm-control | grep -o 'http://localhost:8445/.*' | tail -1
```

If nothing is printed, your server may have been set up with the settings file of version 0.1.0. Use this command instead:

```sh
sudo journalctl -a -u lfm-control |
  grep -ao 'http://localhost:8445/[^[:cntrl:][:space:]]*' | tail -1
```

The cluster manager opens the link in a browser on that computer and follows the *cluster manager guide*. Do not look at or copy the recovery key.

When setup is complete, the page closes for good. Check that users can open the web address. The first visit can take some seconds, while the server gets its certificate.

## Add another control node

A second control node keeps the traffic going when the first one fails. Put it in another place, preferably with another provider. At least one should run on hardware that your organisation controls.

**One control node is the main one,** and changes are made only there. The others copy them. The cluster manager can move the main role with the recovery key, as the *cluster manager guide* tells.

**Before you start:**

- Update the first control node to release 0.14.0 or newer, and check `LFM_DOMAINS` and `LFM_NODE_HOST` on it. Later they cannot be changed.
- Make a backup of it and copy it away from the server. **After the first passkey or join code, you cannot go back to release 0.13.1 or older.**
- Ask the cluster manager to add two passkeys.

**Install the new server** in the same way as the first one, up to the setup page, with the same release. Give it settings of its own:

| Value | Example |
| --- | --- |
| `LFM_NAME` | The new control node's own permanent name |
| `LFM_DOMAINS` | `cn2.lfmconnect.example.com` |
| `LFM_NODE_HOST` | `cn2.lfmconnect.example.com:8444` |

- **The web name must be below the first one's web address,** as in the example. Otherwise the cluster manager's passkeys do not work there.
- **Open the same ports as on the first one.** TCP 8444 must be open at both, because the control nodes use it between themselves, in both directions.
- **Use a fixed address.** If the server's address changes, sound to web pages and phones can stop.

**Join the cluster** together with the cluster manager:

1. Open the setup page through the tunnel, as in [step 5](#5-open-the-setup-page-with-the-cluster-manager). On the new server you can do this yourself.
2. Choose **Another control node for a cluster**.
3. Paste the join code that the cluster manager gives you, and choose **Ask to join**. The code works for 1 hour.
4. Read the fingerprint on the page aloud to the cluster manager, who compares it with their own page and approves.
5. Wait until the page says **This control node is now in the cluster**. Then open its web address and check that you can sign in.

**The new server now has everything,** also password hashes and the keys of the authenticator apps. Protect and back it up as well as the first one.

If a control node must get another name or address, the cluster manager removes it, and you install it again as a new one, with an empty data folder and a new name.

## Protect SSH

SSH opens the whole server, so do not leave it open to every address. How you limit it is your choice. These are common ways:

| Way | How it works | Good to know |
| --- | --- | --- |
| Access service, such as Cloudflare | The server connects out to the service, and you sign in there first | No open SSH port. Works from any network |
| WireGuard | Your computer joins a private network with the server | Depends on no other company |
| Fixed address | The firewall lets in only your own address | Works only if your address never changes |
| Opened when needed | The provider's firewall keeps port 22 closed, and you open it in the provider's control panel for a moment | Good as a second way |

**Always have two ways in, and test both.** If the only one fails, you cannot reach the server. The provider's console does not help, because the server's accounts have no password. The document *control node hardening* in `docs/design` compares the ways and gives the firewall settings for each.

### Example: SSH through Cloudflare

This is one example. LFMconnect does not need Cloudflare, and you can remove it later without reinstalling the server.

A small program on the server, `cloudflared`, connects out to Cloudflare. You sign in to Cloudflare first, and then to the server with your own SSH key as before. Cloudflare carries the connection but cannot read it.

You need:

- A working SSH connection to the server, made as in [step 4](#4-start-the-control-node).
- A domain whose DNS is at Cloudflare, and Cloudflare's Zero Trust turned on for the account. The free plan is enough for a small team.
- Two-step sign-in on the Cloudflare account itself.
- A new name for SSH, directly under the domain. The example uses `ssh-cn1.example.com`. **Do not use the names of LFMconnect.** Their proxy must stay off.

Cloudflare changes its pages now and then, so a button can have another name than here.

**1. Say who may connect.** Do this first, so that the new name is never open to others. In the Cloudflare dashboard:

1. Go to **Zero Trust**, **Access controls**, **Access settings**. Under **Allow multi-factor authentication (MFA)**, choose the methods you accept, such as a security key, and save.
2. Go to **Access controls**, **Applications** and choose **Create new application**.
3. Choose **Self-hosted and private**, then **Add public hostname**, and give the name `ssh-cn1.example.com`.
4. Add an access policy with the action **Allow** that lists the email address of each control node admin. Everybody else is refused.
5. Set the application to require MFA. If you do not see the choice, create the application, open it again with **Edit**, and look for the **MFA** tab under **Authentication**.
6. Each admin then opens `https://YOUR-TEAM.cloudflareaccess.com/AddMfaDevice` and adds their own device. `YOUR-TEAM` is your team name in Zero Trust.

**2. Create the tunnel on your own computer.** Install `cloudflared` from [Cloudflare's download page](https://developers.cloudflare.com/tunnel/downloads/). Then run:

```sh
cloudflared tunnel login
cloudflared tunnel create lfm-cn1
cloudflared tunnel route dns lfm-cn1 ssh-cn1.example.com
```

The first command opens a browser, where you choose the domain. The second shows the tunnel's ID and the name of its key file, which ends with `.json`. Copy that file to the server, with the ID in place of `TUNNEL-ID`:

```sh
scp ~/.cloudflared/TUNNEL-ID.json lfmadmin@cn1.lfmconnect.example.com:tunnel.json
```

**Keep these files secret.** The `.json` file can run your tunnel, and `cert.pem` in the same folder can manage all tunnels of the account. Delete both from your computer when everything works. You get a new `cert.pem` by signing in again.

**3. Install the program on the server.** These commands come from [Cloudflare's package page](https://pkg.cloudflare.com/). The last one adds the program to the automatic updates, because Debian's own do not cover it:

```sh
sudo mkdir -p --mode=0755 /usr/share/keyrings
curl -fsSL https://pkg.cloudflare.com/cloudflare-main.gpg | sudo tee /usr/share/keyrings/cloudflare-main.gpg >/dev/null
echo 'deb [signed-by=/usr/share/keyrings/cloudflare-main.gpg] https://pkg.cloudflare.com/cloudflared any main' | sudo tee /etc/apt/sources.list.d/cloudflared.list
sudo apt-get update && sudo apt-get install cloudflared
echo 'Unattended-Upgrade::Origins-Pattern:: "site=pkg.cloudflare.com";' | sudo tee /etc/apt/apt.conf.d/53cloudflared
```

**4. Start the tunnel.** Put the key file in its place:

```sh
sudo install -d -m 700 /etc/cloudflared
sudo install -m 600 tunnel.json /etc/cloudflared/tunnel.json
rm tunnel.json
```

Create the file `/etc/cloudflared/config.yml`, for example with `sudo nano /etc/cloudflared/config.yml`. It lets the tunnel reach only SSH:

```yaml
tunnel: TUNNEL-ID
credentials-file: /etc/cloudflared/tunnel.json
ingress:
  - hostname: ssh-cn1.example.com
    service: ssh://localhost:22
  - service: http_status:404
```

Check the file and start the service. The first command must say `OK`:

```sh
sudo cloudflared tunnel --config /etc/cloudflared/config.yml ingress validate
sudo cloudflared --config /etc/cloudflared/config.yml service install
systemctl status cloudflared
```

**5. Connect through it.** On your own computer, add this to the file `~/.ssh/config`:

```
Host cn1-admin
  HostName ssh-cn1.example.com
  HostKeyAlias cn1.lfmconnect.example.com
  User lfmadmin
  ProxyCommand cloudflared access ssh --hostname %h
```

If your computer does not find `cloudflared`, write its full path there. The line `HostKeyAlias` makes your computer expect the same server key as before. If it warns about a changed key, stop and find out why.

```sh
ssh cn1-admin
```

A browser opens for the sign-in to Cloudflare, and then the server answers. From now on, use `cn1-admin` in place of `lfmadmin@cn1.lfmconnect.example.com` in the commands of this guide. The tunnel to the setup page works too:

```sh
ssh -L 8445:localhost:8445 cn1-admin
```

**6. Close the direct way.** First choose and test your second way in. If it is a fixed address, keep that address in the file below. If it is WireGuard, first add its lines from the hardening document. If you open port 22 only when needed, close it in the provider's firewall and leave this file open to every address, because otherwise the server itself would still refuse you.

To close direct SSH in the server's own firewall, set these values in `/etc/lfmconnect/admin-addresses.nft`:

```
define admin4 = { 127.0.0.1/32 }
define admin6 = { ::1/128 }
```

Keep your SSH session open, and take the change into use:

```sh
sudo nft -c -f /etc/nftables.conf && sudo systemctl reload nftables
```

Then try both ways in another window. `ssh cn1-admin` must work, and this must fail:

```sh
ssh -o ConnectTimeout=5 lfmadmin@cn1.lfmconnect.example.com
```

**Afterwards:**

- **When an admin leaves,** remove them from the policy in Cloudflare, and their key from `~/.ssh/authorized_keys` on the server.
- **If Cloudflare is out of order,** the radio traffic goes on. Use your second way in.
- **`lfm-backup` does not save the folder `/etc/cloudflared`.** On a new server, repeat the example from the start with a new tunnel.

These steps follow Cloudflare's instructions of December 2026. The settings file, the SSH settings and the firewall have been tested in a simulated network, but the whole example **not yet with a real Cloudflare account**.

## Install without cloud-init

`compose.yaml` in the same folder runs the control node on any computer with Docker or Podman Compose. Put a `control.env` file next to it, with the settings shown in `cloud-init.yaml`. You must then set up the firewall, SSH and automatic updates yourself.

To try LFMconnect on one computer without a server, follow `docs/test-setup.md` in the project.

## Daily care

| Task | Command |
| --- | --- |
| See if it is running | `systemctl status lfm-control` |
| Follow the log | `sudo journalctl -fu lfm-control` |
| Restart | `sudo systemctl restart lfm-control` |
| Check disk space | `df -h` |
| Make a backup | `sudo lfm-backup` |
| See the state of the backups | `sudo lfm-backup status` |

A restart cuts all audio for a moment. People stay signed in, and their pages connect again by themselves. Agree on a time with the dispatchers.

Debian installs its security updates by itself. If one needs a restart, the server restarts at 03:30 by its own clock.

## Update LFMconnect

1. Tell the dispatchers.
2. Run the update with the number of the wanted version:

```sh
sudo lfm-update 0.10.0
```

3. Wait until it says `Running`. It first downloads the version and makes a backup, and only then changes the version and restarts. If the download or the backup fails, nothing is changed.
4. Open the web page, or ask a dispatcher to, and check that the talkgroups and radio nodes are back. The top of the page shows the control node's name and version.

**Releases up to 0.8.0 do not have this form of the command.** They ignore the number and stay at the old version. Update from them like this:

1. Make a backup with `sudo lfm-backup`. In release 0.5.1 and older, [make it by hand](#make-a-backup-in-release-051-or-older).
2. Set the wanted version in the `LFM_IMAGE` line of `/etc/lfmconnect/control.env`.
3. Run `sudo lfm-update` without a number.
4. [Install the server's newest commands](#install-the-servers-newest-commands). From then on, one command is enough.

**The program has a new address.** Releases after 0.4.0 are only at `ghcr.io/lfmsoftware/lfm-control`. If the `LFM_IMAGE` line still says `ghcr.io/khuopio/lfm-control`, change that part by hand. Otherwise the control node stays at release 0.4.0, even if the line ends with `latest`. Releases up to 0.4.0 stay at the old address, so use that one if you must go back to them.

An update cuts all audio for a moment, like a restart. People stay signed in. Open pages say that the control node has been updated and offer to reload.

**With several control nodes,** update the others first and the main one last, one at a time. Check under **Control nodes** in **Management** that each one is connected again before you go on. If a control node is too old to understand a new kind of change, it stops copying changes but still carries traffic.

**The radio nodes follow.** From release 0.4.0, the control node also brings updates to the radio nodes that were installed from an image. It updates them one at a time, each when its radios have been quiet for 10 minutes. They do not go back if you go back to an older release.

- Tell the radio node admins before you update.
- The download is about 280 MB larger than before, because it contains these updates. Check the disk space first.
- To stop these updates, add the line `LFM_NODE_UPDATES=` to `/etc/lfmconnect/control.env` and restart the control node. Remove the line to start them again. Radio nodes then also miss their security fixes, so do not leave it there.
- Update at least once a month when there is a new release, because the security fixes of these radio nodes come only this way.

**You cannot always go back to an older release.** The way back is then the backup from before the update.

- **The first release after 0.15.2** knows a radio card that can change channel, the RIM-Maxtrac. Once somebody has chosen it for a radio, the control node cannot go back to 0.15.2 or older. Update all control nodes and the radio node before anybody chooses it.
- **Release 0.15.0** lets a cluster manager rename and delete talkgroups, and remove a user from one of them. After the first such change, the control node cannot go back to 0.14.0 or older.
- **Release 0.14.0** brings passkeys and several control nodes. After the first passkey or join code, the control node cannot go back to 0.13.1 or older.
- **Release 0.10.0** lets every user have an authenticator app. Once somebody other than the first cluster manager has set one up, the control node cannot go back to 0.9.0 or older. Those releases also do not know the rule that a user must have one.
- **Release 0.5.1** brings the details of each radio and its channels. Once somebody has saved them, the control node cannot go back to 0.5.0 or older.
- **Release 0.4.0** brings talk time limits. Once somebody has set one, the control node cannot go back to 0.3.0 or older. Calls then end after 1 minute unless a manager changes the limit, so tell the dispatchers before you update.
- **Release 0.3.0** brings real radio interface cards. Once somebody has added a radio node or changed a radio there, the control node cannot go back to 0.2.0 or older. Afterwards, each radio needs an interface card, so tell the radio node admin before you update.
- **Release 0.1.2.** Once somebody has added a TEST talkgroup or a parrot, or changed a user's access, the control node can no longer go back to 0.1.0 or 0.1.1, because those releases do not know these changes. Pages of those releases do not show the version or the message about the update, so ask dispatchers to reload after you update from them.

### Remove an old GitHub token

The program is public since 23 December 2026, so a server needs no token to fetch it. A server that was installed earlier may still have one. **Remove it**, because an expired token can block the downloads, and the web page warns about it from 7 days before its end date:

```sh
sudo docker logout ghcr.io
sudo lfm-token-check
```

The second command clears the warning. Then delete the token on GitHub too, if nothing else uses it.

Only releases up to 0.4.0, at the old address, still need a token. If you may have to go back to them, keep it.

### Install the server's newest commands

`lfm-update` replaces only the control node program. Release 0.5.1 brings `lfm-token-check`, release 0.6.0 brings `lfm-backup`, and release 0.9.0 brings `lfm-update` with a version number. After you have updated to each of them, install the server's newest commands. Do it on a new server too:

```sh
sudo docker cp "$(sudo docker ps -qf name=control):/server/." /root/lfm-server
sudo sh /root/lfm-server/install
```

## Back up

One command makes a backup and shows the state of all backups:

```sh
sudo lfm-backup
```

**Release 0.5.1 and older ones do not have it.** With release 0.6.0 or newer, [install the server's newest commands](#install-the-servers-newest-commands) first, if the server does not know it.

- **What is saved:** the LFMconnect program that is running, its settings, and all data, such as users, radios and the cluster's private key. The server's GitHub token is not saved.
- **The newest 10 backups are kept** in `/var/backups/lfmconnect`. When the eleventh is complete, the oldest is deleted.
- **Sound is held for about a tenth of a second.** Nobody is disconnected, so you can make a backup at any time.
- **The state** shows when each backup was made, its folder, its size and whether it is good or damaged, and then the free disk space. `sudo lfm-backup status` shows this without making a backup.

With several control nodes, back up each of them. Make a backup before each update and after larger changes to users or radio nodes.

**Copy the backups away from the server.** They are lost if the server is lost. Run this on your own computer, in Linux, macOS or the Windows Command Prompt (not PowerShell, which can damage the file), and save the file on an encrypted disk:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com "sudo tar c -C /var/backups lfmconnect" > lfm-backups.tar
```

**Anyone with a copy could pretend to be your cluster**, so never keep one unencrypted. Also keep your filled-in settings file.

### Make a backup in release 0.5.1 or older

This stops the control node for a moment, so tell the dispatchers first:

```sh
sudo systemctl stop lfm-control
sudo sh -c 'umask 077; tar czf /root/lfm-backup.tar.gz -C /var/lib lfmconnect'
sudo systemctl start lfm-control
```

Move the file to an encrypted disk away from the server. To restore it, stop the control node, move `/var/lib/lfmconnect` aside, run `sudo tar xzpf lfm-backup.tar.gz -C /var/lib` in the folder of the file, and start the control node again with the release that made the backup.

## Restore

These steps are for backups made with `lfm-backup`. To go back on the same server, start from step 3. The backups are already there.

1. Install a new server with the same settings file, so that the control node keeps its name. Make sure the old server is off. Never run two copies of the same control node.
2. Copy `lfm-backups.tar` to the new server and unpack it:

```sh
scp lfm-backups.tar lfmadmin@cn1.lfmconnect.example.com:
ssh lfmadmin@cn1.lfmconnect.example.com
sudo tar xpf lfm-backups.tar -C /var/backups
rm lfm-backups.tar
```

3. Become root, list the backups and go to the folder of the one you want. The name here is an example:

```sh
sudo -i
ls /var/backups/lfmconnect
cd /var/backups/lfmconnect/20261223-064833-v0.5.0
```

4. Check the backup. Go on only if every line says `OK`:

```sh
sha256sum -c SHA256SUMS
```

5. Stop the control node, put the backup in place and start again:

```sh
systemctl stop lfm-control
mv /var/lib/lfmconnect /var/lib/lfmconnect.old
tar xzpf files.tar.gz -C / --numeric-owner var/lib/lfmconnect etc/lfmconnect
docker load -i image.tar.gz
systemctl start lfm-control
```

6. On a new server, point the DNS records to it.
7. When everything works, delete `/var/lib/lfmconnect.old`. It holds a private key too.

Changes made after the backup are lost. That includes disabled users, so check with the cluster manager that nobody has got their access back.

**With several control nodes,** a main control node that is restored from an old backup gets the newer changes back from the others. If it is gone for good, the cluster manager can make another one the main one instead.

Restoring the program, settings and data from a copied backup has been tested in a test environment. The full restore on a new cloud server has not, so practise it before you need it.

## Remove a cluster manager's lost passkeys

Use this when a cluster manager has lost all their passkeys and cannot open **Management**. **Make sure that the request really comes from them.** Do it on the main control node, with their cluster handle in place of `HANDLE`. All audio on that control node stops for a moment.

```sh
sudo systemctl stop lfm-control
cd /etc/lfmconnect
sudo docker compose --env-file control.env run --rm control -reset-passkeys HANDLE
sudo systemctl start lfm-control
```

The command says how many passkeys it removed. The manager then opens **Management** with their password and one-time code, and adds new passkeys.

## If something goes wrong

| Problem | What to do |
| --- | --- |
| The web page does not open, or shows a certificate or Cloudflare error | First check both names with `nslookup`, as in step 3. They must give the server's own address. Then check TCP port 443 and the log |
| The certificate is refused | The domain must point straight to this server, not to a proxy, and TCP port 443 must be open to everyone |
| Users sign in but hear nothing | Check that UDP port 8443 is open. If the server is behind address translation, set `LFM_PUBLIC_IP` |
| All radios show **Connected without UDP** | They work, but their sound breaks up more easily. Check that UDP port 8443 is open, also in the provider's firewall. Radio nodes with release 0.7.2 or older always show this |
| All radio nodes are offline | Check TCP port 8444, `LFM_NODE_HOST` and that the control node's name is not behind a proxy |
| The log shows `blob data` instead of text | Add `-a` to the command: `sudo journalctl -a -u lfm-control`. This happens on servers set up with the settings file of version 0.1.0 |
| The log repeats `unauthorized` or `denied` | Check the address in the `LFM_IMAGE` line. If the server has an old GitHub token, [remove it](#remove-an-old-github-token) |
| A control node is **Not connected** under **Control nodes** | Check that it runs, and that TCP port 8444 is open at both servers. The log tells why: `sudo journalctl -u lfm-control -n 50` |
| The new control node cannot join | The join code may be used or older than 1 hour. Ask for a new one. Check that the new server reaches TCP port 8444 of the main one |
| The setup link does not work | A new link is made at each start. Use the newest one, and check that the tunnel is open. If the command prints no link, see step 5 |
| The server may have been broken into | Stop it, keep the disk for study and tell the cluster manager |

## Planned: sign a user out at once

You will be able to end any user's sign-in and drop their connection at once, for example when a phone is lost. In the test version, only a cluster manager can do this, under **Active sign-ins** in **Management**. If a user tells you about a lost phone, contact a cluster manager at once.
