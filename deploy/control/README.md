# Installing a control node on a cloud server

This turns a new Debian 13 server into a control node: operating system
settings, firewall, automatic security updates, container and service. It works
with any provider that accepts cloud-init user data.

Keep your filled-in copy of the file outside this repository. Real names and
addresses do not belong here.

## You need

- An account with a cloud provider, and an SSH key pair.
- A domain name whose DNS you can edit. Below it is `lfmconnect.example.org`.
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
| UDP 8443 | Audio to and from browsers |
| TCP 22 | Administration over SSH |

## 2. Add the DNS records

Point both names in `LFM_DOMAINS` to the server with A records, and with AAAA
records if it has IPv6. If your DNS provider can also act as a proxy, turn that
off for both names ("DNS only"). Audio and radio node links cannot pass through
a web proxy.

## 3. Start the control node

Wait a few minutes for the first start, then connect:

```sh
ssh lfmadmin@cn1.lfmconnect.example.org
cloud-init status --wait
```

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
ssh -L 8445:localhost:8445 lfmadmin@cn1.lfmconnect.example.org
```

In that same session, find the one-time link and open it in your browser:

```sh
sudo journalctl -u lfm-control | grep -o 'http://localhost:8445/.*' | tail -1
```

The wizard ends with the address where you sign in. The first visit takes a few
seconds longer, while the server gets its certificate.

## Updating

Set the wanted version in `LFM_IMAGE` in `/etc/lfmconnect/control.env`, then run
`sudo lfm-update`. An update cuts all audio for a moment, but
people stay signed in.

## Backup

Everything is in `/var/lib/lfmconnect`, including the cluster's private key, so
store copies encrypted. Stop the service while you copy:

```sh
sudo systemctl stop lfm-control
sudo tar czf - -C /var/lib lfmconnect > backup.tar.gz
sudo systemctl start lfm-control
```

## Without cloud-init

`compose.yaml` runs the same container on any computer with Docker or Podman
Compose. Copy it to a folder with a `control.env` like the one in
`cloud-init.yaml`.
