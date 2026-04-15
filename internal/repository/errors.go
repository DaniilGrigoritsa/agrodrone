package repository

import "errors"

const pgUniqueViolationCode = "23505"

var (
	ErrUniqueViolation = errors.New("unique violation constraint failed")
	ErrNotFound        = errors.New("resource not found")
)
