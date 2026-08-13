package repository

import "errors"

var (
	ErrNotFound       = errors.New("resource not found")
	ErrDuplicateSKU   = errors.New("duplicate sku")
	ErrDuplicateEmail = errors.New("duplicate email")
)
