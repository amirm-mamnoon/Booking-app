package middleware

import "errors"

var (
	ErrMissingToken  = errors.New("Missing Bearer Token")
	ErrInvalidApiKey = errors.New("invalid API key")
)
