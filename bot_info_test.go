package maxibot

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetMeSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Equal(t, "/me", r.URL.Path)
			assert.Equal(t, "test-token", r.Header.Get("Authorization"))

			w.Header().Set("Content-Type", "application/json")

			fmt.Fprint(w, `{
				"user_id": 123456789,
				"first_name": "Test Bot",
				"last_name": null,
				"username": "test_bot",
				"is_bot": true,
				"last_activity_time": 1797142077715,
				"description": "Test description",
				"avatar_url": null,
				"full_avatar_url": null,
				"commands": [
					{
						"name": "start",
						"description": "Start the bot"
					}
				]
			}`)
		},
	))
	defer server.Close()

	bot, err := NewBot(Settings{
		Token: "test-token",
		URL:   server.URL,
	})
	require.NoError(t, err)

	info, err := bot.GetMe(context.Background())

	require.NoError(t, err)
	require.NotNil(t, info)

	assert.Equal(t, int64(123456789), info.UserID)
	assert.Equal(t, "Test Bot", info.FirstName)
	assert.True(t, info.IsBot)
	assert.Nil(t, info.LastName)
	assert.Nil(t, info.AvatarURL)
	assert.Nil(t, info.FullAvatarURL)

	require.NotNil(t, info.Username)
	assert.Equal(t, "test_bot", *info.Username)

	require.NotNil(t, info.Description)
	assert.Equal(t, "Test description", *info.Description)

	require.NotNil(t, info.LastActivityTime)
	assert.Equal(t, int64(1797142077715), *info.LastActivityTime)

	require.Len(t, info.Commands, 1)
	assert.Equal(t, "start", info.Commands[0].Name)

	require.NotNil(t, info.Commands[0].Description)
	assert.Equal(t, "Start the bot", *info.Commands[0].Description)
}

func TestGetMeUnauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)

			fmt.Fprint(w, `{
				"code": "verify.token",
				"message": "Invalid access token"
			}`)
		},
	))
	defer server.Close()

	bot, err := NewBot(Settings{
		Token: "invalid-token",
		URL:   server.URL,
	})
	require.NoError(t, err)

	info, err := bot.GetMe(context.Background())

	require.ErrorIs(t, err, ErrUnauthorized)
	assert.Nil(t, info)

	var apiErr *Error
	require.ErrorAs(t, err, &apiErr)

	assert.Equal(t, http.StatusUnauthorized, apiErr.StatusCode)
	assert.Equal(t, "verify.token", apiErr.Code)
}

func TestGetMeInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `invalid json`)
		},
	))
	defer server.Close()

	bot, err := NewBot(Settings{
		Token: "test-token",
		URL:   server.URL,
	})
	require.NoError(t, err)

	info, err := bot.GetMe(context.Background())

	require.Error(t, err)
	assert.Nil(t, info)
}
