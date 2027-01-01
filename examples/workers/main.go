// Run with MAX_BOT_TOKEN set. Set MAX_BOT_USERNAME for group mentions.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	bot, err := maxi.NewFromEnv()
	check(err)
	bot.OnError(func(c maxi.Context, err error) {
		log.Printf("dispatch %s failed (%T)", c.Update().UpdateType, err)
	})
	if name := os.Getenv("MAX_BOT_USERNAME"); name != "" {
		check(bot.Pre(maxi.StripBotMention(name)))
	}
	check(bot.SetRetryPolicy(maxi.RetryPolicy{
		Poll:      []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second},
		RateLimit: []time.Duration{time.Second, 2 * time.Second},
	}))
	check(bot.HandleWith("/ping", func(c maxi.Context) error {
		return c.Send("pong")
	}, maxi.RateLimit(3, time.Second)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	check(bot.StartConcurrent(ctx, maxi.WorkerOptions{Workers: 8, ShutdownTimeout: 10 * time.Second}))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
