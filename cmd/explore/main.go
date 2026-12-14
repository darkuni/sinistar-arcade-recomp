// Command explore runs Sinistar headless for research: it saves the raw
// (landscape) frame and a RAM dump at the frames asked for, and logs main
// CPU writes ($WATCH, hex addresses or ranges) and routine calls ($TRACE).
//
//	explore <roms> <outprefix> frame ...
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
)

func main() {
	roms, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b := board.New(roms)
	want := map[int]bool{}
	last := 0
	for _, a := range os.Args[3:] {
		n, _ := strconv.Atoi(a)
		want[n] = true
		last = max(last, n)
	}
	pal := board.Palette()
	img := image.NewRGBA(image.Rect(0, 0, board.W, board.H))
	ns := 0
	f := 0
	watchWrites(b, &f)
	tracePC(b, &f)
	for f = 0; f <= last; f++ {
		b.IN1, b.IN2 = 0, 0
		b.StickX, b.StickY = 0, 0
		if f >= 800 && f < 806 {
			b.IN2 |= board.Advance
		}
		if f >= 1300 && f < 1306 {
			b.IN2 |= board.Coin1
		}
		if f >= 1400 && f < 1406 {
			b.IN1 |= board.Start1
		}
		if f > 1500 {
			r := uint32(f/45) * 2654435761
			b.StickX = int(r>>8%7) - 3
			b.StickY = int(r>>16%7) - 3
			if f%30 < 20 {
				b.IN1 |= board.Sinibomb
			}
			if f%10 < 3 {
				b.IN1 |= board.Fire
			}
		}
		b.RunFrame()
		ns += len(b.DrainSamples())
		if want[f] {
			for i, v := range b.Frame {
				img.Set(i%board.W, i/board.W, pal[v])
			}
			o, _ := os.Create(fmt.Sprintf("%s%05d.png", os.Args[2], f))
			png.Encode(o, img)
			o.Close()
			dumpRAM(b, fmt.Sprintf("%s%05d.ram", os.Args[2], f))
			fmt.Println(f, "pc", fmt.Sprintf("%04x", b.PC()), "samples", ns)
		}
	}
}
