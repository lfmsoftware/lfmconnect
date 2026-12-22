# LFMconnect: control node admin guide

Version 0.3 · 22 December 2026 · Kauto Huopio OH2LFM

A control node admin, also called the core node admin, installs and looks after the computers that run LFMconnect's control nodes. You should be comfortable with a Linux command line.

**About this version.** The control node program works in the test version. The settings of the cloud server installer have been checked on Debian 13, but it has **not yet been tried on a real cloud server**. It can fetch the program only after the project has released its first version. Do not use it for real operations.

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
- A domain name whose DNS records you can edit. The examples use `lfmconnect.example.org` for users and `cn1.lfmconnect.example.org` for the control node.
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
| `LFM_NODE_HOST` | The address and port for radio nodes, for example `cn1.lfmconnect.example.org:8444` |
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

Point both names to the server: an A record for IPv4, and an AAAA record if the server has IPv6. If your DNS provider offers a web proxy, turn it off for both names. Audio and radio links cannot pass through it.

### 4. Start the control node

Wait a few minutes, then connect:

```sh
ssh lfmadmin@cn1.lfmconnect.example.org
cloud-init status --wait
```

While the project is private, the server must sign in once to fetch the program. Make a GitHub token (classic) with only the `read:packages` right, and paste it when you are asked for a password:

```sh
sudo docker login ghcr.io -u YOUR-GITHUB-NAME
sudo lfm-update
```

### 5. Open the setup page with the cluster manager

The setup page can be reached only from the server itself. Open a tunnel from the computer that the cluster manager will use, and leave it open:

```sh
ssh -L 8445:localhost:8445 lfmadmin@cn1.lfmconnect.example.org
```

In the same window, find the newest one-time link:

```sh
sudo journalctl -u lfm-control | grep -o 'http://localhost:8445/.*' | tail -1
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

A restart cuts all audio for a moment and signs everyone out. Agree on a time with the dispatchers.

Debian installs its security updates by itself. If one needs a restart, the server restarts at 03:30 by its own clock.

## Update LFMconnect

1. Make a backup.
2. Tell the dispatchers.
3. Set the wanted version in the `LFM_IMAGE` line of `/etc/lfmconnect/control.env`.
4. Run `sudo lfm-update`.
5. Sign in, or ask a dispatcher to, and check that the talkgroups and radio nodes are back.

Everyone has to sign in again.

## Back up

Everything is in the folder `/var/lib/lfmconnect`, including the cluster's private key and users' details. **Anyone with a copy could pretend to be your cluster**, so keep copies encrypted.

1. Stop the control node, copy the folder and start again:

```sh
sudo systemctl stop lfm-control
sudo sh -c 'umask 077; tar czf /root/lfm-backup.tar.gz -C /var/lib lfmconnect'
sudo systemctl start lfm-control
```

2. Move the file to an encrypted disk or another encrypted store away from the server.
3. Delete the copy on the server.

Also keep your filled-in settings file. Make a backup before each update and after larger changes to users or radio nodes.

## Restore

1. Install a new server with the same settings file, so that the control node keeps its name.
2. Make sure the old server is off. Never run two copies of the same control node.
3. Stop the new control node and put the backup in place:

```sh
sudo systemctl stop lfm-control
sudo mv /var/lib/lfmconnect /var/lib/lfmconnect.empty
sudo tar xzpf lfm-backup.tar.gz -C /var/lib
sudo systemctl start lfm-control
```

4. Point the DNS records to the new server.

Changes made after the backup are lost. That includes disabled users, so check with the cluster manager that nobody has got their access back.

Starting the control node from a copied data folder has been tested. The full restore on a new server has not, so practise it before you need it.

## If something goes wrong

| Problem | What to do |
| --- | --- |
| The web page does not open | Check the DNS records, TCP port 443 and the log |
| The certificate is refused | The domain must point to this server, and TCP port 443 must be open to everyone |
| Users sign in but hear nothing | Check that UDP port 8443 is open. If the server is behind address translation, set `LFM_PUBLIC_IP` |
| All radio nodes are offline | Check TCP port 8444 and `LFM_NODE_HOST` |
| The setup link does not work | A new link is made at each start. Use the newest one, and check that the tunnel is open |
| The server may have been broken into | Stop it, keep the disk for study and tell the cluster manager |

## Planned: sign a user out at once

You will be able to end any user's sign-in and drop their connection at once, for example when a phone is lost. This will matter more when ordinary dispatchers stay signed in on their phones for 30 days. Anyone with admin rights, including you, will sign in again after 12 hours.

The test version does not have this yet, and every sign-in lasts at most 12 hours. If a phone is lost now, ask a cluster manager to choose **New invitation** or **Disable** for that user. Both sign the user out everywhere.

## Planned: several control nodes

Several control nodes will work together as one cluster, so that radio traffic continues when one fails. Three nodes in different places is the suggested number. At least one should run on hardware that your organisation controls.

To add one, you will install it in the same way and read its fingerprint, a short code that identifies it, to the cluster manager. The cluster manager gives you a join code and approves the node. The new node then copies the cluster's data before it takes users.
