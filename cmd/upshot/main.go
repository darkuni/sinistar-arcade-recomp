// Command upshot runs Sinistar headless and saves pictures (Advance at 800
// for a fresh battery RAM, coin at 1300, start at 1400, then random flying
// and firing). WIDE=1 saves the widescreen layout with the panels.
//
//	upshot <roms> <outprefix> frame ...
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/darkuni/sinistar-arcade-recomp/internal/assets"
	"github.com/darkuni/sinistar-arcade-recomp/internal/board"
	"github.com/darkuni/sinistar-arcade-recomp/internal/stats"
	"github.com/darkuni/sinistar-arcade-recomp/internal/video"
)

func main() {
	roms, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b := board.New(roms)
	tr := stats.New()
	tr.Attach(b)
	land := image.NewRGBA(image.Rect(0, 0, video.LandW, video.LandH))
	up := image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH))
	want := map[int]bool{}
	last := 0
	for _, a := range os.Args[3:] {
		n, _ := strconv.Atoi(a)
		want[n] = true
		last = max(last, n)
	}
	for f := 0; f <= last; f++ {
		b.IN1, b.IN2, b.StickX, b.StickY = 0, 0, 0, 0
		switch {
		case f >= 800 && f < 806:
			b.IN2 |= board.Advance
		case f >= 1300 && f < 1306:
			b.IN2 |= board.Coin1
		case f >= 1400 && f < 1406:
			b.IN1 |= board.Start1
		}
		if f > 1500 {
			r := uint32(f/45) * 2654435761
			b.StickX = int(r>>8%7) - 3
			b.StickY = int(r>>16%7) - 3
			if f%10 < 3 {
				b.IN1 |= board.Fire
			}
		}
		b.RunFrame()
		b.DrainSamples()
		tr.Frame()
		if want[f] {
			video.Upright(up, b.Frame[:], board.Palette())
			o, _ := os.Create(fmt.Sprintf("%s%05d.png", os.Args[2], f))
			if os.Getenv("WIDE") != "" {
				video.Landscape(land, up)
				stats.DrawPanels(land, tr)
				png.Encode(o, land)
			} else {
				png.Encode(o, up)
			}
			o.Close()
		}
	}
}
