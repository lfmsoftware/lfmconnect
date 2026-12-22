package auth

import (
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
	for i := range freeTries {
		if !l.Allow("k", now) {
			t.Fatalf("locked after %d tries", i)
		}
		l.Failed("k", now)
	}
	if l.Allow("k", now) {
		t.Error("not locked after repeated failures")
	}
	if !l.Allow("other", now) {
		t.Error("another key was locked too")
	}
	if !l.Allow("k", now.Add(maxLockout)) {
		t.Error("still locked after the longest lockout")
	}
}

func TestSessions(t *testing.T) {
	var s Sessions
	token := s.Create("u")
	if v, ok := s.Get(token); !ok || v.User != "u" {
		t.Fatal("the session was not found")
	}
	s.Delete(token)
	if _, ok := s.Get(token); ok {
		t.Error("the session still works after signing out")
	}
}
