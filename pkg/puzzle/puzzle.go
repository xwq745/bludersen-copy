package puzzle

type Puzzle struct {
	ID         string   `json:"id"`
	Rating     int      `json:"rating"`
	Plays      int      `json:"plays"`
	Solution   []string `json:"solution"`
	Themes     []string `json:"themes"`
	InitialPly int      `json:"initialPly"`
}

func (p *Puzzle) WhoseMove() string {
	if p.InitialPly%2 == 0 {
		return "Black"
	}

	return "White"
}
