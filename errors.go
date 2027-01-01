package maxibot

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Error represents a MAX API or HTTP gateway error.
type Error struct {
	RetryAfter      time.Duration `json:"-"` // Minimum wait suggested by the server.
	UpstreamFailure bool          `json:"-"` // Gateway reported a failure before upstream headers.
	StatusCode      int           `json:"-"`
	Code            string        `json:"code"`
	Message         string        `json:"message"`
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
	if target == ErrUpstreamConnection {
		return e.UpstreamFailure
	}
	t, ok := target.(*Error)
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
	// ErrMissingToken means no nonblank token was configured.
	ErrMissingToken       = errors.New("maxibot: bot token is required")
	ErrBadRequest         = newError(http.StatusBadRequest)
	ErrUnauthorized       = newError(http.StatusUnauthorized)
	ErrForbidden          = newError(http.StatusForbidden)
	ErrNotFound           = newError(http.StatusNotFound)
	ErrTooManyRequests    = newError(http.StatusTooManyRequests)
	ErrServiceUnavailable = newError(http.StatusServiceUnavailable)
	ErrUpstreamConnection = errors.New("maxibot: gateway could not connect to upstream")
	ErrInternal           = newError(http.StatusInternalServerError)
)

// Only recognize a known gateway signature. Do not echo arbitrary proxy
// pages, request details or stack traces in application logs.
func responseError(resp *http.Response) *Error {
	failure := newError(resp.StatusCode)
	failure.RetryAfter = parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())
	const maxBody = 64 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || len(data) > maxBody {
		return failure
	}
	if resp.StatusCode == http.StatusServiceUnavailable && bytes.HasPrefix(bytes.TrimSpace(data), []byte("upstream connect error or disconnect/reset before headers")) {
		failure.UpstreamFailure = true
		failure.Message = "gateway failed to receive upstream response headers"
		return failure
	}
	var details struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if json.Unmarshal(data, &details) == nil {
		failure.Code = details.Code
		failure.Message = details.Message
	}
	return failure
}

func parseRetryAfter(value string, now time.Time) time.Duration {
	value = strings.TrimSpace(value)
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if when, err := http.ParseTime(value); err == nil && when.After(now) {
		return when.Sub(now)
	}
	return 0
}
