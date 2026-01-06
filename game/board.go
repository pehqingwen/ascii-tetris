package game

func (g *Game) Collision(px, py int, shape [][]int) bool {
	for y := range shape {
		for x := range shape[y] {
			if shape[y][x] == 0 {
				continue
			}
			bx := px + x
			by := py + y

			if bx < 0 || bx >= BoardWidth || by >= BoardHeight {
				return true
			}
			if by >= 0 && g.Board[by][bx] != 0 {
				return true
			}
		}
	}
	return false
}

func (g *Game) ClearLines() int {
	cleared := 0

	for y := BoardHeight - 1; y >= 0; y-- {
		full := true
		for x := 0; x < BoardWidth; x++ {
			if g.Board[y][x] == 0 {
				full = false
				break
			}
		}

		if full {
			cleared++
			// Move everything down
			for ty := y; ty > 0; ty-- {
				copy(g.Board[ty], g.Board[ty-1])
			}
			for x := 0; x < BoardWidth; x++ {
				g.Board[0][x] = 0
			}
			y++ // re-check same row
		}
	}

	return cleared
}
