package game

import (
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

// isTree は、木の絵だけに使う色かを返す。根元の影は、草にも使う色なので含めない。
func isTree(color uint8) bool {
	return color >= colorGreenLine && color <= colorGreenShine || color >= colorBrownLine && color <= colorBrownShine
}

// shotAt は、主人公が (x, y) で d を向いて立つ画面と、その左上のマップでの位置を返す。
func shotAt(g *Game, id field.MapID, x, y int, d field.Direction) (screen [canvas.Width * canvas.Height]uint8, left, top int) {
	const size = canvas.TileSize
	g.walker.Position, g.walker.Facing = field.Position{Map: id, X: x, Y: y}, d
	width, height := id.Get().Size()
	return render(g), scroll(x*size, canvas.Width, width*size), scroll(y*size, canvas.Height, height*size)
}

// heroShown は、(x, y) に立つ主人公の画素のうち、画面に出ている数と全体の数を、足元の8行とそれより上に分けて返す。
func heroShown(g *Game, id field.MapID, x, y int) (shown, all [2]int) {
	const size = canvas.TileSize
	screen, left, top := shotAt(g, id, x, y, field.Down)
	for i, color := range g.art.hero[field.Down].Pix {
		if color == colorNone {
			continue
		}
		py := (y-1)*size - top + i/size
		if py < 0 {
			continue
		}
		half := 0
		if i/size >= size+size/2 {
			half = 1
		}
		all[half]++
		if screen[py*canvas.Width+x*size-left+i%size] == color {
			shown[half]++
		}
	}
	return shown, all
}

func TestHeroStandsBehindTheTreeToTheSouthAndInFrontOfTheTreeToTheNorth(t *testing.T) {
	g := newWalk(t)
	for _, id := range grassMaps {
		m := id.Get()
		width, height := m.Size()
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				if !m.At(x, y).Walkable() {
					continue
				}
				shown, all := heroShown(g, id, x, y)
				south := m.At(x, y+1) == field.Tree
				switch {
				case south && shown[1]*2 > all[1]:
					t.Errorf("map %d (%d, %d): the leaves of the tree to the south hide only %d of the lower %d pixels", id, x, y, all[1]-shown[1], all[1])
				case shown[0] == 0:
					t.Errorf("map %d (%d, %d): the hero cannot be seen", id, x, y)
				case !south && m.At(x, y+1) != field.Villager && m.At(x-1, y+1) != field.Tree && m.At(x+1, y+1) != field.Tree && shown != all:
					t.Errorf("map %d (%d, %d): something hides the hero, though no tree is nearer", id, x, y)
				}
			}
		}
	}
}

// 木の前後は、主人公と根元のマスの上端を比べて決まる。歩く途中の位置でも、画素ごとにそうなることを確かめる。
func TestLeavesHideTheHeroBetweenCells(t *testing.T) {
	const size = canvas.TileSize
	g := newWalk(t)
	hiddenOn := [field.DirectionCount]int{}
	for _, id := range grassMaps {
		m, tiles := id.Get(), &g.art.maps[id]
		width, height := m.Size()
		// inFront は、マップの画素 (x, y) に主人公より手前の葉があるかを返す。
		// heroY は主人公の足元のマスの上端で、絵の上端は heroY-size。
		inFront := func(x, y, heroY int) bool {
			for row := 0; row < height; row++ {
				for column := 0; column < width; column++ {
					shape := tiles.treeAt(column, row)
					dx, dy := x-(column*size-size/2), y-(row*size-size)
					if shape != noTree && row*size > heroY && dx >= 0 && dx < 2*size && dy >= 0 && dy < 2*size &&
						g.art.trees[shape].Pix[dy*2*size+dx] != colorNone {
						return true
					}
				}
			}
			return false
		}
		check := func(x, y int, d field.Direction, left int) {
			g.walker.Position, g.walker.Facing, g.walkLeft = field.Position{Map: id, X: x, Y: y}, d, left
			dx, dy := d.Delta()
			heroX, heroY := x*size-dx*left, y*size-dy*left
			cameraX, cameraY := scroll(heroX, canvas.Width, width*size), scroll(heroY, canvas.Height, height*size)
			screen := render(g)
			for i, hero := range g.art.heroFrame(d, left).Pix {
				px, py := heroX+i%size, heroY-size+i/size
				if py < 0 {
					continue
				}
				tile := tiles.at(px/size, py/size)
				want := uint8(tile[(py%size)*size/4+px%size/4] >> (px % 4 * 8))
				for _, v := range tiles.villagers {
					vx, vy := px-v.X*size, py-(v.Y-1)*size
					if v.Y*size > heroY && vx >= 0 && vx < size && vy >= 0 && vy < 2*size && g.art.villager.Pix[vy*size+vx] != colorNone {
						hero = colorNone
					}
				}
				if hero != colorNone {
					if inFront(px, py, heroY) {
						hiddenOn[d]++
					} else {
						want = hero
					}
				}
				if got := screen[(py-cameraY)*canvas.Width+px-cameraX]; got != want {
					t.Errorf("map %d, %d pixels before (%d, %d) facing %d: color %d at pixel (%d, %d) of the hero, want %d",
						id, left, x, y, d, got, i%size, i/size, want)
					return
				}
			}
		}
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				if !m.At(x, y).Walkable() {
					continue
				}
				for d := field.Direction(0); d < field.DirectionCount; d++ {
					dx, dy := d.Delta()
					fromX, fromY := x-dx, y-dy
					if fromX < 0 || fromX >= width || fromY < 0 || fromY >= height || !m.At(fromX, fromY).Walkable() {
						continue
					}
					for left := walkSpeed; left < size; left += walkSpeed {
						check(x, y, d, left)
					}
				}
			}
		}
	}
	for d, hidden := range hiddenOn {
		if hidden == 0 {
			t.Errorf("no leaves hid the hero while walking in direction %d", d)
		}
	}
}

