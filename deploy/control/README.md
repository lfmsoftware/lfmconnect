# Installing a control node on a cloud server

This turns a new Debian 13 server into a control node: operating system
settings, firewall, automatic security updates, container and service. It works
with any provider that accepts cloud-init user data.

Keep your filled-in copy of the file outside this repository. Real names and
addresses do not belong here.

## You need

- An account with a cloud provider, and an SSH key pair.
- A domain name whose DNS you can edit. Below it is `lfmconnect.example.com`.
- An authenticator app on your phone, and a printer or paper for the recovery
  key.

## 1. Create the server

1. Copy `cloud-init.yaml` and change the values marked `CHANGE`.
2. Create a server with the **Debian 13** image. Two processor cores and 4 GB of
   memory are plenty.
3. Paste your copy into the field for user data, often called *cloud config*.
4. In the provider's own firewall, if it has one, allow TCP 443, TCP 8444 and
   UDP 8443 from everywhere, and TCP 22 only from your address.

| Port | Used for |
| --- | --- |
| TCP 443 | Web dispatcher, and proving the domain to Let's Encrypt |
| TCP 8444 | Radio nodes |
| UDP 8443 | Audio to and from browsers, phones and radio nodes |
| TCP 22 | Administration over SSH |

## 2. Add the DNS records

Add a record for each name in `LFM_DOMAINS`, pointing to the server's address:

| Type | Name | Address |
| --- | --- | --- |
| A | `lfmconnect.example.com` | The server's IPv4 address |
| A | `cn1.lfmconnect.example.com` | The same address |

If the server has IPv6, add the same two names as AAAA records with its IPv6
address.

### Turn off the web proxy

Some DNS providers can put their own servers between users and yours. This is
called a proxy. **It must be off for both names**, or the control node will not
work.

With Cloudflare as the example, for each record:

1. Open your domain in the Cloudflare dashboard and go to its DNS records.
2. Choose **Add record**, or **Edit** on a record that exists already.
3. Switch **Proxy status** off, so that it says **DNS only** with a grey cloud.
   **Proxied** with an orange cloud is wrong. Look at this every time, because
   the proxy can be on when you add a record.
4. Choose **Save**.

The proxy must be off, and stay off, because:

- **Certificate:** Let's Encrypt checks the name by connecting to your server on
  port 443. With the proxy on, it reaches Cloudflare instead, and the control
  node gets no certificate. The check is repeated at every renewal.
- **Radio nodes:** they connect to port 8444, which Cloudflare's proxy does not
  pass on. They also accept only the control node's own certificate, never one
  from a proxy.
- **SSH:** it does not pass through the proxy, so you could not connect by name.

Audio on UDP port 8443 always goes straight to the server's address, so a proxy
would not protect or hide it either. The firewall in `cloud-init.yaml` closes
every port that is not needed.

Check both names from your own computer:

```sh
nslookup lfmconnect.example.com 1.1.1.1
nslookup cn1.lfmconnect.example.com 1.1.1.1
```

Both must answer with your server's own address. If you see other addresses, the
proxy is still on. After switching it off, wait five minutes and check again. If
you had already opened the web page, the certificate can take up to an hour more,
because Let's Encrypt limits how often it can be tried.

## 3. Start the control node

Wait a few minutes for the first start, then connect:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com
cloud-init status --wait
```

The control node starts only after the next step. Until then its log repeats
`unauthorized`, which is expected.

While the LFMconnect repository is private, the server must sign in once to
fetch the program. Make a GitHub token (classic) with only the `read:packages`
right, and paste it when asked for the password:

```sh
sudo docker login ghcr.io -u YOUR-GITHUB-NAME
sudo lfm-update
```

## 4. Found the cluster

The setup wizard can only be reached from the server itself, so open a tunnel
from your own computer and leave it running:

```sh
ssh -L 8445:localhost:8445 lfmadmin@cn1.lfmconnect.example.com
```

In that same session, find the one-time link and open it in your browser:

```sh
sudo journalctl -u lfm-control | grep -o 'http://localhost:8445/.*' | tail -1
```

The wizard ends with the address where you sign in. The first visit takes a few
seconds longer, while the server gets its certificate.

## Updating

```sh
sudo lfm-update 0.8.0
```

This fetches that version, makes a backup with `lfm-backup`, writes the version in
`LFM_IMAGE` in `/etc/lfmconnect/control.env`, restarts and checks that the control
node stays running. If the download or the backup fails, nothing is changed. An
update cuts all audio for a moment, but people stay signed in.

Without a version, `sudo lfm-update` fetches the version that `LFM_IMAGE` already
names, and makes no backup. Releases up to 0.8.0 know only this form, so with them
make the backup and change the line yourself. After updating to a newer release,
[install its commands](#commands-on-a-server-that-was-installed-earlier) to get the
new form.

### When the GitHub token expires

GitHub gives the token an end date. After it, the control node keeps running, but
`lfm-update` cannot fetch new versions. The server asks GitHub for the date every
day. From 7 days before it, the warning is shown to cluster managers on the web
page, by `lfm-update`, and in the log of `lfm-token-check`. From 2 days before it,
every dispatcher sees it on the web page and is asked to tell a cluster manager.
Only the date reaches the control node, never the token.

To replace the token, make a new one, sign in with it and check again:

```sh
sudo docker login ghcr.io -u YOUR-GITHUB-NAME
sudo lfm-token-check
```

`sudo lfm-token-check` also tells the date at any time. If the token has no end
date, or the server has no token, there is no warning. When the program can be
downloaded without a token, run `sudo docker logout ghcr.io` instead of signing in
again, because an expired token can block public downloads too.

### Commands on a server that was installed earlier

`lfm-update` replaces only the container. A new version also brings the newest
`lfm-update`, `lfm-token-check` and `lfm-backup` for the server itself, in the
container's folder `/server`. After updating, install them with:

```sh
sudo docker cp "$(sudo docker ps -qf name=control):/server/." /root/lfm-server
sudo sh /root/lfm-server/install
```

## Backup

```sh
sudo lfm-backup
```

This saves the program that is running, its settings in `/etc/lfmconnect` and the
other LFMconnect files on the server, and everything in `/var/lib/lfmconnect`. The
newest 10 backups are kept in `/var/backups/lfmconnect`. The command ends with
their state: age, size, whether each one is undamaged, and the free disk space.
`sudo lfm-backup status` shows only that.

The control node keeps running. It is held still for about a tenth of a second
while its data is copied.

`lfm-backup` is not in `cloud-init.yaml`, because some providers accept only 16 KB
of user data. Install it on a new server too, as shown
[above](#commands-on-a-server-that-was-installed-earlier).

The backups hold the cluster's private key, and are lost if the server is lost.
Copy them to an encrypted disk elsewhere, from your own computer:

```sh
ssh lfmadmin@cn1.lfmconnect.example.com 'sudo tar c -C /var/backups lfmconnect' > lfm-backups.tar
```

To restore one, open a root shell with `sudo -i`, go to the backup's folder and
check it. Then put it in place:

```sh
sha256sum -c SHA256SUMS
systemctl stop lfm-control
mv /var/lib/lfmconnect /var/lib/lfmconnect.old
tar xzpf files.tar.gz -C / --numeric-owner var/lib/lfmconnect etc/lfmconnect
docker load -i image.tar.gz
systemctl start lfm-control
```

## Without cloud-init

`compose.yaml` runs the same container on any computer with Docker or Podman
Compose. Copy it to a folder with a `control.env` like the one in
`cloud-init.yaml`.
