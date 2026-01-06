package input

import "github.com/gdamore/tcell/v2"

type Action int

const (
	None Action = iota
	MoveLeft
	MoveRight
	Rotate
	SoftDrop
	HardDrop
	Hold
	Pause
	Quit
)

func MapKey(ev *tcell.EventKey) Action {
	switch ev.Key() {
	case tcell.KeyLeft:
		return MoveLeft
	case tcell.KeyRight:
		return MoveRight
	case tcell.KeyUp:
		return Rotate
	case tcell.KeyDown:
		return SoftDrop
	case tcell.KeyEscape:
		return Quit
	}

	switch ev.Rune() {
	case ' ':
		return HardDrop
	case 'c', 'C':
		return Hold
	case 'p', 'P':
		return Pause
	}

	return None
}
