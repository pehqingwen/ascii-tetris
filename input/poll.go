package input

import (
	"github.com/gdamore/tcell/v2"
)

func pollInput(input chan *tcell.EventKey) {
	for {
		ev := screen.PollEvent()
		if key, ok := ev.(*tcell.EventKey); ok {
			input <- key
		}
	}
}
