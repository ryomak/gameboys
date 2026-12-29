package game

import (
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

func TestVillagersAndHeroOverlapInFootOrder(t *testing.T) {
	g := newWalk(t)
	villager := villagerDrawing().image()
	hero := g.art.hero[field.Down]
	if hero.Width != 16 || hero.Height != 32 || villager.Width != 16 || villager.Height != 32 {
		t.Fatal("people should be 16x32")
	}
	grass := grassPatterns()
	for _, x := range []int{7, 17} {
		for _, y := range []int{4, 6} {
			screen, left, top := shotAt(g, field.Town, x, y, field.Down)
			want := canvas.New()
			for row := 3; row <= 6; row++ {
				tile := g.art.maps[field.Town].at(x, row)
				if row == 4 || row == 5 {
					ground := canvas.NewTile(grass[patternAt(x, row, len(grass))].pixels())
					tile = &ground
				}
				want.DrawTile(tile, x*16-left, row*16-top)
			}
			if y == 4 {
				want.DrawImage(&hero, x*16-left, (y-1)*16-top)
			}
			want.DrawImage(&villager, x*16-left, 4*16-top)
			if y == 6 {
				want.DrawImage(&hero, x*16-left, (y-1)*16-top)
			}
			for row := 3*16 - top; row < 7*16-top; row++ {
				for col := x*16 - left; col < (x+1)*16-left; col++ {
					i := row*canvas.Width + col
					if screen[i] != want.Pix[i] {
						t.Fatalf("hero (%d,%d): wrong layer at (%d,%d)", x, y, col, row)
					}
				}
			}
		}
	}
}

func TestFacingTreeKeepsStandingPose(t *testing.T) {
	g := newWalk(t)
	standing, _, _ := shotAt(g, field.Grassland, 21, 10, field.Right)
	g.walker.Facing = field.Down
	for i := 0; i < 8; i++ {
		g.Update(Input{Right: true})
		if render(g) != standing {
			t.Fatalf("frame %d: expected standing facing the tree", i)
		}
	}
}
