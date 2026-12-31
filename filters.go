package maxibot

import (
	"slices"
	"strings"
)

// Filter decides whether the matched route should run.
type Filter func(Context) bool

// Only requires every filter to pass. Rejected events do not fall through.
func Only(filters ...Filter) MiddlewareFunc {
	filters = slices.Clone(filters)
	for _, f := range filters {
		if f == nil {
			return nil
		}
	}
	return func(next HandlerFunc) HandlerFunc {
		return func(c Context) error {
			for _, f := range filters {
				if !f(c) {
					return nil
				}
			}
			return next(c)
		}
	}
}

// Private matches messages in one-to-one dialogs.
func Private(c Context) bool {
	return c.Message() != nil && c.Message().Recipient.ChatType == ChatTypeDialog
}

// HasText rejects empty or whitespace-only messages.
func HasText(c Context) bool { return strings.TrimSpace(c.Text()) != "" }

// FromUsers matches the event actor against an allowlist.
func FromUsers(ids ...int64) Filter {
	allowed := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id != 0 {
			allowed[id] = true
		}
	}
	return func(c Context) bool { return c.Sender() != nil && allowed[c.Sender().UserID] }
}

// HasAttachment matches a MAX attachment type such as image or file.
func HasAttachment(kind string) Filter {
	return func(c Context) bool {
		msg := c.Message()
		if msg == nil || msg.Body == nil {
			return false
		}
		for _, a := range msg.Body.Attachments {
			if a.Type == kind {
				return true
			}
		}
		return false
	}
}
