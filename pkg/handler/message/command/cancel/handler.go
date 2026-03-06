package cancel

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mishakrpv/blundersen/pkg/db"
)

func Handle(bot *tgbotapi.BotAPI, message *tgbotapi.Message) error {
	userID := message.From.ID
	chatID := message.Chat.ID

	user, err := db.GetUser(userID)
	if err != nil {
		return err
	}

	text, err := Cancel(user)
	if err != nil {
		return err
	}

	msg := tgbotapi.NewMessage(chatID, text)

	_, err = bot.Send(msg)
	if err != nil {
		return err
	}

	return nil
}
