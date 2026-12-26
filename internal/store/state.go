// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package store

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/lfmsoftware/lfmconnect/internal/radio"
)

// Network types. Audio never passes between them.
const (
	NetworkRHA68 = "RHA68"
	NetworkHAM   = "HAM"
	NetworkTEST  = "TEST"
)

// Networks lists every network type.
var Networks = []string{NetworkRHA68, NetworkHAM, NetworkTEST}

// Right is something a user may do.
type Right string

// The rights of this version.
const (
	RightListen           Right = "listen"
	RightTalk             Right = "talk"
	RightChannel          Right = "channel"
	RightClusterManager   Right = "cluster_manager"
	RightRadioNodeManager Right = "radio_node_manager"
)

// Management reports whether the right requires multi-factor sign-in.
func (r Right) Management() bool {
	return r == RightClusterManager || r == RightRadioNodeManager
}

// Points in the tree of rights: the whole cluster, one network type, one
// talkgroup or one radio.
const (
	ScopeCluster   = "cluster"
	scopeNetwork   = "network:"
	scopeTalkgroup = "talkgroup:"
	scopeRadio     = "radio:"
)

// Grant gives a right at one point in the tree of rights.
type Grant struct {
	Scope string `json:"scope"`
	Right Right  `json:"right"`
}

// Cluster describes the cluster itself.
type Cluster struct {
	Name string `json:"name"`
	// RecoveryKey is the public half of the master recovery key.
	RecoveryKey []byte `json:"recoveryKey"`
}

// User is a person who can sign in.
type User struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	Callsign     string `json:"callsign,omitempty"`
	RHA68Handle  string `json:"rha68Handle,omitempty"`
	Handle       string `json:"handle"`
	PasswordHash string `json:"passwordHash,omitempty"`
	TOTPSecret   []byte `json:"totpSecret,omitempty"`
	// Passkeys are another way to sign in. Cluster managers must have one in a
	// cluster with several control nodes.
	Passkeys []Passkey `json:"passkeys,omitempty"`
	Networks []string  `json:"networks"`
	Grants   []Grant   `json:"grants"`
	// NotIn lists talkgroups that the user has been removed from. It wins over
	// every grant, so a right on all talkgroups does not bring the user back.
	NotIn    []string `json:"notIn,omitempty"`
	Disabled bool     `json:"disabled,omitempty"`
	// RequireAuthenticator is set when a manager has decided that the user must
	// use an authenticator app. Users with management rights always must.
	RequireAuthenticator bool `json:"requireAuthenticator,omitempty"`
	// InviteHash is the SHA-256 of an unused invitation.
	InviteHash    []byte    `json:"inviteHash,omitempty"`
	InviteExpires time.Time `json:"inviteExpires,omitzero"`
}

// MustUseAuthenticator reports whether the user may not sign in with a password
// only.
func (u User) MustUseAuthenticator() bool {
	return u.RequireAuthenticator || slices.ContainsFunc(u.Grants, func(g Grant) bool { return g.Right.Management() })
}

// LacksAuthenticator reports whether the user must set up an authenticator app
// before anything else.
func (u User) LacksAuthenticator() bool { return u.MustUseAuthenticator() && len(u.TOTPSecret) == 0 }

// Talkgroup is a named group of radios and users that hear each other.
type Talkgroup struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Network string `json:"network"`
	// Parrot repeats what was said. Only a TEST talkgroup can have one.
	Parrot bool `json:"parrot,omitempty"`
	// TalkLimit is the longest turn of a user, in seconds. 0 means
	// DefaultTalkLimit.
	TalkLimit int `json:"talkLimit,omitempty"`
}

// Limits for the length of a user's turn, in seconds.
const (
	DefaultTalkLimit = 60
	MinTalkLimit     = 10
	MaxTalkLimit     = 180
)

