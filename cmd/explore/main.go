// Command explore runs Tac/Scan headless for research: coin at 3 s, start
// at 4 s, then spinning and firing. It saves a picture and a RAM dump at
// each time asked for and logs writes to $WATCH (RAM offsets, hex, from
// $C800).
//
//	explore <roms> <outprefix> seconds ...
package main

import (
	"fmt"
	"image/png"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/darkuni/tacscan-arcade-recomp/internal/assets"
	"github.com/darkuni/tacscan-arcade-recomp/internal/board"
	"github.com/darkuni/tacscan-arcade-recomp/internal/vecrender"
)

func main() {
	rom, err := assets.Load(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var times []float64
	for _, a := range os.Args[3:] {
		t, _ := strconv.ParseFloat(a, 64)
		times = append(times, t)
	}
	sort.Float64s(times)
	b := board.New(rom)
	var last []vecrender.Segment
	b.Frame = func(s []vecrender.Segment) { last = append(last[:0], s...) }
	b.Reset()
	watch := map[int]bool{}
	for _, w := range strings.Split(os.Getenv("WATCH"), ",") {
		if v, err := strconv.ParseUint(w, 16, 16); err == nil {
			watch[int(v)] = true
		}
	}
	prev := b.RAM
	step := uint64(board.CPUHz / 60)
	tnow := 0.0
	f := 0
	for _, t := range times {
		for tnow < t {
			b.Ctl.Coin1 = tnow >= 3 && tnow < 3.15 && os.Getenv("NOCOIN") == ""
			b.Ctl.Start1 = tnow >= 4 && tnow < 4.2
			b.Ctl.Spin, b.Ctl.Fire, b.Ctl.Fire2 = 0, false, false
			if tnow > 5 {
				b.Ctl.Spin = []int{3, 0, -3, 0}[(f/50)%4]
				b.Ctl.Fire = f%6 < 3
				b.Ctl.Fire2 = f%300 < 3
			}
			b.RunCycles(step)
			for a := range watch {
				if b.RAM[a] != prev[a] {
					fmt.Printf("t%.2f %03x %02x->%02x pc=%04x\n", tnow, a, prev[a], b.RAM[a], b.CPU.PC)
				}
			}
			prev = b.RAM
			tnow += 1.0 / 60
			f++
		}
		r := vecrender.NewSoft(600, 800, vecrender.Clean())
		img := r.Draw(last)
		o, _ := os.Create(fmt.Sprintf("%s%05.1f.png", os.Args[2], t))
		png.Encode(o, img)
		o.Close()
		os.WriteFile(fmt.Sprintf("%s%05.1f.ram", os.Args[2], t), b.RAM[:], 0o644)
		fmt.Printf("%.1f pc=%04x\n", t, b.CPU.PC)
	}
}
