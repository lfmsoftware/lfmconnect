**English** | [Suomi](fi/first-radio-test.md)

# First test with a real radio

Version 0.4 · 22 December 2026 · Kauto Huopio OH2LFM

© 2026 Kauto Huopio OH2LFM. Licensed under the GNU General Public License, version 2 or (at your option) any later version (GPL-2.0-or-later).

LFMconnect lets people talk through a radio from a web page. A small computer, the *radio node*, sits next to the radio. A USB card, the *radio interface*, joins the two. This page takes you through the first test of that chain, from a card on the table to a radio on a dummy load. You do not need to know the project.

**Nothing here has been tried with real hardware.** The software has been tested only against a simulated card. The card's behaviour and the cable below come from published documents. Lines marked **Measure** are the ones we are least sure of. Expect something to be wrong, and stop when it is.

## Before you start

Two people do this together, on the phone:

- **You**, at the radio. You connect, measure and listen.
- **The manager**, anywhere. They use the Management page of the control node.

You need about two hours and:

- a Raspberry Pi 4 or 5 with its own power supply, a memory card of at least 8 GB and a network cable
- a screen and a keyboard for the Pi, and a computer that can write memory cards
- the Repeater Builder RIM-Lite card and its USB cable
- a multimeter, a soldering iron, two 9-pin D connectors that fit the card, and the parts named below
- for parts B and C, a radio, its power supply, a **dummy load** that fits the antenna connector and can take the radio's power, and a second receiver, such as a handheld

### Safety

1. **A radio can transmit at any time while it is connected to the card.** Keep the dummy load on from the moment the radio has power until the end of the test. Do not connect an antenna in this test.
2. **Keep the radio's power switch within reach.** If the radio transmits when it should not, turn it off first and ask why later.
3. **Set the radio's own time-out timer** to 1 or 2 minutes, if it has one. It works even if everything else fails.
4. **Use the lowest power, and a frequency that you may use.** Some signal leaks out even with a dummy load.
5. **Leave the radio off when nobody is next to it**, until step 7 has shown that the card releases the radio by itself.

## Part A: the card alone

No radio is connected in this part, so nothing can transmit.

### 1. Make the test plug

The card's connector has these pins:

| Pin | Signal | Direction |
| --- | --- | --- |
| 1 | Tone audio, not used | From the card |
| 2 | Transmit audio | From the card |
| 3 | Squelch (COS): low while the radio receives | To the card |
| 4 | Tone squelch (CTCSS), not used yet | To the card |
| 5 | PTT: low while the radio must transmit | From the card |
| 6 | Receive audio | To the card |
| 7 | "PC OK", low while the USB connection works | From the card |
| 8, 9 | Ground | |

The pins are from the RIM-Lite **V2** drawing. The card also has three lights: **HB** for USB traffic, **PC_OK** for a working program, and **PTT**. On the card, find the solder bridge marked **SJ1**. It must be open, because closing it turns off the card's own safety circuit. If your card has another version printed on it, tell the manager before you connect anything.

On a loose connector, join pins 3 and 5, and put a 10 kΩ resistor between pins 2 and 6. The card then hears itself. Leave space for the multimeter on pins 5 and 8.

### 2. Install the radio node

The manager does this first:

1. Back up the control node and update it to release 0.4.0 or newer, because older ones do not have the image that you need. **Release 0.2.0 or an older one cannot start again with the data after a radio node has been added.**
2. Add a talkgroup of the type **TEST** for this test alone. Do not add a parrot to it, and give nobody else access.
3. Under **Management**, choose **Add a radio node** and give it a name.
4. Send the enrolment code `lfmconnect-enrol.txt` and the image `lfmconnect-node-rpi_VERSION.img.xz` from the same release to the person at the radio. The code is as secret as a password.

You:

