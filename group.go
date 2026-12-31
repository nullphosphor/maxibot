package maxibot

import "slices"

// Group shares middleware across a subset of the bot's routes.
type Group struct {
	bot   *Bot
	chain []MiddlewareFunc
}

// Group runs local middleware inside global middleware. Routes share the
// bot's registry, so duplicate commands are still rejected.
func (b *Bot) Group(chain ...MiddlewareFunc) *Group {
	return &Group{b, slices.Clone(chain)}
}

func (g *Group) Handle(command string, h HandlerFunc) error { return g.bot.handle(command, h, g.chain) }
func (g *Group) On(event string, h HandlerFunc) error {
	return g.bot.register(route{"event", event}, h, g.chain...)
}
func (g *Group) OnState(name string, h HandlerFunc) error {
	return g.bot.register(route{"state", name}, h, g.chain...)
}
func (g *Group) OnCallback(payload string, h HandlerFunc) error {
	return g.bot.register(route{"callback", payload}, h, g.chain...)
}
