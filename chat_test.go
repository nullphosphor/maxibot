package maxibot

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type chatRequest struct {
	path, body, result string
}

// chatBot checks each request in order, including calls with no JSON body.
func chatBot(t *testing.T, requests ...chatRequest) *Bot {
	t.Helper()
	t.Cleanup(func() { assert.Empty(t, requests, "expected more API calls") })
	return pollingBot(t, func(r *http.Request) (*http.Response, error) {
		require.NotEmpty(t, requests, "unexpected request %s", r.URL)
		req := requests[0]
		requests = requests[1:]
		assert.Equal(t, req.path, r.Method+" "+r.URL.RequestURI())
		if req.body != "" {
			require.NotNil(t, r.Body)
			data, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			assert.JSONEq(t, req.body, string(data))
		} else {
			assert.Nil(t, r.Body)
		}
		if req.result == "" {
			req.result = `{"success":true}`
		}
		return pollResponse(200, req.result)
	})
}

func TestChatLifecycle(t *testing.T) {
	const chat = `{"chat_id":-45,"title":"Go","type":"chat","participants_count":5,"owner_id":9007199254740993}`
	b := chatBot(t,
		chatRequest{"GET /chats/-45", "", chat},
		chatRequest{"PATCH /chats/-45", `{"description":"","notify":false}`, chat},
		chatRequest{"POST /chats/-45/actions", `{"action":"typing_on"}`, ""},
		chatRequest{"PUT /chats/-45/pin", `{"message_id":"mid.1","notify":false}`, ""},
		chatRequest{"GET /chats/-45/pin", "", `{"message":{"body":{"mid":"mid.1"}}}`},
		chatRequest{"DELETE /chats/-45/pin", "", ""},
		chatRequest{"GET /chats/-45/pin", "", `{"message":null}`},
	)
	ctx := t.Context()
	u := dialogMessage(1, -45, "test")
	u.Message.Recipient.ChatType = ChatTypeChat
	u.Message.Body.MID = "mid.1"
	c := b.NewContext(ctx, u)
	meta, err := c.Chat()
	require.NoError(t, err)
	require.NotNil(t, meta.OwnerID)
	assert.Equal(t, int64(9007199254740993), *meta.OwnerID)
	assert.Equal(t, 5, meta.ParticipantsCount)
	empty, notify := "", false
	_, err = b.EditChat(ctx, -45, ChatPatch{Description: &empty, Notify: &notify})
	require.NoError(t, err)
	require.NoError(t, c.Typing())
	require.NoError(t, c.Pin(false))
	msg, err := b.GetPinnedMessage(ctx, -45)
	require.NoError(t, err)
	require.Equal(t, "mid.1", msg.Body.MID)
	require.NoError(t, c.Unpin())
	msg, err = b.GetPinnedMessage(ctx, -45)
	assert.NoError(t, err)
	assert.Nil(t, msg)
}

