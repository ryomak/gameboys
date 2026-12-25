// Package canvas は、8bit の色番号を持つ 240x160 の作業用バッファと、その上の描画を提供する。
// ハードウェアには触れないので、通常の go test で確かめられる。
package canvas

import "unsafe"

const (
	Width  = 240
	Height = 160
)

// Canvas は1画面分の作業用バッファ。Pix[y*Width+x] が画素 (x, y) の色番号になる。
type Canvas struct {
	_   [0]uint32 // 32bit 単位の DMA で送れるよう、Pix を4バイト境界に置く
	Pix [Width * Height]uint8
}

// New は作業用バッファを確保する。38,400 バイトあるので、起動時に1回だけ関数の中で呼び、使い回す。
//
// パッケージ変数の初期値にしてはいけない。TinyGo では静的な変数になり、
// 32KB の IWRAM に置かれてあふれる。関数の中で呼べばヒープ（EWRAM）に置かれる。
func New() *Canvas {
	return new(Canvas)
}

// Clear は全画素を color にする。
func (c *Canvas) Clear(color uint8) {
	fill(c.Pix[:], color)
}

// SetPixel は1画素だけを描く。画面外なら何もしない。
func (c *Canvas) SetPixel(x, y int, color uint8) {
	if x < 0 || x >= Width || y < 0 || y >= Height {
		return
	}
	c.Pix[y*Width+x] = color
}

// FillRect は矩形を塗る。画面外の部分は描かない。
func (c *Canvas) FillRect(x, y, width, height int, color uint8) {
	left, right := clip(x, width, Width)
	top, bottom := clip(y, height, Height)
	if left == right {
		return
	}
	for row := top; row < bottom; row++ {
		fill(c.Pix[row*Width+left:row*Width+right], color)
	}
}

// Image は色番号で表した絵。Pix は Width*Height 個を左上から行ごとに並べる。
type Image struct {
	Width, Height int
	Transparent   uint8 // この色番号の画素は描かず、下の絵を残す
	Pix           []uint8
}

// DrawImage は左上を (x, y) に合わせて絵を描く。画面外の部分は描かない。
func (c *Canvas) DrawImage(img *Image, x, y int) {
	left, right := clip(x, img.Width, Width)
	top, bottom := clip(y, img.Height, Height)
	if left == right {
		return
	}
	for row := top; row < bottom; row++ {
		start := (row-y)*img.Width + left - x
		src := img.Pix[start : start+right-left]
		dst := c.Pix[row*Width+left : row*Width+right]
		for i, color := range src {
			if color != img.Transparent {
				dst[i] = color
			}
		}
	}
}

// clip は、pos から size だけ続く範囲のうち 0 以上 limit 未満の部分を返す。
// 重なりがなければ start と end が等しい。
func clip(pos, size, limit int) (start, end int) {
	if size <= 0 || pos >= limit {
		return 0, 0
	}
	if pos < 0 {
		size += pos
		pos = 0
		if size <= 0 {
			return 0, 0
		}
	}
	if size > limit-pos {
		size = limit - pos
	}
	return pos, pos + size
}

// fill は dst を color で埋める。TinyGo の copy と memset は1バイトずつ処理するため、
// 1画面を塗ると数フレームかかる。そのため 32bit 単位で書く。
//
// noinline は、色が定数の呼び出しに展開され、memset に置き換えられるのを防ぐ。
//
//go:noinline
func fill(dst []uint8, color uint8) {
	for len(dst) > 0 && uintptr(unsafe.Pointer(&dst[0]))%4 != 0 {
		dst[0] = color
		dst = dst[1:]
	}
	if len(dst) >= 4 {
		words := unsafe.Slice((*uint32)(unsafe.Pointer(&dst[0])), len(dst)/4)
		dst = dst[len(words)*4:]
		fillWords(words, uint32(color)*0x01010101)
	}
	for i := range dst {
		dst[i] = color
	}
}

func fillWords(dst []uint32, value uint32) {
	for len(dst) >= 8 {
		block := (*[8]uint32)(dst)
		block[0], block[1], block[2], block[3] = value, value, value, value
		block[4], block[5], block[6], block[7] = value, value, value, value
		dst = dst[8:]
	}
	for i := range dst {
		dst[i] = value
	}
}
