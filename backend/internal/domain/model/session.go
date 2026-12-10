package model

import "time"

type Session struct {
	UserID    string
	Token     string
	ExpiresAt time.Time
}
