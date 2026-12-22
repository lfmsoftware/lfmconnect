// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package cmedia

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

// vendor is C-Media's USB vendor ID.
const vendor = "0d8c"

// Found is a card in this computer, with the devices that Linux made for it.
type Found struct {
	radio.Card
	// Sound is the number of the sound card, and Hidraw the name of the
	// device for the control lines.
	Sound  int
	Hidraw string
}

// Scan lists the C-Media cards. sys is where Linux describes devices, /sys.
func Scan(sys string) []Found {
	dirs, _ := filepath.Glob(filepath.Join(sys, "bus/usb/devices/*"))
	var (
		found   []Found
		serials []string
	)
	for _, dir := range dirs {
		if strings.Contains(filepath.Base(dir), ":") || attr(dir, "idVendor") != vendor {
			continue
		}
		f := Found{Sound: -1}
		model := vendor + ":" + attr(dir, "idProduct")
		f.Name = strings.TrimSpace(attr(dir, "product") + " (" + model + ")")
		if c, _ := filepath.Glob(filepath.Join(dir, "*:*/sound/card*")); len(c) > 0 {
			if n, err := strconv.Atoi(strings.TrimPrefix(filepath.Base(c[0]), "card")); err == nil {
				f.Sound = n
			}
		}
		if h, _ := filepath.Glob(filepath.Join(dir, "*:*/*/hidraw/hidraw*")); len(h) > 0 {
			f.Hidraw = filepath.Base(h[0])
		}
		switch {
		case f.Sound < 0:
			f.Problem = "Linux has not made a sound card for it"
		case f.Hidraw == "":
			f.Problem = "it has no control lines, so it cannot key a radio"
		}
		serial := attr(dir, "serial")
		if serial != "" {
			serial = model + " serial " + serial
		}
		serials = append(serials, serial)
		f.ID, f.ByPort = model+" port "+port(dir), true
		found = append(found, f)
	}
	for i, s := range serials {
		// Some makers give every card the same serial number. Such cards are
		// told apart by their USB ports instead.
		if s != "" && slices.Index(serials, s) == i && !slices.Contains(serials[i+1:], s) {
			found[i].ID, found[i].ByPort = s, false
		}
	}
	return found
}

func attr(dir, name string) string {
	b, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // a fixed name in /sys
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// port names the USB socket. Linux may number the buses differently after a
// restart, so the bus number is replaced by the controller's place in the
// computer.
func port(dir string) string {
	name := filepath.Base(dir)
	place, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return name
	}
	_, chain, _ := strings.Cut(name, "-")
	for d := filepath.Dir(place); len(d) > 1; d = filepath.Dir(d) {
		if strings.HasPrefix(filepath.Base(d), "usb") {
			return filepath.Base(filepath.Dir(d)) + "-" + chain
		}
	}
	return name
}
