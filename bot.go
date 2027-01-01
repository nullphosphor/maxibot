package maxibot

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const defaultURL = "https://platform-api2.max.ru"

// Bot represents a MAX bot instance.
type Bot struct {
	retry            atomic.Pointer[RetryPolicy]
	requestLimit     atomic.Pointer[requestGate]
	pre              []MiddlewareFunc
	hooks            atomic.Pointer[dispatchHooks]
	store            StateStore
	storeOnce        sync.Once
	dialogs          dialogLocks
	hasStates        bool
	handlersMu       sync.RWMutex
	handlers         map[route]HandlerFunc
	messageRoutes    []messageRoute
	callbackPrefixes []string
	middleware       []MiddlewareFunc
	token            string
	client           *http.Client
	url              string
}

// NewBot creates a new Bot with the provided settings.
func NewBot(pref Settings) (*Bot, error) {
	pref.Token = strings.TrimSpace(pref.Token)
	if pref.Token == "" {
		return nil, ErrMissingToken
	}

	client := pref.Client
	if client == nil {
		client = &http.Client{Timeout: time.Minute}
	}

	if pref.URL == "" {
		pref.URL = defaultURL
	}

	parsed, err := url.Parse(pref.URL)
	if err != nil {
		return nil, fmt.Errorf("maxibot: parse url: %w", err)
	}

	host := parsed.Hostname()
	if host == "" {
		return nil, errors.New("maxibot: host is empty")
	}

	isLocal := host == "localhost" || host == "127.0.0.1" || host == "::1"

	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && isLocal) {
		return nil, errors.New("maxibot: URL must use HTTPS or local HTTP")
	}
	bot := &Bot{
		store:  pref.Store,
		token:  pref.Token,
		client: client,
		url:    pref.URL,
	}

	return bot, nil
}
