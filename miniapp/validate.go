// Package miniapp authenticates MAX WebAppData on the server.
package miniapp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	ErrInvalid = errors.New("miniapp: invalid launch data")
	ErrExpired = errors.New("miniapp: launch data outside allowed time window")
)

// Validate checks the signature and auth_date of the original initData query
// string. Pass a positive maxAge. The result includes all signed fields, with
// JSON values such as user still encoded as strings. This does not prevent
// replay within maxAge. Keep the bot token on the server.
func Validate(initData, botToken string, maxAge time.Duration) (url.Values, error) {
	return validate(initData, botToken, maxAge, time.Now())
}

func validate(raw, token string, age time.Duration, now time.Time) (url.Values, error) {
	if token == "" || age <= 0 {
		return nil, ErrInvalid
	}
	fields, err := url.ParseQuery(raw)
	if err != nil {
		return nil, ErrInvalid
	}
	keys := make([]string, 0, len(fields))
	for k, v := range fields {
		if len(v) != 1 || k == "" || strings.ContainsAny(k, "=\r\n") || strings.ContainsAny(v[0], "\r\n") {
			return nil, ErrInvalid
		}
		if k != "hash" {
			keys = append(keys, k)
		}
	}
	sig, err := hex.DecodeString(fields.Get("hash"))
	if err != nil || len(sig) != sha256.Size {
		return nil, ErrInvalid
	}
	fields.Del("hash")
	sort.Strings(keys)
	for i, k := range keys {
		keys[i] = k + "=" + fields.Get(k)
	}
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	secret.Write([]byte(token))
	mac := hmac.New(sha256.New, secret.Sum(nil))
	mac.Write([]byte(strings.Join(keys, "\n")))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return nil, ErrInvalid
	}
	ts, err := strconv.ParseInt(fields.Get("auth_date"), 10, 64)
	if err != nil || ts <= 0 {
		return nil, ErrInvalid
	}
	if ts > now.Unix() || ts < now.Add(-age).Unix() {
		return nil, ErrExpired
	}
	return fields, nil
}
