package model

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

type SessionUser struct {
	ID   string
	Role Role
}

type Session struct {
	UserID    string
	Token     string
	ExpiresAt time.Time
}

func SessionTokenHash(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}
