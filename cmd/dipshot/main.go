// dipshot writes a PNG of the DIP switch screen (development tool):
//
//	dipshot <tacscan.zip> <out.png>
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/darkuni/tacscan-arcade-recomp/internal/assets"
	"github.com/darkuni/tacscan-arcade-recomp/internal/board"
	"github.com/darkuni/tacscan-arcade-recomp/internal/dipui"
)

func main() {
	rom, err := assets.Load(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	b := board.New(rom)
	s := b.DIPScreen()
	b.DSW1 &^= 0x30 // easy
	s.Focus = 7
	img := image.NewRGBA(image.Rect(0, 0, dipui.CanvasW, dipui.CanvasH))
	s.Draw(img)
	o, _ := os.Create(os.Args[2])
	png.Encode(o, img)
	o.Close()
}
