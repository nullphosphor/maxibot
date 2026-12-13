package maxibot

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/me", r.URL.Path)
		assert.Equal(t, "test-token", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Accept"))
		assert.Empty(t, r.Header.Get("Content-Type"))

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"test-bot"}`))
	}))
	defer server.Close()

	b, err := NewBot(Settings{
		Token: "test-token",
		URL:   server.URL,
	})
	require.NoError(t, err)
	require.NotNil(t, b)

	var response struct {
		Name string `json:"name"`
	}

	err = b.request(
		context.Background(),
		http.MethodGet,
		"/me",
		nil,
		nil,
		&response,
	)

	require.NoError(t, err)
	require.Equal(t, "test-bot", response.Name)
}

func TestRequestPost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/messages", r.URL.Path)
		assert.Equal(t, "test-token", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "application/json", r.Header.Get("Accept"))
		assert.Equal(t, "123", r.URL.Query().Get("chat_id"))

		data, err := io.ReadAll(r.Body)
		if assert.NoError(t, err) {
			assert.JSONEq(t, `{"text":"Hello, MAX!"}`, string(data))
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer server.Close()

	b, err := NewBot(Settings{
		Token: "test-token",
		URL:   server.URL,
	})
	require.NoError(t, err)

	query := url.Values{}
	query.Set("chat_id", "123")

	body := struct {
		Text string `json:"text"`
	}{
		Text: "Hello, MAX!",
	}

	var response struct {
		Success bool `json:"success"`
	}

	err = b.request(
		context.Background(),
		http.MethodPost,
		"/messages",
		query,
		body,
		&response,
	)

	require.NoError(t, err)
	require.True(t, response.Success)
}

func TestRequestHTTPError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantErr    error
	}{
		{"bad request", http.StatusBadRequest, ErrBadRequest},
		{"unauthorized", http.StatusUnauthorized, ErrUnauthorized},
		{"forbidden", http.StatusForbidden, ErrForbidden},
		{"not found", http.StatusNotFound, ErrNotFound},
		{"too many requests", http.StatusTooManyRequests, ErrTooManyRequests},
		{"internal error", http.StatusInternalServerError, ErrInternal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(`{"code":"test.error","message":"Test error"}`))
			}))
			defer server.Close()

			b, err := NewBot(Settings{
				Token: "test-token",
				URL:   server.URL,
			})
			require.NoError(t, err)

			err = b.request(
				context.Background(),
				http.MethodGet,
				"/me",
				nil,
				nil,
				nil,
			)

			require.ErrorIs(t, err, tt.wantErr)

			var apiErr *Error
			require.ErrorAs(t, err, &apiErr)
			require.Equal(t, tt.statusCode, apiErr.StatusCode)
			require.Equal(t, "test.error", apiErr.Code)
			require.Equal(t, "Test error", apiErr.Message)
		})
	}
}

func TestRequestInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`invalid json`))
	}))
	defer server.Close()

	b, err := NewBot(Settings{
		Token: "test-token",
		URL:   server.URL,
	})
	require.NoError(t, err)

	var response struct {
		Name string `json:"name"`
	}

	err = b.request(
		context.Background(),
		http.MethodGet,
		"/me",
		nil,
		nil,
		&response,
	)

	require.Error(t, err)
	require.ErrorContains(t, err, "decode response")
}

func TestRequestInvalidErrorJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	b, err := NewBot(Settings{
		Token: "test-token",
		URL:   server.URL,
	})
	require.NoError(t, err)

	err = b.request(
		context.Background(),
		http.MethodGet,
		"/me",
		nil,
		nil,
		nil,
	)

	require.ErrorIs(t, err, ErrInternal)

	var apiErr *Error
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, http.StatusInternalServerError, apiErr.StatusCode)
}

func TestRequestCanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	b, err := NewBot(Settings{
		Token: "test-token",
		URL:   server.URL,
	})
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = b.request(
		ctx,
		http.MethodGet,
		"/me",
		nil,
		nil,
		nil,
	)

	require.ErrorIs(t, err, context.Canceled)
}

func TestRequestNilResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer server.Close()

	b, err := NewBot(Settings{
		Token: "test-token",
		URL:   server.URL,
	})
	require.NoError(t, err)

	err = b.request(
		context.Background(),
		http.MethodGet,
		"/me",
		nil,
		nil,
		nil,
	)

	require.NoError(t, err)
}
