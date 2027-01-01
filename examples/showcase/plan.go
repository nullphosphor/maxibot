package main

import (
	"strconv"
	"unicode/utf8"

	maxi "github.com/nullphosphor/maxibot"
)

func studyPlan() maxi.Form {
	return maxi.Form{
		Questions: []maxi.Question{
			{Key: "topic", Prompt: "Что будем изучать? Для выхода отправьте /cancel.", Validate: func(text string) string {
				if utf8.RuneCountInString(text) > 80 {
					return "Сократите тему до 80 символов."
				}
				return ""
			}},
			{Key: "minutes", Prompt: "Сколько минут в день выделим на занятия?", Validate: func(text string) string {
				n, err := strconv.Atoi(text)
				if err != nil || n < 1 || n > 180 {
					return "Введите целое число от 1 до 180."
				}
				return ""
			}},
		},
		Complete: func(c maxi.Context, answers map[string]string) error {
			return c.Send("План на неделю — " + answers["topic"] + ", каждый день по " + answers["minutes"] + " мин.")
		},
	}
}
