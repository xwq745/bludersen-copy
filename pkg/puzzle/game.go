package puzzle

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/corentings/chess/v2"
)

type Game struct {
	ID      string   `json:"id"`
	Perf    *Perf    `json:"perf"`
	Rated   bool     `json:"rated"`
	Players []Player `json:"players"`
	Pgn     string   `json:"pgn"`
	Clock   string   `json:"clock"`
}

type Perf struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

type Player struct {
	Name   string `json:"name"`
	ID     string `json:"id"`
	Color  string `json:"color"`
	Rating int    `json:"rating"`
}

func (g *Game) ReadableMoveOrder() (string, error) {
	splitPgn := strings.Split(g.Pgn, " ")
	splitPgnLen := len(splitPgn)

	if splitPgnLen == 0 {
		return "", errors.New("empty PGN")
	}

	var moves []string

	if splitPgnLen%2 == 0 {
		count := 1
		for i := 0; i < splitPgnLen; i++ {
			whiteMove := splitPgn[i]
			i++
			blackMove := splitPgn[i]
			moves = append(moves, fmt.Sprintf("%d. %s %s", count, whiteMove, blackMove))
			count++
		}
	} else {
		count := 1
		for i := 0; i < splitPgnLen-1; i++ {
			whiteMove := splitPgn[i]
			i++
			blackMove := splitPgn[i]
			moves = append(moves, fmt.Sprintf("%d. %s %s", count, whiteMove, blackMove))
			count++
		}

		moves = append(moves, fmt.Sprintf("%d. %s", count, splitPgn[splitPgnLen-1]))
	}

	return strings.Join(moves, " "), nil
}

func (g *Game) PieceSummary() (string, error) {
	pgnMoves, err := g.ReadableMoveOrder()
	if err != nil {
		return "", err
	}

	properPgn := fmt.Sprintf("[Site \"https://lichess.org/%s\"]\n\n%s", g.ID, pgnMoves)

	pgnReader := strings.NewReader(properPgn)
	pgn, err := chess.PGN(pgnReader)
	if err != nil {
		return "", fmt.Errorf("could not parse PGN: %v", err)
	}

	game := chess.NewGame(pgn)

	board := game.Position().Board()

	white := []string{}
	black := []string{}

	pieceUnicodes := map[string]string{
		"":  "",
		"♘": "N",
		"♗": "B",
		"♖": "R",
		"♕": "Q",
		"♔": "K",
		"♞": "N",
		"♝": "B",
		"♜": "R",
		"♛": "Q",
		"♚": "K",
	}

	for sq := chess.A1; sq <= chess.H8; sq++ {
		piece := board.Piece(sq)
		if piece != chess.NoPiece {
			pos := sq.String()
			pieceStr := ""

			if piece.Type() == chess.Pawn {
				pieceStr = pos
			} else {
				unicodePiece := piece.String()
				if piece, exists := pieceUnicodes[unicodePiece]; exists {
					pieceStr = piece + pos
				}
			}

			if piece.Color() == chess.White {
				white = append(white, pieceStr)
			} else {
				black = append(black, pieceStr)
			}
		}
	}

	sort.Slice(white, func(i, j int) bool {
		return pieceRank(white[i]) < pieceRank(white[j])
	})
	sort.Slice(black, func(i, j int) bool {
		return pieceRank(black[i]) < pieceRank(black[j])
	})

	return fmt.Sprintf("White pieces: %s\nBlack pieces: %s",
		strings.Join(white, " "), strings.Join(black, " ")), nil
}

var order = map[rune]int{
	0:   0,
	'K': 1,
	'R': 2,
	'N': 3,
	'B': 4,
	'Q': 5,
}

func pieceRank(move string) int {
	first := rune(move[0])
	if unicode.IsUpper(first) {
		return order[first]
	}
	return order[0]
}
