package render

import "github.com/gdamore/tcell/v2"

var Screen tcell.Screen

func InitScreen() {
	s, err := tcell.NewScreen()
	if err != nil {
		panic(err)
	}
	if err := s.Init(); err != nil {
		panic(err)
	}
	Screen = s
}
