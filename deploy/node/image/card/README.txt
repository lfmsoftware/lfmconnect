# SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
# SPDX-License-Identifier: GPL-2.0-or-later
LFMconnect radio node: memory card for the Raspberry Pi 4 or 5
(c) 2026 Kauto Huopio OH2LFM. Free software, GNU GPL version 2 or later.

1. Copy the file with your enrolment code, lfmconnect-enrol.txt, to this drive.
   You get it from the person who manages your LFMconnect network. It works for
   one radio node only, so keep it secret.
2. Put the card in the Raspberry Pi and connect the network cable. A screen is
   useful but not needed.
3. Connect the power. After a few minutes the radio node shows as online in
   LFMconnect.

If a Raspberry Pi 4 does not start, the program on its board may be older than
25 November 2022. Update it once: in Raspberry Pi Imager, choose "Misc utility
images", "Bootloader", "SD Card Boot", and write that to another card. Start the
Pi with it, wait until the green light blinks evenly, and use this card again.

If the computer asks to format part of this card, answer No.
Do not change the file autoboot.txt.
