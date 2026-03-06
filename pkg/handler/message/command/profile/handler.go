package profile

import (
	"fmt"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mishakrpv/blundersen/pkg/db"
	puser "github.com/mishakrpv/blundersen/pkg/user"
)

func Handle(bot *tgbotapi.BotAPI, message *tgbotapi.Message) error {
	userID := message.From.ID
	chatID := message.Chat.ID

	user, err := db.GetUser(userID)
	if err != nil {
		return err
	}

	difficulty := "off"
	switch user.Preferences.DifficultyMode {
	case puser.DifficultyModeAuto:
		difficulty = fmt.Sprintf("auto (%s)", user.Preferences.EffectiveDifficulty(user.Rating))
	case puser.DifficultyModeManual:
		difficulty = user.Preferences.PuzzleDifficulty
	}

	color := "random"
	switch user.Preferences.PuzzleColor {
	case puser.PuzzleColorWhite:
		color = "white"
	case puser.PuzzleColorBlack:
		color = "black"
	}

	themes := "off"
	if len(user.Preferences.PuzzleThemes) > 0 {
		themes = strings.Join(user.Preferences.PuzzleThemes, ", ")
	}

	notation := "piece summary"
	if user.Preferences.PuzzleNotation == puser.PuzzleNotationMoveOrder {
		notation = "move order"
	}

	text := fmt.Sprintf(
		"📝 @%s info.\n\nrating: %d\nnotation: %s\ndifficulty: %s\ncolor: %s\nthemes: %s",
		message.From.UserName,
		user.Rating,
		notation,
		difficulty,
		color,
		themes,
	)

	msg := tgbotapi.NewMessage(chatID, text)

	_, err = bot.Send(msg)
	if err != nil {
		return err
	}

	return nil
}
