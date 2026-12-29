package game

import (
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

func TestPeopleAndHeroOverlapInFootOrder(t *testing.T) {
	g := newWalk(t)

	hero := g.art.hero[field.Down]
	if hero.Width != 16 || hero.Height != 32 {
		t.Fatal("people should be 16x32")
	}
	grass := grassPatterns()
	for _, person := range []struct {
		id   field.MapID
		x, y int
		art  drawing
	}{
		{field.Town, 7, 5, villagerDrawing()},
		{field.Town, 17, 5, villagerDrawing()},
		{field.Grassland, 27, 11, grasslandRivalFigureDrawing()},
	} {
		x, feet := person.x, person.y
		villager := person.art.image()
		if villager.Width != 16 || villager.Height != 32 {
			t.Fatal("people should be 16x32")
		}
		for _, y := range []int{feet - 1, feet + 1} {
			screen, left, top := shotAt(g, person.id, x, y, field.Down)
			want := canvas.New()
			for row := feet - 2; row <= feet+1; row++ {
				tile := g.art.maps[person.id].at(x, row)
				if row == feet-1 || row == feet {
					ground := canvas.NewTile(grass[patternAt(x, row, len(grass))].pixels())
					tile = &ground
				}
				want.DrawTile(tile, x*16-left, row*16-top)
			}
			if y == feet-1 {
				want.DrawImage(&hero, x*16-left, (y-1)*16-top)
			}
			want.DrawImage(&villager, x*16-left, (feet-1)*16-top)
			if y == feet+1 {
				want.DrawImage(&hero, x*16-left, (y-1)*16-top)
			}
			for row := (feet-2)*16 - top; row < (feet+2)*16-top; row++ {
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

func TestGrasslandRivalStandsTwoCellsTall(t *testing.T) {
	g := newWalk(t)
	screen, left, top := shotAt(g, field.Grassland, 26, 11, field.Right)
	for _, y := range []int{10*16 + 2, 11*16 + 14} {
		if c := screen[(y-top)*canvas.Width+27*16+6-left]; c >= colorMeadowLine && c <= colorMeadowShine {
			t.Errorf("grass visible instead of rival at y=%d", y)
		}
	}
}
