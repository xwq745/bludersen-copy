package start

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Handle(bot *tgbotapi.BotAPI, message *tgbotapi.Message) error {
	userID := message.From.ID
	chatID := message.Chat.ID

	text, err := Start(userID, message.CommandArguments())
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
