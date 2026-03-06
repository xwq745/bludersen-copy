package preferences

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mishakrpv/blundersen/pkg/db"
	puser "github.com/mishakrpv/blundersen/pkg/user"
)

func Handle(bot *tgbotapi.BotAPI, message *tgbotapi.Message) error {
	user, err := db.GetUser(message.From.ID)
	if err != nil {
		return err
	}

	chatID := message.Chat.ID

	miniAppURL, err := buildMiniAppURL(user, bot.Self.UserName)
	if err != nil {
		return err
	}

	text := fmt.Sprintf("⚙️ Edit @%s preferences.", message.From.UserName)
	if miniAppURL == "" {
		text += "\n\nSet TELEGRAM_MINIAPP_URL to enable Mini App settings."
	} else {
		text += "\n\nOpen Mini App and press Save In Bot Chat."
	}

	msg := tgbotapi.NewMessage(chatID, text)

	keyboard := PreferencesKeyboardMarkup(miniAppURL)

	msg.ReplyMarkup = keyboard

	_, err = bot.Send(msg)
	if err != nil {
		return err
	}

	return nil
}

func PreferencesKeyboardMarkup(miniAppURL string) tgbotapi.InlineKeyboardMarkup {
	rows := make([][]tgbotapi.InlineKeyboardButton, 0, 3)

	if miniAppURL != "" {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonURL("🚀 Mini App", miniAppURL),
		))
	}

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("♟️ Puzzle notation", "notation"),
	))

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🌍 Language", "lang"),
	))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

func buildMiniAppURL(user *puser.User, botUsername string) (string, error) {
	baseURL := strings.TrimSpace(os.Getenv("TELEGRAM_MINIAPP_URL"))
	botUsername = strings.TrimPrefix(strings.TrimSpace(botUsername), "@")

	if baseURL == "" || botUsername == "" {
		return "", nil
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("invalid TELEGRAM_MINIAPP_URL: %w", err)
	}

	q := parsedURL.Query()
	q.Set("rating", strconv.Itoa(user.Rating))
	q.Set("difficulty_mode", user.Preferences.DifficultyMode)
	q.Set("difficulty", user.Preferences.PuzzleDifficulty)
	q.Set("color", user.Preferences.PuzzleColor)
	q.Set("notation", user.Preferences.PuzzleNotation)
	q.Set("bot_username", botUsername)

	if len(user.Preferences.PuzzleThemes) > 0 {
		q.Set("themes", strings.Join(user.Preferences.PuzzleThemes, ","))
	} else {
		q.Del("themes")
	}

	parsedURL.RawQuery = q.Encode()

	return parsedURL.String(), nil
}
