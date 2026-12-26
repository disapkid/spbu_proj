package login

import "time"

type Result struct {
	UserID    string
	Token     string
	ExpiresAt time.Time
}
