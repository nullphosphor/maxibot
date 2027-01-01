package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	maxi "github.com/nullphosphor/maxibot"
	"github.com/nullphosphor/maxibot/redisstore"
	"github.com/redis/go-redis/v9"
)

func configureRedis(settings *maxi.Settings, raw, prefix string) (*redis.Client, error) {
	opts, err := redis.ParseURL(raw)
	if err != nil || prefix == "" {
		return nil, errors.New("проверьте MAX_REDIS_URL и уникальный MAX_REDIS_PREFIX")
	}
	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if client.Ping(ctx).Err() != nil {
		client.Close()
		return nil, errors.New("Redis недоступен, проверьте адрес и права")
	}
	store, err := redisstore.New(client, prefix, 10*time.Minute)
	if err != nil {
		client.Close()
		return nil, err
	}
	settings.Store = store
	return client, nil
}

// Only reply to an explicit test command from one configured user in one channel.
func comments(bot *maxi.Bot, channel, actor string) error {
	if channel == "" && actor == "" {
		return nil
	}
	id, e1 := strconv.ParseInt(channel, 10, 64)
	uid, e2 := strconv.ParseInt(actor, 10, 64)
	if e1 != nil || e2 != nil || id == 0 || uid <= 0 {
		return errors.New("проверьте MAX_CHANNEL_ID и MAX_TEST_USER_ID")
	}
	return bot.On(maxi.CommentCreated, func(c maxi.Context) error {
		chat, err := c.ChatID()
		if err != nil || chat != id || c.Sender() == nil || c.Sender().UserID != uid || strings.TrimSpace(c.Text()) != "/testcomment" {
			return nil
		}
		return c.Reply("Тестовый ответ maxibot в ветке комментариев.")
	})
}

func webhook(ctx context.Context, bot *maxi.Bot, mode string) error {
	secret := os.Getenv("MAX_WEBHOOK_SECRET")
	endpoint := os.Getenv("MAX_WEBHOOK_URL")
	switch mode {
	case "subscribe":
		return bot.Subscribe(ctx, endpoint, secret, maxi.MessageCreated, maxi.MessageCallback, maxi.BotStarted, maxi.CommentCreated)
	case "unsubscribe":
		return bot.Unsubscribe(ctx, endpoint)
	case "serve":
	default:
		return errors.New("MAX_WEBHOOK_MODE должен быть serve, subscribe или unsubscribe")
	}
	hook, err := bot.Webhook(secret)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle("/max", hook)
	server := &http.Server{Addr: "127.0.0.1:8080", Handler: mux, ReadTimeout: 10 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: time.Minute}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	log.Print("Webhook на 127.0.0.1:8080/max")
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
