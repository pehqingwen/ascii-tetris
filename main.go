package main

import (
	"time"
	"math/rand"

	"ascii-tetris/game"
	"ascii-tetris/render"
	"ascii-tetris/audio"
	"github.com/gdamore/tcell/v2"
)

var levelScores = map[int]int{
	1: 100,
	2: 300,
	3: 500,
	4: 800,
}

const linesPerLevel = 10
const maxLevel = 4

func gameOver(screen tcell.Screen, input chan *tcell.EventKey) bool {
	screen.Clear()

	style := tcell.StyleDefault.Foreground(tcell.ColorRed).Bold(true)

	drawTextCentered(screen, game.BoardHeight/2-1, "GAME OVER", style)
	drawTextCentered(screen, game.BoardHeight/2+1, "R = Restart | ESC = Quit", style)
	screen.Show()

	for {
		ev := <-input
		switch ev.Key() {
		case tcell.KeyEscape:
			return false
		case tcell.KeyRune:
			if ev.Rune() == 'r' || ev.Rune() == 'R' {
				return true
			}
		}
	}
}

func drawTextCentered(s tcell.Screen, y int, text string, style tcell.Style) {
	screenWidth, _ := s.Size()
	x := (screenWidth - len(text)) / 2
	for i, r := range text {
		s.SetContent(x+i, y, r, nil, style)
	}
}

func drawBlockChar(s tcell.Screen, x, y int, char rune, style tcell.Style) {
	s.SetContent(x*2, y, char, nil, style)
	s.SetContent(x*2+1, y, char, nil, style)
}

func main() {
	screen, _ := tcell.NewScreen()
	screen.Init()
	defer screen.Fini()
	running := true
	rand.Seed(time.Now().UnixNano())
	paused := false
	audio.Init()

	g := game.New()
	
	input := make(chan *tcell.EventKey)
	go func() {
		for {
			if ev, ok := screen.PollEvent().(*tcell.EventKey); ok {
				input <- ev
			}
		}
	}()

	interval := g.FallInterval()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	handleLock := func(lines int) {
	if lines > 0 {
		g.Score += lines * levelScores[g.Level]
		g.LinesCleared += lines
		audio.PlaySound("audio/chime.wav")
	}

	if g.Score > g.HighScore {
		g.HighScore = g.Score
		g.NewHighScoreFlash = 1
		game.SaveHighScore(g.HighScore)
	}

	for g.LinesCleared >= 10 {
		g.LinesCleared -= 10
		g.Level++
		if g.Level > maxLevel {
			render.DrawGameFinished(screen)
			for {
			ev := <-input
				if ev.Key() == tcell.KeyEscape {
					running = false
					return
				}
			}
		}
	}

	newInterval := g.FallInterval()
	if newInterval != interval {
		ticker.Stop()
		ticker = time.NewTicker(newInterval)
		interval = newInterval
	}

	g.Piece = g.NextPiece
	g.Piece.X = game.BoardWidth/2 - len(g.Piece.Shape[0])/2
	g.Piece.Y = 0

	g.NextPiece = game.NewPiece()

	if g.Collision(g.Piece.X, g.Piece.Y, g.Piece.Shape) {
		restart := gameOver(screen, input)
		if restart {
			for len(input) > 0 {
				<-input
			}
			g = game.New()
		} else {
			running = false
		}
	}
}

	for running {
		select {
		case <-ticker.C:
			if paused {
				break // skip gravity while paused
			}
			if g.Collision(g.Piece.X, g.Piece.Y+1, g.Piece.Shape) {
				lines := g.LockPiece()
				handleLock(lines)
			} else {
				g.Piece.Y++
			}

		case ev := <-input:
			// Toggle pause with P/p
			if ev.Key() == tcell.KeyRune {
				r := ev.Rune()
				if r == 'p' || r == 'P' {
					paused = !paused
					// (optional) flush buffered inputs so nothing "fires" on unpause
					for len(input) > 0 {
						<-input
					}
					break
				}
			}

			// While paused, ignore everything else (except ESC)
			if paused {
				if ev.Key() == tcell.KeyEscape {
					running = false
				}
				break
			}
			switch ev.Key() {
			case tcell.KeyLeft:
				if !g.Collision(g.Piece.X-1, g.Piece.Y, g.Piece.Shape) {
					g.Piece.X--
				}
			case tcell.KeyRight:
				if !g.Collision(g.Piece.X+1, g.Piece.Y, g.Piece.Shape) {
					g.Piece.X++
				}
			case tcell.KeyUp:
				newShape := game.RotatedShape(g.Piece.Shape, 1)

				if !g.Collision(g.Piece.X, g.Piece.Y, newShape) {
					g.Piece.Shape = newShape
					g.Piece.Rotation = (g.Piece.Rotation + 1) % 4
				}
			case tcell.KeyDown:
				// Soft drop: move down once
	 			if !g.Collision(g.Piece.X, g.Piece.Y+1, g.Piece.Shape) {
		   			g.Piece.Y++
				} else {
					lines := g.LockPiece()
					handleLock(lines)
				}
			case tcell.KeyRune:
    			if ev.Rune() == ' ' {
        			drop := 0
					audio.PlaySound("audio/drop.wav")
					for !g.Collision(g.Piece.X, g.Piece.Y+1, g.Piece.Shape) {
						g.Piece.Y++
						drop++
					}
					lines := g.LockPiece()
					handleLock(lines)
    			}
			case tcell.KeyEscape:
    			running = false
			}
		}

		render.Draw(screen, g, paused)
	}
}
