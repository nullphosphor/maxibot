package maxibot

import (
	"errors"
	"regexp"
	"slices"
	"strings"
)

// TextIs matches any listed text, ignoring case and outer whitespace.
func TextIs(values ...string) Filter {
	values = slices.Clone(values)
	for i := range values {
		values[i] = strings.TrimSpace(values[i])
	}
	return func(c Context) bool {
		text := strings.TrimSpace(c.Text())
		return text != "" && slices.ContainsFunc(values, func(v string) bool { return strings.EqualFold(v, text) })
	}
}

// TextPrefix matches a nonempty, case-sensitive prefix of the original text.
func TextPrefix(prefix string) Filter {
	return func(c Context) bool { return prefix != "" && strings.HasPrefix(c.Text(), prefix) }
}

// TextMatches applies a compiled regular expression to nonempty message text.
func TextMatches(re *regexp.Regexp) Filter {
	if re == nil {
		return nil
	}
	return func(c Context) bool { text := c.Text(); return text != "" && re.MatchString(text) }
}

// All requires every filter. Invalid or empty compositions return nil.
func All(filters ...Filter) Filter { return combine(true, filters) }

// Any requires at least one filter. Invalid or empty compositions return nil.
func Any(filters ...Filter) Filter { return combine(false, filters) }

func combine(all bool, filters []Filter) Filter {
	if len(filters) == 0 {
		return nil
	}
	for _, f := range filters {
		if f == nil {
			return nil
		}
	}
	filters = slices.Clone(filters)
	return func(c Context) bool {
		for _, f := range filters {
			if f(c) != all {
				return !all
			}
		}
		return all
	}
}

// Not negates a filter. A nil input remains invalid.
func Not(f Filter) Filter {
	if f == nil {
		return nil
	}
	return func(c Context) bool { return !f(c) }
}

type messageRoute struct {
	match  Filter
	handle HandlerFunc
}

// OnMessage tries filters in registration order after commands and active
// states, before the MessageCreated fallback. The first match wins.
// Filters run before route middleware and should be side-effect free.
func (b *Bot) OnMessage(f Filter, h HandlerFunc) error {
	return b.Group().OnMessage(f, h)
}

// OnMessage registers a filtered route with this group's middleware.
func (g *Group) OnMessage(f Filter, h HandlerFunc) error {
	if f == nil || h == nil {
		return errors.New("maxibot: message filter and handler are required")
	}
	wrapped, err := g.bot.wrapHandler(h, g.chain)
	if err != nil {
		return err
	}
	b := g.bot
	b.handlersMu.Lock()
	defer b.handlersMu.Unlock()
	b.messageRoutes = append(b.messageRoutes, messageRoute{f, wrapped})
	return nil
}
