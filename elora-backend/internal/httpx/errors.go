package httpx

import (
	"errors"
	"net/http"
)

// Error is an API error with an HTTP status, a stable code, and optional
// field-level validation messages.
type Error struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func NewError(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func Validation(fields map[string]string) *Error {
	if len(fields) == 0 {
		fields = map[string]string{"request": "Invalid request."}
	}
	return &Error{
		Status:  http.StatusBadRequest,
		Code:    "VALIDATION_ERROR",
		Message: "Invalid request.",
		Fields:  fields,
	}
}

func Field(field, message string) *Error {
	return Validation(map[string]string{field: message})
}

func Unauthorized(message string) *Error {
	if message == "" {
		message = "Authentication required."
	}
	return NewError(http.StatusUnauthorized, "UNAUTHORIZED", message)
}

func Forbidden(message string) *Error {
	if message == "" {
		message = "Access denied."
	}
	return NewError(http.StatusForbidden, "FORBIDDEN", message)
}

func NotFound(resource string) *Error {
	if resource == "" {
		resource = "Resource"
	}
	return NewError(http.StatusNotFound, "NOT_FOUND", resource+" not found.")
}

func Conflict(message string) *Error {
	if message == "" {
		message = "Resource already exists."
	}
	return NewError(http.StatusConflict, "CONFLICT", message)
}

func TooLarge(message string) *Error {
	if message == "" {
		message = "Payload too large."
	}
	return NewError(http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", message)
}

func UnsupportedMedia(message string) *Error {
	if message == "" {
		message = "Unsupported media type."
	}
	return NewError(http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", message)
}

func RateLimited() *Error {
	return NewError(http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests. Try again later.")
}

func Internal() *Error {
	return NewError(http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error.")
}

// As returns err as an *Error, falling back to a generic internal error.
func As(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return Internal()
}
