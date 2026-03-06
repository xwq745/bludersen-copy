package user

import (
	"math"

	"github.com/mishakrpv/blundersen/pkg/puzzle"
)

const K_FACTOR = 40.0

const (
	SCORE_SUCCESS = 1.0
	SCORE_FAILURE = 0.0
)

func NewRating(userRating int, puzzleRating int, score float64) int {
	expectedScore := 1 / (1 + math.Pow(10, float64(puzzleRating-userRating)/400))

	newRating := float64(userRating) + K_FACTOR*(score-expectedScore)

	return int(newRating)
}

type User struct {
	ID           int64         `json:"id"`
	Rating       int           `json:"rating"`
	Preferences  *Preferences  `json:"preferences"`
	Conversation *Conversation `json:"conversation"`
}

type Preferences struct {
	PuzzleNotation  string   `json:"puzzleNotation"`
	Language        string   `json:"language"`
	DifficultyMode  string   `json:"difficultyMode,omitempty"`
	PuzzleDifficulty string   `json:"puzzleDifficulty,omitempty"`
	PuzzleColor     string   `json:"puzzleColor,omitempty"`
	PuzzleThemes    []string `json:"puzzleThemes,omitempty"`
}

type Conversation struct {
	PuzzleID     string   `json:"puzzleId"`
	PuzzleRating int      `json:"puzzleRating"`
	Waiting      bool     `json:"waiting"`
	Solution     []string `json:"solution"`
	CorrectMoves int      `json:"correctMoves"`
	Failed       bool     `json:"failed"`
}

type Option func(*Conversation)

func (c *Conversation) Clear(opts ...Option) {
	c.PuzzleID = ""
	c.PuzzleRating = -1
	c.Waiting = false
	c.Solution = []string{}
	c.CorrectMoves = 0
	c.Failed = false

	for _, opt := range opts {
		opt(c)
	}
}

func StartPuzzle(puzzle *puzzle.Puzzle) Option {
	return func(c *Conversation) {
		c.PuzzleID = puzzle.ID
		c.PuzzleRating = puzzle.Rating
		c.Waiting = true
		c.Solution = puzzle.Solution
	}
}
