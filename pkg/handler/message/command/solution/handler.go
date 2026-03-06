package solution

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

	if !user.Conversation.Waiting {
		msg := tgbotapi.NewMessage(chatID, "Oh dear, you have no puzzle in progress")

		_, err = bot.Send(msg)
		if err != nil {
			return err
		}

		return nil
	}

	oldRating := user.Rating
	newRating := puser.NewRating(oldRating, user.Conversation.PuzzleRating, puser.SCORE_FAILURE)

	user.Rating = newRating

	solution := user.Conversation.Solution

	user.Conversation.Clear()

	err = db.UpdateUser(user)
	if err != nil {
		return err
	}

	text := fmt.Sprintf("🔎 Here you go.\n\n%s\n\nNew rating: %d → %d.", strings.Join(solution, "\n"), oldRating, newRating)

	msg := tgbotapi.NewMessage(chatID, text)

	_, err = bot.Send(msg)
	if err != nil {
		return err
	}

	return nil
}