1. Write the image to the memory card with [Raspberry Pi Imager](https://www.raspberrypi.com/software/). Choose **Use custom** as the operating system, and the image file. If Imager offers to change settings, answer **No**.
2. Take the card out and put it back in. A drive named **LFMCONNECT** appears. If Windows wants to format another part of the card, answer **Cancel**. Copy `lfmconnect-enrol.txt` to the drive.
3. For steps 3 and 7 you must type commands on the Pi. Make a text file `admin-password.txt` on the same drive, with a password of at least 12 characters on one line.
4. Eject the drive, and put the card in the Pi. Connect a screen, a keyboard and the network cable, then the power. The first start takes a few minutes.
5. Press Alt+F2 and sign in as `lfmadmin` with your password.

The manager chooses **Refresh** and should see the node **Online**. If a Raspberry Pi 4 does not start, its board may need [a newer start program](../deploy/node/README.md#2b-raspberry-pi). If that does not help, tell the manager: a computer with Debian or Raspberry Pi OS works too, with [the package](../deploy/node/README.md).

### 3. Connect the card

Connect the card to the Pi, with the test plug in place. Then run:

```sh
lfm-node -cards
```

It should show one card with `0d8c` in its name, and no line that says *cannot be used*. The command cannot transmit.

### 4. Set the card up

The manager chooses **Add a radio** on the node, and:

- gives it a name and chooses the TEST talkgroup
- chooses the card, and the kind **Repeater Builder RIM-Lite**
- leaves the levels at 50 % and 10 %, and the squelch line at **low (usual)**

The page now shows **Squelch closed**, and a sound level that hardly moves. The **PC_OK** light should be on. If it is not, the card will not key the radio at all. Write that down, and stop here.

### 5. Test it with the plug

Measure the voltage between pins 5 and 8. Expect a few volts. Then the manager chooses **Test transmission**, twice, because it asks first. For 5 seconds:

| What | Expected |
| --- | --- |
| Pin 5 | Falls to nearly 0 V, and returns at the end |
| The card | The **PTT** light is on |
| The page | **Squelch open** and **TRANSMITTING** |
| The page | The received sound rises clearly |

The manager can raise the transmit level and turn the card's receive potentiometer up or down with you until the sound peaks at about −12 dB.

### 6. Pull the plug

The manager opens the dispatcher page and holds the talk button. While it is held, pull the card's USB plug out.

- The page should show the card as missing within a second or two.
- Put the plug back into the **same** USB port. Pin 5 must stay high, also if the manager still holds the button. The card should work again in a few seconds.

### 7. Does the card release the radio by itself?

This is the most important step. The card has a circuit, a *missing pulse detector*, that watches the USB traffic light and cuts PTT about 1.1 seconds after it stops blinking. That is how we read the drawing. Watch the voltage on pin 5 and the **PC_OK** light. The manager holds the talk button, so that pin 5 is low, and you freeze the program:

```sh
sudo systemctl kill -s STOP lfm-node
```

Measure how long it takes until pin 5 goes high:

| Time | Meaning |
| --- | --- |
| Up to 2 seconds, and **PC_OK** goes out | The card did it. This is what we hope for |
| About 4 to 6 seconds | The card did not do it. The Pi noticed the frozen program and released PTT. The radio must then not be left alone |
| Longer, or never | **Stop the test here.** Do not connect a radio |

The program starts again by itself in about 10 seconds. Do the step three times.

Then do the same with a program that is killed. Pin 5 should go high almost at once:

```sh
sudo systemctl kill -s KILL lfm-node
```

## Part B: receiving

### 8. Make the cable

This cable is for the Motorola **CM360** and its 16-pin accessory connector on the back. The pin numbers and levels are from Motorola's basic service manual for the CM series. **For any other radio, find the same five signals in its service manual, and send the plan to the manager first.**

| Card pin | Through | CM360 pin | Signal |
| --- | --- | --- | --- |
| 5 | **Schottky diode**, such as BAT85 or 1N5817, with its band (cathode) towards the card | 3 | PTT. The radio pulls it to 3.3 V, and low means transmit |
| 2 | 4.7 kΩ resistor | 2 | Microphone audio. The input is 500 Ω and very sensitive: 80 mV gives 60 % of full deviation |
| 6 | Directly | 11 | Receive audio, 330 or 660 mV |
| 3 | Directly | 8 | Squelch. The pin does what the radio has been programmed to do |
| 8 and 9 | Directly | 7 | Ground |

- **Never connect CM360 pin 1, 9, 13, 15 or 16.** Pins 1, 15 and 16 are a loudspeaker output that must not touch ground, 13 carries 13.8 V, and 9 is the emergency input. Pin 4 carries battery voltage. Put tape or sleeving on any wire that ends there.
- The resistor weakens the card's output to about a tenth. Without it, the radio is easily driven into distortion.
- **Do not leave out the diode.** While the card has no power, for example when the Pi is off or the USB plug is out, the card itself draws current from the PTT line. We calculate that the line falls to about 0.75 V, and the radio transmits below about 0.66 V. That is too close. The diode adds about 0.3 V. An ordinary silicon diode adds too much, so that the radio might not transmit at all.
- The card has its own capacitors in the audio lines, so the cable needs none.
- **Pin 8 must be programmed** in the radio's programming software (CPS) as an output that shows that the channel is busy or the carrier is detected, active low. Set the receive audio on pin 11 to the filtered kind that is muted by the squelch, if the software offers it.

Check the finished cable with the multimeter: every connection in the table, and no connection between neighbouring pins.

### 9. Receive

1. Leave **PTT unconnected**: take the wire off card pin 5, or do not solder it yet.
2. Connect the dummy load to the radio. Set the channel by hand, and the lowest power. Turn it on.
3. **Measure** the voltage from CM360 pin 8 to pin 7, first in silence and then while the second receiver, now used as a transmitter, transmits on the channel. It should be high in silence and low during the call.
4. Connect the cable to the card. Speak on the handheld, at its lowest power and some metres away.

| What | Expected |
| --- | --- |
| Silence | The page shows **Squelch closed** |
| A call | **Squelch open**, and the manager hears you |
| Your normal voice | Peaks at about −12 dB on the page |

If the squelch is the wrong way round, the manager changes **While the radio receives, its squelch line is** to **high**. Set the sound level with the potentiometer first and the page's receive level second. Use **Boost** only if both are at their highest and the sound is still weak.

## Part C: transmitting into the dummy load

### 10. Transmit for the first time

1. Turn the radio off. Connect the PTT wire. Check that the dummy load is on.
2. **Unplug the card's USB cable, and then turn the radio on.** It must not transmit. **Measure** CM360 pin 3 to pin 7: it should be well above 0.66 V, about 1 V. If it is under 0.9 V, turn the radio off, and stop. Turn the radio off and connect the USB cable again.
3. The manager sets the transmit level to **10 %**.
4. Turn the radio on. **It must not transmit now.** If it does, turn it off, and stop.
5. Tune the second receiver to the channel, some metres away. Keep your hand on the radio's switch.
6. The manager chooses **Test transmission**. The radio transmits a tone for 5 seconds and stops. **Measure** pin 3 meanwhile: it should be under 0.5 V.

If it does not stop by itself, turn it off, and stop the test.

### 11. Set the transmit level

The manager raises the level in steps of 10 % and makes a test transmission after each one. Best is to measure the deviation: the test tone should give 60 % of the largest that the channel allows. That is 1.5 kHz on a channel of 12.5 kHz, and 3 kHz on one of 25 kHz. If you cannot measure it, raise the level until the tone is about as loud as a call from another radio, and stop when it no longer gets louder or starts to sound rough.

If 100 % is too weak, change the resistor to 2.2 kΩ. If 10 % is too strong, use 10 kΩ.

### 12. Talk both ways

1. The manager talks, and you listen on the second receiver. Is the beginning or the end of the words cut? Is there a hum?
2. You call from the handheld, and the manager answers at once. Do this ten times.
3. While the manager talks, turn off the network at the Pi by pulling out its cable. The radio must stop within about one second.
4. While the manager talks, do step 7 once more, with the radio. It must stop in the same time as before.
5. Change the levels while nobody talks. The radio must not transmit when the manager chooses **Save**.

Turn the radio off when you are ready.

## What to send back

The manager chooses **Save a report** on the node after step 6, after step 9 and after point 3 of step 12. Freezing or killing the program empties the report, so save it before that. The files have no names, addresses, keys or serial numbers. Read them before you send them on, and add these answers. A photo of the card is useful too, without its serial number.

```text
Card and version printed on it:
Radio model:
Computer (Pi 4 or 5, memory):

 3. Card found (yes/no):
 5. Pin 5 at rest / transmitting (V):
    PC_OK light on (yes/no). SJ1 open (yes/no):
    Test plug worked (yes/no):
 6. Worked again after unplugging (yes/no). PTT stayed off (yes/no):
 7. Frozen program, seconds until PTT went off, 3 times:
    Killed program, seconds:
 9. CM360 pin 8 in silence / during a call (V):
    Receive level and potentiometer used:
10. CM360 pin 3 with USB unplugged / at rest / transmitting (V):
    Radio stayed off at power-on (yes/no). Tone stopped by itself (yes/no):
11. Transmit level used, and deviation if measured:
    Resistor used:
12. Words cut at the beginning or end:
    Hum or other noise:
    Network unplugged, seconds until the radio stopped:

Anything strange, with the time:
```

## If something goes wrong

| Problem | Try |
| --- | --- |
| The node does not come online | `sudo journalctl -u lfm-node -n 50` shows why. Check the network and whether the code has expired |
| No card found | Another USB cable or port. `lsusb` should show a line with `0d8c` |
| *Card not found* after you moved the card | A card without a serial number is known by its USB port. Put it back, or the manager chooses it again |
| Test transmission is refused | The squelch is open, or somebody talks. Check the squelch line and its setting |
| The Pi restarts or the card disappears when the radio transmits | Radio energy or a weak power supply. Move the dummy load away, use a shorter USB cable and the Pi's own supply |
| Hum | The Pi and the radio use different supplies. Write down whether it goes away when the Pi runs from a battery |

## What this version cannot do

- Change the channel. The RIM-Lite has no lines for it, so the radio stays on the channel you set by hand.
- Use the tone squelch input.
- Play the very last moment of speech, about a tenth of a second, before PTT is released. Step 12 shows whether anybody notices.

## Sources

- RIM-Lite V2 schematic, dated 3 May 2020, and product page, Repeater Builder (`repeater-builder.com`). Its maker has also published a cable for the Motorola Maxtrac and GM300, which have a similar 16-pin connector. It uses the same pins for PTT, voice, receive audio and ground, but an active-high squelch line on pin 12.
- Motorola *CM Series Basic Service Manual*, the accessory connector's pin table and audio levels.
- C-Media CM119 data sheet, for the control lines.
