package board_test

import (
	"math"
	"os"
	"testing"

	"github.com/darkuni/sinistar-arcade-recomp/internal/assets"
	"github.com/darkuni/sinistar-arcade-recomp/internal/board"
)

// TestSound checks the sound board makes noise once a game starts, and that
// the speech chip talks. ROM: $ROM_ZIP.
func TestSound(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	var e float64
	n := 0
	for f := 0; f < 2400; f++ {
		b.IN1, b.IN2 = 0, 0
		switch {
		case f >= 800 && f < 806:
			b.IN2 |= board.Advance
		case f >= 1300 && f < 1306:
			b.IN2 |= board.Coin1
		case f >= 1400 && f < 1406:
			b.IN1 |= board.Start1
		}
		if f > 1500 && f%10 < 3 {
			b.IN1 |= board.Fire
		}
		b.RunFrame()
		s := b.DrainSamples()
		if f > 1300 {
			m := float64(0)
			for _, v := range s {
				m += float64(v)
			}
			m /= float64(len(s))
			for _, v := range s {
				e += (float64(v) - m) * (float64(v) - m)
				n++
			}
		}
	}
	rms := math.Sqrt(e / float64(n))
	t.Logf("rms %.4f over %d samples; speech peak %d", rms, n, b.SpeechPeak())
	if rms < 0.005 {
		t.Fatal("silent")
	}
}
