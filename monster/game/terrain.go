package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

// terrain は、地形1種類の絵。
type terrain struct {
	patterns []drawing // 敷き詰める模様。マスの位置で1つを選ぶ
	object   drawing   // 模様の上に重ねる絵。dots が空なら重ねない
	edge     *edge     // ほかの地形との境目。nil なら、境目を描かない
}

// edge は、地形の境目の絵。マスを 8x8 の4つに分け、それぞれに合う部分を模様に重ねる。
type edge struct {
	sides  drawing               // 32x32。2x2 マスの広さを、4辺とも境目にした絵
	corner drawing               // 16x16。4辺がつながり、斜めだけが境目のときの、4つの角
	meets  func(field.Tile) bool // 隣がこの地形なら境目にするか
}

const (
	partSize    = canvas.TileSize / 2
	sidesParts  = 4 // edge.sides の1辺にある部分の数
	cornerParts = 2 // edge.corner の1辺にある部分の数
)

// part は、edge の絵から切り出す 8x8 の部分。
type part uint8

const (
	noPart      part = iota
	firstSides       // ここから、edge.sides の部分が左上から並ぶ
	firstCorner = firstSides + sidesParts*sidesParts
)

// mapTiles は、1つのマップのマスごとの絵。同じ絵のマスは、同じ Tile を指す。
//
// 歩いている間に選ぶと遅くなるので、起動時にすべて選んでおく。
type mapTiles struct {
	person canvas.Image
	people []field.Position
	width  int
	tiles  []*canvas.Tile
	trees  []treeShape // マスを根元とする木
}

func (m *mapTiles) at(x, y int) *canvas.Tile {
	return m.tiles[y*m.width+x]
}

// treeAt は、(x, y) を根元とする木の形を返す。マップの外は noTree にする。
func (m *mapTiles) treeAt(x, y int) treeShape {
	if x < 0 || x >= m.width || y < 0 || y*m.width >= len(m.trees) {
		return noTree
	}
	return m.trees[y*m.width+x]
}

// tileLook は、マスの絵を決めるもの。これが同じマスは、同じ絵になる。
type tileLook struct {
	head    field.Tile
	terrain field.Tile
	pattern uint8
	parts   [4]part // 左上、右上、左下、右下
	trees   cellTrees
}

func standingPerson(t field.Tile) bool { return t == field.Villager || t == field.GrasslandRivalFigure }

func newMapTiles(trees *[treeShapeCount]canvas.Image) [field.MapCount]mapTiles {
	terrains := newTerrains()
	var decoded [field.TileCount]terrainPixels
	for i := range terrains {
		decoded[i] = terrains[i].decode()
	}
	drawn := make(map[tileLook]*canvas.Tile, 256)         // 途中で広げると、起動が延びる
	pix := make([]uint8, canvas.TileSize*canvas.TileSize) // すべてのマスで使い回す
	var maps [field.MapCount]mapTiles
	for id := range maps {
		m := field.MapID(id).Get()
		width, height := m.Size()
		built := mapTiles{width: width, tiles: make([]*canvas.Tile, width*height), trees: treeShapes(m)}
		switch field.MapID(id) {
		case field.Grassland:
			built.person = grasslandRivalFigureDrawing().image()
		case field.Town:
			built.person = villagerDrawing().image()
			house := make([]uint8, housePixels)
			for y := houseSignRow; y < height; y++ {
				for x := houseSignCol; x < width; x++ {
					if style, ok := houseStyleFor(m.At(x, y)); ok {
						built.placeHouse(x, y, style, house)
					}
				}
			}
		}
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				if built.at(x, y) != nil {
					continue
				}
				l := lookAt(m, x, y, &terrains)
				if standingPerson(l.terrain) {
					built.people = append(built.people, field.Position{Map: field.MapID(id), X: x, Y: y})
				}
				if below := m.At(x, y+1); standingPerson(below) {
					l.head = below
				}
				l.trees = built.treesOver(x, y)
				tile := drawn[l]
				if tile == nil {
					decoded[l.terrain].draw(pix, l)
					l.trees.drawOn(pix, trees)
					// 人物は動かないので、歩くたびに全員を描かずに済むよう地形に重ねておく。
					if standingPerson(l.head) {
						paintObject(pix, built.person.Pix[:len(pix)])
					}
					if standingPerson(l.terrain) {
						paintObject(pix, built.person.Pix[len(pix):])
					}
					picture := canvas.NewTile(pix)
					tile = &picture
					drawn[l] = tile
				}
				built.tiles[y*width+x] = tile
			}
		}
		maps[id] = built
	}
	return maps
}

