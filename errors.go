package maxibot

import (
	"fmt"
	"net/http"
)

type Error struct {
	StatusCode int    `json:"-"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}

func (e *Error) Error() string {
	msg := e.Message
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	return fmt.Sprintf("maxibot: %s (%d)", msg, e.StatusCode)
}

func newError(statusCode int) *Error {
	return &Error{
		StatusCode: statusCode,
	}
}

func (e *Error) Is(target error) bool {
	t, ok := target.(*Error) //t -> targetErr
	if !ok || t == nil {
		return false
	}

	if t.StatusCode != e.StatusCode {
		return false
	}
	if t.Code != "" && t.Code != e.Code {
		return false
	}
	return true
}

var (
	ErrBadRequest      = newError(http.StatusBadRequest)
	ErrUnauthorized    = newError(http.StatusUnauthorized)
	ErrForbidden       = newError(http.StatusForbidden)
	ErrNotFound        = newError(http.StatusNotFound)
	ErrTooManyRequests = newError(http.StatusTooManyRequests)
	ErrInternal        = newError(http.StatusInternalServerError)
)
