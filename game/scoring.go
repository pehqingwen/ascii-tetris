package game

import (
	"os"
	"strconv"
	"strings"
)

func LoadHighScore() int {
	data, err := os.ReadFile("highscore.txt")
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0
	}
	return n
}

func SaveHighScore(hs int) {
	_ = os.WriteFile("highscore.txt", []byte(strconv.Itoa(hs)), 0644)
}
