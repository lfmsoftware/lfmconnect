# Installing a radio node

The radio node is a Debian package that runs as a service. For a computer
without an operating system, such as a Dell Wyse 3040, there is also a USB
installer that sets up Debian 13 and the radio node in one go.

The first supported radio interface card is the Repeater Builder RIM-Lite. It has
not been tried with real hardware yet. Do
[the first test](../../docs/first-radio-test.md) with a dummy load.

## 1. Get an enrolment code

In the web dispatcher, open **Management**, add a radio node and save the code
as `enrol.txt`. The code works once, for 7 days. Keep it secret until then.

## 2a. New computer: USB installer (x86-64)

You need a Linux computer with `xorriso` and `openssl`, the Debian 13 *netinst*
image for amd64 from <https://www.debian.org/distrib/>, and the radio node
package. Check the Debian image's checksum as described on that page.

```sh
deploy/node/make-installer.sh -i debian-13-amd64-netinst.iso \
    -d lfm-node_VERSION_amd64.deb -e enrol.txt -n my-radio-site
```

It prints a password for the local administrator. Write it down, then copy the
image to a USB stick. **This erases the stick**, so check the device name:

```sh
sudo dd if=lfm-node-installer.iso of=/dev/sdX bs=4M conv=fsync status=progress
```

At the radio node:

1. Connect the network cable. The installer needs the internet and DHCP.
2. In the BIOS settings, turn off Secure Boot only if the stick does not start,
   and set the computer to turn on when power returns (*AC Recovery: Power On*).
3. Start from the stick and choose **Install an LFMconnect radio node**. This
   erases the computer's internal disk.
4. The computer restarts when it is ready. Remove the stick. The node should
   then show as online in the web dispatcher.

Erase the USB stick afterwards.

## 2b. Existing Debian 13 or Raspberry Pi OS (64-bit)

```sh
sudo install -D -m 0600 enrol.txt /etc/lfmconnect/enrol.txt
sudo apt install ./lfm-node_VERSION_arm64.deb   # or amd64
```

## 3. Add the radios

When the node is online, connect the interface card. In **Management**, choose
**Refresh**, then **Add a radio** on the node. Choose the card, the talkgroup and
the levels. A node can have several radios, each with its own card. Until a radio
has been added, the node cannot transmit.

To try the node without a card, put `LFM_OPTIONS=-sim-parrot` in
`/etc/lfmconnect/node.env` and restart it. It then offers one simulated card.

## Looking after it

- Log: `sudo journalctl -fu lfm-node`
- Settings: `/etc/lfmconnect/node.env`. Radios and levels are on the Management page.
- Interface cards found: `lfm-node -cards`
- Update: install the newer package the same way.
- Replace a broken node: choose **Replace node** in the web dispatcher and
  install the new computer with the new code.

The USB installer blocks all incoming connections and does not install SSH.
Debian's security updates install themselves. The radio node itself does not
update itself yet.