// Node is a computer at a radio site. It runs any number of radios.
type Node struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// KeyHash is the SHA-256 of the enrolled node's public key.
	KeyHash []byte `json:"keyHash,omitempty"`
	// EnrolHash is the SHA-256 of an unused enrolment token.
	EnrolHash    []byte    `json:"enrolHash,omitempty"`
	EnrolExpires time.Time `json:"enrolExpires,omitzero"`
}

// Radio is one radio, connected to a node through an interface card.
type Radio struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Network   string `json:"network"`
	Talkgroup string `json:"talkgroup"`
	// Node runs the radio. Changes made before v0.3 have none: each of those
	// radios had a node of its own, with the radio's ID and name.
	Node string `json:"node,omitempty"`
	// Interface is the radio's card and its settings. Without it, the radio
	// cannot transmit.
	Interface *radio.Settings `json:"interface,omitempty"`
	// TalkLimit is the longest turn of a user that this radio transmits, in
	// seconds. 0 means that the radio has no limit of its own.
	TalkLimit int `json:"talkLimit,omitempty"`
	// Details say what the radio is and which channels it has. They never
	// decide where audio goes: that depends on the talkgroup alone.
	Details radio.Details `json:"details,omitzero"`
}

// State is the cluster's configuration. A State is never modified once it is
// published, so readers need no lock.
type State struct {
	Cluster    *Cluster
	Users      map[string]User
	Talkgroups map[string]Talkgroup
	Nodes      map[string]Node
	Radios     map[string]Radio
	// ControlNodes is empty while the cluster has only one control node.
	ControlNodes map[string]ControlNode
	// Main names the control node that makes changes. Term counts how often
	// the role has moved.
	Main string
	Term int
	// TakenOver is the latest takeover, or nil.
	TakenOver *Takeover
}

// NewState returns the state before the first change.
func NewState() *State {
	return &State{
		Users: map[string]User{}, Talkgroups: map[string]Talkgroup{}, Nodes: map[string]Node{}, Radios: map[string]Radio{},
		ControlNodes: map[string]ControlNode{},
	}
}

// Can reports whether the user holds the right on a talkgroup. It covers
// grants on the talkgroup, its network type and the cluster, but never a
// talkgroup that the user has been removed from.
func (s *State) Can(userID string, r Right, talkgroup string) bool {
	tg, ok := s.Talkgroups[talkgroup]
	return ok && s.holds(userID, r, tg.Network, tg.ID, scopeTalkgroup+tg.ID)
}

// CanRadio is like Can, for a radio. Grants on the radio's talkgroup count too.
func (s *State) CanRadio(userID string, r Right, radio string) bool {
	rd, ok := s.Radios[radio]
	return ok && (s.holds(userID, r, rd.Network, rd.Talkgroup, scopeRadio+rd.ID) || s.Can(userID, r, rd.Talkgroup))
}

// Member tells what a user may do in a talkgroup. A user who has been removed
// from it, or is disabled, has these rights again when that ends.
type Member struct {
	User    string  `json:"user"`
	Rights  []Right `json:"rights"`
	Removed bool    `json:"removed,omitempty"`
}

// TalkgroupUsers lists the users of a talkgroup by their handles, and those who have
// been removed from it but would otherwise have a right there.
func (s *State) TalkgroupUsers(talkgroup string) []Member {
	tg, list := s.Talkgroups[talkgroup], []Member{}
	for _, u := range s.Users {
		m := Member{User: u.ID, Removed: slices.Contains(u.NotIn, tg.ID)}
		for _, r := range []Right{RightListen, RightTalk, RightChannel} {
			if u.granted(r, tg.Network, scopeTalkgroup+tg.ID) {
				m.Rights = append(m.Rights, r)
			}
		}
		if len(m.Rights) > 0 {
			list = append(list, m)
		}
	}
	slices.SortFunc(list, func(a, b Member) int { return strings.Compare(s.Users[a.User].Handle, s.Users[b.User].Handle) })
	return list
}

