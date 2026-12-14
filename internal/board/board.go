// Package board is a native port of the Williams first-generation board as
// Sinistar uses it (MAME "williams" driver, sinistar_upright): a 6809E at
// 1 MHz with the SC1 blitter, 48K of bitmap video RAM, three 6821 PIAs and
// the sound board, a 6808 with an 8-bit DAC and the HC-55516 speech chip.
package board

import (
	"image/color"

	"github.com/darkuni/sinistar-arcade-recomp/internal/assets"
	"github.com/darkuni/sinistar-arcade-recomp/internal/m6800"
	"github.com/darkuni/sinistar-arcade-recomp/internal/m6809"
	"github.com/darkuni/sinistar-arcade-recomp/internal/pia"
)

const (
	MainClock  = 1000000 // 12 MHz / 3 / 4
	SoundClock = 894886  // 3.579545 MHz / 4
	Lines      = 260     // 15625 Hz lines, 60.1 frames a second
	LineCycles = MainClock / 15625

	// visible picture (MAME visarea 6..297 x 7..246)
	X0, Y0 = 6, 7
	W, H   = 292, 240

	SampleRate = 48000
)

// IN1 (PIA 0 port B), active high.
const (
	Fire     = 0x01
	Sinibomb = 0x02
	Start1   = 0x10
	Start2   = 0x20
)

// IN2 (PIA 1 port A), active high.
const (
	AutoUp  = 0x01
	Advance = 0x02
	Coin3   = 0x04
	HSReset = 0x08
	Coin1   = 0x10
	Coin2   = 0x20
	Tilt    = 0x40
)

// Board is the whole machine.
type Board struct {
	cpu  m6809.CPU
	snd  m6800.CPU
	pia  [3]*pia.PIA
	main []byte // ROM image ($0000-$8fff, $e000-$ffff)
	sndR []byte

	VRAM   [0xc000]byte
	SRAM   [0x1000]byte // $d000-$dfff
	NVRAM  [0x400]byte  // $cc00-$cfff, 4 bits used
	sndRAM [0x100]byte
	pal    [16]byte

	romView bool
	window  bool
	bl      blitter

	NVDirty bool

	// inputs
	StickX, StickY int  // -3 .. 3 each (49-way joystick: left/up negative)
	IN1, IN2       byte // active high

	line  int
	debt  int // main CPU cycles owed (blitter stalls)
	sdebt float64

	// sound
	dac       byte
	cvsd      cvsd
	samples   []float32
	sampFrac  float64
	sndCycles float64

	// Frame is the visible picture, one palette byte (BBGGGRRR) a pixel,
	// row by row, W x H, in the board's own (landscape) orientation.
	Frame [W * H]byte

	// Hooks for research and the stats tracker.
	OnWrite func(a uint16, v byte)
	OnPC    map[uint16]func()
}

// New builds a board around a ROM set.
func New(r *assets.ROMs) *Board {
	b := &Board{main: r.Main, sndR: r.Sound}
	b.cpu.Bus = mainBus{b}
	b.snd.Bus = soundBus{b}
	for i := range b.pia {
		b.pia[i] = pia.New()
	}
	p0, p1, p2 := b.pia[0], b.pia[1], b.pia[2]
	p0.ReadA = b.read49
	p0.ReadB = func() byte { return b.IN1 }
	p1.ReadA = func() byte { return b.IN2 }
	p1.WriteB = func(v byte) { b.soundCommand(v | 0xc0) }
	p1.IRQA = func(bool) { b.cpu.IRQ = p1.IRQLevel() }
	p1.IRQB = func(bool) { b.cpu.IRQ = p1.IRQLevel() }
	p2.WriteA = func(v byte) { b.dac = v }
	p2.IRQA = func(bool) { b.snd.IRQ = p2.IRQLevel() }
	p2.IRQB = func(bool) { b.snd.IRQ = p2.IRQLevel() }
	p2.CA2Out = func(l bool) { b.cvsd.digit = l }
	p2.CB2Out = func(l bool) { b.cvsd.clock(l) }
	b.bl.b = b
	b.Reset()
	return b
}

