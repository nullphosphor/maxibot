package maxibot

import (
	"encoding/pem"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMAXClientRejectsUnknownRoots(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	for _, data := range [][]byte{nil, []byte("not PEM"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})} {
		client, err := NewMAXHTTPClient(data)
		require.Error(t, err)
		require.Nil(t, client)
	}
}

func TestMAXClientOfficialRoot(t *testing.T) {
	path := os.Getenv("MAXIBOT_TEST_CA")
	if path == "" {
		t.Skip("set MAXIBOT_TEST_CA to the official root PEM file")
	}
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	base := http.DefaultTransport.(*http.Transport)
	// Clone may lazily initialize HTTP/2 on the default transport.
	before := base.Clone().TLSClientConfig
	client, err := NewMAXHTTPClient(data)
	require.NoError(t, err)
	transport := client.Transport.(*http.Transport)
	require.NotSame(t, base, transport)
	require.Same(t, base, http.DefaultTransport)
	if before == nil {
		require.Nil(t, base.TLSClientConfig)
	} else {
		require.Same(t, before.RootCAs, base.TLSClientConfig.RootCAs)
	}
	require.NotSame(t, base.TLSClientConfig, transport.TLSClientConfig)
	require.NotNil(t, transport.TLSClientConfig.RootCAs)
	require.False(t, transport.TLSClientConfig.InsecureSkipVerify)
}
