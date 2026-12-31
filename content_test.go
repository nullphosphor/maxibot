package maxibot

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadAttachments(t *testing.T) {
	var u Update
	require.NoError(t, json.Unmarshal([]byte(`{
 "update_type":"message_created",
 "message":{"body":{"mid":"m","text":"hello","markup":[{"type":"strong","from":0,"length":5}],
 "attachments":[
 {"type":"location","latitude":0,"longitude":-12.5},
 {"type":"contact","payload":{"vcf_info":"card","max_info":{"user_id":23},"hash":"opaque"}},
 {"type":"file","filename":"file.txt","size":4294967297,"payload":{"token":"abc","url":"https://example.org/private"}},
 {"type":"video","duration":30,"width":640,"height":480,"payload":{"token":"def"}},
 {"type":"future","payload":{"unknown":1}}
 ]}}}`), &u))
	c := (&Bot{}).NewContext(t.Context(), u)
	require.Len(t, c.Attachments(), 5)
	assert.Equal(t, 5, c.Message().Body.Markup[0].Length)
	location, ok := c.Attachment("location")
	require.True(t, ok)
	lat, lon, ok := location.Coordinates()
	require.True(t, ok)
	assert.Zero(t, lat)
	assert.Equal(t, -12.5, lon)
	card, ok := c.Attachment("contact")
	require.True(t, ok)
	contact, err := card.DecodeContact()
	require.NoError(t, err)
	assert.Equal(t, int64(23), contact.MaxInfo.UserID)
	assert.Equal(t, "card", contact.VCFInfo)
	file, ok := c.Attachment("file")
	require.True(t, ok)
	assert.Equal(t, "file.txt", file.Filename)
	assert.Equal(t, int64(4294967297), file.Size)
	out, err := file.ReuseMedia()
	require.NoError(t, err)
	data, err := json.Marshal(out)
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"file","payload":{"token":"abc"}}`, string(data))
	assert.Equal(t, 30, c.Attachments()[3].Duration)
	assert.JSONEq(t, `{"unknown":1}`, string(c.Attachments()[4].Payload))
	assert.Empty(t, (Context{}).Attachments())
}

func TestSendContactAndCoordinates(t *testing.T) {
	const send = "POST /messages?chat_id=-2"
	const result = `{"message":{"body":{"mid":"sent"}}}`
	bot := chatBot(t,
		chatRequest{send, `{"attachments":[{"type":"location","latitude":0,"longitude":0}]}`, result},
		chatRequest{send, `{"attachments":[{"type":"contact","payload":{"name":"User","contact_id":42}}]}`, result},
	)
	c := bot.NewContext(t.Context(), dialogMessage(1, -2, ""))
	require.NoError(t, c.SendLocation(0, 0))
	require.NoError(t, c.SendContact("User", 42))
	for _, pair := range [][2]float64{{91, 0}, {0, -181}, {math.NaN(), 0}, {0, math.Inf(1)}} {
		require.Error(t, c.SendLocation(pair[0], pair[1]))
	}
	require.Error(t, c.SendContact("User", 0))
	_, err := Location(-90, 180)
	require.NoError(t, err)
	v, err := VCard("A", "BEGIN:VCARD\r\nFN:A\r\nEND:VCARD")
	require.NoError(t, err)
	assert.NoError(t, Text("ok", v, Keyboard(Row(MessageButton("Hi")))).Validate())
	assert.Error(t, Text("bad", v, v).Validate())
	assert.Error(t, Text("bad", v, Media("file", "f")).Validate())
	_, err = ImageURL("https://example.org/image").ReuseMedia()
	assert.Error(t, err)
	_, err = (Attachment{Type: "contact", Payload: json.RawMessage("null")}).DecodeContact()
	assert.Error(t, err)
}

func TestContextMessageOperations(t *testing.T) {
	b := chatBot(t,
		chatRequest{"PUT /messages?message_id=m", `{"text":"edit"}`, ""},
		chatRequest{"POST /messages?user_id=7", `{"link":{"type":"forward","mid":"m"}}`, `{"message":{"body":{"mid":"new"}}}`},
		chatRequest{"DELETE /messages?message_id=m", "", ""},
		chatRequest{"PUT /messages/post/comments?comment_id=m", `{"text":"comment"}`, ""},
		chatRequest{"DELETE /messages/post/comments?comment_id=m", "", ""},
		chatRequest{"DELETE /scheduled-messages?message_id=m", "", ""},
	)
	u := dialogMessage(1, 2, "")
	u.Message.Body.MID = "m"
	c := b.NewContext(t.Context(), u)
	require.NoError(t, c.Edit(Text("edit")))
	id := int64(7)
	sent, err := c.ForwardTo(SendMessageOptions{UserID: &id})
	require.NoError(t, err)
	assert.Equal(t, "new", sent.Body.MID)
	require.NoError(t, c.Delete())
	u.UpdateType = CommentCreated
	u.PostID = "post"
	c = b.NewContext(t.Context(), u)
	require.NoError(t, c.Edit(Text("comment")))
	require.NoError(t, c.Delete())
	_, err = c.ForwardTo(SendMessageOptions{UserID: &id})
	require.Error(t, err)
	u.UpdateType = ScheduledMessageEdited
	c = b.NewContext(t.Context(), u)
	require.Error(t, c.Edit(Text("x")))
	require.NoError(t, c.Delete())
	c = b.NewContext(t.Context(), Update{UpdateType: MessageRemoved, MessageID: "deleted"})
	assert.Equal(t, "deleted", c.MessageID())
	require.Error(t, c.Delete())
}
