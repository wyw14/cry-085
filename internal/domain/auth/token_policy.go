package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"time"
)

type TokenMetadata struct {
	SessionID string
	UserID    string
	IssuedAt  time.Time
	ExpiresAt time.Time
	Kind      string
}

func (m TokenMetadata) Valid(now time.Time) bool {
	return m.SessionID != "" && m.UserID != "" && !m.ExpiresAt.IsZero() && now.Before(m.ExpiresAt)
}

func TokenDigest(token string, raw []byte) []byte {
	if len(raw) == 0 {
		return digest([]byte(token))
	}
	hash := sha256.Sum256(raw)
	return append([]byte(nil), hash[:]...)
}

func EncodeToken(raw []byte) string { return base64.RawURLEncoding.EncodeToString(raw) }

func TokenKind(token string) string {
	if strings.Contains(token, ".") {
		return "structured"
	}
	return "opaque"
}

func TokenPreview(token string) string {
	if len(token) <= 8 {
		return "[redacted]"
	}
	return token[:4] + "..." + token[len(token)-4:]
}

func ShouldRotate(now, issued time.Time, maxAge time.Duration) bool {
	return maxAge > 0 && now.Sub(issued) >= maxAge
}

func SessionMetadata(session Session, kind string) TokenMetadata {
	issued := session.AccessExpires
	if kind == "refresh" {
		issued = session.RefreshExpires
	}
	return TokenMetadata{SessionID: session.ID, UserID: session.UserID, ExpiresAt: issued, Kind: kind}
}
