// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package auth

import (
	"maps"
	"testing"
	"time"
)

func TestPassword(t *testing.T) {
	h, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword("correct horse battery", h) {
		t.Error("the right password was refused")
	}
	if CheckPassword("wrong horse battery", h) || CheckPassword("", "") {
		t.Error("a wrong password was accepted")
	}
	if _, err := HashPassword("short"); err == nil {
		t.Error("a short password was accepted")
	}
}

// The secret and codes are the SHA-1 test values in RFC 6238, appendix B,
// shortened to six digits.
func TestTOTPMatchesRFC6238(t *testing.T) {
	secret := []byte("12345678901234567890")
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 20000000000: "353130"} {
		if got := TOTPCode(secret, time.Unix(at, 0)); got != want {
			t.Errorf("code at %d = %s, want %s", at, got, want)
		}
	}
}

func TestTOTPCodeWorksOnce(t *testing.T) {
	var c TOTP
	secret, now := RandomToken(20), time.Unix(1_800_000_000, 0)
	code := TOTPCode(secret, now)
	if !c.Check("u", secret, code, now) {
		t.Fatal("a valid code was refused")
	}
	if c.Check("u", secret, code, now) {
		t.Error("the same code was accepted twice")
	}
	if c.Check("u", secret, TOTPCode(secret, now.Add(-5*time.Minute)), now) {
		t.Error("an old code was accepted")
	}
}

func TestLimiterSlowsGuessing(t *testing.T) {
	var l Limiter
	now := time.Now()
	for range freeTries {
		if !l.Try(now, "k", "shared") {
			t.Fatal("locked too early")
		}
	}
	if l.Try(now, "k") || l.Try(now, "new", "shared") {
		t.Error("not locked after repeated failures")
	}
	if !l.Try(now, "other") {
		t.Error("another key was locked too")
	}
	if l.m["new"].count != 0 {
		t.Error("a refused try was counted")
	}
	if !l.Try(now.Add(maxLockout), "k") {
		t.Error("still locked after the longest lockout")
	}
	l.Succeeded("k", "shared")
	if !l.Try(now, "k", "shared") {
		t.Error("locked after a success")
	}
}

type memoryDisk map[string][]byte

func (d memoryDisk) LoadSessions() (map[string][]byte, error)  { return maps.Clone(d), nil }
func (d memoryDisk) SaveSession(key string, data []byte) error { d[key] = data; return nil }
func (d memoryDisk) DeleteSessions(keys []string) error {
	for _, k := range keys {
		delete(d, k)
	}
	return nil
}

func TestSessionsSurviveARestartUntilTheyEnd(t *testing.T) {
	disk := memoryDisk{}
	open := func() *Sessions {
		s, err := NewSessions(disk)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	token, made, err := s.Create(Session{User: "u", Device: "Phone", Network: "192.0.2.1", Phone: true})
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := s.Create(Session{User: "u", Device: "Browser", Network: "192.0.2.2"})
	if err != nil {
		t.Fatal(err)
	}
	s = open()
	if v, ok := s.Get(token); !ok || v != made {
		t.Fatalf("after a restart: %+v, want %+v", v, made)
	}
	if found, err := s.End(made.ID); !found || err != nil {
		t.Fatal(found, err)
	}
	for _, s := range []*Sessions{s, open()} {
		if _, ok := s.Get(token); ok || s.Active(made.ID) {
			t.Error("the ended session still works")
		}
		if _, ok := s.Get(other); !ok {
			t.Error("the other session ended too")
		}
	}
	if err := s.EndUser("u"); err != nil || len(open().List()) != 0 {
		t.Error("the user is still signed in", err)
	}
}
