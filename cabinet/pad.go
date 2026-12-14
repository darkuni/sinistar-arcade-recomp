package cabinet

import "github.com/hajimehoshi/ebiten/v2"

// Gamepad (standard layout: Xbox / PlayStation / Switch Pro / Steam Deck).
//
//	D-pad or left stick   fly (the stick is analog: 7 positions an axis)
//	A                     fire
//	B                     sinibomb
//	Select (Back)         insert coin (on release)
//	Start                 1 player start
//	X or Y                2 player start
//	Right bumper          change view
//	Left bumper           Sinistar+ panels on / off
//	Right stick click     reset the machine
//	Select + Start held   quit (about one second)
type padState struct {
	sx, sy         int // the 49-way stick, -3 .. 3 an axis
	fire, bomb     bool
	start1, start2 bool
	coin           bool // one-frame pulse
	view           bool // one-frame pulse
	plus           bool // one-frame pulse
	reset          bool // one-frame pulse
	quit           bool
}

func (t *padTracker) poll() padState {
	var s padState
	var sel, start, view, lb, rs bool
	ids := ebiten.AppendGamepadIDs(nil)
	t.connected = false
	for _, id := range ids {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		t.connected = true
		b := func(btn ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(id, btn) }
		ax := func(a ebiten.StandardGamepadAxis) float64 { return ebiten.StandardGamepadAxisValue(id, a) }
		hx := ax(ebiten.StandardGamepadAxisLeftStickHorizontal)
		hy := ax(ebiten.StandardGamepadAxisLeftStickVertical)
		if x, y := stick49(hx), stick49(hy); x != 0 || y != 0 {
			s.sx, s.sy = x, y
		}
		if b(ebiten.StandardGamepadButtonLeftLeft) {
			s.sx = -3
		}
		if b(ebiten.StandardGamepadButtonLeftRight) {
			s.sx = 3
		}
		if b(ebiten.StandardGamepadButtonLeftTop) {
			s.sy = -3
		}
		if b(ebiten.StandardGamepadButtonLeftBottom) {
			s.sy = 3
		}
		s.fire = s.fire || b(ebiten.StandardGamepadButtonRightBottom)
		s.bomb = s.bomb || b(ebiten.StandardGamepadButtonRightRight)
		sel = sel || b(ebiten.StandardGamepadButtonCenterLeft)
		start = start || b(ebiten.StandardGamepadButtonCenterRight)
		view = view || b(ebiten.StandardGamepadButtonFrontTopRight)
		lb = lb || b(ebiten.StandardGamepadButtonFrontTopLeft)
		rs = rs || b(ebiten.StandardGamepadButtonRightStick)
		if b(ebiten.StandardGamepadButtonRightLeft) || b(ebiten.StandardGamepadButtonRightTop) {
			s.start2 = true
		}
	}
	s.start1, s.coin, s.quit = t.buttons(sel, start)
	if sel && start {
		s.start2 = false
	}
	s.view = view && !t.prevView
	t.prevView = view
	s.plus = lb && !t.prevLB
	t.prevLB = lb
	s.reset = rs && !t.prevRS
	t.prevRS = rs
	return s
}

// stick49 turns an analog axis (-1 .. 1) into the 49-way stick's 7
// positions, with a small dead zone.
func stick49(v float64) int {
	switch {
	case v < -0.80:
		return -3
	case v < -0.50:
		return -2
	case v < -0.20:
		return -1
	case v > 0.80:
		return 3
	case v > 0.50:
		return 2
	case v > 0.20:
		return 1
	}
	return 0
}
