package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/font"
)

const (
	titleName  = "モンスターのぼうけん"
	titleStart = "はじめから"

	titleTop = 38 // 相棒候補の絵の上端。題名と「はじめから」の枠の間に収める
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
	font.Font.Draw(c, titleName, (canvas.Width-font.Font.Width(titleName))/2, 16, colorOutline)
	x := (canvas.Width - len(battle.Starters)*pictureSize) / 2
	for _, s := range battle.Starters {
		drawStanding(c, g.pictureOf(s, battle.Enemy), x, titleTop)
		x += pictureSize
	}
	titleBox.Draw(c, &font.Font, []string{titleStart})
}