// TalkLimit returns the longest turn of a user in a talkgroup, in seconds. The
// smallest limit wins: the talkgroup's own or that of any of its radios.
func (s *State) TalkLimit(talkgroup string) int {
	limit := cmp.Or(s.Talkgroups[talkgroup].TalkLimit, DefaultTalkLimit)
	for _, r := range s.Radios {
		if r.Talkgroup == talkgroup && r.TalkLimit > 0 {
			limit = min(limit, r.TalkLimit)
		}
	}
	return limit
}

func (s *State) holds(userID string, r Right, network, talkgroup, scope string) bool {
	u, ok := s.Users[userID]
	return ok && !u.Disabled && !slices.Contains(u.NotIn, talkgroup) && u.granted(r, network, scope)
}

// granted looks only at the user's network types and grants.
func (u User) granted(r Right, network, scope string) bool {
	return slices.Contains(u.Networks, network) && slices.ContainsFunc(u.Grants, func(g Grant) bool {
		return g.Right == r && (g.Scope == ScopeCluster || g.Scope == scopeNetwork+network || g.Scope == scope)
	})
}

// Manages reports whether the user holds a management right on the cluster.
func (s *State) Manages(userID string, r Right) bool {
	u, ok := s.Users[userID]
	return ok && !u.Disabled && slices.Contains(u.Grants, Grant{ScopeCluster, r})
}

// Manager reports whether the user holds any management right.
func (s *State) Manager(userID string) bool {
	return slices.ContainsFunc(s.Users[userID].Grants, func(g Grant) bool { return g.Right.Management() })
}

// FindUser finds a user by email or cluster handle, ignoring letter case.
func (s *State) FindUser(signIn string) (User, bool) {
	signIn = strings.TrimSpace(signIn)
	for _, u := range s.Users {
		if strings.EqualFold(u.Email, signIn) || strings.EqualFold(u.Handle, signIn) {
			return u, true
		}
	}
	return User{}, false
}

func (s *State) clone() *State {
	return &State{
		Cluster:    s.Cluster,
		Users:      maps.Clone(s.Users),
		Talkgroups: maps.Clone(s.Talkgroups),
		Nodes:      maps.Clone(s.Nodes),
		Radios:     maps.Clone(s.Radios),

		ControlNodes: maps.Clone(s.ControlNodes),
		Main:         s.Main,
		Term:         s.Term,
		TakenOver:    s.TakenOver,
	}
}

// Change is one management change. Exactly one field is set. New kinds of
// change may be added, but stored ones must stay readable.
type Change struct {
	Founded        *Founded   `json:"founded,omitempty"`
	AddUser        *User      `json:"addUser,omitempty"`
	AcceptInvite   *Accept    `json:"acceptInvite,omitempty"`
	SetDisabled    *Disable   `json:"setDisabled,omitempty"`
	SetAccess      *Access    `json:"setAccess,omitempty"`
	Reinvite       *Invite    `json:"reinvite,omitempty"`
	AddTalkgroup   *Talkgroup `json:"addTalkgroup,omitempty"`
	SetParrot      *Parrot    `json:"setParrot,omitempty"`
	AddNode        *Node      `json:"addNode,omitempty"`
	RemoveNode     *Remove    `json:"removeNode,omitempty"`
	AddRadio       *Radio     `json:"addRadio,omitempty"`
	SetInterface   *Interface `json:"setInterface,omitempty"`
	RemoveRadio    *Remove    `json:"removeRadio,omitempty"`
	OfferEnrolment *Offer     `json:"offerEnrolment,omitempty"`
	EnrolRadio     *Enrol     `json:"enrolRadio,omitempty"`

	SetTalkgroupLimit *TalkLimit `json:"setTalkgroupLimit,omitempty"`
	SetRadioLimit     *TalkLimit `json:"setRadioLimit,omitempty"`
	SetDetails        *Details   `json:"setDetails,omitempty"`

	RenameTalkgroup *Rename     `json:"renameTalkgroup,omitempty"`
	RemoveTalkgroup *Remove     `json:"removeTalkgroup,omitempty"`
	SetMembership   *Membership `json:"setMembership,omitempty"`

	SetAuthenticator *Authenticator `json:"setAuthenticator,omitempty"`
	AddPasskey       *NewPasskey    `json:"addPasskey,omitempty"`
	RemovePasskey    *OldPasskey    `json:"removePasskey,omitempty"`

	// StartControlNodes puts the first control node on the list, just before
	// the second one is invited.
	StartControlNodes *ControlNode  `json:"startControlNodes,omitempty"`
	AddControlNode    *ControlJoin  `json:"addControlNode,omitempty"`
	RemoveControlNode *ControlLeave `json:"removeControlNode,omitempty"`
	TakeOver          *Takeover     `json:"takeOver,omitempty"`
}

