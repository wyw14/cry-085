package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"
	"time"
)

var ErrSession = errors.New("session is invalid")

type User struct {
	ID            string
	Email         string
	PasswordHash  []byte
	RevokedBefore time.Time
}
type Session struct {
	ID             string
	UserID         string
	AccessHash     []byte
	RefreshHash    []byte
	AccessExpires  time.Time
	RefreshExpires time.Time
	RevokedAt      *time.Time
}

func NewSession(userID string, now time.Time, accessTTL, refreshTTL time.Duration) (Session, string, string, error) {
	if strings.TrimSpace(userID) == "" || accessTTL <= 0 || refreshTTL <= 0 {
		return Session{}, "", "", ErrSession
	}
	a, err := secret()
	if err != nil {
		return Session{}, "", "", err
	}
	r, err := secret()
	if err != nil {
		return Session{}, "", "", err
	}
	accessToken := base64.RawURLEncoding.EncodeToString(a[:])
	refreshToken := base64.RawURLEncoding.EncodeToString(r[:])
	return Session{
		ID:             base64.RawURLEncoding.EncodeToString(a[:6]),
		UserID:         userID,
		AccessHash:     TokenDigest(accessToken, a[:]),
		RefreshHash:    TokenDigest(refreshToken, r[:]),
		AccessExpires:  now.Add(accessTTL),
		RefreshExpires: now.Add(refreshTTL),
	}, accessToken, refreshToken, nil
}
func (s Session) ValidAccess(token string, now time.Time) bool {
	return s.RevokedAt == nil && now.Before(s.AccessExpires) && equal(s.AccessHash, token)
}
func (s Session) ValidRefresh(token string, now time.Time) bool {
	return s.RevokedAt == nil && now.Before(s.RefreshExpires) && equal(s.RefreshHash, token)
}
func (s *Session) Revoke(at time.Time) { s.RevokedAt = &at }
func secret() ([32]byte, error)        { var v [32]byte; _, err := rand.Read(v[:]); return v, err }
func digest(v []byte) []byte           { h := sha256.Sum256(v); return h[:] }
func equal(hash []byte, token string) bool {
	if token == "" {
		return false
	}
	want := digest([]byte(token))
	return subtle.ConstantTimeCompare(hash, want) == 1
}
