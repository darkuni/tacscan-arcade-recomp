package cabinet

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/darkuni/tacscan-arcade-recomp/internal/assets"
	"github.com/darkuni/tacscan-arcade-recomp/internal/board"
	"github.com/darkuni/tacscan-arcade-recomp/internal/hiscore"
)

// TestHiscoreRestore boots the game twice: the first time the table is
// taken from the game, the second time a saved (changed) table must go in
// and stay. ROM: $ROM_ZIP.
func TestHiscoreRestore(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	var want []byte
	for pass := 0; pass < 2; pass++ {
		r, err := assets.Load(zip)
		if err != nil {
			t.Fatal(err)
		}
		b := board.New(r)
		b.Reset()
		mem := b.RAM[:]
		hi := hiscore.New("tacscan",
			hiscore.Region{Mem: mem, Off: 0x344, Len: 0x0f, Start: 0x4d, End: 0x48},
			hiscore.Region{Mem: mem, Off: 0x395, Len: 0x0f, Start: 0x02, End: 0x00})
		f := 0
		for ; f < 5000 && !hi.Restored(); f++ {
			b.RunCycles(board.CPUHz / tps)
			hi.Frame()
		}
		if !hi.Restored() {
			t.Fatalf("pass %d: the table never matched its set-up values", pass)
		}
		for k := 0; k < 2000; k++ {
			b.RunCycles(board.CPUHz / tps)
			hi.Frame()
		}
		got := hi.Snapshot()
		t.Logf("pass %d: restored at frame %d, table % x", pass, f, got[:24])
		if pass == 0 {
			want = append([]byte(nil), got...)
			want[1] ^= 0x01
			os.MkdirAll(filepath.Dir(hiscore.Path("tacscan")), 0o755)
			os.WriteFile(hiscore.Path("tacscan"), want, 0o644)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("restored table % x, want % x", got, want)
		}
	}
}
