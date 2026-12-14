package board

// cvsd is the Harris HC-55516 speech decoder (MAME hc55516), clocked by
// the sound CPU through PIA 2's CB2 with the data bit on CA2.
type cvsd struct {
	digit     bool
	lastClock bool
	shiftreg  int
	syl, intg int32
	out       int32
	peak      int32
}

func (c *cvsd) reset() {
	*c = cvsd{syl: 0x3f, peak: c.peak}
}

func sext10(v int32) int32 { return (v&0x3ff ^ 0x200) - 0x200 }

func (c *cvsd) clock(level bool) {
	if level == c.lastClock {
		return
	}
	c.lastClock = level
	bit := c.digit
	frozen := (c.intg >= 0x180 && !bit) || (c.intg <= -0x180 && bit)
	var sum int32
	if level { // rising edge: the active one
		c.shiftreg <<= 1
		if bit {
			c.shiftreg |= 1
		}
		if m := c.shiftreg & 7; m == 0 || m == 7 {
			if !frozen {
				c.syl += (^c.syl & 0xfc0) >> 6
			}
		} else if !frozen {
			c.syl += (^c.syl&0xfc0)>>6 + 0xfc1
		}
		c.syl &= 0xfff
		sum = sext10((^c.intg >> 4) + 1)
	} else {
		d := c.syl >> 6
		if d < 2 {
			d = 2
		}
		if c.shiftreg&1 != 0 {
			sum = sext10(^d + 1)
		} else {
			sum = sext10(d)
		}
	}
	if !frozen {
		c.intg = sext10(c.intg + sum)
	}
	c.out = c.intg<<6 | ((c.intg&0x3ff)^0x200)>>4
	if c.out > c.peak {
		c.peak = c.out
	}
}
