package dto

import "time"

type AuthCodeInput struct {
	Code        string
	ClientId    int
	UserId      int
	RedirectUri string
	Scope       string // semicolon-separated
	Nonce       string
	ExpiresAt   time.Time
}