func TestLeavesDoNotHideWhatTheCellIs(t *testing.T) {
	const size = canvas.TileSize
	g := newWalk(t)
	for _, id := range grassMaps {
		m := id.Get()
		width, height := m.Size()
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				tile := m.At(x, y)
				if tile == field.Tree || tile == field.Ground {
					continue
				}
				var c canvas.Canvas
				c.DrawTile(g.art.maps[id].at(x, y), 0, 0)
				hidden := 0
				for i := 0; i < size*size; i++ {
					if isTree(c.Pix[i/size*canvas.Width+i%size]) {
						hidden++
					}
				}
				if hidden*2 > size*size {
					t.Errorf("map %d (%d, %d): leaves hide %d of %d pixels", id, x, y, hidden, size*size)
				}
			}
		}
	}
}

// 歩く途中も含め、マップの同じ場所がいつも同じ絵になることを確かめる。
// 画面の外の木を描き忘れると、葉が端から遅れて現れるので失敗する。
func TestTreesStayStillWhileWalking(t *testing.T) {
	const size = canvas.TileSize
	for name, walk := range map[string]struct {
		from field.Position
		in   Input
	}{
		"right": {field.Position{Map: field.Grassland, X: 13, Y: 7}, Input{Right: true}},
		"left":  {field.Position{Map: field.Grassland, X: 20, Y: 8}, Input{Left: true}},
		"down":  {field.Position{Map: field.Grassland, X: 21, Y: 5}, Input{Down: true}},
		"up":    {field.Position{Map: field.Grassland, X: 10, Y: 18}, Input{Up: true}},
		"town":  {field.Position{Map: field.Town, X: 7, Y: 12}, Input{Right: true}},
	} {
		g := newWalk(t)
		g.walker.Position = walk.from
		width, height := walk.from.Map.Get().Size()
		seen := map[[2]int]uint8{}
		firstLeft, firstTop, scrolled := 0, 0, false
		for step := 0; step < 5*size/walkSpeed; step++ {
			dx, dy := g.walker.Facing.Delta()
			heroX, heroY := g.walker.X*size-dx*g.walkLeft, g.walker.Y*size-dy*g.walkLeft
			left, top := scroll(heroX, canvas.Width, width*size), scroll(heroY, canvas.Height, height*size)
			if step == 0 {
				firstLeft, firstTop = left, top
			}
			scrolled = scrolled || left != firstLeft || top != firstTop
			for i, color := range render(g) {
				x, y := left+i%canvas.Width, top+i/canvas.Width
				if x >= heroX && x < heroX+size && y >= heroY-size && y < heroY+size {
					continue
				}
				if before, ok := seen[[2]int{x, y}]; ok && before != color {
					t.Fatalf("%s, step %d: the picture at (%d, %d) changed", name, step, x, y)
				}
				seen[[2]int{x, y}] = color
			}
			g.Update(walk.in)
			if g.scene != walkScene {
				break // 草むらで出会った
			}
		}
		if !scrolled {
			t.Errorf("%s: the screen never scrolled, so no tree came in from outside", name)
		}
	}
}

func TestHeroStopsBesideATree(t *testing.T) {
	for _, tt := range []struct {
		name string
		from field.Position
		in   Input
	}{
		{"from the north", field.Position{Map: field.Grassland, X: 22, Y: 8}, Input{Down: true}},
		{"from the south", field.Position{Map: field.Grassland, X: 22, Y: 11}, Input{Up: true}},
		{"from the west", field.Position{Map: field.Grassland, X: 21, Y: 10}, Input{Right: true}},
		{"from the east", field.Position{Map: field.Grassland, X: 24, Y: 10}, Input{Left: true}},
	} {
		g := newWalk(t)
		g.walker.Position = tt.from
		hold(t, g, tt.in)
		if g.walker.Position != tt.from {
			t.Errorf("%s: moved to %+v", tt.name, g.walker.Position)
		}
	}
}
