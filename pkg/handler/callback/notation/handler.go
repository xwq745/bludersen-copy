package notation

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

	selectedNotation := ""

	switch user.Preferences.PuzzleNotation {
	case "piece_summary":
		selectedNotation = "Piece summary"
	case "move_order":
		selectedNotation = "Move order"
	default:
		selectedNotation = "Unknown"
	}

	editText := tgbotapi.NewEditMessageText(chatID, messageID, fmt.Sprintf("Select puzzle notation [Selected: %s]", selectedNotation))

	_, err = bot.Send(editText)
	if err != nil {
		return err
	}

	updatedKeyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Piece summary", "piece_summary"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Move order", "move_order"),
		),
	)

	editKeyboard := tgbotapi.NewEditMessageReplyMarkup(chatID, messageID, updatedKeyboard)

	_, err = bot.Send(editKeyboard)
	if err != nil {
		return err
	}

	return nil
}

func HandleSet(bot *tgbotapi.BotAPI, callbackQuery *tgbotapi.CallbackQuery, puzzleNotation string) error {
	userID := callbackQuery.From.ID
	chatID := callbackQuery.Message.Chat.ID
	messageID := callbackQuery.Message.MessageID

	user, err := db.GetUser(userID)
	if err != nil {
		return err
	}

	user.Preferences.PuzzleNotation = puzzleNotation

	err = db.UpdateUser(user)
	if err != nil {
		return err
	}

	editText := tgbotapi.NewEditMessageText(chatID, messageID, "👌 Puzzle notation has been updated")

	_, err = bot.Send(editText)
	if err != nil {
		return err
	}

	return nil
}
