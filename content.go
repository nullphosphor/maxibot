package maxibot

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
)

// ContactPayload contains a MAX contact or vCard. Hash and MaxInfo are
// received metadata. A decoded contact is not proof of the sender's identity.
type ContactPayload struct {
	Name      string `json:"name,omitempty"`
	ContactID int64  `json:"contact_id,omitempty"`
	VCFInfo   string `json:"vcf_info,omitempty"`
	Hash      string `json:"hash,omitempty"`
	MaxInfo   *User  `json:"max_info,omitempty"`
}

// MediaPayload contains the reusable token and optional temporary download URL.
type MediaPayload struct {
	Photos  Photos `json:"photos,omitempty"`
	Token   string `json:"token,omitempty"`
	URL     string `json:"url,omitempty"`
	PhotoID *int64 `json:"photo_id,omitempty"`
}

// Contact builds a card for a registered MAX user.
func Contact(name string, userID int64) (Attachment, error) {
	if userID <= 0 {
		return Attachment{}, errors.New("maxibot: invalid contact ID")
	}
	return contactAttachment(ContactPayload{Name: name, ContactID: userID})
}

// VCard attaches an existing vCard string.
func VCard(name, vcf string) (Attachment, error) {
	if strings.TrimSpace(vcf) == "" {
		return Attachment{}, errors.New("maxibot: missing vCard")
	}
	return contactAttachment(ContactPayload{Name: name, VCFInfo: vcf})
}

func contactAttachment(contact ContactPayload) (Attachment, error) {
	data, err := json.Marshal(contact)
	if err != nil {
		return Attachment{}, err
	}
	return Attachment{Type: "contact", Payload: data}, nil
}

// Location creates an attachment with top-level coordinates, including zero.
func Location(latitude, longitude float64) (Attachment, error) {
	a := Attachment{Type: "location", Latitude: &latitude, Longitude: &longitude}
	if _, _, ok := a.Coordinates(); !ok {
		return Attachment{}, errors.New("maxibot: invalid latitude or longitude")
	}
	return a, nil
}

// Coordinates returns latitude and longitude when both are present and in range.
func (a Attachment) Coordinates() (latitude, longitude float64, ok bool) {
	if a.Type != "location" || a.Latitude == nil || a.Longitude == nil {
		return 0, 0, false
	}
	lat, lon := *a.Latitude, *a.Longitude
	if !(math.Abs(lat) <= 90 && math.Abs(lon) <= 180) {
		return 0, 0, false
	}
	return lat, lon, true
}

// DecodeContact reads a contact without modifying the original raw payload.
func (a Attachment) DecodeContact() (*ContactPayload, error) {
	if a.Type != "contact" {
		return nil, errors.New("maxibot: expected a contact")
	}
	var data *ContactPayload
	if err := json.Unmarshal(a.Payload, &data); err != nil {
		return nil, err
	}
	if data == nil {
		return nil, errors.New("maxibot: missing contact payload")
	}
	return data, nil
}

// DecodeMedia reads the payload of an image, audio, video or file.
func (a Attachment) DecodeMedia() (*MediaPayload, error) {
	switch a.Type {
	case "image", "audio", "video", "file":
	default:
		return nil, errors.New("maxibot: expected media")
	}
	var data MediaPayload
	if err := json.Unmarshal(a.Payload, &data); err != nil {
		return nil, err
	}
	if data.Token == "" && data.URL == "" && !(a.Type == "image" && data.Photos.valid()) {
		return nil, errors.New("maxibot: missing media token or URL")
	}
	return &data, nil
}

// ReuseMedia creates a fresh outbound attachment without copying download URLs.
func (a Attachment) ReuseMedia() (Attachment, error) {
	data, err := a.DecodeMedia()
	if err != nil {
		return Attachment{}, err
	}
	if a.Type == "image" && data.Photos.valid() {
		return ImagePhotos(data.Photos)
	}
	if data.Token == "" {
		return Attachment{}, errors.New("maxibot: media has no reusable token")
	}
	return Media(a.Type, data.Token), nil
}

// Attachments returns the message's attachments in order. Treat them as read-only.
func (c Context) Attachments() []Attachment {
	if msg := c.Message(); msg != nil && msg.Body != nil {
		return msg.Body.Attachments
	}
	return nil
}

// Attachment returns the first attachment matching kind.
func (c Context) Attachment(kind string) (Attachment, bool) {
	for _, a := range c.Attachments() {
		if a.Type == kind {
			return a, true
		}
	}
	return Attachment{}, false
}

// SendLocation posts coordinates to the current chat.
func (c Context) SendLocation(latitude, longitude float64) error {
	a, err := Location(latitude, longitude)
	if err != nil {
		return err
	}
	return c.SendMedia("", a)
}

// SendContact posts a registered user's contact card to the current chat.
func (c Context) SendContact(name string, userID int64) error {
	a, err := Contact(name, userID)
	if err != nil {
		return err
	}
	return c.SendMedia("", a)
}

// VideoThumbnail contains the preview returned for a video.
type VideoThumbnail struct {
	URL string `json:"url"`
}

// UploadedPhoto is one entry in a MAX upload response.
type UploadedPhoto struct {
	Token string `json:"token,omitempty"`
}

// Photos keeps the original identifiers from the upload server.
type Photos map[string]UploadedPhoto

func (p Photos) valid() bool {
	for key, v := range p {
		if key == "" || v.Token == "" {
			return false
		}
	}
	return len(p) > 0
}

// ImagePhotos attaches the full photos object returned by an upload.
func ImagePhotos(p Photos) (Attachment, error) {
	if !p.valid() {
		return Attachment{}, errors.New("maxibot: invalid photo map")
	}
	raw, err := json.Marshal(MediaPayload{Photos: p})
	return Attachment{Type: "image", Payload: raw}, err
}

// StickerPayload describes an incoming sticker.
type StickerPayload struct {
	Code string `json:"code"`
	URL  string `json:"url,omitempty"`
}

// DecodeSticker returns the sticker code and optional download URL.
func (a Attachment) DecodeSticker() (*StickerPayload, error) {
	var v StickerPayload
	if a.Type != "sticker" || json.Unmarshal(a.Payload, &v) != nil || v.Code == "" {
		return nil, errors.New("maxibot: invalid sticker")
	}
	return &v, nil
}

// SharePayload identifies the content in a link preview.
type SharePayload struct {
	URL   string `json:"url,omitempty"`
	Token string `json:"token,omitempty"`
}

// DecodeShare reads a link preview's URL or token.
func (a Attachment) DecodeShare() (*SharePayload, error) {
	var v SharePayload
	if a.Type != "share" || json.Unmarshal(a.Payload, &v) != nil || v.Token == "" && v.URL == "" {
		return nil, errors.New("maxibot: invalid share")
	}
	return &v, nil
}

// ShareToken attaches a previously generated preview.
func ShareToken(token string) Attachment { return Media("share", token) }

// DecodeKeyboard returns the rows of an inline keyboard.
func (a Attachment) DecodeKeyboard() ([][]Button, error) {
	var v struct {
		Buttons [][]Button `json:"buttons"`
	}
	if a.Type != "inline_keyboard" || json.Unmarshal(a.Payload, &v) != nil || len(v.Buttons) == 0 {
		return nil, errors.New("maxibot: invalid keyboard")
	}
	return v.Buttons, nil
}
