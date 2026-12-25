// Package screen は、作業用バッファ（canvas.Canvas）を Mode 4 の画面に表示する。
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
// 転送中の面は表示されないので、転送は VBlank の外で始めてよい。
//
// noinline は、DMA が読む前に作業用バッファへの書き込みを終わらせるために付ける。
// DMA の読み取りはコンパイラから見えず、展開されると書き込みを後ろへ動かされうる。
//
//go:noinline
func Present(c *canvas.Canvas) {
	backBuffer := unsafe.Pointer(graphics.GetMode4BackBuffer())
	memory.DMA3Copy32(backBuffer, unsafe.Pointer(&c.Pix), uint32(unsafe.Sizeof(c.Pix)/4))
	memory.WaitDMA3()

	display.WaitForVBlank()
	display.SetFrameBuffer(graphics.GetCurrentDrawBuffer())
	graphics.SwapBuffers()
}
