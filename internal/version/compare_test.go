// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package version

import "testing"

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"v0.1.4", "v0.1.3", true},
		{"v0.1.10", "v0.1.9", true},
		{"v1.0.0", "v0.99.99", true},
		{"v0.1.3", "v0.1.3", false},
		{"v0.1.3", "v0.1.4", false},
		{"v0.1.4", "dev", false},
		{"dev", "v0.1.4", false},
		{"v0.1.4-3-gabc", "v0.1.3", false},
		{"0.1.4", "v0.1.3", false},
	} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.a, c.b, got)
		}
	}
}
