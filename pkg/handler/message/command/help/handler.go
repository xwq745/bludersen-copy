package help

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mishakrpv/blundersen/pkg/handler"
)

func Handle(bot *tgbotapi.BotAPI, message *tgbotapi.Message) error {
	chatID := message.Chat.ID

	msg := tgbotapi.NewMessage(chatID, handler.MsgHelp)

	_, err := bot.Send(msg)
	if err != nil {
		return err
	}

	return nil
}
