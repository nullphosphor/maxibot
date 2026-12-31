package maxibot

import "net/http"

// Settings configures the bot. Set URL only for a trusted MAX API endpoint.
// Client is optional. The default HTTP timeout is one minute.
type Settings struct {
	Token  string
	Client *http.Client
	URL    string
}
