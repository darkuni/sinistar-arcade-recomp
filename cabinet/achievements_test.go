package cabinet

import (
	"os"
	"testing"

	"github.com/darkuni/sinistar-arcade-recomp/internal/achieve"
	"github.com/darkuni/sinistar-arcade-recomp/internal/assets"
	"github.com/darkuni/sinistar-arcade-recomp/internal/board"
	"github.com/darkuni/sinistar-arcade-recomp/internal/stats"
)

// TestAchievementsPlay runs a scripted game (random flying and firing) and lists what
// unlocks, and when. ROM: $ROM_ZIP.
func TestAchievementsPlay(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	a := &Cabinet{b: b, tr: stats.New()}
	a.tr.Attach(b)
	a.ach = achieve.New(achievementGame, achievementList, nil)
	for f := 0; f < 30000; f++ {
		b.IN1, b.IN2, b.StickX, b.StickY = 0, 0, 0, 0
		switch {
		case f >= 800 && f < 806:
			b.IN2 |= board.Advance // factory settings restored: carry on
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
			if f%30 < 20 {
				b.IN1 |= board.Sinibomb
			}
		}
		b.RunFrame()
		b.DrainSamples()
		a.tr.Frame()
		before := map[int]bool{}
		for _, d := range achievementList {
			before[d.ID] = a.ach.Has(d.ID)
		}
		a.updateAchievements()
		for _, d := range achievementList {
			if a.ach.Has(d.ID) && !before[d.ID] {
				t.Logf("frame %5d score %d: %s", f, a.tr.Score(), d.Title)
			}
		}
		if f%6000 == 5999 {
			t.Logf("frame %d counts %+v", f, a.tr.Game)
		}
	}
	t.Logf("all time %+v", a.tr.Life)
	n, total, p, all := a.ach.Count()
	t.Logf("%d / %d achievements, %d / %d points", n, total, p, all)
	if a.tr.Life.Games != 1 || a.tr.Life.Deaths != 3 || a.tr.Life.Workers == 0 {
		t.Fatalf("want 1 game, 3 ships lost and some workers: %+v", a.tr.Life)
	}
}
