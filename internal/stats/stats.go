// Package stats keeps the Tac/Scan+ statistics and draws the side panels.
// It only reads the game's RAM; it never changes how the game plays.
//
// What it reads: the score (BCD hundreds), the ships in formation and in
// reserve, the attract-mode flag, and the phase byte that goes to $10
// while a wave's bonus is paid (the wave is cleared).
package stats

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
)

// RAM offsets (from $C800).
const (
	ramAttract   = 0x220 // 1 in the attract mode, 0 in play
	ramReserve   = 0x2a2 // ships waiting to join the formation
	ramFormation = 0x2a4 // ships in the formation
	ramScore     = 0x373 // 3 BCD bytes, highest first: the score in hundreds
	ramPhase     = 0x3f3 // $10 while a cleared wave's bonus is paid
)

// Counts are one set of totals (this game, or all games).
type Counts struct {
	Games      int
	Waves      int // waves cleared
	Clean      int // waves cleared without losing a ship
	Hits       int // score awards
	BestHit    int
	ShipsLost  int
	BestScore  int
	BestWaves  int // most waves cleared in one game
	BiggestSqd int // most ships in formation at once
}

// Tracker follows the game.
type Tracker struct {
	Game, Life Counts
	Active     bool
	Dirty      bool
	WaveHits   int

	ram       func(off int) byte
	inPlay    bool
	away      int // frames the attract flag has been up
	here      int // frames it has been down
	score     int
	formation int
	phase     byte
	waveLost  int
}

// New makes a tracker reading the game's RAM through ram.
func New(ram func(off int) byte) *Tracker { return &Tracker{ram: ram} }

func bcd(v byte) int { return int(v>>4)*10 + int(v&15) }

// Score is the score.
func (t *Tracker) Score() int {
	return (bcd(t.ram(ramScore))*10000 + bcd(t.ram(ramScore+1))*100 + bcd(t.ram(ramScore+2))) * 100
}

// Ships is the formation and the reserve.
func (t *Tracker) Ships() (formation, reserve int) {
	return int(t.ram(ramFormation)), int(t.ram(ramReserve))
}

func (t *Tracker) both(f func(c *Counts)) {
	f(&t.Game)
	f(&t.Life)
	t.Dirty = true
}

// Frame is called once per emulated frame.
func (t *Tracker) Frame() {
	attract := t.ram(ramAttract) != 0
	score := t.Score()
	form, _ := t.Ships()
	phase := t.ram(ramPhase)
	if attract {
		// the flag flickers at game over: a second of it ends the game
		t.here = 0
		if t.away++; t.away > 60 {
			t.inPlay = false
		}
	} else {
		t.away = 0
		// the attract mode's demo drops the flag for moments: a game is a
		// second of it down
		if t.here++; !t.inPlay && t.here > 60 && score == 0 {
			t.inPlay = true
			t.Game = Counts{}
			t.WaveHits, t.waveLost = 0, 0
			t.score, t.formation, t.phase = 0, form, phase
			t.both(func(c *Counts) { c.Games++ })
		}
	}
	t.Active = t.inPlay
	if !t.inPlay || attract {
		return
	}
	if score > t.score && score-t.score <= 100000 {
		pts := score - t.score
		t.WaveHits++
		t.both(func(c *Counts) {
			c.Hits++
			c.BestHit = max(c.BestHit, pts)
		})
	}
	if form < t.formation && form >= 0 {
		n := t.formation - form
		t.waveLost += n
		t.both(func(c *Counts) { c.ShipsLost += n })
	}
	if phase == 0x10 && t.phase != 0x10 {
		clean := t.waveLost == 0
		t.both(func(c *Counts) {
			c.Waves++
			if clean {
				c.Clean++
			}
		})
		t.WaveHits, t.waveLost = 0, 0
	}
	t.score, t.formation, t.phase = score, form, phase
	for _, c := range []*Counts{&t.Game, &t.Life} {
		if score > c.BestScore {
			c.BestScore = score
			t.Dirty = true
		}
		if t.Game.Waves > c.BestWaves {
			c.BestWaves = t.Game.Waves
			t.Dirty = true
		}
		if form <= 9 && form > c.BiggestSqd {
			c.BiggestSqd = form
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

// ---- panels ----

// PanelW x PanelH is the size each side panel is drawn at, before scaling.
const PanelW, PanelH = 120, 170

var (
	colLabel = color.RGBA{90, 150, 255, 255}
	colValue = color.RGBA{230, 230, 255, 255}
	colHot   = color.RGBA{255, 220, 60, 255}
	colDim   = color.RGBA{110, 120, 160, 255}
	colRed   = color.RGBA{235, 60, 50, 255}
)

func num(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// DrawLeft draws this game's panel.
func DrawLeft(dst *image.RGBA, t *Tracker) {
	clear(dst.Pix)
	g := &t.Game
	x, y := 4, 4
	line := func(label, value string, c color.RGBA) {
		DrawText(dst, x, y, label, colDim, 1)
		DrawText(dst, PanelW-4-TextWidth(value, 1), y, value, c, 1)
		y += 7
	}
	DrawText(dst, x, y, "SCORE", colLabel, 1)
	DrawText(dst, x, y+7, num(t.Score()), colValue, 2)
	y += 21
	DrawText(dst, x, y, "THIS GAME", colHot, 1)
	y += 9
	DrawText(dst, x, y, "WAVES CLEARED", colLabel, 1)
	DrawText(dst, x, y+7, num(g.Waves), colValue, 2)
	y += 21
	line("CLEAN WAVES", num(g.Clean), colHot)
	line("HITS", num(g.Hits), colValue)
	line("BEST HIT", num(g.BestHit), colHot)
	line("BIGGEST SQUADRON", num(g.BiggestSqd), colValue)
	line("SHIPS LOST", num(g.ShipsLost), colRed)
	y += 6
	DrawText(dst, x, y, "THIS WAVE", colHot, 1)
	y += 9
	if t.Active {
		form, res := t.Ships()
		line("HITS", num(t.WaveHits), colValue)
		line("IN FORMATION", num(form), colHot)
		line("IN RESERVE", num(res), colValue)
	} else {
		DrawText(dst, x, y, "PRESS 5 FOR COIN", colDim, 1)
		y += 7
		DrawText(dst, x, y, "1 TO START", colDim, 1)
	}
}

// DrawRight draws the all-time panel.
func DrawRight(dst *image.RGBA, t *Tracker) {
	clear(dst.Pix)
	a := t.Total()
	x, y := 4, 4
	line := func(label, value string, c color.RGBA) {
		DrawText(dst, x, y, label, colDim, 1)
		DrawText(dst, PanelW-4-TextWidth(value, 1), y, value, c, 1)
		y += 7
	}
	DrawText(dst, x, y, "HIGH SCORE", colLabel, 1)
	DrawText(dst, x, y+7, num(a.BestScore), colHot, 2)
	y += 21
	DrawText(dst, x, y, "ALL TIME", colHot, 1)
	y += 9
	line("GAMES", num(a.Games), colValue)
	line("WAVES CLEARED", num(a.Waves), colValue)
	line("MOST IN A GAME", num(a.BestWaves), colHot)
	line("CLEAN WAVES", num(a.Clean), colValue)
	line("HITS", num(a.Hits), colValue)
	line("BEST HIT", num(a.BestHit), colValue)
	line("BIGGEST SQUADRON", num(a.BiggestSqd), colValue)
	line("SHIPS LOST", num(a.ShipsLost), colValue)
}
