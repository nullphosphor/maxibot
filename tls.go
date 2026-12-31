package maxibot

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"net/http"
	"time"
)

// Russian Trusted Root CA, issued March 2022. Compare the DER certificate,
// not the PEM formatting. Never import additional certificates from the file.
const maxRootSHA256 = "d26d2d0231b7c39f92cc738512ba54103519e4405d68b5bd703e9788ca8ecf31"

// NewMAXHTTPClient adds the verified Russian Trusted Root CA to a dedicated
// client for MAX. Pass the official root certificate in PEM form. The client
// retains system roots, proxy settings and normal hostname verification.
// It does not modify the system trust store or http.DefaultTransport.
func NewMAXHTTPClient(rootPEM []byte) (*http.Client, error) {
	block, _ := pem.Decode(rootPEM)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("maxibot: expected a PEM certificate")
	}
	digest := sha256.Sum256(block.Bytes)
	if hex.EncodeToString(digest[:]) != maxRootSHA256 {
		return nil, errors.New("maxibot: unrecognized Russian Trusted Root CA fingerprint")
	}
	root, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		return nil, err
	}
	roots.AddCert(root)
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, errors.New("maxibot: custom default transport, configure Settings.Client directly")
	}
	transport := base.Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	return &http.Client{Transport: transport, Timeout: time.Minute}, nil
}
