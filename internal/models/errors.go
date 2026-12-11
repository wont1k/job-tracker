package models

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrValidation   = errors.New("validation error")
	ErrUnauthorized = errors.New("authentication failed")
	ErrConflict     = errors.New("email is already taken")
)
