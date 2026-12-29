package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

// 木の絵は 32x32。根元のマスの中央と下端にそろえるので、左右に半マス、上に1マスはみ出す。
const (
	treeSize = 2 * canvas.TileSize
	treeSide = (treeSize - canvas.TileSize) / 2 // 根元のマスから左右にはみ出す幅
	treeRise = treeSize - canvas.TileSize       // 根元のマスから上にはみ出す高さ
)

// treeShape は、木の形。
type treeShape uint8

const (
	noTree treeShape = iota
	tallTree
	wideTree
	lowTree
	treeShapeCount
)

func newTrees() [treeShapeCount]canvas.Image {
	return [treeShapeCount]canvas.Image{
		tallTree: tallTreeDrawing().image(),
		wideTree: wideTreeDrawing().image(),
		lowTree:  lowTreeDrawing().image(),
	}
}

// treeShapes は、m のマスごとに、そこを根元とする木の形を並べて返す。
func treeShapes(m *field.Map) []treeShape {
	width, height := m.Size()
	shapes := make([]treeShape, 0, width*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			shapes = append(shapes, shapeAt(m, x, y))
		}
	}
	return shapes
}

// 葉は1つ北のマスに重なる。そこが道や花なら、何のマスか分かるよう、低い木にする。
func shapeAt(m *field.Map, x, y int) treeShape {
	if m.At(x, y) != field.Tree {
		return noTree
	}
	switch neighbor(m, x, y-1) {
	case field.Ground, field.Tree:
	default:
		return lowTree
	}
	if nearerInRow(x, y) {
		return tallTree
	}
	return wideTree
}

// nearerInRow は、横に並ぶ木のうち、(x, y) の木を両隣より手前に描くかを返す。
// 1本おきに手前へ出すと、同じ形が端から順に重なるより、自然な茂みに見える。
// 上下左右に隣り合うマスで必ず逆になる。drawOn がこれを前提にしているので、式を変えるときは一緒に直す。
func nearerInRow(x, y int) bool {
	return (x+y)&1 == 0
}

// cellTrees は、1マスにかかる木。マスと同じ行の3本、1つ南の行の3本の順に、左から並べる。
type cellTrees struct {
	shapes [6]treeShape
	nearer bool // マスと同じ位置の木が、両隣より手前か
}

func (m *mapTiles) treesOver(x, y int) cellTrees {
	var trees cellTrees
	found := false
	for i := range trees.shapes {
		shape := m.treeAt(x+i%3-1, y+i/3)
		trees.shapes[i] = shape
		found = found || shape != noTree
	}
	trees.nearer = found && nearerInRow(x, y) // 木のないマスどうしで、同じ絵を共有できるようにする
	return trees
}

// drawOn は、マスの絵 pix に、奥の木から順に重ねる。
func (trees *cellTrees) drawOn(pix []uint8, images *[treeShapeCount]canvas.Image) {
	sides, center := [...]int{0, 2}, [...]int{1}
	first, second := center[:], sides[:]
	if trees.nearer {
		first, second = second, first
	}
	trees.drawRow(pix, images, 0, first)
	trees.drawRow(pix, images, 0, second)
	// 1つ南の行では、手前と奥が逆になる（nearerInRow が市松模様のため）
	trees.drawRow(pix, images, 1, second)
	trees.drawRow(pix, images, 1, first)
}

func (trees *cellTrees) drawRow(pix []uint8, images *[treeShapeCount]canvas.Image, row int, columns []int) {
	const size = canvas.TileSize
	for _, column := range columns {
		if shape := trees.shapes[row*3+column]; shape != noTree {
			putTree(pix, &images[shape], (column-1)*size-treeSide, row*size-treeRise, paintLeaves)
		}
	}
}

// putTree に渡す mask。木の色番号との論理積を書く。
const (
	paintLeaves = 0xFF
	eraseBehind = colorNone
)

// putTree は、16x16 の絵 dst のうち、左上が (x, y) の木に重なる画素を書き換える。
// 起動時と歩くたびに通るので、画素ごとの関数呼び出しを避け、2つの使い方を mask で分ける。
func putTree(dst []uint8, tree *canvas.Image, x, y int, mask uint8) {
	const size = canvas.TileSize
	left, right := max(x, 0), min(x+treeSize, size)
	if left >= right {
		return
	}
	for row := max(y, 0); row < min(y+treeSize, size); row++ {
		start := (row-y)*treeSize - x
		src := tree.Pix[start+left : start+right]
		out := dst[row*size+left : row*size+right]
		for i, color := range src {
			if color != colorNone {
				out[i] = color & mask
			}
		}
	}
}

// drawHero は、手前の木の葉に隠れる所を除いて、主人公を描く。(x, y) はマップの中での位置。
//
// 木は地面の絵に重ねてあるので、葉を描き直す代わりに、葉のある画素に主人公を描かない。
func (a *fieldArt) drawHero(c *canvas.Canvas, tiles *mapTiles, facing field.Direction, x, y, cameraX, cameraY int) {
	const size = canvas.TileSize
	hero := &a.hero[facing]
	hidden := false
	for row := y/size + 1; row <= (y+size-1)/size+1; row++ {
		for column := x/size - 1; column <= (x+size-1)/size+1; column++ {
			shape := tiles.treeAt(column, row)
			if shape == noTree {
				continue
			}
			if !hidden {
				hidden = true
				copy(a.behind.Pix, hero.Pix)
				hero = &a.behind
			}
			putTree(a.behind.Pix, &a.trees[shape], column*size-treeSide-x, row*size-treeRise-y, eraseBehind)
		}
	}
	c.DrawImage(hero, x-cameraX, y-cameraY)
}
