package auth

import (
	"testing"
	"time"
)

func TestSessionRotationAndRevocation(t *testing.T) {
	hash, _ := HashPassword("long-enough-secret")
	if !CheckPassword(hash, "long-enough-secret") {
		t.Fatal("password")
	}
	s, a, r, err := NewSession("u", time.Unix(10, 0), time.Minute, time.Hour)
	if err != nil || !s.ValidAccess(a, time.Unix(20, 0)) || !s.ValidRefresh(r, time.Unix(20, 0)) {
		t.Fatal("session")
	}
	s.Revoke(time.Unix(30, 0))
	if s.ValidAccess(a, time.Unix(31, 0)) {
		t.Fatal("revoked")
	}
}
