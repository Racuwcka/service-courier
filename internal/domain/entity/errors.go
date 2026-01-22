package entity

import "errors"

var (
	ErrFailedRequest  = errors.New("failed to decode request")
	ErrFailedValidate = errors.New("failed to validate request")
)
