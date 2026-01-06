package game

import "time"

const (
	BoardWidth  = 10
	BoardHeight = 20
)

type Game struct {
	Board        [][]int
	Piece        Piece
	NextPiece     Piece 
	Score        int
	HighScore	int
	Level        int
	LinesCleared int
	NewHighScoreFlash int // frames/ticks remaining
}

func New() *Game {
	board := make([][]int, BoardHeight)
	for i := range board {
		board[i] = make([]int, BoardWidth)
	}

	return &Game{
		Board:        board,
		Piece:        NewPiece(),
		NextPiece:     NewPiece(), 
		Score:        0,
		HighScore: LoadHighScore(),
		Level:        1,
		LinesCleared: 0,
	}
}

func (g *Game) LockPiece() int {
	p := g.Piece
	for y := range p.Shape {
		for x := range p.Shape[y] {
			if p.Shape[y][x] == 1 {
				g.Board[p.Y+y][p.X+x] = p.ID
			}
		}
	}
	lines := g.ClearLines()

	return lines 
}

func (g *Game) IsGameOver() bool {
	p := g.Piece
	for y := range p.Shape {
		for x := range p.Shape[y] {
			if p.Shape[y][x] == 1 {
				boardY := p.Y + y
				boardX := p.X + x
				if boardY < 0 || boardY >= BoardHeight || boardX < 0 || boardX >= BoardWidth {
					continue
				}
				if g.Board[boardY][boardX] == 1 {
					return true
				}
			}
		}
	}
	return false
}

func (g *Game) FallInterval() time.Duration {
	// Example: speed up by 50ms per level, minimum 100ms
	base := 500 * time.Millisecond
	step := 50 * time.Millisecond
	min := 100 * time.Millisecond

	d := base - time.Duration(g.Level-1)*step
	if d < min {
		return min
	}
	return d
}