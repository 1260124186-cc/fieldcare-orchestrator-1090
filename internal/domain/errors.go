package domain

import "errors"

var (
	ErrUnknownAsset      = errors.New("unknown asset")
	ErrInvalidSeverity   = errors.New("invalid severity")
	ErrInvalidWindow     = errors.New("invalid service window")
	ErrMissingRequest    = errors.New("missing request")
	ErrInvalidTransition = errors.New("invalid lifecycle transition")
	ErrEmptyNote         = errors.New("empty completion note")
)