// Founded creates the cluster and its first manager.
type Founded struct {
	Cluster Cluster `json:"cluster"`
	Manager User    `json:"manager"`
}

// Accept uses up an invitation.
type Accept struct {
	User         string `json:"user"`
	PasswordHash string `json:"passwordHash"`
}

// Authenticator saves the secret that a user's authenticator app has.
type Authenticator struct {
	User   string `json:"user"`
	Secret []byte `json:"secret"`
}

// Invite lets a user choose a new password. It ends the current one, and the
// authenticator app has to be set up again.
type Invite struct {
	User      string    `json:"user"`
	TokenHash []byte    `json:"tokenHash"`
	Expires   time.Time `json:"expires"`
}

// Disable blocks or unblocks a user.
type Disable struct {
	User     string `json:"user"`
	Disabled bool   `json:"disabled"`
}

// Access replaces what a user may use. Management rights stay as they are.
type Access struct {
	User        string   `json:"user"`
	Callsign    string   `json:"callsign,omitempty"`
	RHA68Handle string   `json:"rha68Handle,omitempty"`
	Networks    []string `json:"networks"`
	Grants      []Grant  `json:"grants"`
	// RequireAuthenticator is missing when the rule stays as it is.
	RequireAuthenticator *bool `json:"requireAuthenticator,omitempty"`
}

// Parrot adds a parrot to a talkgroup or removes it.
type Parrot struct {
	Talkgroup string `json:"talkgroup"`
	On        bool   `json:"on"`
}

// TalkLimit sets the talk time limit of a talkgroup or a radio. 0 seconds
// removes it.
type TalkLimit struct {
	ID      string `json:"id"`
	Seconds int    `json:"seconds"`
}

func (l TalkLimit) validate() error {
	if l.Seconds != 0 && (l.Seconds < MinTalkLimit || l.Seconds > MaxTalkLimit) {
		return fmt.Errorf("a talk time limit must be from %d to %d seconds", MinTalkLimit, MaxTalkLimit)
	}
	return nil
}

// Offer allows a new computer to enrol as a node. It revokes the current one.
// The field is called radio because each node had one radio before v0.3.
type Offer struct {
	Node      string    `json:"radio"`
	TokenHash []byte    `json:"tokenHash"`
	Expires   time.Time `json:"expires"`
}

// Enrol binds a node to the key of its computer and uses up the offer.
type Enrol struct {
	Node    string `json:"radio"`
	KeyHash []byte `json:"keyHash"`
}

// Interface replaces the settings of a radio's interface card.
type Interface struct {
	Radio    string         `json:"radio"`
	Settings radio.Settings `json:"settings"`
}

// Details replaces what is written down about a radio and its channels.
type Details struct {
	Radio   string        `json:"radio"`
	Details radio.Details `json:"details"`
}

// Rename gives a talkgroup a new name.
type Rename struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Membership removes a user from one talkgroup, or lets a removed user back.
type Membership struct {
	User      string `json:"user"`
	Talkgroup string `json:"talkgroup"`
	Member    bool   `json:"member"`
}

// Remove names the talkgroup, node or radio to remove. IDs are never used again.
type Remove struct {
	ID string `json:"id"`
}

