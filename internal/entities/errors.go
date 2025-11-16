package entities

import "errors"

var (
	ErrInvalidInterface = errors.New("invalid interface")
	ErrInvalidField     = errors.New("invalid structure field")
)
