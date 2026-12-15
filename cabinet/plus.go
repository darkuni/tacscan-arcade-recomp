package cabinet

import (
	"image"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/darkuni/tacscan-arcade-recomp/internal/achieve"
	"github.com/darkuni/tacscan-arcade-recomp/internal/stats"
)

// Tac/Scan+: the statistics panels in the black space beside the upright
// tube, and MonroeWorld's achievements.

const achievementGame = "tacscan"

var achievementList = []achieve.Def{
	{ID: 1, Title: "Scramble!", Desc: "Score your first hit", Points: 3},
	{ID: 2, Title: "Sector Secure", Desc: "Clear a wave", Points: 5},
	{ID: 3, Title: "Wing Commander", Desc: "Clear 5 waves in one game", Points: 10},
	{ID: 4, Title: "Squadron Leader", Desc: "Clear 10 waves in one game", Points: 25},
	{ID: 5, Title: "No Casualties", Desc: "Clear a wave without losing a ship", Points: 10},
	{ID: 6, Title: "Ten Thousand", Desc: "Score 10,000", Points: 5},
	{ID: 7, Title: "Fifty Thousand", Desc: "Score 50,000", Points: 10},
	{ID: 8, Title: "Hundred Grand", Desc: "Score 100,000", Points: 25},
}

// Achievement is one of the game's achievements.
type Achievement = achieve.Def

// AchievementGame is the game's key in the shared progress file.
const AchievementGame = achievementGame

// Achievements is the game's achievement list, for front ends.
func Achievements() []Achievement { return append([]Achievement(nil), achievementList...) }

type plus struct {
	tr          *stats.Tracker
	ach         *achieve.Engine
	left, right *image.RGBA
	leftEb      *ebiten.Image
	rightEb     *ebiten.Image
	achImg      *image.RGBA
	achEb       *ebiten.Image
	hide        bool
	frames      int
	panelsOn    bool // the panels were drawn last frame
}

// The game's score and reserve-ship read-outs sit in fixed slots of the
// symbol list: player 1's score $00a-$046, player 2's $050-$096, the
// reserve counts $0a0-$0d2. While the panels show them, the tube leaves
// them out.
const hudFirst, hudLast = 0x00a, 0x0d2

func statsFile() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "tacscan", "stats.json")
}

func (g *Cabinet) initPlus() {
	g.tr = stats.New(func(off int) byte { return g.b.RAM[off] })
	if f := statsFile(); f != "" {
		g.tr.Load(f)
	}
	g.ach = achieve.New(achievementGame, achievementList, audio.CurrentContext())
	g.b.Gen.Skip = func(off int, _, _, _ uint16) bool {
		return g.panelsOn && g.tr.Active && off >= hudFirst && off <= hudLast
	}
}

func (g *Cabinet) saveStats() {
	if f := statsFile(); f != "" && g.tr.Dirty {
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		_ = g.tr.Save(f)
	}
}

// stockDIPs: the achievements count with the factory ship count.
func (g *Cabinet) stockDIPs() (bool, string) { return true, "" }

func (g *Cabinet) updatePlus() {
	g.tr.Frame()
	ok, why := g.stockDIPs()
	g.ach.SetEligible(ok, why)
	if g.tr.Active {
		c := g.tr.Game
		score := g.tr.Score()
		if c.Hits >= 1 {
			g.ach.Unlock(1)
		}
		if c.Waves >= 1 {
			g.ach.Unlock(2)
		}
		if c.Waves >= 5 {
			g.ach.Unlock(3)
		}
		if c.Waves >= 10 {
			g.ach.Unlock(4)
		}
		if c.Clean >= 1 {
			g.ach.Unlock(5)
		}
		if score >= 10000 {
			g.ach.Unlock(6)
		}
		if score >= 50000 {
			g.ach.Unlock(7)
		}
		if score >= 100000 {
			g.ach.Unlock(8)
		}
	}
	g.ach.Frame()
	if g.frames++; g.frames%600 == 0 {
		g.saveStats()
	}
}

// drawPlus draws the panels in the space beside the tube (x is its left
// edge, gw its width) and the achievement pop-up over the tube.
func (g *Cabinet) drawPlus(screen *ebiten.Image, x, y, gw, gh int) {
	w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
	g.panelsOn = !g.hide && x >= 80
	if g.panelsOn {
		if g.left == nil {
			g.left = image.NewRGBA(image.Rect(0, 0, stats.PanelW, stats.PanelH))
			g.right = image.NewRGBA(image.Rect(0, 0, stats.PanelW, stats.PanelH))
			g.leftEb = ebiten.NewImage(stats.PanelW, stats.PanelH)
			g.rightEb = ebiten.NewImage(stats.PanelW, stats.PanelH)
		}
		stats.DrawLeft(g.left, g.tr)
		stats.DrawRight(g.right, g.tr)
		g.leftEb.WritePixels(g.left.Pix)
		g.rightEb.WritePixels(g.right.Pix)
		// whole-number scale that fits the side space
		k := float64(int(float64(x) * 0.92 / stats.PanelW))
		if kh := float64(int(float64(h) * 0.9 / stats.PanelH)); kh < k {
			k = kh
		}
		if k < 1 {
			k = float64(x) * 0.92 / stats.PanelW
		}
		pw := k * stats.PanelW
		top := float64(h) * 0.06
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(k, k)
		op.GeoM.Translate((float64(x)-pw)/2, top)
		screen.DrawImage(g.leftEb, op)
		op = &ebiten.DrawImageOptions{}
		op.GeoM.Scale(k, k)
		op.GeoM.Translate(float64(x+gw)+(float64(w-x-gw)-pw)/2, top)
		screen.DrawImage(g.rightEb, op)
	}
	if g.ach.Showing() {
		const aw, ah = 240, 320
		if g.achImg == nil {
			g.achImg = image.NewRGBA(image.Rect(0, 0, aw, ah))
			g.achEb = ebiten.NewImage(aw, ah)
		}
		clear(g.achImg.Pix)
		g.ach.DrawToast(g.achImg, 0, aw)
		g.achEb.WritePixels(g.achImg.Pix)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(float64(gw)/aw, float64(gh)/ah)
		op.GeoM.Translate(float64(x), float64(y))
		screen.DrawImage(g.achEb, op)
	}
}
