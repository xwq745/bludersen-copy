package daily

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/mishakrpv/blundersen/pkg/db"
	"github.com/mishakrpv/blundersen/pkg/puzzle"
	puser "github.com/mishakrpv/blundersen/pkg/user"
	"github.com/rs/zerolog/log"
)

func Daily(user *puser.User) (string, error) {
	response, err := http.Get("https://lichess.org/api/puzzle/daily")
	if err != nil {
		return "🛠️ Sorry, we couldn't fetch the daily puzzle at the moment. Please try again later. /help", err
	}
	defer response.Body.Close()

	bytes, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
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
			return "", err
		}
	default:
		notation, err = r.Game.PieceSummary()
		if err != nil {
			return "", err
		}
	}

	side := r.Puzzle.WhoseMove()

	user.Conversation.Clear(puser.StartPuzzle(r.Puzzle))

	log.Info().Str("solution", strings.Join(r.Puzzle.Solution, " | ")).Msgf("User %d started the daily puzzle %s", user.ID, r.Puzzle.ID)

	err = db.UpdateUser(user)
	if err != nil {
		return "", err
	}

	text := notation + "\n\n"
	text += side + " plays and wins\\.\n\nPlease, send your move in [UCI format](https://en.wikipedia.org/wiki/Universal_Chess_Interface) \\(e\\.g\\., for a kingside castle e1g1\\)\\.\n\nrating: " + strconv.Itoa(r.Puzzle.Rating) + "\n"
	text += "themes: __" + strings.Join(r.Puzzle.Themes, "__ __") + "__"

	return text, nil
}