// apply returns the state after a change, or why the change is not allowed.
func (s *State) apply(c Change) (*State, error) {
	n := s.clone()
	if c.Founded == nil && s.Cluster == nil {
		return nil, errors.New("the cluster has not been founded yet")
	}
	switch {
	case c.Founded != nil:
		if s.Cluster != nil {
			return nil, errors.New("the cluster has already been founded")
		}
		if c.Founded.Cluster.Name == "" || len(c.Founded.Cluster.RecoveryKey) == 0 {
			return nil, errors.New("a cluster needs a name and a recovery key")
		}
		n.Cluster = &c.Founded.Cluster
		return n, n.addUser(c.Founded.Manager)
	case c.AddUser != nil:
		return n, n.addUser(*c.AddUser)
	case c.AcceptInvite != nil:
		u, ok := n.Users[c.AcceptInvite.User]
		if !ok || len(u.InviteHash) == 0 {
			return nil, errors.New("this invitation is not valid")
		}
		u.PasswordHash, u.InviteHash, u.InviteExpires = c.AcceptInvite.PasswordHash, nil, time.Time{}
		n.Users[u.ID] = u
	case c.SetDisabled != nil:
		u, ok := n.Users[c.SetDisabled.User]
		if !ok {
			return nil, errors.New("no such user")
		}
		u.Disabled = c.SetDisabled.Disabled
		n.Users[u.ID] = u
	case c.SetAccess != nil:
		return n, n.setAccess(*c.SetAccess)
	case c.Reinvite != nil:
		u, ok := n.Users[c.Reinvite.User]
		if !ok {
			return nil, errors.New("no such user")
		}
		u.PasswordHash, u.TOTPSecret, u.InviteHash, u.InviteExpires = "", nil, c.Reinvite.TokenHash, c.Reinvite.Expires
		u.Passkeys = nil
		n.Users[u.ID] = u
	case c.SetAuthenticator != nil:
		u, ok := n.Users[c.SetAuthenticator.User]
		if !ok {
			return nil, errors.New("no such user")
		}
		if len(u.TOTPSecret) > 0 || len(c.SetAuthenticator.Secret) == 0 {
			return nil, errors.New("the authenticator app has already been set up")
		}
		u.TOTPSecret = c.SetAuthenticator.Secret
		n.Users[u.ID] = u
	case c.AddPasskey != nil:
		return n, n.addPasskey(*c.AddPasskey)
	case c.RemovePasskey != nil:
		return n, n.removePasskey(*c.RemovePasskey)
	case c.StartControlNodes != nil:
		return n, n.startControlNodes(*c.StartControlNodes)
	case c.AddControlNode != nil:
		return n, n.addControlNode(*c.AddControlNode)
	case c.RemoveControlNode != nil:
		return n, n.removeControlNode(*c.RemoveControlNode)
	case c.TakeOver != nil:
		n.Main, n.Term, n.TakenOver = c.TakeOver.Name, c.TakeOver.Term, c.TakeOver
		return n, s.CheckTakeover(*c.TakeOver)
	case c.AddTalkgroup != nil:
		return n, n.addTalkgroup(*c.AddTalkgroup)
	case c.SetParrot != nil:
		t, ok := n.Talkgroups[c.SetParrot.Talkgroup]
		if !ok {
			return nil, errors.New("no such talkgroup")
		}
		t.Parrot = c.SetParrot.On
		if err := t.checkParrot(); err != nil {
			return nil, err
		}
		n.Talkgroups[t.ID] = t
	case c.RenameTalkgroup != nil:
		t, ok := n.Talkgroups[c.RenameTalkgroup.ID]
		if !ok {
			return nil, errors.New("no such talkgroup")
		}
		if strings.TrimSpace(c.RenameTalkgroup.Name) == "" {
			return nil, errors.New("the talkgroup needs a name")
		}
		t.Name = c.RenameTalkgroup.Name
		n.Talkgroups[t.ID] = t
	case c.RemoveTalkgroup != nil:
		return n, n.removeTalkgroup(c.RemoveTalkgroup.ID)
	case c.SetMembership != nil:
		return n, n.setMembership(*c.SetMembership)
	case c.SetTalkgroupLimit != nil:
		t, ok := n.Talkgroups[c.SetTalkgroupLimit.ID]
		if !ok {
			return nil, errors.New("no such talkgroup")
		}
		t.TalkLimit = c.SetTalkgroupLimit.Seconds
		n.Talkgroups[t.ID] = t
		return n, c.SetTalkgroupLimit.validate()
	case c.SetRadioLimit != nil:
		r, ok := n.Radios[c.SetRadioLimit.ID]
		if !ok {
			return nil, errors.New("no such radio")
		}
		r.TalkLimit = c.SetRadioLimit.Seconds
		n.Radios[r.ID] = r
		return n, c.SetRadioLimit.validate()
	case c.SetDetails != nil:
		r, ok := n.Radios[c.SetDetails.Radio]
		if !ok {
			return nil, errors.New("no such radio")
		}
		r.Details = c.SetDetails.Details
		n.Radios[r.ID] = r
		return n, r.Details.Validate()
	case c.AddRadio != nil:
		return n, n.addRadio(*c.AddRadio)
	case c.AddNode != nil:
		return n, n.addNode(*c.AddNode)
	case c.RemoveNode != nil:
		id := c.RemoveNode.ID
		if _, ok := n.Nodes[id]; !ok {
			return nil, errors.New("no such radio node")
		}
		for _, r := range n.Radios {
			if r.Node == id {
				return nil, errors.New("remove the radios of this node first")
			}
		}
		delete(n.Nodes, id)
	case c.SetInterface != nil:
		r, ok := n.Radios[c.SetInterface.Radio]
		if !ok {
			return nil, errors.New("no such radio")
		}
		r.Interface = &c.SetInterface.Settings
		if err := n.checkInterface(r); err != nil {
			return nil, err
		}
		n.Radios[r.ID] = r
	case c.RemoveRadio != nil:
		if _, ok := n.Radios[c.RemoveRadio.ID]; !ok {
			return nil, errors.New("no such radio")
		}
		n.removeRadio(c.RemoveRadio.ID)
	case c.OfferEnrolment != nil:
		x, ok := n.Nodes[c.OfferEnrolment.Node]
		if !ok {
			return nil, errors.New("no such radio node")
		}
		x.KeyHash, x.EnrolHash, x.EnrolExpires = nil, c.OfferEnrolment.TokenHash, c.OfferEnrolment.Expires
		n.Nodes[x.ID] = x
	case c.EnrolRadio != nil:
		x, ok := n.Nodes[c.EnrolRadio.Node]
		if !ok || len(x.EnrolHash) == 0 {
			return nil, errors.New("this enrolment code is not valid")
		}
		x.KeyHash, x.EnrolHash, x.EnrolExpires = c.EnrolRadio.KeyHash, nil, time.Time{}
		n.Nodes[x.ID] = x
	default:
		b, _ := json.Marshal(c)
		return nil, fmt.Errorf("unknown kind of change: %s", b)
	}
	return n, nil
}

