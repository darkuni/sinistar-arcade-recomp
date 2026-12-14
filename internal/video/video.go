// Package video turns the board's 292x240 frame into the pictures the player
// sees: the original upright (portrait) screen or the widescreen layout.
package video

import (
	"image"
	"image/color"
)

// Upright picture: the board's frame turned 90 degrees anticlockwise (MAME
// ROT270), 240 wide and 292 tall.
const (
	ScreenW = 240
	ScreenH = 292
	boardW  = 292
)

// Upright converts a board frame (palette bytes) into the upright picture.
func Upright(dst *image.RGBA, frame []byte, pal *[256]color.RGBA) {
	for uy := 0; uy < ScreenH; uy++ {
		do := uy * dst.Stride
		x := boardW - 1 - uy
		for ux := 0; ux < ScreenW; ux++ {
			c := pal[frame[ux*boardW+x]]
			dst.Pix[do], dst.Pix[do+1], dst.Pix[do+2], dst.Pix[do+3] = c.R, c.G, c.B, 255
			do += 4
		}
	}
}

// The upright picture is the read-outs and the scanner (rows 0-63), a blue
// rule (64-65) and the playfield (66-291).
const (
	FieldTop = 66
	FieldH   = ScreenH - FieldTop // 226
)

// Widescreen layout: a 520x292 (16:9) canvas with 140 pixel side bars.
// In play, the playfield sits in the middle without the read-outs, and the
// player read-outs and the scanner move into the side bars; any other
// screen (the attract mode, the high score tables) is shown whole.
const (
	LandW  = 520
	LandH  = 292
	SideW  = 140
	FieldY = (LandH - FieldH) / 2
	RightX = SideW + ScreenW

	LeftStatsY  = 132 // where the stats panels start
	RightStatsY = 56
)

type Rect struct{ X, Y, W, H int }

// Pieces of the upright picture's top.
var (
	HudP1      = Rect{8, 12, 68, 38}   // player 1: sinibombs, score, bonus, ships
	HudP2      = Rect{168, 12, 68, 38} // player 2
	HudScanner = Rect{78, 0, 87, 64}   // the long-range scanner
)

// Blit copies src rectangle r to (dx, dy) in dst.
func Blit(dst, src *image.RGBA, r Rect, dx, dy int) {
	for y := 0; y < r.H; y++ {
		so := src.PixOffset(r.X, r.Y+y)
		do := dst.PixOffset(dx, dy+y)
		copy(dst.Pix[do:do+r.W*4], src.Pix[so:so+r.W*4])
	}
}

// Fill paints a rectangle.
func Fill(dst *image.RGBA, r Rect, c color.RGBA) {
	for y := r.Y; y < r.Y+r.H; y++ {
		o := dst.PixOffset(r.X, y)
		for x := 0; x < r.W; x++ {
			dst.Pix[o+4*x], dst.Pix[o+4*x+1], dst.Pix[o+4*x+2], dst.Pix[o+4*x+3] = c.R, c.G, c.B, c.A
		}
	}
}

var (
	black   = color.RGBA{0, 0, 0, 255}
	divider = color.RGBA{40, 40, 110, 255}
)

// InPlay reports whether the upright picture is the play screen: the blue
// rule under the read-outs runs the full width.
func InPlay(up *image.RGBA) bool {
	for _, x := range []int{0, 40, 120, 200, ScreenW - 1} {
		o := up.PixOffset(x, FieldTop-2)
		r, g, b := up.Pix[o], up.Pix[o+1], up.Pix[o+2]
		if b < 120 || r > 80 || g > 80 {
			return false
		}
	}
	return true
}

// Landscape builds the widescreen picture from the upright one.
func Landscape(dst, up *image.RGBA) {
	Fill(dst, Rect{0, 0, LandW, LandH}, black)
	if InPlay(up) {
		Blit(dst, up, Rect{0, FieldTop, ScreenW, FieldH}, SideW, FieldY)
		Blit(dst, up, HudP1, (SideW-HudP1.W)/2, 6)
		Blit(dst, up, HudScanner, (SideW-HudScanner.W)/2, 56)
		Blit(dst, up, HudP2, RightX+1+(SideW-1-HudP2.W)/2, 6)
	} else {
		Blit(dst, up, Rect{0, 0, ScreenW, ScreenH}, SideW, 0)
	}
	for y := 0; y < LandH; y++ {
		dst.SetRGBA(SideW-1, y, divider)
		dst.SetRGBA(RightX, y, divider)
	}
}
