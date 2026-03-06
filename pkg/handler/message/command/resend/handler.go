package resend

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/mishakrpv/blundersen/pkg/db"
	"github.com/mishakrpv/blundersen/pkg/puzzle"
	puser "github.com/mishakrpv/blundersen/pkg/user"
	"github.com/rs/zerolog/log"
)

func Handle(bot *tgbotapi.BotAPI, message *tgbotapi.Message) error {
	userID := message.From.ID
	chatID := message.Chat.ID

	user, err := db.GetUser(userID)
	if err != nil {
		return err
	}

	puzzleID := user.Conversation.PuzzleID

	if puzzleID == "" {
		text := "There is no active puzzle to resend."
		msg := tgbotapi.NewMessage(chatID, text)

		_, err = bot.Send(msg)
		if err != nil {
			return err
		}

		return nil
	}

	response, err := http.Get("https://lichess.org/api/puzzle/" + puzzleID)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	bytes, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	var r struct {
		Game   *puzzle.Game   `json:"game"`
		Puzzle *puzzle.Puzzle `json:"puzzle"`
	}

	json.Unmarshal(bytes, &r)

	notation := ""

	switch user.Preferences.PuzzleNotation {
	case "move_order":
		notation, err = r.Game.ReadableMoveOrder()
		if err != nil {
			return err
		}
	default:
		notation, err = r.Game.PieceSummary()
		if err != nil {
			return err
		}
	}

	side := r.Puzzle.WhoseMove()

	user.Conversation.Clear(puser.StartPuzzle(r.Puzzle))

	log.Info().Str("solution", strings.Join(r.Puzzle.Solution, " | ")).Msgf("User %d resent puzzle %s", userID, puzzleID)

	err = db.UpdateUser(user)
	if err != nil {
		return err
	}

	text := "🧩 The puzzle has been updated\n\n" + notation + "\n\n" + side + " plays and wins.\n\nPlease, send your move in UCI format (e.g., for a kingside castle e1g1)"

	msg := tgbotapi.NewMessage(chatID, text)

	_, err = bot.Send(msg)
	if err != nil {
		return err
	}

	return nil
}
