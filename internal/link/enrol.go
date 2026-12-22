// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package link

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const codePrefix = "lfm1."

// Enrolment is what a new radio node needs to join its cluster. It is handed
// over as one line of text, which also fits in a file or a QR code. It is
// single-use, and secret until it has been used.
type Enrolment struct {
	// Address is the control node's host and port for radio nodes.
	Address string `json:"a"`
	// CAHash is the SHA-256 of the cluster's CA certificate. The node checks
	// it, so that the code cannot be sent to an impostor.
	CAHash []byte `json:"c"`
	// NodeID is the new node. Its short name dates from when each node had
	// exactly one radio.
	NodeID  string `json:"r"`
	Token   []byte `json:"t"`
	Expires int64  `json:"e"`
}

// String returns the enrolment code.
func (e Enrolment) String() string {
	b, err := json.Marshal(e)
	if err != nil {
		panic(err) // plain strings, bytes and numbers always marshal
	}
	return codePrefix + base64.RawURLEncoding.EncodeToString(b)
}

// ParseEnrolment reads an enrolment code.
func ParseEnrolment(code string) (Enrolment, error) {
	var e Enrolment
	body, ok := strings.CutPrefix(strings.TrimSpace(code), codePrefix)
	if !ok {
		return e, errors.New("this is not an LFMconnect enrolment code")
	}
	b, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil || json.Unmarshal(b, &e) != nil ||
		e.Address == "" || len(e.CAHash) != 32 || e.NodeID == "" || len(e.Token) == 0 {
		return e, errors.New("the enrolment code is damaged or incomplete")
	}
	if time.Now().Unix() > e.Expires {
		return e, errors.New("the enrolment code has expired; ask for a new one")
	}
	return e, nil
}

// EnrolRequest is posted to EnrolPath by a new radio node.
type EnrolRequest struct {
	NodeID string `json:"radioId"`
	Token  []byte `json:"token"`
	CSR    []byte `json:"csr"`
}

// EnrolResponse carries the node's new certificate.
type EnrolResponse struct {
	Certificate []byte `json:"certificate"`
}

// Paths served on the control node's radio node port.
//
// A node opens one connection to SetupPath, and one to NodePath for each radio
// that it runs, with the radio's ID in RadioParam. Without RadioParam, the
// radio has the same ID as its node, which is how nodes before v0.3 connect.
const (
	EnrolPath  = "/v1/enrol"
	NodePath   = "/v1/node"
	SetupPath  = "/v1/setup"
	RadioParam = "radio"
)
