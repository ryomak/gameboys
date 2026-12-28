//go:build tinygo

package main

import (
	"unsafe"

	"github.com/ryomak/gameboys/common/font"
	"github.com/ryomak/gameboys/common/gba/display"
	"github.com/ryomak/gameboys/common/gba/graphics"
	"github.com/ryomak/gameboys/common/gba/memory"
	"github.com/ryomak/gameboys/story/play"
)

// FillRectMode4 が正しく塗れるよう、矩形の横の位置と幅は偶数にする。
const (
	textX      = (graphics.Mode4Width - play.TextWidth) / 2
	lineHeight = 14

	headerHeight = 18
	headerTextY  = 3
	bodyY        = 25
	ruleY        = 140
	footerY      = 145

	menuY          = bodyY + play.LinesAboveMenu*lineHeight
	menuItemHeight = 20
	menuX          = 16
	menuWidth      = graphics.Mode4Width - menuX*2
	menuTextX      = (graphics.Mode4Width - play.MenuTextWidth) / 2
	menuTextY      = (menuItemHeight - font.Height) / 2

	titleY      = 56
	titleRuleY  = 80
	titleStartY = 104
)

// show は1画面を裏のバッファに描いてから、表示を切り替える。
func show(v play.View) {
	clearScreen()
	if v.Screen == play.ScreenTitle {
		drawTitle(v)
	} else {
		drawPage(v)
	}
	display.WaitForVBlank()
	display.SetFrameBuffer(graphics.GetCurrentDrawBuffer())
	graphics.SwapBuffers()
}

// clearScreen は、描画先の面を背景の色で塗る。
func clearScreen() {
	const fourPixels = graphics.PalUIBG * 0x01010101
	screen := unsafe.Pointer(graphics.GetMode4BackBuffer())
	memory.DMA3Fill32(screen, fourPixels, graphics.Mode4Width*graphics.Mode4Height/4)
	memory.WaitDMA3()
}

func drawTitle(v play.View) {
	drawCentered(titleY, v.Heading, graphics.PalGold)
	graphics.FillRectMode4(menuX, titleRuleY, menuWidth, 1, graphics.PalGray)
	drawCentered(titleStartY, v.Hint, graphics.PalWhite)
}

func drawPage(v play.View) {
	headingColor := uint8(graphics.PalWhite)
	if v.Screen == play.ScreenEnding {
		headingColor = graphics.PalGold
	}
	graphics.FillRectMode4(0, 0, graphics.Mode4Width, headerHeight, graphics.PalBlueBG)
	graphics.DrawTextMode4(textX, headerTextY, v.Heading, headingColor)
	drawRight(headerTextY, v.Progress, graphics.PalWhite)

	for i, line := range v.Lines {
		graphics.DrawTextMode4(textX, bodyY+i*lineHeight, line, graphics.PalWhite)
	}
	for i, item := range v.Menu {
		y := menuY + i*menuItemHeight
		color := uint8(graphics.PalWhite)
		if i == v.Selected {
			graphics.FillRectMode4(menuX, y, menuWidth, menuItemHeight, graphics.PalGold)
			color = graphics.PalBlack
		}
		graphics.DrawTextMode4(menuTextX, y+menuTextY, item, color)
	}

	graphics.FillRectMode4(textX, ruleY, play.TextWidth, 1, graphics.PalGray)
	graphics.DrawTextMode4(textX, footerY, v.Hint, graphics.PalCyan)
	drawRight(footerY, v.PageNumber, graphics.PalCyan)
}

func drawCentered(y int, s string, color uint8) {
	graphics.DrawTextMode4((graphics.Mode4Width-font.StringWidth(s))/2, y, s, color)
}

func drawRight(y int, s string, color uint8) {
	graphics.DrawTextMode4(textX+play.TextWidth-font.StringWidth(s), y, s, color)
}
