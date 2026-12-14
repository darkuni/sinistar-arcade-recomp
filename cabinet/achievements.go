package cabinet

import (
	"github.com/darkuni/sinistar-arcade-recomp/internal/achieve"
)

// Sinistar's achievements are MonroeWorld's own set. The counts come from
// the Sinistar+ tracker, which follows the game's own scoring calls.
const achievementGame = "sinistar"

var achievementList = []achieve.Def{
	{ID: 1, Title: "Crystal Clear", Desc: "Catch a crystal and make a sinibomb", Points: 3},
	{ID: 2, Title: "Bomb Bay Full", Desc: "Carry 20 sinibombs at once", Points: 10},
	{ID: 3, Title: "Union Buster", Desc: "Shoot 25 workers in one game", Points: 5},
	{ID: 4, Title: "Warrior Slayer", Desc: "Shoot 10 warriors in one game", Points: 10},
	{ID: 5, Title: "Chipping Away", Desc: "Blast a piece off the Sinistar with a sinibomb", Points: 5},
	{ID: 6, Title: "Beware, I Live... Not", Desc: "Destroy the Sinistar", Points: 25},
	{ID: 7, Title: "I Hunger... For More", Desc: "Destroy the Sinistar twice in one game", Points: 50},
	{ID: 8, Title: "Run, Coward? Never", Desc: "Destroy the Sinistar without losing a ship", Points: 50},
	{ID: 9, Title: "Rock Breaker", Desc: "Hit planetoids 200 times in one game", Points: 5},
	{ID: 10, Title: "Quarter Muncher", Desc: "Score 25,000", Points: 10},
	{ID: 11, Title: "Galactic Hero", Desc: "Score 100,000", Points: 50},
}

type achRun struct {
	started bool
}

// stockDIPs: the game's difficulty options live in its battery RAM, not in
// switches; any setting counts.
func (a *Cabinet) stockDIPs() (bool, string) { return true, "" }

func (a *Cabinet) checkAchievements() {
	c := a.tr.Game
	score := a.tr.Score()
	if c.Crystals >= 1 {
		a.ach.Unlock(1)
	}
	if a.tr.Bombs() == 20 && c.Crystals > 0 {
		a.ach.Unlock(2)
	}
	if c.Workers >= 25 {
		a.ach.Unlock(3)
	}
	if c.Warriors >= 10 {
		a.ach.Unlock(4)
	}
	if c.Pieces >= 1 {
		a.ach.Unlock(5)
	}
	if c.Sinistars >= 1 {
		a.ach.Unlock(6)
	}
	if c.Sinistars >= 2 {
		a.ach.Unlock(7)
	}
	if c.Sinistars >= 1 && a.tr.SinistarNoDeath {
		a.ach.Unlock(8)
	}
	if c.RockHits >= 200 {
		a.ach.Unlock(9)
	}
	if score >= 25000 {
		a.ach.Unlock(10)
	}
	if score >= 100000 {
		a.ach.Unlock(11)
	}
}
