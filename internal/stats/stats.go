// Package stats keeps the Sinistar+ statistics and draws them in the side
// panels. It only watches the game (its RAM and which of its own routines
// run); it never changes how the game plays.
//
// Every score goes through one routine ($3B2A, D = the points in BCD), and
// the routine's caller says what happened: a worker or warrior shot, a
// crystal caught, a sinibomb blasting a piece off the Sinistar, the Sinistar
// destroyed, a planetoid hit.
package stats

import (
	"encoding/json"
	"os"

	"github.com/darkuni/sinistar-arcade-recomp/internal/board"
)

// RAM and code the tracker reads.
const (
	ramShips   = 0x9ffc // ships left, the one in play included
	ramScore   = 0x9ffd // 4 BCD bytes, highest first
	ramBombs   = 0xa013 // sinibombs on board (20 at most)
	ramAttract = 0x9896 // non-zero in the attract mode and its demos

	pcAddScore = 0x3b2a
	pcNewGame  = 0x30af
	pcShipLost = 0x585c
)

// Callers of the score routine (return addresses).
const (
	retCrystal  = 0x567d
	retWorker1  = 0x56ed
	retWorker2  = 0x578a
	retWarrior1 = 0x57a9
	retWarrior2 = 0x5814
	retSinistar = 0x58e0 // the first of the two awards (7,000 + 8,000)
	retPiece    = 0x5953
	retRock     = 0x7081
)

// Counts are one set of totals (this game, or all games).
type Counts struct {
	Games         int
	Sinistars     int // destroyed
	Pieces        int // blasted off the Sinistar by sinibombs
	Crystals      int // caught (each one a sinibomb)
	Workers       int
	Warriors      int
	RockHits      int // shots into planetoids
	Deaths        int
	BestSinistars int // most destroyed in one game
	BestScore     int
	MostBombs     int // most sinibombs carried at once
}

// Tracker follows the game.
type Tracker struct {
	Game, Life Counts
	Active     bool
	Dirty      bool
	LifeKills  int // workers and warriors since this ship came on

	// Events of the last frame, for achievements.
	SinistarNoDeath bool // the Sinistar fell to a ship that had not lost a life this game

	b      *board.Board
	inPlay bool
}

func New() *Tracker { return &Tracker{} }

func bcd(v byte) int { return int(v>>4)*10 + int(v&15) }

// Score is the current player's score.
func (t *Tracker) Score() int {
	s := 0
	for i := 0; i < 4; i++ {
		v := t.b.Peek(uint16(ramScore + i))
		if v&15 > 9 || v>>4 > 9 {
			return 0
		}
		s = s*100 + bcd(v)
	}
	return s
}

// Ships is the ships left, the one in play included.
func (t *Tracker) Ships() int { return int(t.b.Peek(ramShips)) }

// Bombs is the sinibombs on board.
func (t *Tracker) Bombs() int { return int(t.b.Peek(ramBombs)) }

// Attach starts watching the board.
func (t *Tracker) Attach(b *board.Board) {
	t.b = b
	if b.OnPC == nil {
		b.OnPC = map[uint16]func(){}
	}
	b.OnPC[pcAddScore] = t.onScore
	b.OnPC[pcNewGame] = t.onNewGame
	b.OnPC[pcShipLost] = t.onShipLost
}

func (t *Tracker) both(f func(c *Counts)) {
	f(&t.Game)
	f(&t.Life)
	t.Dirty = true
}

func (t *Tracker) attract() bool { return t.b.Peek(ramAttract) != 0 }

func (t *Tracker) onNewGame() {
	if t.attract() {
		return
	}
	if !t.inPlay {
		t.inPlay = true
		t.Game = Counts{}
		t.LifeKills = 0
		t.both(func(c *Counts) { c.Games++ })
	}
}

func (t *Tracker) onShipLost() {
	if !t.inPlay || t.attract() {
		return
	}
	t.LifeKills = 0
	t.both(func(c *Counts) { c.Deaths++ })
}

func (t *Tracker) onScore() {
	if !t.inPlay || t.attract() {
		return
	}
	c := t.b.CPU()
	ret := uint16(t.b.Peek(c.S))<<8 | uint16(t.b.Peek(c.S+1))
	switch ret {
	case retCrystal:
		t.both(func(c *Counts) { c.Crystals++ })
	case retWorker1, retWorker2:
		t.LifeKills++
		t.both(func(c *Counts) { c.Workers++ })
	case retWarrior1, retWarrior2:
		t.LifeKills++
		t.both(func(c *Counts) { c.Warriors++ })
	case retPiece:
		t.both(func(c *Counts) { c.Pieces++ })
	case retSinistar:
		t.SinistarNoDeath = t.Game.Deaths == 0
		t.both(func(c *Counts) { c.Sinistars++ })
	case retRock:
		t.both(func(c *Counts) { c.RockHits++ })
	}
}

// Frame is called once per emulated frame.
func (t *Tracker) Frame() {
	if t.b == nil {
		return
	}
	if t.inPlay && t.attract() {
		t.inPlay = false // game over: back to the attract mode
	}
	t.Active = t.inPlay
	if !t.inPlay {
		return
	}
	sc, bombs := t.Score(), t.Bombs()
	for _, c := range []*Counts{&t.Game, &t.Life} {
		if sc > c.BestScore {
			c.BestScore = sc
			t.Dirty = true
		}
		if t.Game.Sinistars > c.BestSinistars {
			c.BestSinistars = t.Game.Sinistars
			t.Dirty = true
		}
		if bombs <= 20 && bombs > c.MostBombs {
			c.MostBombs = bombs
			t.Dirty = true
		}
	}
}

// Total is the all-time counts.
func (t *Tracker) Total() Counts { return t.Life }

type saved struct{ Life Counts }

// Save writes the all-time counts.
func (t *Tracker) Save(file string) error {
	d, err := json.MarshalIndent(saved{t.Life}, "", " ")
	if err != nil {
		return err
	}
	t.Dirty = false
	return os.WriteFile(file, d, 0o644)
}

// Load reads the all-time counts.
func (t *Tracker) Load(file string) {
	d, err := os.ReadFile(file)
	if err != nil {
		return
	}
	var s saved
	if json.Unmarshal(d, &s) == nil {
		t.Life = s.Life
	}
}
