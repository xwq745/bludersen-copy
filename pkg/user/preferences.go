package user

import (
	"math/rand"
	"regexp"
	"strings"
	"time"
)

const (
	PuzzleNotationPieceSummary = "piece_summary"
	PuzzleNotationMoveOrder    = "move_order"
)

const (
	LanguageEnglish = "en_us"
	LanguageRussian = "ru_ru"
)

const (
	DifficultyModeOff    = "off"
	DifficultyModeManual = "manual"
	DifficultyModeAuto   = "auto"
)

const (
	PuzzleDifficultyEasiest = "easiest"
	PuzzleDifficultyEasier  = "easier"
	PuzzleDifficultyNormal  = "normal"
	PuzzleDifficultyHarder  = "harder"
	PuzzleDifficultyHardest = "hardest"
)

const (
	PuzzleColorRandom = "random"
	PuzzleColorWhite  = "white"
	PuzzleColorBlack  = "black"
)

const maxPuzzleThemes = 8

var validDifficultyModes = map[string]struct{}{
	DifficultyModeOff:    {},
	DifficultyModeManual: {},
	DifficultyModeAuto:   {},
}

var validPuzzleDifficulties = map[string]struct{}{
	PuzzleDifficultyEasiest: {},
	PuzzleDifficultyEasier:  {},
	PuzzleDifficultyNormal:  {},
	PuzzleDifficultyHarder:  {},
	PuzzleDifficultyHardest: {},
}

var validPuzzleColors = map[string]struct{}{
	PuzzleColorRandom: {},
	PuzzleColorWhite:  {},
	PuzzleColorBlack:  {},
}

var validPuzzleTheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]+$`)

func (u *User) Normalize() {
	if u.Preferences == nil {
		u.Preferences = &Preferences{}
	}

	u.Preferences.Normalize()

	if u.Conversation == nil {
		u.Conversation = &Conversation{}
	}

	if u.Conversation.Solution == nil {
		u.Conversation.Solution = []string{}
	}
}

func (p *Preferences) Normalize() {
	if p.PuzzleNotation != PuzzleNotationMoveOrder {
		p.PuzzleNotation = PuzzleNotationPieceSummary
	}

	switch p.Language {
	case LanguageEnglish, LanguageRussian:
	default:
		p.Language = LanguageEnglish
	}

	if _, ok := validDifficultyModes[p.DifficultyMode]; !ok {
		p.DifficultyMode = DifficultyModeOff
	}

	if _, ok := validPuzzleDifficulties[p.PuzzleDifficulty]; !ok {
		p.PuzzleDifficulty = PuzzleDifficultyNormal
	}

	if _, ok := validPuzzleColors[p.PuzzleColor]; !ok {
		p.PuzzleColor = PuzzleColorRandom
	}

	p.PuzzleThemes = normalizePuzzleThemes(p.PuzzleThemes)
}

func (p *Preferences) EffectiveDifficulty(userRating int) string {
	switch p.DifficultyMode {
	case DifficultyModeManual:
		return p.PuzzleDifficulty
	case DifficultyModeAuto:
		switch {
		case userRating < 1200:
			return PuzzleDifficultyEasiest
		case userRating < 1450:
			return PuzzleDifficultyEasier
		case userRating < 1700:
			return PuzzleDifficultyNormal
		case userRating < 1950:
			return PuzzleDifficultyHarder
		default:
			return PuzzleDifficultyHardest
		}
	default:
		return ""
	}
}

func (p *Preferences) EffectiveColor() string {
	if p.PuzzleColor == PuzzleColorWhite || p.PuzzleColor == PuzzleColorBlack {
		return p.PuzzleColor
	}

	return ""
}

func (p *Preferences) PickTheme() string {
	themes := normalizePuzzleThemes(p.PuzzleThemes)
	if len(themes) == 0 {
		return ""
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	return themes[rng.Intn(len(themes))]
}

func normalizePuzzleThemes(themes []string) []string {
	if len(themes) == 0 {
		return []string{}
	}

	result := make([]string, 0, len(themes))
	seen := make(map[string]struct{}, len(themes))

	for _, theme := range themes {
		theme = strings.TrimSpace(theme)
		if theme == "" || len(theme) > 32 || !validPuzzleTheme.MatchString(theme) {
			continue
		}

		if _, exists := seen[theme]; exists {
			continue
		}

		result = append(result, theme)
		seen[theme] = struct{}{}

		if len(result) == maxPuzzleThemes {
			break
		}
	}

	if len(result) == 0 {
		return []string{}
	}

	return result
}
