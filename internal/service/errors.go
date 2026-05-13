package service

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrValidation        = errors.New("validation error")
	ErrConflict          = errors.New("conflict")
	ErrCycle             = errors.New("department cycle is not allowed")
	ErrReassignTarget    = errors.New("reassign_to_department_id is required")
	ErrInvalidDeleteMode = errors.New("invalid delete mode")
)