// Reset is the power-on / reset button. Battery RAM is kept.
func (b *Board) Reset() {
	for _, p := range b.pia {
		p.Reset()
	}
	b.romView, b.window = false, false
	b.bl = blitter{b: b}
	b.cvsd.reset()
	b.soundCommand(0xff)
	b.cpu.Reset()
	b.snd.Reset()
	b.line = 0
}

// read49 is the 49-way joystick: 7 positions an axis, 4 bits each.
func (b *Board) read49() byte {
	tr := [7]byte{0x0, 0x4, 0x6, 0x7, 0xb, 0x9, 0x8}
	cl := func(v int) int {
		if v < -3 {
			return 0
		}
		if v > 3 {
			return 6
		}
		return v + 3
	}
	// MAME: Y is PORT_REVERSE, so up reads as the high end
	return tr[cl(b.StickX)]<<4 | tr[cl(-b.StickY)]
}

func (b *Board) soundCommand(v byte) {
	b.pia[2].PortBIn(v)
	b.pia[2].CB1(v != 0xff)
}

// ---- main CPU bus ----

type mainBus struct{ b *Board }

func (m mainBus) Read(a uint16) byte { return m.b.read(a) }
func (m mainBus) Write(a uint16, v byte) {
	m.b.write(a, v)
}

func (b *Board) read(a uint16) byte {
	switch {
	case a < 0x9000:
		if b.romView {
			return b.main[a]
		}
		return b.VRAM[a]
	case a < 0xc000:
		return b.VRAM[a]
	case a >= 0xe000:
		return b.main[a]
	case a >= 0xd000:
		return b.SRAM[a-0xd000]
	case a >= 0xcc00:
		return b.NVRAM[a-0xcc00]
	case a >= 0xcb00:
		if b.line < 0x100 {
			return byte(b.line) & 0xfc
		}
		return 0xfc
	case a >= 0xc800 && a < 0xc900:
		switch a & 0x0c {
		case 0x04:
			return b.pia[0].Read(byte(a & 3))
		case 0x0c:
			return b.pia[1].Read(byte(a & 3))
		}
	}
	return 0
}

func (b *Board) write(a uint16, v byte) {
	if b.OnWrite != nil {
		b.OnWrite(a, v)
	}
	switch {
	case a < 0xc000:
		b.VRAM[a] = v
	case a >= 0xe000:
	case a >= 0xd000:
		b.SRAM[a-0xd000] = v
	case a >= 0xcc00:
		if b.NVRAM[a-0xcc00] != v|0xf0 {
			b.NVRAM[a-0xcc00] = v | 0xf0
			b.NVDirty = true
		}
	case a >= 0xcb00:
		// $cbff: watchdog (not modelled)
	case a >= 0xca00:
		b.bl.write(a&7, v)
	case a >= 0xc900:
		b.romView = v&1 != 0
		b.window = v&4 != 0
	case a >= 0xc800:
		switch a & 0x0c {
		case 0x04:
			b.pia[0].Write(byte(a&3), v)
		case 0x0c:
			b.pia[1].Write(byte(a&3), v)
		}
	case a < 0xc400:
		b.pal[a&15] = v
	}
}

// ---- sound CPU bus ----

type soundBus struct{ b *Board }

func (s soundBus) Read(a uint16) byte {
	b := s.b
	switch {
	case a < 0x100:
		return b.sndRAM[a]
	case a&0x7ffc == 0x0400:
		return b.pia[2].Read(byte(a & 3))
	case a >= 0xb000:
		return b.sndR[a]
	}
	return 0
}
func (s soundBus) Write(a uint16, v byte) {
	b := s.b
	switch {
	case a < 0x100:
		b.sndRAM[a] = v
	case a&0x7ffc == 0x0400:
		b.pia[2].Write(byte(a&3), v)
	}
}

