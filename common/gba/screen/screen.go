// Package screen は、Mode 4 の2つの面を切り替えて表示する。
// 作業用バッファ（canvas.Canvas）は Present で、裏の面へ直接描いた画面は Flip で出す。
package screen

import (
	"unsafe"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/gba/display"
	"github.com/ryomak/gameboys/common/gba/graphics"
	"github.com/ryomak/gameboys/common/gba/memory"
)

// Init は Mode 4 を有効にし、描画先と逆の面を表示する。
func Init() {
	control := uint16(display.Mode4 | display.EnableBG2)
	if graphics.GetCurrentDrawBuffer() == 0 {
		control |= display.FrameSelect
	}
	display.SetControl(control)
}

// Present は作業用バッファを裏の面へ送り終えてから、次の VBlank の始まりで表示を切り替える。
func Present(c *canvas.Canvas) {
	Copy(c)
	Flip()
}

// Copy は作業用バッファを裏の面へ送る。表示は切り替えないので、続けて裏の面に描き足せる。
// 転送中の面は表示されないので、VBlank の外で呼んでよい。
//
// noinline は、DMA が読む前に作業用バッファへの書き込みを終わらせるために付ける。
// DMA の読み取りはコンパイラから見えず、展開されると書き込みを後ろへ動かされうる。
//
//go:noinline
func Copy(c *canvas.Canvas) {
	backBuffer := unsafe.Pointer(graphics.GetMode4BackBuffer())
	memory.DMA3Copy32(backBuffer, unsafe.Pointer(&c.Pix), uint32(unsafe.Sizeof(c.Pix)/4))
	memory.WaitDMA3()
}

// Flip は、描き終えた裏の面を次の VBlank の始まりで表示し、もう一方の面を描画先にする。
func Flip() {
	display.WaitForVBlank()
	display.SetFrameBuffer(graphics.GetCurrentDrawBuffer())
	graphics.SwapBuffers()
}
