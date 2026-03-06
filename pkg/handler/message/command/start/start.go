package start

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/mishakrpv/blundersen/pkg/db"
	puser "github.com/mishakrpv/blundersen/pkg/user"
)

var payloadThemeOptions = []string{
	"opening",
	"middlegame",
	"endgame",
	"mateIn1",
	"mateIn2",
	"mateIn3",
	"fork",
	"pin",
	"skewer",
	"discoveredAttack",
	"doubleCheck",
	"sacrifice",
	"deflection",
	"interference",
	"quietMove",
	"zugzwang",
	"promotion",
	"kingsideAttack",
	"queensideAttack",
}

func Start(userID int64, args string) (string, error) {
	user, _ := db.GetUser(userID)
	isNewUser := user == nil

	if isNewUser {
		user = defaultUser(userID)
	}

	args = strings.TrimSpace(args)
	if args == "" {
		if !isNewUser {
			return "You are already logged in", nil
		}

		err := db.CreateUser(user)
		if err != nil {
			return "", err
		}

		return `✨ You've successfully started the bot.

I'm here to teach you how to play blindfold chess.

🧩 Let's start solving some puzzle. /help`, nil
	}

	if !strings.HasPrefix(args, "prefs_") {
		if isNewUser {
			err := db.CreateUser(user)
			if err != nil {
				return "", err
			}
		}

		return "Unknown /start payload. Use /help for command list.", nil
	}

	err := applyPreferencesPayload(user, strings.TrimPrefix(args, "prefs_"))
	if err != nil {
		return "Could not apply Mini App settings payload. Please open /preferences and try again.", nil
	}

	if isNewUser {
		err = db.CreateUser(user)
	} else {
		err = db.UpdateUser(user)
	}
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"✅ Preferences imported from Mini App.\n\nnotation: %s\ndifficulty: %s\ncolor: %s\nthemes: %s",
		formatNotation(user.Preferences.PuzzleNotation),
		formatDifficulty(user),
		formatColor(user.Preferences.PuzzleColor),
		formatThemes(user.Preferences.PuzzleThemes),
	), nil
}

func defaultUser(userID int64) *puser.User {
	user := &puser.User{
		ID:     userID,
		Rating: 1000,
		Preferences: &puser.Preferences{
			PuzzleNotation:   puser.PuzzleNotationPieceSummary,
			Language:         puser.LanguageEnglish,
			DifficultyMode:   puser.DifficultyModeOff,
			PuzzleDifficulty: puser.PuzzleDifficultyNormal,
			PuzzleColor:      puser.PuzzleColorRandom,
			PuzzleThemes:     []string{},
		},
		Conversation: &puser.Conversation{},
	}

	user.Normalize()

	return user
}

func applyPreferencesPayload(user *puser.User, encodedPayload string) error {
	if encodedPayload == "" {
		return errors.New("empty payload")
	}

	parts := strings.Split(encodedPayload, ".")
	if len(parts) != 3 || parts[0] != "v1" {
		return errors.New("unsupported payload")
	}

	settings := parts[1]
	if len(settings) != 4 {
		return errors.New("invalid settings payload")
	}

	themeMask, err := strconv.ParseUint(parts[2], 36, 64)
	if err != nil {
		return fmt.Errorf("invalid theme mask: %w", err)
	}

	user.Preferences.DifficultyMode = decodeDifficultyMode(settings[0])
	user.Preferences.PuzzleDifficulty = decodePuzzleDifficulty(settings[1])
	user.Preferences.PuzzleColor = decodePuzzleColor(settings[2])
	user.Preferences.PuzzleNotation = decodePuzzleNotation(settings[3])
	user.Preferences.PuzzleThemes = decodeThemeMask(themeMask)

	user.Normalize()

	return nil
}

func decodeDifficultyMode(code byte) string {
	switch code {
	case '1':
		return puser.DifficultyModeManual
	case '2':
		return puser.DifficultyModeAuto
	default:
		return puser.DifficultyModeOff
	}
}

func decodePuzzleDifficulty(code byte) string {
	switch code {
	case '0':
		return puser.PuzzleDifficultyEasiest
	case '1':
		return puser.PuzzleDifficultyEasier
	case '3':
		return puser.PuzzleDifficultyHarder
	case '4':
		return puser.PuzzleDifficultyHardest
	default:
		return puser.PuzzleDifficultyNormal
	}
}

func decodePuzzleColor(code byte) string {
	switch code {
	case '1':
		return puser.PuzzleColorWhite
	case '2':
		return puser.PuzzleColorBlack
	default:
		return puser.PuzzleColorRandom
	}
}

func decodePuzzleNotation(code byte) string {
	if code == '1' {
		return puser.PuzzleNotationMoveOrder
	}

	return puser.PuzzleNotationPieceSummary
}

func decodeThemeMask(mask uint64) []string {
	themes := make([]string, 0, len(payloadThemeOptions))
	for i, theme := range payloadThemeOptions {
		if mask&(uint64(1)<<i) != 0 {
			themes = append(themes, theme)
		}
	}

	return themes
}

func formatNotation(notation string) string {
	switch notation {
	case puser.PuzzleNotationMoveOrder:
		return "move order"
	default:
		return "piece summary"
	}
}

func formatDifficulty(user *puser.User) string {
	switch user.Preferences.DifficultyMode {
	case puser.DifficultyModeAuto:
		return fmt.Sprintf("auto (rating %d -> %s)", user.Rating, user.Preferences.EffectiveDifficulty(user.Rating))
	case puser.DifficultyModeManual:
		return user.Preferences.PuzzleDifficulty
	default:
		return "off"
	}
}

func formatColor(color string) string {
	switch color {
	case puser.PuzzleColorWhite:
		return "white"
	case puser.PuzzleColorBlack:
		return "black"
	default:
		return "random"
	}
}

func formatThemes(themes []string) string {
	if len(themes) == 0 {
		return "off"
	}

	return strings.Join(themes, ", ")
}
