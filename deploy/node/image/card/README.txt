# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
LFMconnect radio node: memory card for the Raspberry Pi 4, 5 or Zero 2 W
(c) 2026 Kauto Huopio OH2LFM. Free software, GNU GPL version 2 or later.

1. Copy the file with your enrolment code, lfmconnect-enrol.txt, to this drive.
   You get it from the person who manages your LFMconnect network. It works for
   one radio node only, so keep it secret.
2. For Wi-Fi, open the file lfmconnect-wifi.txt on this drive. Write the name of
   the network after "name=", its password after "password=", and the two letters
   of your country after "country=". Save the file. With a network cable, leave
   the file as it is.
3. Put the card in the Raspberry Pi and connect the network cable, if you use one.
   A screen is useful but not needed.
4. Connect the power. After a few minutes the radio node shows as online in
   LFMconnect.

If a Raspberry Pi 4 does not start, the program on its board may be older than
25 November 2022. Update it once: in Raspberry Pi Imager, choose "Misc utility
images", "Bootloader", "SD Card Boot", and write that to another card. Start the
Pi with it, wait until the green light blinks evenly, and use this card again.

If the computer asks to format part of this card, answer No.
Do not change or delete autoboot.txt or bootcode.bin.

The radio node deletes the files with the code and the Wi-Fi password when it has
taken them over. To change the Wi-Fi network later, write a new lfmconnect-wifi.txt
with the same three lines and restart the node. The Raspberry Pi Zero 2 W sees only
2.4 GHz networks.
