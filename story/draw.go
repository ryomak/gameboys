//go:build tinygo

package main

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/font"
	"github.com/ryomak/gameboys/common/gba/graphics"
	"github.com/ryomak/gameboys/common/gba/screen"
	"github.com/ryomak/gameboys/story/background"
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

	// 背景の上で文字が読めるよう、暗くする範囲。OrRectMode4 のため、横の位置と幅は4の倍数にする。
	shadeX       = 8
	shadeWidth   = graphics.Mode4Width - shadeX*2
	shadePadding = 3

	// 待つ画面の、並んだ印。
	markY     = 88
	markSize  = 8
	markPitch = 24
	marksX    = (graphics.Mode4Width - (play.WaitSteps-1)*markPitch - markSize) / 2

	titleY      = 56
	titleRuleY  = 80
	titleStartY = 104
)

// renderer は画面を描く。背景は広げるのに時間がかかるので、最後に使った1枚を取っておく。
type renderer struct {
	picture *canvas.Canvas
	loaded  background.ID
}

func newRenderer() *renderer {
	return &renderer{picture: canvas.New()}
}

// loadBackgroundPalettes は、すべての背景の色を書く。表示を始める前に1回だけ呼ぶ。
func loadBackgroundPalettes() {
	for id := background.ID(1); id.Valid(); id++ {
		first := background.FirstColor(id)
		for i, color := range background.Palette(id) {
			graphics.SetMode4Palette(first+uint8(i), color)
		}
	}
}

// show は1画面を裏のバッファに描いてから、表示を切り替える。
func (r *renderer) show(v play.View) {
	if r.drawBackground(v.Background) {
		shadeText(v)
	} else {
		graphics.ClearMode4Screen(graphics.PalUIBG)
	}
	if v.Screen == play.ScreenTitle {
		drawTitle(v)
	} else {
		drawPage(v)
	}
	screen.Flip()
}

// drawBackground は背景を画面全体に描く。一覧にない番号なら、何も描かずに false を返す。
func (r *renderer) drawBackground(id background.ID) bool {
	if !id.Valid() {
		return false
	}
	if id != r.loaded {
		background.Draw(r.picture, id)
		r.loaded = id
	}
	screen.Copy(r.picture)
	return true
}

// shadeText は、文字を置く所だけ背景を暗くする。
func shadeText(v play.View) {
	shadeRows(bodyY-shadePadding, len(v.Lines)*lineHeight+shadePadding)
	if len(v.Menu) > 0 {
		shadeRows(menuY-shadePadding, len(v.Menu)*menuItemHeight+shadePadding*2)
	}
	graphics.OrRectMode4(0, ruleY, graphics.Mode4Width, graphics.Mode4Height-ruleY, background.DimBit)
}

func shadeRows(y, height int) {
	graphics.OrRectMode4(shadeX, y, shadeWidth, height, background.DimBit)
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

	if v.Screen == play.ScreenWaiting {
		drawWaitMarks(v.WaitStep)
	}

	graphics.FillRectMode4(textX, ruleY, play.TextWidth, 1, graphics.PalGray)
	graphics.DrawTextMode4(textX, footerY, v.Hint, graphics.PalCyan)
	drawRight(footerY, v.PageNumber, graphics.PalCyan)
}

// drawWaitMarks は、並んだ印のうち step 番目だけを大きく光らせる。
func drawWaitMarks(step int) {
	for i := 0; i < play.WaitSteps; i++ {
		x := marksX + i*markPitch
		if i == step {
			graphics.FillRectMode4(x-2, markY-2, markSize+4, markSize+4, graphics.PalGold)
			continue
		}
		graphics.FillRectMode4(x, markY, markSize, markSize, graphics.PalGray)
	}
}

func drawCentered(y int, s string, color uint8) {
	graphics.DrawTextMode4((graphics.Mode4Width-font.StringWidth(s))/2, y, s, color)
}

func drawRight(y int, s string, color uint8) {
	graphics.DrawTextMode4(textX+play.TextWidth-font.StringWidth(s), y, s, color)
}
