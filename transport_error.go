package maxibot

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"syscall"
)

// TransportError means an API request failed before an HTTP response was
// available. Error omits the URL and query parameters. Use errors.As to
// inspect the original network or certificate error.
type TransportError struct {
	Method string
	cause  error
}

// Unwrap preserves matching via errors.Is and errors.As.
func (e *TransportError) Unwrap() error { return e.cause }

func (e *TransportError) Error() string {
	var unknown x509.UnknownAuthorityError
	var hostname x509.HostnameError
	var cert *tls.CertificateVerificationError
	var dns *net.DNSError
	var network net.Error
	var reason string
	switch {
	case errors.Is(e.cause, context.Canceled):
		reason = "request canceled"
	case errors.As(e.cause, &unknown):
		reason = "untrusted TLS issuer; check the certificate chain or use MAX_USE_BUNDLED_CA=1 with NewFromEnv"
	case errors.As(e.cause, &hostname):
		reason = "TLS hostname mismatch"
	case errors.As(e.cause, &cert):
		reason = "TLS certificate validation failed"
	case errors.As(e.cause, &dns):
		reason = "DNS lookup failed"
	case errors.Is(e.cause, syscall.ECONNREFUSED):
		reason = "connection refused"
	case errors.Is(e.cause, syscall.ECONNRESET):
		reason = "connection reset"
	case errors.As(e.cause, &network) && network.Timeout():
		reason = "request timed out"
	case errors.Is(e.cause, io.EOF):
		reason = "connection closed without a response"
	default:
		reason = "transport failure"
	}
	return fmt.Sprintf("maxibot: %s: %s", e.Method, reason)
}
