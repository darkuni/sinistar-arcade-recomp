package board

// The SC1 "special chip" blitter at $ca00-$ca07 (MAME williamsblitter).
// Sinistar's board clips blits to video RAM below $7400 when the window bit
// of $c900 is set.

const clipAddress = 0x7400

type blitter struct {
	b                    *Board
	control, solidColor  byte
	src, dst             uint16
	width, height        byte
	noEven, noOdd, solid bool
	fgOnly               bool
}

func (bl *blitter) write(r uint16, v byte) {
	switch r {
	case 0:
		bl.start(v)
	case 1:
		bl.solidColor = v
	case 2:
		bl.src = bl.src&0x00ff | uint16(v)<<8
	case 3:
		bl.src = bl.src&0xff00 | uint16(v)
	case 4:
		bl.dst = bl.dst&0x00ff | uint16(v)<<8
	case 5:
		bl.dst = bl.dst&0xff00 | uint16(v)
	case 6:
		bl.width = v
	case 7:
		bl.height = v
	}
}

func (bl *blitter) start(v byte) {
	bl.control = v
	bl.noEven = v&0x80 != 0
	bl.noOdd = v&0x40 != 0
	bl.solid = v&0x10 != 0
	bl.fgOnly = v&0x08 != 0
	w, h := int(bl.width^4), int(bl.height^4) // SC1: sizes are XORed with 4
	if w == 0 {
		w = 1
	}
	if h == 0 {
		h = 1
	}
	acc := bl.core(w, h)
	clk := 4
	if v&0x04 != 0 {
		clk += 4 * (acc + 2)
	} else {
		clk += 2 * (acc + 3)
	}
	bl.b.debt -= (clk + 3) / 4 // the CPU is halted while the blitter runs
}

func (bl *blitter) pixel(dst uint16, src byte) {
	b := bl.b
	var cur byte
	if dst < 0xc000 {
		cur = b.VRAM[dst]
	} else {
		cur = b.read(dst)
	}
	keep := byte(0xff)
	if bl.fgOnly && src&0xf0 == 0 {
		if bl.noEven {
			keep &= 0x0f
		}
	} else if !bl.noEven {
		keep &= 0x0f
	}
	if bl.fgOnly && src&0x0f == 0 {
		if bl.noOdd {
			keep &= 0xf0
		}
	} else if !bl.noOdd {
		keep &= 0xf0
	}
	cur &= keep
	if bl.solid {
		cur |= bl.solidColor &^ keep
	} else {
		cur |= src &^ keep
	}
	if !b.window || dst < clipAddress || dst >= 0xc000 {
		b.write(dst, cur)
	}
}

func (bl *blitter) core(w, h int) int {
	dst256 := bl.control&0x02 != 0
	src256 := bl.control&0x01 != 0
	sx, sy := uint16(1), uint16(w)
	if src256 {
		sx, sy = 0x100, 1
	}
	dx, dy := uint16(1), uint16(w)
	if dst256 {
		dx, dy = 0x100, 1
	}
	shift := bl.control&0x20 != 0
	acc, pix := 0, 0
	ss, ds := bl.src, bl.dst
	for y := 0; y < h; y++ {
		s, d := ss, ds
		for x := 0; x < w; x++ {
			raw := bl.b.read(s)
			if shift {
				pix = pix<<8 | int(raw)
				bl.pixel(d, byte(pix>>4))
			} else {
				bl.pixel(d, raw)
			}
			acc += 2
			s += sx
			d += dx
		}
		if dst256 {
			ds = ds&0xff00 | (ds+dy)&0xff
		} else {
			ds += dy
		}
		if src256 {
			ss = ss&0xff00 | (ss+sy)&0xff
		} else {
			ss += sy
		}
	}
	return acc
}