// Validate checks a user on its own, without looking at other users.
func (u User) Validate() error {
	for what, v := range map[string]string{"name": u.Name, "email": u.Email, "phone number": u.Phone, "cluster handle": u.Handle} {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("the user needs a %s", what)
		}
	}
	if !strings.Contains(u.Email, "@") {
		return errors.New("the email address is not valid")
	}
	if strings.Contains(u.Handle, "@") {
		return errors.New("a cluster handle cannot contain @")
	}
	for _, n := range u.Networks {
		if !slices.Contains(Networks, n) {
			return fmt.Errorf("unknown network type %q", n)
		}
	}
	if slices.Contains(u.Networks, NetworkRHA68) && u.RHA68Handle == "" {
		return errors.New("a user of RHA68 needs an RHA68 handle")
	}
	return nil
}

func (s *State) addUser(u User) error {
	if err := u.Validate(); err != nil {
		return err
	}
	for _, signIn := range []string{u.Email, u.Handle} {
		if _, taken := s.FindUser(signIn); taken {
			return fmt.Errorf("%q is already in use", signIn)
		}
	}
	for _, g := range u.Grants {
		if err := s.checkGrant(g); err != nil {
			return err
		}
		if g.Right.Management() && len(u.TOTPSecret) == 0 {
			return errors.New("management rights need multi-factor sign-in")
		}
	}
	if _, exists := s.Users[u.ID]; exists || u.ID == "" {
		return errors.New("the user ID is missing or already in use")
	}
	s.Users[u.ID] = u
	return nil
}

