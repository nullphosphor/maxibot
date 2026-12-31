package maxibot

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStart(t *testing.T) {
	failure := errors.New("handler failed")
	for _, tc := range []struct {
		name             string
		cancel           bool
		handlerErr, want error
	}{
		{"cancel", true, nil, nil},
		{"cancel during handler", true, context.Canceled, nil},
		{"handler failure", false, failure, failure},
		{"independent cancellation", false, context.Canceled, context.Canceled},
		{"failure during shutdown", true, failure, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			polls := 0
			bot := pollingBot(t, func(r *http.Request) (*http.Response, error) {
				polls++
				require.Equal(t, 1, polls)
				return pollResponse(200, `{"updates":[
 {"update_type":"message_created","message":{"sender":{"user_id":1},"body":{"text":"/ping one"}}},
 {"update_type":"message_created","message":{"sender":{"user_id":1},"body":{"text":"/ping two"}}},
 {"update_type":"message_created","message":{"sender":{"user_id":1},"body":{"text":"/ping three"}}}
 ]}`)
			})
			var seen []string
			require.NoError(t, bot.Handle("/ping", func(c Context) error {
				seen = append(seen, c.Text())
				if len(seen) == 2 {
					if tc.cancel {
						cancel()
						assert.ErrorIs(t, c.Context().Err(), context.Canceled)
					}
					return tc.handlerErr
				}
				return nil
			}))
			assert.ErrorIs(t, bot.Start(ctx), tc.want)
			assert.Equal(t, []string{"/ping one", "/ping two"}, seen)
		})
	}
}

func TestStartPollingError(t *testing.T) {
	bot := pollingBot(t, func(*http.Request) (*http.Response, error) {
		return pollResponse(401, `{}`)
	})
	assert.ErrorIs(t, bot.Start(t.Context()), ErrUnauthorized)
}
