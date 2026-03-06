package message

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mishakrpv/blundersen/pkg/db"
	"github.com/mishakrpv/blundersen/pkg/handler"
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
		msg := tgbotapi.NewMessage(chatID, handler.MsgHelp)

		_, err = bot.Send(msg)
		if err != nil {
			return err
		}

		return nil
	}

	correctMoves := user.Conversation.CorrectMoves
	solution := user.Conversation.Solution

	yourMoves := []string{}
	myMoves := []string{}

	for i, move := range solution {
		if i%2 == 0 {
			yourMoves = append(yourMoves, move)
		} else {
			myMoves = append(myMoves, move)
		}
	}

	nextMove := yourMoves[correctMoves]

	var msg tgbotapi.MessageConfig

	if message.Text == nextMove {
		if correctMoves == len(yourMoves)-1 {
			if user.Conversation.Failed {
				msg = tgbotapi.NewMessage(chatID, "✅ The puzzle is complete. Congratulations!")
			} else {
				oldRating := user.Rating
				newRating := puser.NewRating(oldRating, user.Conversation.PuzzleRating, puser.SCORE_SUCCESS)

				user.Rating = newRating

				msg = tgbotapi.NewMessage(chatID, fmt.Sprintf("💎 Brilliant! The puzzle is complete.\n\nNew rating: %d → %d", oldRating, newRating))
			}

			user.Conversation.Clear()
		} else {
			msg = tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ Correct so far. Then I play %s\n\nCorrect moves: %d", myMoves[correctMoves], correctMoves+1))

			user.Conversation.CorrectMoves++
		}
	} else {
		if user.Conversation.Failed {
			msg = tgbotapi.NewMessage(chatID, fmt.Sprintf("❌ Incorrect. Try again.\n\nCorrect moves: %d", correctMoves))
		} else {
			user.Conversation.Failed = true

			oldRating := user.Rating
			newRating := puser.NewRating(oldRating, user.Conversation.PuzzleRating, puser.SCORE_FAILURE)

			user.Rating = newRating

			msg = tgbotapi.NewMessage(chatID, fmt.Sprintf("❌ Incorrect. Try again.\n\nCorrect moves: %d\n\nNew rating: %d → %d", correctMoves, oldRating, newRating))
		}
	}

	err = db.UpdateUser(user)
	if err != nil {
		return err
	}

	_, err = bot.Send(msg)
	if err != nil {
		return err
	}

	return nil
}