func (s *State) setAccess(a Access) error {
	u, ok := s.Users[a.User]
	if !ok {
		return errors.New("no such user")
	}
	u.Callsign, u.RHA68Handle, u.Networks = a.Callsign, a.RHA68Handle, a.Networks
	if a.RequireAuthenticator != nil {
		u.RequireAuthenticator = *a.RequireAuthenticator
	}
	var grants []Grant
	for _, g := range u.Grants {
		if g.Right.Management() {
			grants = append(grants, g)
		}
	}
	for _, g := range a.Grants {
		if g.Right.Management() {
			return errors.New("management rights cannot be changed here")
		}
		if err := s.checkGrant(g); err != nil {
			return err
		}
		grants = append(grants, g)
		// Choosing this very talkgroup lets the user back into it.
		u.NotIn = slices.DeleteFunc(slices.Clone(u.NotIn), func(id string) bool { return g.Scope == scopeTalkgroup+id })
	}
	u.Grants = grants
	if err := u.Validate(); err != nil {
		return err
	}
	s.Users[u.ID] = u
	return nil
}

func (s *State) checkGrant(g Grant) error {
	known := []Right{RightListen, RightTalk, RightChannel, RightClusterManager, RightRadioNodeManager}
	if !slices.Contains(known, g.Right) {
		return fmt.Errorf("unknown right %q", g.Right)
	}
	if g.Scope == ScopeCluster {
		return nil
	}
	if n, ok := strings.CutPrefix(g.Scope, scopeNetwork); ok && slices.Contains(Networks, n) {
		return nil
	}
	if id, ok := strings.CutPrefix(g.Scope, scopeTalkgroup); ok {
		if _, ok := s.Talkgroups[id]; ok {
			return nil
		}
	}
	if id, ok := strings.CutPrefix(g.Scope, scopeRadio); ok {
		if _, ok := s.Radios[id]; ok {
			return nil
		}
	}
	return fmt.Errorf("unknown place for a right: %q", g.Scope)
}

// checkParrot keeps parrots away from real radio networks, where a parrot would
// transmit on the air by itself.
func (t Talkgroup) checkParrot() error {
	if t.Parrot && t.Network != NetworkTEST {
		return errors.New("only a TEST talkgroup can have a parrot")
	}
	return nil
}

func (s *State) addTalkgroup(t Talkgroup) error {
	if _, exists := s.Talkgroups[t.ID]; exists || t.ID == "" {
		return errors.New("the talkgroup ID is missing or already in use")
	}
	if strings.TrimSpace(t.Name) == "" {
		return errors.New("the talkgroup needs a name")
	}
	if !slices.Contains(Networks, t.Network) {
		return fmt.Errorf("unknown network type %q", t.Network)
	}
	if err := t.checkParrot(); err != nil {
		return err
	}
	s.Talkgroups[t.ID] = t
	return nil
}

// removeTalkgroup also takes away every right that was given for it alone.
func (s *State) removeTalkgroup(id string) error {
	if _, ok := s.Talkgroups[id]; !ok {
		return errors.New("no such talkgroup")
	}
	for _, r := range s.Radios {
		if r.Talkgroup == id {
			return errors.New("remove the radios of this talkgroup first")
		}
	}
	delete(s.Talkgroups, id)
	s.removeGrants(scopeTalkgroup + id)
	for _, u := range s.Users {
		if slices.Contains(u.NotIn, id) {
			u.NotIn = slices.DeleteFunc(slices.Clone(u.NotIn), func(x string) bool { return x == id })
			s.Users[u.ID] = u
		}
	}
	return nil
}