// ---- running ----

// RunFrame runs one video frame (260 lines) and renders the picture.
func (b *Board) RunFrame() {
	for l := 0; l < Lines; l++ {
		b.line = l
		// VA11 into PIA 1 CB1 every 32 lines; COUNT240 into CA1
		if l%32 == 0 && l != 256 {
			b.pia[1].CB1(l&0x20 != 0)
		}
		if l == 0 || l == 240 {
			b.pia[1].CA1(l >= 240)
		}
		b.debt += LineCycles
		for b.debt > 0 {
			if b.OnPC != nil {
				if f := b.OnPC[b.cpu.PC]; f != nil {
					f()
				}
			}
			b.debt -= b.cpu.Step()
		}
		b.runSound(float64(SoundClock) / 15625)
		if l >= Y0 && l < Y0+H {
			b.renderLine(l)
		}
	}
}

func (b *Board) runSound(cycles float64) {
	b.sdebt += cycles
	step := float64(SoundClock) / SampleRate
	for b.sdebt > 0 {
		n := b.snd.Step()
		b.sdebt -= float64(n)
		b.sndCycles += float64(n)
		for b.sndCycles >= step {
			b.sndCycles -= step
			d := (float32(b.dac) - 128) / 128 * 0.4
			s := float32(b.cvsd.out) / 32768 * 0.8
			v := (d + s) * 0.7
			b.samples = append(b.samples, v, v) // the cabinet's one speaker, as stereo pairs
		}
	}
}

// DrainSamples returns the samples made since the last call, as
// interleaved stereo pairs (both sides the same).
func (b *Board) DrainSamples() []float32 {
	s := b.samples
	b.samples = nil
	return s
}

func (b *Board) renderLine(l int) {
	o := (l - Y0) * W
	for x := 0; x < W; x += 2 {
		px := X0 + x
		v := b.VRAM[(px/2)*256+l]
		b.Frame[o+x] = b.pal[v>>4]
		b.Frame[o+x+1] = b.pal[v&15]
	}
}

// Palette maps a palette byte (BBGGGRRR) to a colour, by the board's
// resistor weights.
func Palette() *[256]color.RGBA { return &palette }

var palette = func() (p [256]color.RGBA) {
	g := func(rs ...float64) []float64 {
		w := make([]float64, len(rs))
		for i, r := range rs {
			w[i] = 1 / r
		}
		return w
	}
	rg, bl := g(1200, 560, 330), g(560, 330)
	tot := rg[0] + rg[1] + rg[2]
	c := func(w []float64, bits ...int) uint8 {
		s := 0.0
		for i, v := range bits {
			if v != 0 {
				s += w[i]
			}
		}
		return uint8(s/tot*255 + 0.5)
	}
	for i := 0; i < 256; i++ {
		bit := func(n int) int { return i >> n & 1 }
		p[i] = color.RGBA{c(rg, bit(0), bit(1), bit(2)), c(rg, bit(3), bit(4), bit(5)), c(bl, bit(6), bit(7)), 255}
	}
	return
}()

// Peek reads main CPU memory without side effects on devices.
func (b *Board) Peek(a uint16) byte {
	switch {
	case a < 0xc000:
		return b.VRAM[a]
	case a >= 0xe000:
		return b.main[a]
	case a >= 0xd000:
		return b.SRAM[a-0xd000]
	case a >= 0xcc00:
		return b.NVRAM[a-0xcc00]
	}
	return 0
}

// PC is the main CPU's program counter.
func (b *Board) PC() uint16 { return b.cpu.PC }

// CPU exposes the main CPU registers (research tools).
func (b *Board) CPU() *m6809.CPU { return &b.cpu }

// SpeechPeak is the largest speech chip output seen (tests).
func (b *Board) SpeechPeak() int32 { return b.cvsd.peak }
