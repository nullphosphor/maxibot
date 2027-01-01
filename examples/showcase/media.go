package main

import (
	"bytes"
	"embed"
	maxi "github.com/nullphosphor/maxibot"
)

//go:embed assets/demo.*
var assets embed.FS

func media(c maxi.Context) error {
	samples := map[string]string{"image": "demo.png", "audio": "demo.mp3", "video": "demo.mp4", "file": "demo.txt"}
	name := samples[c.CallbackData()]
	if name == "" {
		return c.SendKeyboard("Какое вложение загрузить?",
			maxi.Row(maxi.CallbackButton("Фото", "media:image"), maxi.CallbackButton("Видео", "media:video")),
			maxi.Row(maxi.CallbackButton("Аудио", "media:audio"), maxi.CallbackButton("Файл", "media:file")))
	}
	if err := c.Answer("Загружаю…"); err != nil {
		return err
	}
	data, err := assets.ReadFile("assets/" + name)
	if err != nil {
		return err
	}
	return c.SendUpload(c.CallbackData(), name, bytes.NewReader(data), int64(len(data)), name)
}
