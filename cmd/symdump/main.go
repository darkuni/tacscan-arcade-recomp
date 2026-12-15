// Command symdump runs Tac/Scan into play and lists the vector symbols.
package main

import (
	"fmt"
	"image/png"
	"os"
	"strconv"

	"github.com/darkuni/tacscan-arcade-recomp/internal/vecrender"

	"github.com/darkuni/tacscan-arcade-recomp/internal/assets"
	"github.com/darkuni/tacscan-arcade-recomp/internal/board"
)

func main() {
	rom, _ := assets.Load(os.Args[1])
	t, _ := strconv.ParseFloat(os.Args[2], 64)
	b := board.New(rom)
	b.Reset()
	step := uint64(board.CPUHz / 60)
	f := 0
	for tn := 0.0; tn < t; tn += 1.0 / 60 {
		b.Ctl.Coin1 = tn >= 3 && tn < 3.15
		b.Ctl.Start1 = tn >= 4 && tn < 4.2
		b.Ctl.Fire = tn > 5 && f%6 < 3
		b.RunCycles(step)
		f++
	}
	v := b.VRAM[:]
	for s := 0; s < 0x1000; s += 10 {
		d := v[s]
		x := int(v[s+1]) | int(v[s+2]&7)<<8
		y := int(v[s+3]) | int(v[s+4]&7)<<8
		vec := int(v[s+5]) | int(v[s+6]&0xf)<<8
		fmt.Printf("%03x draw=%02x x=%03x y=%03x vec=%03x ang=%02x%02x sc=%02x\n", s, d, x, y, vec, v[s+8]&3, v[s+7], v[s+9])
		if d&0x80 != 0 {
			break
		}
	}
	fmt.Println("score", b.RAM[0x373:0x376])
	for i, rng := range [][2]int{{-1, -1}, {0x00a, 0x046}, {0x0a0, 0x0b4}} {
		b.Gen.Skip = func(off int, x, y, vec uint16) bool { return off >= rng[0] && off <= rng[1] }
		segs, _ := b.Gen.Frame(b.VRAM[:], nil, false)
		img := vecrender.NewSoft(600, 800, vecrender.Clean()).Draw(segs)
		o, _ := os.Create(fmt.Sprintf("/tmp/sym%d.png", i))
		png.Encode(o, img)
		o.Close()
	}
}
