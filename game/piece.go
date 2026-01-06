package game

import "math/rand"

type Piece struct {
	ID       int
	Shape    [][]int
	X, Y     int
	Rotation int // 0..3
}

type ShapeDef struct {
	ID    int
	Shape [][]int
}

var shapeDefs = []ShapeDef{
	{PieceI, [][]int{{1, 1, 1, 1}}},
	{PieceO, [][]int{{1, 1}, {1, 1}}},
	{PieceT, [][]int{{0, 1, 0}, {1, 1, 1}}},
	{PieceL, [][]int{{1, 0}, {1, 0}, {1, 1}}},
	{PieceJ, [][]int{{0, 1}, {0, 1}, {1, 1}}},
	{PieceS, [][]int{{0, 1, 1}, {1, 1, 0}}},
	{PieceZ, [][]int{{1, 1, 0}, {0, 1, 1}}},
}

const (
	PieceI = 1
	PieceO = 2
	PieceT = 3
	PieceL = 4
	PieceJ = 5
	PieceS = 6
	PieceZ = 7
)

func rotate90(shape [][]int) [][]int {
	h := len(shape)
	w := len(shape[0])

	rotated := make([][]int, w)
	for i := range rotated {
		rotated[i] = make([]int, h)
	}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			rotated[x][h-1-y] = shape[y][x]
		}
	}

	return rotated
}

func RotatedShape(base [][]int, rotation int) [][]int {
	shape := base
	for i := 0; i < rotation; i++ {
		shape = rotate90(shape)
	}
	return shape
}

func NewPiece() Piece {
	def := shapeDefs[rand.Intn(len(shapeDefs))]
	rotation := rand.Intn(4)

	rot := RotatedShape(def.Shape, rotation)

	return Piece{
		ID:       def.ID,
		Shape:    rot,
		X:        BoardWidth/2 - len(rot[0])/2,
		Y:        0,
		Rotation: rotation,
	}
}

func (p *Piece) Rotate() [][]int {
	w := len(p.Shape[0])
	h := len(p.Shape)

	newShape := make([][]int, w)
	for i := range newShape {
		newShape[i] = make([]int, h)
		for j := range h {
			newShape[i][j] = p.Shape[h-j-1][i]
		}
	}
	return newShape
}

func cloneShape(s [][]int) [][]int {
	c := make([][]int, len(s))
	for i := range s {
		c[i] = make([]int, len(s[i]))
		copy(c[i], s[i])
	}
	return c
}
