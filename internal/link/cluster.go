// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package link

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"
)

// Control nodes connect to each other on the radio nodes' port, with client
// certificates from their own certificate authorities. Every control node that
// is not the main one keeps one connection to the main one, at ClusterPath.
//
// It carries the log of changes one way, and three kinds of live things both
// ways: who talks (Live), the speech itself, and who and what is connected
// (Presence).

// Paths for control nodes on the radio node port.
const (
	JoinPath     = "/v1/cluster/join"
	ClusterPath  = "/v1/cluster/link"
	TakeoverPath = "/v1/cluster/takeover"
)

// ControlNamePrefix is in front of the name in a control node's client
// certificate, so that it can never be taken for a radio node's.
const ControlNamePrefix = "control:"

const joinPrefix = "lfmj1."

// Invitation is what a new control node needs to ask to join a cluster.
type Invitation struct {
	// Address is the main control node's host and port for radio nodes.
	Address string `json:"a"`
	// CAHash is the SHA-256 of the main control node's CA certificate.
	CAHash  []byte `json:"c"`
	Token   []byte `json:"t"`
	Expires int64  `json:"e"`
}

// String returns the join code.
func (i Invitation) String() string {
	b, err := json.Marshal(i)
	if err != nil {
		panic(err) // plain strings, bytes and numbers always marshal
	}
	return joinPrefix + base64.RawURLEncoding.EncodeToString(b)
}

// ParseInvitation reads a join code. People paste it, so spaces and line breaks
// in it do not matter.
func ParseInvitation(code string) (Invitation, error) {
	var i Invitation
	body, ok := strings.CutPrefix(strings.Join(strings.Fields(code), ""), joinPrefix)
	if !ok {
		return i, errors.New("this is not a join code for a control node")
	}
	b, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil || json.Unmarshal(b, &i) != nil || i.Address == "" || len(i.CAHash) != 32 || len(i.Token) == 0 {
		return i, errors.New("the join code is damaged or incomplete")
	}
	if time.Now().Unix() > i.Expires {
		return i, errors.New("the join code has expired. Make a new one")
	}
	return i, nil
}

// JoinRequest is posted to JoinPath by a new control node, again and again until
// a cluster manager has answered.
type JoinRequest struct {
	Token   []byte `json:"token"`
	Name    string `json:"name"`
	CA      []byte `json:"ca"`
	Address string `json:"address"`
	Web     string `json:"web"`
	Version string `json:"version"`
	// Signature shows that the sender has the key of CA. It covers JoinProof.
	Signature []byte `json:"signature"`
}

// JoinProof is what a new control node signs.
func JoinProof(token, ca []byte) []byte {
	return append(append([]byte("LFMconnect join\x00"), token...), ca...)
}

// JoinReply answers a JoinRequest. Log is set once the node has been approved.
type JoinReply struct {
	Cluster string   `json:"cluster"`
	Root    []byte   `json:"root,omitempty"`
	Log     [][]byte `json:"log,omitempty"`
}

// ClusterMessage is a message between control nodes. Exactly one field is set.
type ClusterMessage struct {
	Hello *ClusterHello `json:"hello,omitempty"`
	// Want asks the other control node for changes that only it has. That
	// happens when the main one was restored from an old backup.
	Want    *LogPosition `json:"want,omitempty"`
	Changes *Changes     `json:"changes,omitempty"`

	Live     *Live     `json:"live,omitempty"`
	Presence *Presence `json:"presence,omitempty"`
	// Channel changes the channel of a radio on the other control node.
	Channel *ChannelRequest `json:"channel,omitempty"`
	// Ended has the IDs of sign-ins that have ended, with the time.
	Ended map[string]time.Time `json:"ended,omitempty"`
	// Blocked has the users that a manager blocked on a control node that
	// could not reach the main one, with who did it.
	Blocked map[string]string `json:"blocked,omitempty"`
}

// ClusterHello is the first message of the control node that connects.
type ClusterHello struct {
	Version string `json:"version"`
	LogPosition
}

// LogPosition names the newest change that a control node has.
type LogPosition struct {
	Seq  uint64 `json:"seq"`
	Hash []byte `json:"hash"`
}

// Changes carries part of the log.
type Changes struct {
	// Root begins a whole log, which replaces the one that the receiver has. It
	// is the key that signed the first change. The log ends with Replace.
	Root    []byte   `json:"root,omitempty"`
	Replace bool     `json:"replace,omitempty"`
	Records [][]byte `json:"records,omitempty"`
	// Done means that nothing newer is waiting.
	Done bool `json:"done,omitempty"`
}

