package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/monster/font"
)

const (
	titleName  = "モンスターのぼうけん"
	titleStart = "はじめから"
)

var titleBox = window(84, 112, 72, 24)

func (g *Game) updateTitle(in Input) bool {
	g.titleFrames++
	if !in.Confirm {
		return false
	}
	g.rng = math.NewSource(g.titleFrames)
	g.partners = newPartnerMenu()
	g.scene = partnerScene
	return true
}

func (g *Game) drawTitle(c *canvas.Canvas) {
	c.Clear(colorSky)
	font.Font.Draw(c, titleName, (canvas.Width-font.Font.Width(titleName))/2, 40, colorOutline)
	c.DrawImage(&g.title, (canvas.Width-g.title.Width)/2, 72)
	titleBox.Draw(c, &font.Font, []string{titleStart})
}
