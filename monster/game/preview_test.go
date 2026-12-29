package game

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

func TestPreviewScenesShowTheIntendedScreens(t *testing.T) {
	walkingOn := func(id field.MapID) func(*Game) bool {
		return func(g *Game) bool { return g.scene == walkScene && g.walker.Map == id }
	}
	choosing := func(c choice, items int) func(*Game) bool {
		return func(g *Game) bool {
			f := g.fight
			return g.scene == battleScene && len(f.pages) == 0 && f.choice == c && len(f.menus[c].Items) == items
		}
	}
	want := map[string]func(*Game) bool{
		"title":          func(g *Game) bool { return g.scene == titleScene },
		"partner":        func(g *Game) bool { return g.scene == partnerScene },
		"town":           walkingOn(field.Town),
		"grassland":      walkingOn(field.Grassland),
		"battle-message": func(g *Game) bool { return g.scene == battleScene && len(g.fight.pages) > 0 },
		"battle-command": choosing(chooseCommand, 5),
		"battle-moves3":  choosing(chooseMove, 3),
		"battle-moves4":  choosing(chooseMove, 4),
		"status": func(g *Game) bool {
			return g.scene == sheetScene && len(g.notices) == 0 && len(g.sheets) == 1 && g.sheets[0].viewOnly()
		},
	}
	scenes := previewScenes()
	if len(scenes) != len(want) {
		t.Errorf("%d scenes, want %d", len(scenes), len(want))
	}
	for _, s := range scenes {
		if ok := want[s.name]; ok == nil || !ok(s.game) {
			t.Errorf("%s: not the intended screen", s.name)
		}
	}
}

func TestPreviewWalkShowsEveryUpdateUntilTheNextCell(t *testing.T) {
	for d := field.Direction(0); d < field.DirectionCount; d++ {
		frames := PreviewWalk(d)
		if want := 1 + canvas.TileSize/walkSpeed; len(frames) != want {
			t.Errorf("direction %d: %d frames, want %d", d, len(frames), want)
		}
		for i := 1; i < len(frames); i++ {
			if bytes.Equal(frames[i].Pix, frames[i-1].Pix) {
				t.Errorf("direction %d: frame %d is the same as the one before", d, i)
			}
		}

		g := newWalk(t)
		g.walker.Facing = d
		before := render(g)
		dx, dy := d.Delta()
		g.walker.X += dx
		g.walker.Y += dy
		after := render(g)
		if !bytes.Equal(frames[0].Pix, before[:]) || !bytes.Equal(frames[len(frames)-1].Pix, after[:]) {
			t.Errorf("direction %d: does not walk one cell in that direction", d)
		}
	}
}

func TestEveryPreviewedPictureHasItsOwnName(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range PreviewArt() {
		if strings.TrimSpace(p.Name) != p.Name || p.Name == "" || seen[p.Name] {
			t.Errorf("name %q is empty or used twice", p.Name)
		}
		seen[p.Name] = true
	}
}

func TestWalkingFeetAlternateAndReturnToStanding(t *testing.T) {
	for d := field.Direction(0); d < field.DirectionCount; d++ {
		var feet [5][8 * 16]byte
		for i, p := range PreviewWalk(d) {
			for y := 0; y < 8; y++ {
				start := (canvas.Height/2+y)*canvas.Width + canvas.Width/2 - 8
				for x, color := range p.Pix[start : start+16] {
					if color == colorOutline {
						feet[i][y*16+x] = color
					}
				}
			}
		}
		if feet[0] != feet[2] || feet[0] != feet[4] || feet[1] == feet[3] || feet[1] == feet[0] || feet[3] == feet[0] {
			t.Errorf("direction %d: want standing, step, standing, opposite step, standing", d)
		}
	}
}
