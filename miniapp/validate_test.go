package miniapp

import (
	"strings"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	// Independent fixture with unsorted keys and an encoded literal plus.
	const raw = "user=%7B%22id%22%3A42%7D&auth_date=1700000000&start_param=a%2Bb+c&hash=b30400a0faf6312a2e35f369e4bd6497019c1fe9c544772400e144ddcb205bbc"
	now := time.Unix(1700000010, 0)
	v, err := validate(raw, "test", time.Minute, now)
	if err != nil || v.Get("start_param") != "a+b c" || v.Has("hash") || v.Get("user") != `{"id":42}` {
		t.Fatal(v, err)
	}
	for _, bad := range []string{raw + "&hash=bad", raw + "&%75ser=foo", strings.Replace(raw, "42", "43", 1), raw + "&x=%", raw + "&x=%0A", "hash=zz", ""} {
		if got, err := validate(bad, "test", time.Minute, now); err != ErrInvalid || got != nil {
			t.Fatal("accepted invalid data")
		}
	}
	for _, delta := range []time.Duration{-time.Minute, time.Minute} {
		if _, err := validate(raw, "test", time.Minute, now.Add(delta)); err != ErrExpired {
			t.Fatal(err)
		}
	}
	if _, err := Validate(raw, "wrong", time.Minute); err != ErrInvalid {
		t.Fatal(err)
	}
}
