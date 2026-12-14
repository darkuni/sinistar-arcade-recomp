package stats

import (
	"fmt"
	"image"
	"image/color"

	"github.com/darkuni/sinistar-arcade-recomp/internal/video"
)

var (
	ColLabel = color.RGBA{120, 220, 90, 255}
	ColValue = color.RGBA{255, 255, 255, 255}
	ColHot   = color.RGBA{255, 220, 60, 255}
	ColDim   = color.RGBA{120, 130, 120, 255}
	ColRed   = color.RGBA{235, 60, 50, 255}
	colDark  = color.RGBA{45, 55, 45, 255}
)

func num(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// bar draws a small progress bar, full = w pixels.
func bar(dst *image.RGBA, x, y, w int, frac float64, c color.RGBA) {
	video.Fill(dst, video.Rect{X: x, Y: y, W: w, H: 3}, colDark)
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	if n := int(frac*float64(w) + 0.5); n > 0 {
		video.Fill(dst, video.Rect{X: x, Y: y, W: n, H: 3}, c)
	}
}

// DrawPanels draws the Sinistar+ read-outs in the side bars of the
// widescreen picture.
func DrawPanels(dst *image.RGBA, t *Tracker) {
	game := &t.Game

	// ---- left: this game ------------------------------------------------
	x, y := 6, video.LeftStatsY
	DrawText(dst, x, y, "THIS GAME", ColHot, 1)
	y += 9
	DrawText(dst, x, y, "SINISTARS DESTROYED", ColLabel, 1)
	DrawText(dst, x, y+7, num(game.Sinistars), ColValue, 2)
	y += 21
	line := func(label, value string, c color.RGBA) {
		DrawText(dst, x, y, label, ColDim, 1)
		DrawText(dst, video.SideW-6-TextWidth(value, 1), y, value, c, 1)
		y += 7
	}
	line("PIECES BLASTED", num(game.Pieces), ColHot)
	line("CRYSTALS", num(game.Crystals), ColValue)
	line("WORKERS", num(game.Workers), ColValue)
	line("WARRIORS", num(game.Warriors), ColValue)
	line("ROCK HITS", num(game.RockHits), ColValue)
	line("SHIPS LOST", num(game.Deaths), ColRed)
	y += 5
	DrawText(dst, x, y, "THIS SHIP", ColHot, 1)
	y += 9
	if t.Active {
		line("KILLS", num(t.LifeKills), ColValue)
		line("SINIBOMBS", num(t.Bombs()), ColHot)
		bar(dst, x, y, video.SideW-12, float64(t.Bombs())/20, ColHot)
	} else {
		DrawText(dst, x, y, "PRESS 5 FOR COIN", ColDim, 1)
		y += 7
		DrawText(dst, x, y, "1 OR 2 TO START", ColDim, 1)
	}

	// ---- right: all time ------------------------------------------------
	x, y = video.RightX+6, video.RightStatsY
	rline := func(label, value string, c color.RGBA) {
		DrawText(dst, x, y, label, ColDim, 1)
		DrawText(dst, video.LandW-6-TextWidth(value, 1), y, value, c, 1)
		y += 7
	}
	all := t.Total()
	DrawText(dst, x, y, "ALL TIME", ColHot, 1)
	y += 9
	rline("GAMES", num(all.Games), ColValue)
	rline("BEST SCORE", num(all.BestScore), ColHot)
	rline("SINISTARS", num(all.Sinistars), ColHot)
	rline("BEST IN A GAME", num(all.BestSinistars), ColValue)
	rline("PIECES BLASTED", num(all.Pieces), ColValue)
	rline("CRYSTALS", num(all.Crystals), ColValue)
	rline("MOST BOMBS", num(all.MostBombs), ColValue)
	rline("WORKERS", num(all.Workers), ColValue)
	rline("WARRIORS", num(all.Warriors), ColValue)
	rline("ROCK HITS", num(all.RockHits), ColValue)
	rline("SHIPS LOST", num(all.Deaths), ColValue)
}

// DrawToast shows a short message at the bottom centre of a picture.
func DrawToast(dst *image.RGBA, s string) {
	b := dst.Bounds()
	w := TextWidth(s, 1)
	x := (b.Dx() - w) / 2
	y := b.Dy() - 30
	for yy := y - 3; yy < y+8; yy++ {
		for xx := x - 4; xx < x+w+4; xx++ {
			if image.Pt(xx, yy).In(b) {
				dst.SetRGBA(xx, yy, color.RGBA{0, 0, 0, 255})
			}
		}
	}
	DrawText(dst, x, y, s, ColHot, 1)
}
