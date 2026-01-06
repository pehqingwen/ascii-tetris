package render

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"ascii-tetris/game"
)

func Draw(s tcell.Screen, g *game.Game, paused bool) {
	s.Clear()
	blockStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Bold(true)
	textStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Bold(true)
	// shadowStyle := tcell.StyleDefault.Foreground(tcell.ColorGray) 

	// --- Draw Score ---
	xOffset := game.BoardWidth*2 + 4 // offset to the right of the board
	yOffset := 1

	// --- Draw Board ---
	for y := 0; y < game.BoardHeight; y++ {
		for x := 0; x < game.BoardWidth; x++ {
			id := g.Board[y][x]
			if id != 0 {
				drawBlock(s, x, y, styleForID(id))
			}
		}
	}

	// --- Draw Piece ---
	p := g.Piece
	pieceStyle := styleForID(p.ID)
	for y := range p.Shape {
		for x := range p.Shape[y] {
			if p.Shape[y][x] == 1 {
				drawBlock(s, p.X+x, p.Y+y, pieceStyle)
			}
		}
	}

	ghostY := p.Y
	// Drop the piece until it collides
	for !g.Collision(p.X, ghostY+1, p.Shape) {
		ghostY++
	}

	// Draw shadow (semi-transparent by using ░ instead of █)
	ghostStyle := styleForID(p.ID).Dim(true)
	for y := range p.Shape {
		for x := range p.Shape[y] {
			if p.Shape[y][x] == 1 {
				drawBlockChar(s, p.X+x, ghostY+y, '░', ghostStyle)
			}
		}
	}

	np := g.NextPiece
	previewX := xOffset
	previewY := yOffset + 5

	for y := range np.Shape {
		for x := range np.Shape[y] {
			if np.Shape[y][x] == 1 {
				drawBlock(s, previewX/2+x, previewY+y, blockStyle)
			}
		}
	}

	if g.NewHighScoreFlash > 0 {
		g.NewHighScoreFlash--
		style := tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)
		drawText(s, xOffset, yOffset+5, "NEW HIGH SCORE!", style)
	}

	drawText(s, xOffset, yOffset, "Score:", textStyle)
	drawText(s, xOffset+6, yOffset, fmt.Sprintf("%d", g.Score), textStyle)

	drawText(s, xOffset, yOffset+1, "Level:", textStyle)
	drawText(s, xOffset+6, yOffset+1, fmt.Sprintf("%d", g.Level), textStyle)

	drawText(s, xOffset, yOffset+2, "Lines:", textStyle)
	drawText(s, xOffset+6, yOffset+2, fmt.Sprintf("%d", g.LinesCleared), textStyle)

	drawText(s, xOffset, yOffset+4, "Next:", textStyle)

	drawText(s, xOffset, yOffset+3, "High:", textStyle)
	drawText(s, xOffset+6, yOffset+3, fmt.Sprintf("%d", g.HighScore), textStyle)

	if paused {
		drawText(s, xOffset, yOffset+4, "PAUSED", tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true))
	}

	s.Show()
}

// --- Draw a block as two wide characters ---
func drawBlock(s tcell.Screen, x, y int, style tcell.Style) {
	s.SetContent(x*2, y, '█', nil, style)
	s.SetContent(x*2+1, y, '█', nil, style)
}

// --- Draw text ---
func drawText(s tcell.Screen, x, y int, text string, style tcell.Style) {
	for i, r := range text {
		s.SetContent(x+i, y, r, nil, style)
	}
}

func drawBlockChar(s tcell.Screen, x, y int, char rune, style tcell.Style) {
	s.SetContent(x*2, y, char, nil, style)
	s.SetContent(x*2+1, y, char, nil, style)
}

func drawBlockAtScreen(s tcell.Screen, sx, sy int, style tcell.Style) {
	s.SetContent(sx, sy, '█', nil, style)
	s.SetContent(sx+1, sy, '█', nil, style)
}

func styleForID(id int) tcell.Style {
	switch id {
	case game.PieceI:
		return tcell.StyleDefault.Foreground(tcell.ColorAqua).Bold(true)
	case game.PieceO:
		return tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)
	case game.PieceT:
		return tcell.StyleDefault.Foreground(tcell.ColorPurple).Bold(true)
	case game.PieceL:
		return tcell.StyleDefault.Foreground(tcell.ColorOrange).Bold(true)
	case game.PieceJ:
		return tcell.StyleDefault.Foreground(tcell.ColorBlue).Bold(true)
	case game.PieceS:
		return tcell.StyleDefault.Foreground(tcell.ColorGreen).Bold(true)
	case game.PieceZ:
		return tcell.StyleDefault.Foreground(tcell.ColorRed).Bold(true)
	default:
		return tcell.StyleDefault.Foreground(tcell.ColorWhite).Bold(true)
	}
} 

func drawTextCentered(s tcell.Screen, y int, text string, style tcell.Style) {
	w, _ := s.Size()
	x := (w - len(text)) / 2

	for i, r := range text {
		s.SetContent(x+i, y, r, nil, style)
	}
}

func DrawGameFinished(s tcell.Screen) {
	s.Clear()

	style := tcell.StyleDefault.Foreground(tcell.ColorGreen).Bold(true)

	drawTextCentered(s, game.BoardHeight/2-1, "CONGRATULATIONS!", style)
	drawTextCentered(s, game.BoardHeight/2, "YOU HAVE COMPLETED THE GAME!", style)
	drawTextCentered(s, game.BoardHeight/2+2, "ESC = Quit", style)

	s.Show()
}
