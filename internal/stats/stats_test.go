package stats_test

import (
	"os"
	"testing"

	"github.com/darkuni/tacscan-arcade-recomp/internal/assets"
	"github.com/darkuni/tacscan-arcade-recomp/internal/board"
	"github.com/darkuni/tacscan-arcade-recomp/internal/stats"
)

// TestGame plays a scripted game (coin at 3 s, start at 4 s, then spinning
// and firing) and checks the counts. ROM: $ROM_ZIP.
func TestGame(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	b.Reset()
	tr := stats.New(func(off int) byte { return b.RAM[off] })
	for f := 0; f < 60*120; f++ {
		tnow := float64(f) / 60
		b.Ctl.Coin1 = tnow >= 3 && tnow < 3.15
		b.Ctl.Start1 = tnow >= 4 && tnow < 4.2
		b.Ctl.Spin, b.Ctl.Fire = 0, false
		if tnow > 5 {
			b.Ctl.Spin = []int{3, 0, -3, 0}[(f/50)%4]
			b.Ctl.Fire = f%6 < 3
		}
		b.RunCycles(board.CPUHz / 60)
		tr.Frame()
	}
	t.Logf("game %+v", tr.Game)
	if tr.Life.Games != 1 || tr.Life.Hits == 0 || tr.Life.Waves == 0 || tr.Life.ShipsLost == 0 {
		t.Fatalf("want 1 game with hits, waves and ships lost: %+v", tr.Life)
	}
}
