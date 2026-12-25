package game

import "github.com/ryomak/gameboys/common/text"

// messageBox は、画面の下に文章を出す枠。どの画面でも使う。
var messageBox = window(4, 100, 232, 56)

// window は、このゲームの配色の文章枠を返す。
func window(x, y, width, height int) text.Box {
	return text.Box{
		X: x, Y: y, Width: width, Height: height,
		Border: colorText, Fill: colorWindow, Ink: colorText,
	}
}
