package next

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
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

	requestURL, filterSummary := buildNextPuzzleRequest(user)

	response, err := http.Get(requestURL)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status from lichess: %s", response.Status)
	}

	bytes, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	var r struct {
		Game   *puzzle.Game   `json:"game"`
		Puzzle *puzzle.Puzzle `json:"puzzle"`
	}

	if err := json.Unmarshal(bytes, &r); err != nil {
		return err
	}

	if r.Game == nil || r.Puzzle == nil {
		return errors.New("invalid puzzle payload from lichess")
	}

	notation := ""

	switch user.Preferences.PuzzleNotation {
	case puser.PuzzleNotationMoveOrder:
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

	log.Info().Str("solution", strings.Join(r.Puzzle.Solution, " | ")).Msgf("User %d started next puzzle %s", userID, r.Puzzle.ID)

	err = db.UpdateUser(user)
	if err != nil {
		return err
	}

	text := notation + "\n\n"
	text += side + " plays and wins\\.\n\nPlease, send your move in [UCI format](https://en.wikipedia.org/wiki/Universal_Chess_Interface) \\(e\\.g\\., for a kingside castle e1g1\\)\\.\n\nrating: " + strconv.Itoa(r.Puzzle.Rating) + "\n"
	text += "themes: __" + strings.Join(r.Puzzle.Themes, "__ __") + "__"
	if filterSummary != "" {
		text += "\nactive filters: " + filterSummary
	}

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = tgbotapi.ModeMarkdownV2

	_, err = bot.Send(msg)
	if err != nil {
		return err
	}

	return nil
}

func buildNextPuzzleRequest(user *puser.User) (string, string) {
	q := url.Values{}
	summaryParts := []string{}

	difficulty := user.Preferences.EffectiveDifficulty(user.Rating)
	if difficulty != "" {
		q.Set("difficulty", difficulty)
		summaryParts = append(summaryParts, "difficulty="+difficulty)
	}

	theme := user.Preferences.PickTheme()
	if theme != "" {
		q.Set("angle", theme)
		summaryParts = append(summaryParts, "theme="+theme)
	}

	color := user.Preferences.EffectiveColor()
	if color != "" {
		q.Set("color", color)
		summaryParts = append(summaryParts, "color="+color)
	}

	baseURL := "https://lichess.org/api/puzzle/next"
	if encoded := q.Encode(); encoded != "" {
		baseURL += "?" + encoded
	}

	return baseURL, escapeMarkdownV2(strings.Join(summaryParts, ", "))
}

func escapeMarkdownV2(text string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"_", "\\_",
		"*", "\\*",
		"[", "\\[",
		"]", "\\]",
		"(", "\\(",
		")", "\\)",
		"~", "\\~",
		"`", "\\`",
		">", "\\>",
		"#", "\\#",
		"+", "\\+",
		"-", "\\-",
		"=", "\\=",
		"|", "\\|",
		"{", "\\{",
		"}", "\\}",
		".", "\\.",
		"!", "\\!",
	)

	return replacer.Replace(text)
}
