# LFMconnect: control node admin guide

Version 0.18 · 23 December 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

A control node admin, also called the core node admin, installs and looks after the computers that run LFMconnect's control nodes. You should be comfortable with a Linux command line.

**About this version.** The control node program works in the test version. The cloud server installer has been used **only once** on a real cloud server, with release 0.1.0. It fetches the newest released version of the program. Do not use it for real operations.

## What the role covers

A control node signs users in, connects the talkgroups' audio and links the radio nodes. The test version supports one control node.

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
| `LFM_DOMAINS` | The users' address first, then the control node's own name |
| `LFM_NODE_HOST` | The address and port for radio nodes, for example `cn1.lfmconnect.example.com:8444` |
| `admin4` | The network addresses that may use SSH |

Do not put passwords in the file, because the provider stores it. Keep your copy private and out of the project's repository.

If you use IPv6, also limit `admin6`. It allows every address unless you change it.

### 2. Create the server

1. Choose the **Debian 13** image.
2. Paste your file into the field for user data, often called *cloud config*.
3. If the provider has its own firewall, open these ports:

| Port | Open to | Used for |
| --- | --- | --- |
| TCP 443 | Everyone | Web pages and the web certificate |
| TCP 8444 | Everyone | Radio nodes |
| UDP 8443 | Everyone | Audio to and from browsers |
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

While the project is private, the server must sign in once to fetch the program. Make a GitHub token (classic) with only the `read:packages` right, and paste it when you are asked for a password:

```sh
sudo docker login ghcr.io -u YOUR-GITHUB-NAME
sudo lfm-update
```

The control node starts only after this step. Until then its log repeats `unauthorized`, which is expected.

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
sudo lfm-update 0.8.0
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

**The radio nodes follow.** From release 0.4.0, the control node also brings updates to the radio nodes that were installed from an image. It updates them one at a time, each when its radios have been quiet for 10 minutes. They do not go back if you go back to an older release.

- Tell the radio node admins before you update.
- The download is about 280 MB larger than before, because it contains these updates. Check the disk space first.
- To stop these updates, add the line `LFM_NODE_UPDATES=` to `/etc/lfmconnect/control.env` and restart the control node. Remove the line to start them again. Radio nodes then also miss their security fixes, so do not leave it there.
- Update at least once a month when there is a new release, because the security fixes of these radio nodes come only this way.

**You cannot always go back to an older release.** The way back is then the backup from before the update.

- **Release 0.5.1** brings the details of each radio and its channels. Once somebody has saved them, the control node cannot go back to 0.5.0 or older.
- **Release 0.4.0** brings talk time limits. Once somebody has set one, the control node cannot go back to 0.3.0 or older. Calls then end after 1 minute unless a manager changes the limit, so tell the dispatchers before you update.
- **Release 0.3.0** brings real radio interface cards. Once somebody has added a radio node or changed a radio there, the control node cannot go back to 0.2.0 or older. Afterwards, each radio needs an interface card, so tell the radio node admin before you update.
- **Release 0.1.2.** Once somebody has added a TEST talkgroup or a parrot, or changed a user's access, the control node can no longer go back to 0.1.0 or 0.1.1, because those releases do not know these changes. Pages of those releases do not show the version or the message about the update, so ask dispatchers to reload after you update from them.

### When the GitHub token expires

GitHub gives the token an end date. After it, the control node keeps running, but `lfm-update` cannot fetch new versions. The server asks GitHub for the date every day. From 7 days before it, the cluster managers see a warning on the web page, and `lfm-update` shows it too. From 2 days before it, all other users of the web page are asked to tell a cluster manager. The token itself never reaches the control node.

To replace the token:

1. On GitHub, make a new token (classic) with only the `read:packages` right.
2. On the server, sign in with it and check again:

```sh
sudo docker login ghcr.io -u YOUR-GITHUB-NAME
sudo lfm-token-check
```

`sudo lfm-token-check` also tells the date at any time. There is no warning if the token has no end date or the server has no token. When the program can be downloaded without a token, run `sudo docker logout ghcr.io` instead of signing in again, because an expired token can block public downloads too.

### Install the server's newest commands

`lfm-update` replaces only the control node program. Release 0.5.1 brings `lfm-token-check`, release 0.6.0 brings `lfm-backup`, and the first release after 0.8.0 brings `lfm-update` with a version number. After you have updated to each of them, install the server's newest commands. Do it on a new server too:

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

Make a backup before each update and after larger changes to users or radio nodes.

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

6. On a new server, point the DNS records to it, and sign in to GitHub's registry as in step 4 of the installation.
7. When everything works, delete `/var/lib/lfmconnect.old`. It holds a private key too.

Changes made after the backup are lost. That includes disabled users, so check with the cluster manager that nobody has got their access back.

Restoring the program, settings and data from a copied backup has been tested in a test environment. The full restore on a new cloud server has not, so practise it before you need it.

## If something goes wrong

| Problem | What to do |
| --- | --- |
| The web page does not open, or shows a certificate or Cloudflare error | First check both names with `nslookup`, as in step 3. They must give the server's own address. Then check TCP port 443 and the log |
| The certificate is refused | The domain must point straight to this server, not to a proxy, and TCP port 443 must be open to everyone |
| Users sign in but hear nothing | Check that UDP port 8443 is open. If the server is behind address translation, set `LFM_PUBLIC_IP` |
| All radio nodes are offline | Check TCP port 8444, `LFM_NODE_HOST` and that the control node's name is not behind a proxy |
| The log shows `blob data` instead of text | Add `-a` to the command: `sudo journalctl -a -u lfm-control`. This happens on servers set up with the settings file of version 0.1.0 |
| The log repeats `unauthorized` | The server is not yet signed in to GitHub's registry. Do step 4 |
| The setup link does not work | A new link is made at each start. Use the newest one, and check that the tunnel is open. If the command prints no link, see step 5 |
| The server may have been broken into | Stop it, keep the disk for study and tell the cluster manager |

## Planned: sign a user out at once

You will be able to end any user's sign-in and drop their connection at once, for example when a phone is lost. In the test version, only a cluster manager can do this, under **Active sign-ins** in **Management**. If a user tells you about a lost phone, contact a cluster manager at once.

## Planned: several control nodes

Several control nodes will work together as one cluster, so that radio traffic continues when one fails. Three nodes in different places is the suggested number. At least one should run on hardware that your organisation controls.

To add one, you will install it in the same way and read its fingerprint, a short code that identifies it, to the cluster manager. The cluster manager gives you a join code and approves the node. The new node then copies the cluster's data before it takes users.