func TestChatMembers(t *testing.T) {
	b := chatBot(t,
		chatRequest{"GET /chats/-3/members?count=100&marker=0", "", `{"members":[],"marker":9007199254740993}`},
		chatRequest{"GET /chats/-3/members?marker=9007199254740993", "", `{"members":[],"marker":null}`},
		chatRequest{"GET /chats/-3/members?user_ids=11%2C22", "", `{"members":[{"user_id":11}]}`},
		chatRequest{"GET /chats/-3/members?user_ids=22", "", `{"members":[{"user_id":22,"is_admin":true}]}`},
		chatRequest{"GET /chats/-3/members?user_ids=33", "", `{"members":[{"user_id":44}]}`},
		chatRequest{"GET /chats/-3/members/me", "", `{"user_id":1,"is_bot":true,"permissions":["pin_message"]}`},
		chatRequest{"GET /chats/-3/members/admins", "", `{"members":[{"user_id":22,"is_owner":true}]}`},
		chatRequest{"POST /chats/-3/members", `{"user_ids":[11,22]}`, ""},
		chatRequest{"POST /chats/-3/members/admins", `{"admins":[{"user_id":11,"permissions":["pin_message"]}]}`, ""},
		chatRequest{"DELETE /chats/-3/members/admins/11", "", ""},
		chatRequest{"DELETE /chats/-3/members?block=false&user_id=11", "", ""},
		chatRequest{"DELETE /chats/-3/members?block=true&user_id=22", "", ""},
		chatRequest{"DELETE /chats/-3/members/me", "", ""},
	)
	ctx := t.Context()
	zero := int64(0)
	page, err := b.GetMembers(ctx, -3, MembersOptions{Count: 100, Marker: &zero})
	require.NoError(t, err)
	next, err := b.GetMembers(ctx, -3, MembersOptions{Marker: page.Marker})
	require.NoError(t, err)
	assert.Nil(t, next.Marker)
	_, err = b.GetMembers(ctx, -3, MembersOptions{UserIDs: []int64{11, 22}})
	require.NoError(t, err)
	id := int64(-3)
	c := b.NewContext(ctx, Update{ChatID: &id, Callback: &Callback{User: User{UserID: 22}}})
	actor, err := c.SenderMember()
	require.NoError(t, err)
	assert.True(t, actor.IsAdmin)
	_, err = b.GetMember(ctx, -3, 33)
	assert.ErrorIs(t, err, ErrMemberNotFound)
	self, err := b.GetMembership(ctx, -3)
	require.NoError(t, err)
	assert.Contains(t, self.Permissions, "pin_message")
	admins, err := b.GetAdmins(ctx, -3)
	require.NoError(t, err)
	require.Len(t, admins, 1)
	assert.True(t, admins[0].IsOwner)
	require.NoError(t, b.AddMembers(ctx, -3, 11, 22))
	require.NoError(t, b.SetAdmins(ctx, -3, ChatAdmin{UserID: 11, Permissions: []string{"pin_message"}}))
	require.NoError(t, b.RevokeAdmin(ctx, -3, 11))
	require.NoError(t, b.RemoveMember(ctx, -3, 11, false))
	require.NoError(t, b.RemoveMember(ctx, -3, 22, true))
	require.NoError(t, b.LeaveChat(ctx, -3))
}

func TestInvalidChatRequests(t *testing.T) {
	b := chatBot(t)
	ctx := t.Context()
	long := strings.Repeat("я", 201)
	for _, p := range []ChatPatch{{}, {Title: &long}, {Icon: &ChatIcon{Token: "a", URL: "b"}}} {
		_, err := b.EditChat(ctx, -1, p)
		assert.Error(t, err)
	}
	for _, opts := range []MembersOptions{{Count: 101}, {UserIDs: []int64{}}, {Count: 1, UserIDs: []int64{1}}, {UserIDs: []int64{-1}}} {
		_, err := b.GetMembers(ctx, -1, opts)
		assert.Error(t, err)
	}
	assert.Error(t, b.AddMembers(ctx, -1, make([]int64, 101)...))
	assert.Error(t, b.RemoveMember(ctx, -1, 0, false))
	assert.Error(t, b.SetAdmins(ctx, -1, ChatAdmin{UserID: 1}))
	assert.Error(t, b.RevokeAdmin(ctx, -1, 0))
	assert.Error(t, b.PinMessage(ctx, -1, "", false))
	assert.Error(t, b.SendChatAction(ctx, -1, "unknown"))
	c := b.NewContext(ctx, Update{})
	assert.ErrorIs(t, c.Typing(), ErrNoChatID)
	assert.ErrorIs(t, c.Pin(false), ErrNoChatID)
	assert.ErrorIs(t, c.Unpin(), ErrNoChatID)
}

func TestChatErrors(t *testing.T) {
	b := chatBot(t, chatRequest{"DELETE /chats/-1/members/me", "", `{"success":"false","code":"denied"}`})
	var apiErr *Error
	require.ErrorAs(t, b.LeaveChat(t.Context(), -1), &apiErr)
	assert.Equal(t, "denied", apiErr.Code)
	b = pollingBot(t, func(r *http.Request) (*http.Response, error) {
		return pollResponse(403, `{"message":"denied"}`)
	})
	_, err := b.GetChat(t.Context(), -1)
	assert.ErrorIs(t, err, ErrForbidden)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	b, err = NewBot(Settings{Token: "test", URL: "http://localhost"})
	require.NoError(t, err)
	_, err = b.GetMembers(ctx, -1, MembersOptions{})
	assert.ErrorIs(t, err, context.Canceled)
}
