package user

import (
	"crypto/sha256"
	"encoding/hex"
)

type SessionUser struct {
	ID   string
	Role Role
}

func SessionTokenHash(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}
