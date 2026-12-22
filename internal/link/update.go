// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package link

import "time"

// UpdatePath is where a radio node fetches the update for its platform. It
// needs the node's certificate, like NodePath.
const UpdatePath = "/v1/update"

// RetryUpdateAfter is how long a version that did not work on a node is left
// alone. The reason may have been outside the node, such as a network fault.
const RetryUpdateAfter = 24 * time.Hour

// UpdateOffer tells a radio node which version to install. The control node
// cannot change what is in it: the radio node checks the signature.
type UpdateOffer struct {
	Version string `json:"version"`
	Size    int64  `json:"size"`
}

// UpdateState says how far an update has come.
type UpdateState string

// The states of an update, in order.
const (
	UpdateIdle        UpdateState = "idle"
	UpdateDownloading UpdateState = "downloading"
	UpdateInstalling  UpdateState = "installing"
	// UpdateReady waits for the radios to be quiet.
	UpdateReady      UpdateState = "ready"
	UpdateRestarting UpdateState = "restarting"
	// UpdateTrial runs the new version, which must prove that it works.
	UpdateTrial UpdateState = "trial"
	// UpdateFailed runs the previous version again.
	UpdateFailed UpdateState = "failed"
)

// UpdateStatus reports the update of a radio node.
type UpdateStatus struct {
	State   UpdateState `json:"state"`
	Version string      `json:"version,omitempty"`
}
