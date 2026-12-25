package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/font"
)

const (
	titleName  = "モンスターのぼうけん"
	titleStart = "はじめから"
)

var titleMenu = text.Box{
	X: 84, Y: 112, Width: 72, Height: 24,
	Border: colorText, Fill: colorWindow, Ink: colorText,
}

func drawTitle(c *canvas.Canvas) {
	c.Clear(colorSky)
	font.Font.Draw(c, titleName, (canvas.Width-font.Font.Width(titleName))/2, 40, colorOutline)
	c.DrawImage(&monster, (canvas.Width-monster.Width)/2, 72)
	titleMenu.Draw(c, &font.Font, []string{titleStart})
}
