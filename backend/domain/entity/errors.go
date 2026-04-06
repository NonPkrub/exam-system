package entity

import "errors"

var (
	ErrEmptyQuestion = errors.New("question text is required")
	ErrEmptyChoice   = errors.New("all 4 choices are required")
	ErrNotFound      = errors.New("question not found")
)
