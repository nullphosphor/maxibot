package maxibot

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

var linkName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// BotLink creates a bot launch link with up to 128 payload characters.
func BotLink(username, payload string) (string, error) {
	return launchLink(username, "start", payload, 128)
}

// AppLink opens the bot's mini app with an optional launch parameter.
func AppLink(username, payload string) (string, error) {
	return launchLink(username, "startapp", payload, 512)
}

func launchLink(name, key, payload string, limit int) (string, error) {
	name = strings.TrimPrefix(name, "@")
	if !linkName.MatchString(name) || !utf8.ValidString(payload) || utf8.RuneCountInString(payload) > limit {
		return "", errors.New("maxibot: invalid bot name or launch parameter")
	}
	return "https://max.ru/" + name + "?" + key + "=" + url.QueryEscape(payload), nil
}

// ShareLink opens MAX's chat picker with prefilled text.
func ShareLink(text string) string { return "https://max.ru/:share?text=" + url.QueryEscape(text) }