// Takeover is posted to TakeoverPath of a control node that has not noticed that
// another one has become the main one.
type Takeover struct {
	Name      string `json:"name"`
	Term      int    `json:"term"`
	Signature []byte `json:"signature"`
}

// Live tells who talks. It is sent on every change and at least once every
// BeatInterval, and is also the heartbeat of every turn in it.
//
// N numbers the messages of one sender, and Ack is the newest N that the sender
// has received. The receiver believes a message only if Ack names a message that
// it sent at most MaxAge ago. Delayed traffic can therefore not keep a radio
// transmitting. It is the same rule as between a radio node and a control node.
type Live struct {
	N     uint64 `json:"n"`
	Ack   uint64 `json:"ack"`
	Turns []Turn `json:"turns,omitempty"`
}

// Turn is one talk spurt.
type Turn struct {
	Talkgroup string `json:"tg"`
	Spurt     uint64 `json:"spurt"`
	// Member is the talker, with the name of the control node where the talker
	// is connected in front: @name:member.
	Member string `json:"member"`
	// Left is how many milliseconds the turn may still last. 0 means no limit.
	Left int64 `json:"left,omitempty"`
}

// Presence tells what is connected to the sender. The main control node also
// passes on what the others have told it.
type Presence struct {
	Terminals []Terminal      `json:"terminals"`
	Radios    []RadioPresence `json:"radios"`
	Nodes     []NodePresence  `json:"nodes"`
	// Versions has the software of each control node.
	Versions map[string]string `json:"versions"`
}

// Add adds what another control node has told.
func (p *Presence) Add(o Presence) {
	p.Terminals = append(p.Terminals, o.Terminals...)
	p.Radios = append(p.Radios, o.Radios...)
	p.Nodes = append(p.Nodes, o.Nodes...)
	maps.Copy(p.Versions, o.Versions)
}

// Sort gives equal contents the same order.
func (p *Presence) Sort() {
	slices.SortFunc(p.Terminals, func(a, b Terminal) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(p.Radios, func(a, b RadioPresence) int { return strings.Compare(a.ID+a.Control, b.ID+b.Control) })
	slices.SortFunc(p.Nodes, func(a, b NodePresence) int { return strings.Compare(a.ID+a.Control, b.ID+b.Control) })
}

// Terminal is a dispatcher terminal.
type Terminal struct {
	ID     string `json:"id"`
	Member string `json:"member"` // as in Turn
	User   string `json:"user"`
	Place  string `json:"place,omitempty"`
}

// RadioPresence is a radio that is connected.
type RadioPresence struct {
	ID       string `json:"id"`
	Control  string `json:"control"`
	Status   Status `json:"status"`
	Channels int    `json:"channels"`
	MaxTX    int    `json:"maxTx"`
	Muted    bool   `json:"muted,omitempty"`
	UDP      bool   `json:"udp,omitempty"`
}

// NodePresence is a radio node that is connected.
type NodePresence struct {
	ID      string    `json:"id"`
	Control string    `json:"control"`
	State   NodeState `json:"state"`
}

// ChannelRequest asks for another channel on behalf of a user.
type ChannelRequest struct {
	Radio   string `json:"radio"`
	Channel int    `json:"channel"`
	User    string `json:"user"`
}

// MaxClusterMessage limits the size of one ClusterMessage.
const MaxClusterMessage = 8 << 20

// EncodeSpeech packs 20 ms of a turn for another control node. An empty packet
// stands for one that was lost.
func EncodeSpeech(talkgroup string, spurt uint64, opus []byte) []byte {
	b := make([]byte, 0, 2+len(talkgroup)+8+len(opus))
	b = append(b, byte(len(talkgroup))) //nolint:gosec // talkgroup IDs are short
	b = append(b, talkgroup...)
	b = append(b, EncodeAudio(spurt, opus)...)
	return b
}

// DecodeSpeech unpacks a message made by EncodeSpeech.
func DecodeSpeech(b []byte) (talkgroup string, spurt uint64, opus []byte, err error) {
	if len(b) < 1 || len(b) < 1+int(b[0])+8 {
		return "", 0, nil, errors.New("speech message is too short")
	}
	n := 1 + int(b[0])
	return string(b[1:n]), be64(b[n:]), b[n+8:], nil
}
