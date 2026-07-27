package apperror

import (
	"errors"
	"net/http"
)

type Code string

const (
	CodeValidation         Code = "validation_error"
	CodeUnauthorized       Code = "unauthorized"
	CodeForbidden          Code = "forbidden"
	CodeNotFound           Code = "not_found"
	CodeConflict           Code = "conflict"
	CodeRateLimited        Code = "rate_limited"
	CodeInternal           Code = "internal_error"
	CodeServiceUnavailable Code = "service_unavailable"
)

type Error struct {
	Code     Code
	Message  string
	Fields   map[string][]string
	Status   int
	Internal error
}

func (e *Error) Error() string {
	if e.Internal != nil {
		return e.Internal.Error()
	}
	return e.Message
}
func (e *Error) Unwrap() error { return e.Internal }

func New(code Code, message string, status int) *Error {
	return &Error{Code: code, Message: message, Status: status}
}
func Validation(fields map[string][]string) *Error {
	return &Error{
		Code: CodeValidation, Status: http.StatusUnprocessableEntity,
		Message: "The submitted information is invalid.", Fields: fields,
	}
}
func Unauthorized() *Error {
	return New(CodeUnauthorized, "Authentication is required.", http.StatusUnauthorized)
}
func Forbidden() *Error {
	return New(CodeForbidden, "You do not have permission to perform this action.", http.StatusForbidden)
}
func NotFound() *Error {
	return New(CodeNotFound, "The requested resource was not found.", http.StatusNotFound)
}
func Conflict(message string) *Error {
	if message == "" {
		message = "The request conflicts with the current resource state."
	}
	return New(CodeConflict, message, http.StatusConflict)
}
func RateLimited() *Error {
	return New(CodeRateLimited, "Too many requests. Please try again later.", http.StatusTooManyRequests)
}
func Internal(err error) *Error {
	return &Error{
		Code: CodeInternal, Status: http.StatusInternalServerError,
		Message: "An unexpected error occurred.", Internal: err,
	}
}
func ServiceUnavailable() *Error {
	return New(CodeServiceUnavailable, "The service is temporarily unavailable.", http.StatusServiceUnavailable)
}

func From(err error) *Error {
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr
	}
	return Internal(err)
}