func lookAt(m *field.Map, x, y int, terrains *[field.TileCount]terrain) tileLook {
	tile := m.At(x, y)
	t := &terrains[tile]
	l := tileLook{terrain: tile, pattern: uint8(patternAt(x, y, len(t.patterns)))}
	if t.edge == nil {
		return l
	}
	for i := range l.parts {
		right, down := i&1, i>>1
		dx, dy := right*2-1, down*2-1
		l.parts[i] = partOf(right, down,
			t.edge.meets(neighbor(m, x+dx, y)),
			t.edge.meets(neighbor(m, x, y+dy)),
			t.edge.meets(neighbor(m, x+dx, y+dy)))
	}
	return l
}

// patternAt は、(x, y) のマスに使う模様を、count 個から選ぶ。
// 乱数を使わず位置だけで決めるので、いつ描いても同じ模様になる。係数は、並びが規則的に見えないためのもの。
// GBA には割り算の命令がなく遅いので、剰余を使わずに 0 以上 count 未満へ縮める。
func patternAt(x, y, count int) int {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return int(h >> 16 * uint32(count) >> 16)
}

// neighbor は (x, y) の地形を返す。マップの外には、端のマスが続いているとみなす。
// 出入り口の道が、マップの端で途切れて見えないようにするため。
func neighbor(m *field.Map, x, y int) field.Tile {
	width, height := m.Size()
	return m.At(min(max(x, 0), width-1), min(max(y, 0), height-1))
}

// partOf は、マスを4つに分けた1つに重ねる部分を返す。right と down は、マスの中の位置（0 か 1）。
// horizontal、vertical、diagonal は、その位置に接する横、縦（down が 0 なら上、1 なら下）、斜めのマスとの間が境目かを表す。
func partOf(right, down int, horizontal, vertical, diagonal bool) part {
	if !horizontal && !vertical {
		if diagonal {
			return firstCorner + part(down*cornerParts+right)
		}
		return noPart
	}
	// 境目のある側は絵の外側から、ない側は内側から取る。
	column, row := 2-right, 2-down
	if horizontal {
		column = right * (sidesParts - 1)
	}
	if vertical {
		row = down * (sidesParts - 1)
	}
	return firstSides + part(row*sidesParts+column)
}

// terrainPixels は、色番号に直した terrain。patterns には object を重ねてある。
type terrainPixels struct {
	patterns      [][]uint8
	sides, corner []uint8
}

func (t *terrain) decode() terrainPixels {
	var p terrainPixels
	object := t.object.pixels()
	for _, d := range t.patterns {
		pix := d.pixels()
		paintObject(pix, object)
		p.patterns = append(p.patterns, pix)
	}
	if t.edge != nil {
		p.sides, p.corner = t.edge.sides.pixels(), t.edge.corner.pixels()
	}
	return p
}

// draw は、l の模様と境目を、マスの絵 pix に描く。
func (p *terrainPixels) draw(pix []uint8, l tileLook) {
	copy(pix, p.patterns[l.pattern])
	for i, piece := range l.parts {
		at := i/2*partSize*canvas.TileSize + i%2*partSize
		switch {
		case piece >= firstCorner:
			overlay(pix[at:], p.corner, int(piece-firstCorner), cornerParts)
		case piece >= firstSides:
			overlay(pix[at:], p.sides, int(piece-firstSides), sidesParts)
		}
	}
}

// overlay は、1辺に count 個の部分が並ぶ src から index 番目を取り、マスの絵 dst に重ねる。
func overlay(dst, src []uint8, index, count int) {
	width := count * partSize
	start := index/count*partSize*width + index%count*partSize
	for y := 0; y < partSize; y++ {
		for x := 0; x < partSize; x++ {
			if color := src[start+y*width+x]; color != colorNone {
				dst[y*canvas.TileSize+x] = color
			}
		}
	}
}

func paintObject(pix, object []uint8) {
	for i, color := range object {
		if color != colorNone {
			pix[i] = color
		}
	}
}
