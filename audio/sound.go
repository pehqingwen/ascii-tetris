package audio

import (
	"os"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/speaker"
	"github.com/faiface/beep/wav"
)

var sampleRate = beep.SampleRate(44100)

func Init() {
	speaker.Init(
		sampleRate,
		sampleRate.N(time.Second/10),
	)
}

func PlaySound(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}

	streamer, _, err := wav.Decode(f)
	if err != nil {
		_ = f.Close()
		return
	}

	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		streamer.Close()
		f.Close()
	})))
}
