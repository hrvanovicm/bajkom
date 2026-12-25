package shared

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

type ErrorCode string

const (
	CodeNotFound               ErrorCode = "not_found"
	CodeValidation             ErrorCode = "validation"
	CodeMalformedRequest       ErrorCode = "malformed_request"
	CodeConflict               ErrorCode = "conflict"
	CodeConcurrentModification ErrorCode = "concurrent_modification"
	CodeInternal               ErrorCode = "internal"
	CodeSearchInvalid          ErrorCode = "search_invalid"
	CodeUnauthorized           ErrorCode = "unauthorized"
	CodeForbidden              ErrorCode = "forbidden"
	CodeMissingContext         ErrorCode = "missing_context"
	CodeTooManyRequests        ErrorCode = "too_many_requests"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type APIError struct {
	Code          ErrorCode    `json:"code"`
	Message       string       `json:"message"`
	FieldErrors   []FieldError `json:"fieldErrors,omitempty"`
	CorrelationID string       `json:"correlationId"`
	Timestamp     time.Time    `json:"timestamp"`
	Status        int          `json:"-"`
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func (e *APIError) WithCorrelationID(id string) *APIError {
	clone := *e
	clone.CorrelationID = id
	return &clone
}

func (e *APIError) WithFieldErrors(fields []FieldError) *APIError {
	clone := *e
	clone.FieldErrors = fields
	return &clone
}

func (e *APIError) WithMessage(message string) *APIError {
	clone := *e
	clone.Message = message
	return &clone
}

func (e *APIError) HTTPStatus() int {
	if e == nil {
		return http.StatusInternalServerError
	}
	return e.Status
}

func newAPIError(status int, code ErrorCode, message string) *APIError {
	return &APIError{
		Code:      code,
		Message:   message,
		Status:    status,
		Timestamp: time.Now().UTC(),
	}
}

func NotFound(message string) error {
	return newAPIError(http.StatusNotFound, CodeNotFound, message)
}

func Validation(message string) error {
	return newAPIError(http.StatusUnprocessableEntity, CodeValidation, message)
}

func ValidationFailed(message string, fields []FieldError) error {
	return newAPIError(http.StatusUnprocessableEntity, CodeValidation, message).WithFieldErrors(fields)
}

func MalformedRequest(message string) error {
	return newAPIError(http.StatusBadRequest, CodeMalformedRequest, message)
}

func Conflict(message string) error {
	return newAPIError(http.StatusConflict, CodeConflict, message)
}

func ConcurrentModification(message string) error {
	return newAPIError(http.StatusConflict, CodeConcurrentModification, message)
}

func Internal(message string) error {
	return newAPIError(http.StatusInternalServerError, CodeInternal, message)
}

func SearchInvalid(message string) error {
	return newAPIError(http.StatusBadRequest, CodeSearchInvalid, message)
}

func Unauthorized(message string) error {
	return newAPIError(http.StatusUnauthorized, CodeUnauthorized, message)
}

func Forbidden(message string) error {
	return newAPIError(http.StatusForbidden, CodeForbidden, message)
}

func TooManyRequests(message string) error {
	return newAPIError(http.StatusTooManyRequests, CodeTooManyRequests, message)
}

func ErrMissingContext() error {
	return newAPIError(http.StatusInternalServerError, CodeMissingContext, "application context is missing from the request")
}

func AsAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

func WrapAPIError(status int, code ErrorCode, err error) *APIError {
	message := ""
	if err != nil {
		message = err.Error()
	}
	return newAPIError(status, code, message)
}

func Errorf(status int, code ErrorCode, format string, args ...any) error {
	return newAPIError(status, code, fmt.Sprintf(format, args...))
}
