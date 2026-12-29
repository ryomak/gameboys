package canvas

import "unsafe"

// TileSize は Tile の1辺の画素数。
const TileSize = 16

const tileWords = TileSize / 4

// Tile は、画面に敷き詰めるための、透過しない 16x16 の絵。
// 1画素ずつ描く Image と違い、32bit 単位で描く。
type Tile [TileSize * tileWords]uint32

// NewTile は、左上から行ごとに並べた TileSize*TileSize 個の色番号から Tile を作る。
func NewTile(pix []uint8) Tile {
	var t Tile
	for i := range t {
		p := pix[i*4 : i*4+4]
		t[i] = uint32(p[0]) | uint32(p[1])<<8 | uint32(p[2])<<16 | uint32(p[3])<<24
	}
	return t
}

// DrawTile は左上を (x, y) に合わせて描く。画面外の部分は描かない。
// 32bit 単位で書くため、x は4の倍数に切り捨てる。
func (c *Canvas) DrawTile(t *Tile, x, y int) {
	left, right := clip(x>>2, tileWords, Width/4)
	top, bottom := clip(y, TileSize, Height)
	if left == right || top == bottom {
		return
	}
	screen := (*[Width * Height / 4]uint32)(unsafe.Pointer(&c.Pix))
	if right-left == tileWords {
		copyRows(&screen[top*Width/4+left], &t[(top-y)*tileWords], bottom-top)
		return
	}
	copyPart(&screen[top*Width/4+left], &t[(top-y)*tileWords+left-x>>2], right-left, bottom-top)
}

// copyRows は、全幅が画面に収まるタイルを rows 行（1以上）写す。
//
// 1語ずつ範囲を検査しながら写すと、1画面に数フレームかかり、歩く動きが遅くなる。
// そのため、1行をまとめて写し、範囲は呼び出し側で1回だけ確かめる。
func copyRows(dst, src *uint32, rows int) {
	d, s := (*[tileWords]uint32)(unsafe.Pointer(dst)), (*[tileWords]uint32)(unsafe.Pointer(src))
	for {
		d[0], d[1], d[2], d[3] = s[0], s[1], s[2], s[3]
		rows--
		if rows == 0 {
			return
		}
		d = (*[tileWords]uint32)(unsafe.Add(unsafe.Pointer(d), Width))
		s = (*[tileWords]uint32)(unsafe.Add(unsafe.Pointer(s), TileSize))
	}
}

// copyPart は、画面の左右の端にかかるタイルの、words 語（1以上）の幅を rows 行（1以上）写す。
// 横に歩くと毎回通るので、copyRows と同じ理由で、範囲は呼び出し側で1回だけ確かめる。
func copyPart(dst, src *uint32, words, rows int) {
	d, s := unsafe.Pointer(dst), unsafe.Pointer(src)
	for {
		for i := words*4 - 4; i >= 0; i -= 4 {
			*(*uint32)(unsafe.Add(d, i)) = *(*uint32)(unsafe.Add(s, i))
		}
		rows--
		if rows == 0 {
			return
		}
		d, s = unsafe.Add(d, Width), unsafe.Add(s, TileSize)
	}
}
