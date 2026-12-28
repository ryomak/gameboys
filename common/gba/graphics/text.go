package graphics

import (
	"runtime/volatile"
	"unsafe"

	"github.com/ryomak/gameboys/common/font"
)

// DrawTextMode4 Mode 4で文字列を1行描画（バックバッファ）
//
// x, y は左上の位置。背景は塗らず、画面の外にはみ出した点は描かない。
// 改行は描かずに読み飛ばすので、text.WrapFunc の行をそのまま渡せる。
// 収録していない文字は「〓」で描く。
func DrawTextMode4(x, y int, s string, colorIndex uint8) {
	for _, r := range s {
		width := font.Width(r)
		if width == 0 {
			continue
		}
		glyph, _ := font.Lookup(r)
		drawGlyphMode4(x, y, glyph, colorIndex)
		x += width
	}
}

// drawGlyphMode4 は1文字を、VRAM の書き込み単位である横2ピクセルずつ描く。
// 8bitで書くと隣のピクセルにも同じ値が入るため、片側だけのときは16bitで読んで差し替える。
// Register16 のメソッドは -opt=z で関数呼び出しになって遅いので、命令に直接変わる関数を使う。
func drawGlyphMode4(x, y int, glyph font.Glyph, colorIndex uint8) {
	if x <= -font.FullWidth || x >= Mode4Width {
		return
	}
	clipLeft := max(0, -x)
	x += clipLeft
	visible := uint16(0xFFFF)
	if right := Mode4Width - x; right < 16 {
		visible <<= 16 - right
	}
	odd := x & 1

	left := uint16(colorIndex)
	right := left << 8
	buffer := GetMode4BackBuffer()
	for row := max(0, -y); row < min(font.Height, Mode4Height-y); row++ {
		bits := glyph.Row(row) << clipLeft & visible >> odd
		addr := buffer + uintptr((y+row)*Mode4Width+x-odd)
		for ; bits != 0; bits <<= 2 {
			pair := (*uint16)(unsafe.Pointer(addr))
			switch bits >> 14 {
			case 0b11:
				volatile.StoreUint16(pair, left|right)
			case 0b10:
				volatile.StoreUint16(pair, volatile.LoadUint16(pair)&0xFF00|left)
			case 0b01:
				volatile.StoreUint16(pair, volatile.LoadUint16(pair)&0x00FF|right)
			}
			addr += 2
		}
	}
}
