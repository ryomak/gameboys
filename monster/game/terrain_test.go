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
		return x >= left && x < left+size && y >= top-size && y < top+size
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
	g := New(noBackup{})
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

// joins は、境目のある地形 tile が、隣の地形と境目なしでつながるかを返す。
// 本体の grassy の間違いや足し忘れを見つけるため、grassy は使わず、ここに書いていない地形は失敗にする。
func joins(t *testing.T, tile, next field.Tile) bool {
	t.Helper()
	if tile == field.TallGrass {
		return next == field.TallGrass
	}
	switch next {
	case field.Ground, field.Flower, field.TallGrass, field.Tree, field.Villager, field.GrasslandRivalFigure:
		return false
	case field.Path, field.Water, field.Roof, field.Wall, field.Door,
		field.RestSign, field.ShopSign, field.StorageSign, field.FusionSign:
		return true
	}
	t.Fatalf("terrain %d: decide here whether it is drawn on grass", next)
	return false
}

func hasEdges(tile field.Tile) bool {
	return tile == field.Path || tile == field.Water || tile == field.TallGrass
}

// side は、マスの4辺の1つ。(dx, dy) が隣のマスの向き。
type side struct{ dx, dy int }

// colors は、マスの s の辺に並ぶ画素の色を返す。
func (s side) colors(tile *canvas.Tile) (colors [canvas.TileSize]uint8) {
	const last = canvas.TileSize - 1
	var c canvas.Canvas
	c.DrawTile(tile, 0, 0)
	for i := range colors {
		x, y := i, i
		if s.dx != 0 {
			x = (s.dx + 1) / 2 * last
		} else {
			y = (s.dy + 1) / 2 * last
		}
		colors[i] = c.Pix[y*canvas.Width+x]
	}
	return colors
}

// border は、マスの s の辺に並ぶ画素が、境目の外の草かどうかを返す。
// 草むらは本体にも colorMeadowDark を使うので、本体に使わない colorMeadowMid だけで見分ける。
func (s side) border(terrain field.Tile, tile *canvas.Tile) (grass [canvas.TileSize]bool) {
	for i, color := range s.colors(tile) {
		grass[i] = color == colorMeadowMid || color == colorMeadowDark && terrain != field.TallGrass
	}
	return grass
}

// middle は、角の境目が届かない範囲で、境目の外の草の画素と、木の葉に隠れた画素を数える。
func middle(terrain field.Tile, tile *canvas.Tile, s side) (grass, leaves int) {
	colors, border := s.colors(tile), s.border(terrain, tile)
	for i := 5; i < 11; i++ {
		switch {
		case isTree(colors[i]):
			leaves++
		case border[i]:
			grass++
		}
	}
	return grass, leaves
}

func TestEdgesAppearOnlyWhereTheTerrainEnds(t *testing.T) {
	g := New(noBackup{})
	for _, id := range grassMaps {
		m := id.Get()
		width, height := m.Size()
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				tile := m.At(x, y)
				if !hasEdges(tile) {
					continue
				}
				for _, s := range []side{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					nx, ny := x+s.dx, y+s.dy
					outside := nx < 0 || nx >= width || ny < 0 || ny >= height
					least, most := 0, 0
					if !outside && !joins(t, tile, m.At(nx, ny)) {
						least, most = 6, 6
						if tile == field.TallGrass {
							least = 4 // 下の縁は、草の根元の影が端に届く所がある
						}
					}
					if got, leaves := middle(tile, g.art.maps[id].at(x, y), s); got+leaves < least || got > most {
						t.Errorf("map %d (%d, %d) side %+v: %d grass pixels and %d hidden by leaves, want %d to %d", id, x, y, s, got, leaves, least, most)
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
	g := New(noBackup{})
	for _, id := range grassMaps {
		m := id.Get()
		width, height := m.Size()
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				tile := m.At(x, y)
				if !hasEdges(tile) {
					continue
				}
				for _, s := range []side{{1, 0}, {0, 1}} {
					if x+s.dx >= width || y+s.dy >= height || m.At(x+s.dx, y+s.dy) != tile {
						continue
					}
					here := s.border(tile, g.art.maps[id].at(x, y))
					there := side{-s.dx, -s.dy}.border(tile, g.art.maps[id].at(x+s.dx, y+s.dy))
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
