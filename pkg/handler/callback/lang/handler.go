package lang

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mishakrpv/blundersen/pkg/db"
)

func Handle(bot *tgbotapi.BotAPI, callbackQuery *tgbotapi.CallbackQuery) error {
	userID := callbackQuery.From.ID
	chatID := callbackQuery.Message.Chat.ID
	messageID := callbackQuery.Message.MessageID

	user, err := db.GetUser(userID)
	if err != nil {
		return err
	}

	selectedLang := ""

	switch user.Preferences.Language {
	case "en_us":
		selectedLang = "🇺🇸"
	case "ru_ru":
		selectedLang = "🇷🇺"
	default:
		selectedLang = "🇺🇸"
	}

	editText := tgbotapi.NewEditMessageText(chatID, messageID, fmt.Sprintf("Select language [Selected: %s]", selectedLang))

	_, err = bot.Send(editText)
	if err != nil {
		return err
	}

	updatedKeyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🇺🇸 English", "en_us"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🇷🇺 Russian", "ru_ru"),
		),
	)

	editKeyboard := tgbotapi.NewEditMessageReplyMarkup(chatID, messageID, updatedKeyboard)

	_, err = bot.Send(editKeyboard)
	if err != nil {
		return err
	}

	return nil
}

func HandleSet(bot *tgbotapi.BotAPI, callbackQuery *tgbotapi.CallbackQuery, language string) error {
	userID := callbackQuery.From.ID
	chatID := callbackQuery.Message.Chat.ID
	messageID := callbackQuery.Message.MessageID

	user, err := db.GetUser(userID)
	if err != nil {
		return err
	}

	user.Preferences.Language = language

	err = db.UpdateUser(user)
	if err != nil {
		return err
	}

	editText := tgbotapi.NewEditMessageText(chatID, messageID, "👌 Language has been updated")

	_, err = bot.Send(editText)
	if err != nil {
		return err
	}

	return nil
}
