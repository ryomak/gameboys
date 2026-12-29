package game

import (
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

// grassMaps は、草と接する境目があるマップ。
var grassMaps = []field.MapID{field.Town, field.Grassland}

func TestCellsKeepTheirPictureWhileWalking(t *testing.T) {
	const size = canvas.TileSize
	g := newWalk(t)
	g.walker.Position = field.Position{Map: field.Grassland, X: 12, Y: 9}
	before := render(g)
	hold(t, g, Input{Right: true})
	after := render(g)
	hero := func(x, y int) bool {
		left, top := canvas.Width/2-size/2, canvas.Height/2-size/2
		return x >= left && x < left+size && y >= top && y < top+size
	}
	for y := 0; y < canvas.Height; y++ {
		for x := 0; x < canvas.Width-size; x++ {
			if hero(x, y) || hero(x+size, y) {
				continue
			}
			if after[y*canvas.Width+x] != before[y*canvas.Width+x+size] {
				t.Fatalf("(%d, %d): the ground changed after one step", x, y)
			}
		}
	}
}

func TestTownLooksTheSameAfterComingBack(t *testing.T) {
	g := newWalk(t)
	g.walker.Position = field.Position{Map: field.Town, X: 18, Y: 6}
	g.walker.Facing = field.Left
	before := render(g)
	hold(t, g, Input{Right: true})
	if g.walker.Map != field.Grassland {
		t.Fatal("did not leave the town")
	}
	hold(t, g, Input{Left: true})
	if g.walker.Map != field.Town {
		t.Fatal("did not come back to the town")
	}
	if render(g) != before {
		t.Error("the town changed while the hero was away")
	}
}

// 隣の並びが同じマスどうしを比べ、境目の違いを模様の違いに数えないようにする。
func TestTerrainsUseSeveralPatternsOnEachMap(t *testing.T) {
	type surroundings [3][3]field.Tile
	g := New()
	for _, id := range grassMaps {
		m := id.Get()
		width, height := m.Size()
		pictures := map[surroundings]map[canvas.Tile]bool{}
		for y := 1; y < height-1; y++ {
			for x := 1; x < width-1; x++ {
				var around surroundings
				for i := range around {
					for j := range around[i] {
						around[i][j] = m.At(x+j-1, y+i-1)
					}
				}
				if pictures[around] == nil {
					pictures[around] = map[canvas.Tile]bool{}
				}
				pictures[around][*g.art.maps[id].at(x, y)] = true
			}
		}
		most := map[field.Tile]int{}
		for around, seen := range pictures {
			most[around[1][1]] = max(most[around[1][1]], len(seen))
		}
		for _, tile := range []field.Tile{field.Ground, field.Path, field.Water} {
			if most[tile] < 2 {
				t.Errorf("map %d: terrain %d always uses the same pattern", id, tile)
			}
		}
	}
}

// side は、マスの4辺の1つ。(dx, dy) が隣のマスの向き。
type side struct{ dx, dy int }

// border は、マスの s の辺に並ぶ画素が、草の地の色かどうかを返す。
func (s side) border(tile *canvas.Tile) (grass [canvas.TileSize]bool) {
	const last = canvas.TileSize - 1
	var c canvas.Canvas
	c.DrawTile(tile, 0, 0)
	for i := range grass {
		x, y := i, i
		if s.dx != 0 {
			x = (s.dx + 1) / 2 * last
		} else {
			y = (s.dy + 1) / 2 * last
		}
		color := c.Pix[y*canvas.Width+x]
		grass[i] = color == colorMeadowMid || color == colorMeadowDark
	}
	return grass
}

// middle は、角の境目が届かない範囲の、草の地の色の画素を数える。
func middle(tile *canvas.Tile, s side) (count int) {
	border := s.border(tile)
	for _, grass := range border[5:11] {
		if grass {
			count++
		}
	}
	return count
}

func TestEdgesAppearOnlyWhereTheTerrainMeetsGrass(t *testing.T) {
	g := New()
	for _, id := range grassMaps {
		m := id.Get()
		width, height := m.Size()
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				tile := m.At(x, y)
				if tile != field.Path && tile != field.Water {
					continue
				}
				for _, s := range []side{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					nx, ny := x+s.dx, y+s.dy
					outside := nx < 0 || nx >= width || ny < 0 || ny >= height
					want := 0
					if !outside && grassy(m.At(nx, ny)) {
						want = 6
					}
					if got := middle(g.art.maps[id].at(x, y), s); got != want {
						t.Errorf("map %d (%d, %d) side %+v: %d grass pixels, want %d", id, x, y, s, got, want)
					}
				}
			}
		}
	}
}

// つながったマスの境で、両側の草の画素がそろうことを確かめる。そろわなければ、縁や角が途切れて見える。
func TestEdgesContinueAcrossCells(t *testing.T) {
	const slack = 2 // 縁の凹凸でずれてよい画素数
	near := func(grass [canvas.TileSize]bool, i int) bool {
		for j := max(i-slack, 0); j <= min(i+slack, canvas.TileSize-1); j++ {
			if grass[j] {
				return true
			}
		}
		return false
	}
	g := New()
	for _, id := range grassMaps {
		m := id.Get()
		width, height := m.Size()
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				tile := m.At(x, y)
				if tile != field.Path && tile != field.Water {
					continue
				}
				for _, s := range []side{{1, 0}, {0, 1}} {
					if x+s.dx >= width || y+s.dy >= height || m.At(x+s.dx, y+s.dy) != tile {
						continue
					}
					here := s.border(g.art.maps[id].at(x, y))
					there := side{-s.dx, -s.dy}.border(g.art.maps[id].at(x+s.dx, y+s.dy))
					for i := range here {
						if here[i] && !near(there, i) || there[i] && !near(here, i) {
							t.Errorf("map %d (%d, %d) side %+v: the edge breaks at pixel %d", id, x, y, s, i)
							break
						}
					}
				}
			}
		}
	}
}