func (s *State) setMembership(m Membership) error {
	u, ok := s.Users[m.User]
	if !ok {
		return errors.New("no such user")
	}
	tg, ok := s.Talkgroups[m.Talkgroup]
	if !ok {
		return errors.New("no such talkgroup")
	}
	removed := slices.Contains(u.NotIn, tg.ID)
	if m.Member {
		if !removed {
			return errors.New("the user has not been removed from this talkgroup")
		}
		u.NotIn = slices.DeleteFunc(slices.Clone(u.NotIn), func(id string) bool { return id == tg.ID })
		s.Users[u.ID] = u
		return nil
	}
	if removed {
		return errors.New("the user has already been removed from this talkgroup")
	}
	// Rights for this talkgroup alone go away. Wider ones stay, and NotIn makes
	// an exception to them.
	own := func(g Grant) bool {
		if id, ok := strings.CutPrefix(g.Scope, scopeRadio); ok {
			return s.Radios[id].Talkgroup == tg.ID
		}
		return g.Scope == scopeTalkgroup+tg.ID
	}
	had := slices.ContainsFunc(u.Grants, own)
	u.Grants = slices.DeleteFunc(slices.Clone(u.Grants), own)
	wider := slices.ContainsFunc([]Right{RightListen, RightTalk, RightChannel}, func(r Right) bool {
		return u.granted(r, tg.Network, scopeTalkgroup+tg.ID)
	})
	if !had && !wider {
		return errors.New("the user has no access to this talkgroup")
	}
	if wider {
		u.NotIn = append(slices.Clone(u.NotIn), tg.ID)
	}
	s.Users[u.ID] = u
	return nil
}

func (s *State) addRadio(r Radio) error {
	if _, exists := s.Radios[r.ID]; exists || r.ID == "" {
		return errors.New("the radio ID is missing or already in use")
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("the radio needs a name")
	}
	tg, ok := s.Talkgroups[r.Talkgroup]
	if !ok {
		return errors.New("no such talkgroup")
	}
	if tg.Network != r.Network {
		return fmt.Errorf("a %s radio cannot join a %s talkgroup", r.Network, tg.Network)
	}
	if r.Node == "" {
		// Made before v0.3, when each radio had its own node.
		r.Node = r.ID
		if err := s.addNode(Node{ID: r.ID, Name: r.Name}); err != nil {
			return err
		}
	}
	if _, ok := s.Nodes[r.Node]; !ok {
		return errors.New("no such radio node")
	}
	if r.Interface != nil {
		if err := s.checkInterface(r); err != nil {
			return err
		}
	}
	if err := r.Details.Validate(); err != nil {
		return err
	}
	s.Radios[r.ID] = r
	return nil
}

func (s *State) addNode(x Node) error {
	if _, exists := s.Nodes[x.ID]; exists || x.ID == "" {
		return errors.New("the radio node ID is missing or already in use")
	}
	if strings.TrimSpace(x.Name) == "" {
		return errors.New("the radio node needs a name")
	}
	s.Nodes[x.ID] = x
	return nil
}

// checkInterface refuses settings that cannot work, and a card that another
// radio already uses: audio and PTT would reach the wrong radio.
func (s *State) checkInterface(r Radio) error {
	if err := r.Interface.Validate(); err != nil {
		return err
	}
	for _, o := range s.Radios {
		if o.ID != r.ID && o.Node == r.Node && o.Interface != nil && o.Interface.Card == r.Interface.Card {
			return fmt.Errorf("the radio %q already uses this card", o.Name)
		}
	}
	return nil
}

func (s *State) removeRadio(id string) {
	delete(s.Radios, id)
	s.removeGrants(scopeRadio + id)
}

// removeGrants takes away every right that was given at one place.
func (s *State) removeGrants(scope string) {
	gone := func(g Grant) bool { return g.Scope == scope }
	for _, u := range s.Users {
		if slices.ContainsFunc(u.Grants, gone) {
			u.Grants = slices.DeleteFunc(slices.Clone(u.Grants), gone)
			s.Users[u.ID] = u
		}
	}
}
