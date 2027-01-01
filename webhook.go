package maxibot

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
)

var validSecret = regexp.MustCompile(`^[a-zA-Z0-9_-]{5,256}$`)

var errSecret = errors.New("maxibot: webhook secret must contain 5–256 letters, digits, underscores or hyphens")

// Webhook returns an authenticated HTTP handler. MAX may redeliver failed
// events, so application handlers should make side effects idempotent.
func (b *Bot) Webhook(secret string) (http.Handler, error) {
	if !validSecret.MatchString(secret) {
		return nil, errSecret
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		values := r.Header.Values("X-Max-Bot-Api-Secret")
		if len(values) != 1 || subtle.ConstantTimeCompare([]byte(secret), []byte(values[0])) != 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			var size *http.MaxBytesError
			if errors.As(err, &size) {
				w.WriteHeader(http.StatusRequestEntityTooLarge)
			} else {
				w.WriteHeader(http.StatusBadRequest)
			}
			return
		}
		var update Update
		if json.Unmarshal(data, &update) != nil || update.UpdateType == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := b.Dispatch(r.Context(), update); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}), nil
}

// Subscription describes a registered webhook.
type Subscription struct {
	URL         string   `json:"url"`
	Time        int64    `json:"time"`
	UpdateTypes []string `json:"update_types"`
	Version     string   `json:"version"`
}

// Subscribe registers a public HTTPS endpoint with MAX.
func (b *Bot) Subscribe(ctx context.Context, endpoint, secret string, events ...string) error {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return errors.New("maxibot: expected HTTPS webhook URL")
	}
	if !validSecret.MatchString(secret) {
		return errSecret
	}
	body := struct {
		URL    string   `json:"url"`
		Secret string   `json:"secret"`
		Types  []string `json:"update_types,omitempty"`
	}{endpoint, secret, events}
	return b.action(ctx, http.MethodPost, "/subscriptions", nil, body)
}

// Unsubscribe removes the webhook registered for endpoint.
func (b *Bot) Unsubscribe(ctx context.Context, endpoint string) error {
	if endpoint == "" {
		return errors.New("maxibot: missing webhook URL")
	}
	return b.action(ctx, http.MethodDelete, "/subscriptions", url.Values{"url": {endpoint}}, nil)
}

// GetSubscriptions lists the current webhook subscriptions.
func (b *Bot) GetSubscriptions(ctx context.Context) ([]Subscription, error) {
	var result struct {
		Subscriptions []Subscription `json:"subscriptions"`
	}
	err := b.request(ctx, http.MethodGet, "/subscriptions", nil, nil, &result)
	return result.Subscriptions, err
}
