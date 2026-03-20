package domain

import "errors"

var (
	DBError           = errors.New("database error")
	DBNotFoundError   = errors.New("element not found")
	RightValueInvalid = errors.New("right value is invalid")
	InvalidTokenError = errors.New("invalid token")
	TokenExpiredError = errors.New("token is expired")
)
