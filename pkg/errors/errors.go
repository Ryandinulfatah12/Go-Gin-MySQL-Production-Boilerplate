package errors

import (
	"errors"
	"net/http"
)

type Code string

const (
	BadRequest      Code = "bad_request"
	Unauthorized    Code = "unauthorized"
	Forbidden       Code = "forbidden"
	NotFound        Code = "not_found"
	Conflict        Code = "conflict"
	ValidationError Code = "validation_error"
	InternalError   Code = "internal_error"
)

type AppError struct {
	Code    Code
	Message string
	Details any
	Err     error
	Status  int
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(status int, code Code, message string, details any, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Details: details,
		Err:     err,
		Status:  status,
	}
}

func Is(err error, target Code) bool {
	var appErr *AppError
	return errors.As(err, &appErr) && appErr.Code == target
}

func NewBadRequest(message string, details any) *AppError {
	return New(http.StatusBadRequest, BadRequest, message, details, nil)
}

func NewUnauthorized(message string) *AppError {
	return New(http.StatusUnauthorized, Unauthorized, message, nil, nil)
}

func NewForbidden(message string) *AppError {
	return New(http.StatusForbidden, Forbidden, message, nil, nil)
}

func NewNotFound(message string) *AppError {
	return New(http.StatusNotFound, NotFound, message, nil, nil)
}

func NewConflict(message string, err error) *AppError {
	return New(http.StatusConflict, Conflict, message, nil, err)
}

func NewInternal(message string, err error) *AppError {
	return New(http.StatusInternalServerError, InternalError, message, nil, err)
}
