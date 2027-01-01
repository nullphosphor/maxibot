package maxibot

import (
	"context"
	"errors"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestPollCheckpoint(t *testing.T) {
	for _, fail := range []bool{false, true} {
		b := chatBot(t, chatRequest{"GET /updates?limit=2&marker=7&timeout=10&types=bot_started%2Cbot_stopped", "", `{"updates":[{"update_type":"bot_started"},{"update_type":"bot_stopped"}],"marker":9}`})
		handlerErr, saveErr := errors.New("handler"), errors.New("save")
		handled := 0
		for _, event := range []string{"bot_started", "bot_stopped"} {
			require.NoError(t, b.On(event, func(Context) error {
				handled++
				if fail && handled == 2 {
					return handlerErr
				}
				return nil
			}))
		}
		marker, timeout := int64(7), 10
		opts := PollOptions{GetUpdatesOptions: GetUpdatesOptions{Limit: 2, Marker: &marker, Timeout: &timeout, Types: []string{"bot_started", "bot_stopped"}}, SaveMarker: func(_ context.Context, m int64) error {
			require.False(t, fail)
			require.Equal(t, 2, handled)
			require.Equal(t, int64(9), m)
			return saveErr
		}}
		err := b.StartWithOptions(t.Context(), opts)
		if fail {
			require.ErrorIs(t, err, handlerErr)
		} else {
			require.ErrorIs(t, err, saveErr)
		}
		require.Equal(t, int64(7), marker)
	}
	timeout := 0
	require.Error(t, chatBot(t).StartWithOptions(t.Context(), PollOptions{GetUpdatesOptions: GetUpdatesOptions{Timeout: &timeout}}))
}

func TestLaunchLinks(t *testing.T) {
	link, err := BotLink("@my_bot", "promo_1")
	require.NoError(t, err)
	require.Equal(t, "https://max.ru/my_bot?start=promo_1", link)
	_, err = BotLink("bot", strings.Repeat("a", 129))
	require.Error(t, err)
	_, err = AppLink("../", "")
	require.Error(t, err)
	link, err = AppLink("bot", "x")
	require.NoError(t, err)
	require.Equal(t, "https://max.ru/bot?startapp=x", link)
	require.Equal(t, "https://max.ru/:share?text=a%26b+%2B", ShareLink("a&b +"))
}

func TestPhotoMapAndUploadTarget(t *testing.T) {
	b := chatBot(t, chatRequest{"POST /uploads?type=image", "", `{"url":"https://example.org/image"}`}, chatRequest{"PATCH /chats/-1", `{"icon":{"photos":{"1":{"token":"a"},"2":{"token":"b"}}}}`, `{"chat_id":-1}`})
	dest, err := b.CreateUpload(t.Context(), "image")
	require.NoError(t, err)
	require.Equal(t, "https://example.org/image", dest.URL)
	photos := Photos{"1": {Token: "a"}, "2": {Token: "b"}}
	img, err := ImagePhotos(photos)
	require.NoError(t, err)
	require.JSONEq(t, `{"photos":{"1":{"token":"a"},"2":{"token":"b"}}}`, string(img.Payload))
	reused, err := img.ReuseMedia()
	require.NoError(t, err)
	require.Equal(t, img, reused)
	_, err = b.EditChat(t.Context(), -1, ChatPatch{Icon: &ChatIcon{Photos: photos}})
	require.NoError(t, err)
	_, err = b.EditChat(t.Context(), -1, ChatPatch{Icon: &ChatIcon{Photos: photos, Token: "a"}})
	require.Error(t, err)
	_, err = ImagePhotos(Photos{"1": {}})
	require.Error(t, err)
}

func TestAttachmentReaders(t *testing.T) {
	sticker, err := Sticker("42").DecodeSticker()
	require.NoError(t, err)
	require.Equal(t, "42", sticker.Code)
	share, err := ShareToken("a").DecodeShare()
	require.NoError(t, err)
	require.Equal(t, "a", share.Token)
	kb := Keyboard(Row(MessageButton("ok")))
	rows, err := kb.DecodeKeyboard()
	require.NoError(t, err)
	require.Equal(t, "ok", rows[0][0].Text)
	_, err = kb.DecodeSticker()
	require.Error(t, err)
	_, err = Sticker("a").DecodeKeyboard()
	require.Error(t, err)
	_, err = Share("").DecodeShare()
	require.Error(t, err)
	f := Media("file", "x")
	require.NoError(t, Text("", f, kb).Validate())
	require.Error(t, Text("", f, f).Validate())
	require.Error(t, Text("", f, ImageURL("x")).Validate())
}

func TestVerifyContact(t *testing.T) {
	b := chatBot(t)
	a := Attachment{Type: "contact", Payload: []byte(`{"vcf_info":"BEGIN:VCARD\r\nEND:VCARD\r\n","hash":"96a123cbf2c597b2227f9a69fac1271376f2c5d00b953007d5e6f6987e70ff0f"}`)}
	card, err := a.DecodeContact()
	require.NoError(t, err)
	require.True(t, b.VerifyContact(card))
	card.VCFInfo += "!"
	require.False(t, b.VerifyContact(card))
	require.False(t, b.VerifyContact(nil))
}

func TestAdditionalButtons(t *testing.T) {
	k, err := NewKeyboard(Row(AppButtonByID("App", 42, "cart"), QuickLocationButton("Here")))
	require.NoError(t, err)
	rows, err := k.DecodeKeyboard()
	require.NoError(t, err)
	require.Equal(t, int64(42), rows[0][0].ContactID)
	require.True(t, *rows[0][1].Quick)
	_, err = NewKeyboard(Row(AppButtonByID("App", -1, "")))
	require.Error(t, err)
}

func TestDialogProfile(t *testing.T) {
	b := chatBot(t, chatRequest{"GET /chats/1", "", `{"chat_id":1,"dialog_with_user":{"user_id":3,"name":"Sam","avatar_url":"small","full_avatar_url":"large","description":"about"}}`})
	c, err := b.GetChat(t.Context(), 1)
	require.NoError(t, err)
	require.Equal(t, "large", *c.DialogWithUser.FullAvatarURL)
	require.Equal(t, "Sam", *c.DialogWithUser.Name)
}
