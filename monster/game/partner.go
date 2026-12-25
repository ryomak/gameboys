package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/roster"
)

const partnerLevel = 5

var (
	partnerBox = text.Box{
		X: 4, Y: 32, Width: 136, Height: 56,
		Border: colorText, Fill: colorWindow, Ink: colorText,
	}
	yesNoBox = text.Box{
		X: 164, Y: 32, Width: 72, Height: 40,
		Border: colorText, Fill: colorWindow, Ink: colorText,
	}
	messageBox = text.Box{
		X: 4, Y: 100, Width: 232, Height: 56,
		Border: colorText, Fill: colorWindow, Ink: colorText,
	}
)

func newPartnerMenu() text.Menu {
	items := make([]string, len(battle.Starters))
	for i, s := range battle.Starters {
		items[i] = s.Name + "（" + s.Element.Name() + "）"
	}
	return text.Menu{Items: items}
}

const (
	yes = iota
	no
)

func (g *Game) updatePartner(in text.MenuInput) bool {
	before := g.partners.Selected
	var result text.MenuResult
	g.partners, result = g.partners.Update(in)
	switch result {
	case text.MenuConfirmed:
		g.yesNo = text.Menu{Items: []string{yes: "はい", no: "いいえ"}}
		g.scene = confirmScene
	case text.MenuCanceled:
		g.scene = titleScene
	default:
		return g.partners.Selected != before
	}
	return true
}

func (g *Game) updateConfirm(in text.MenuInput) bool {
	before := g.yesNo.Selected
	var result text.MenuResult
	g.yesNo, result = g.yesNo.Update(in)
	switch {
	case result == text.MenuOpen:
		return g.yesNo.Selected != before
	case result == text.MenuCanceled || g.yesNo.Selected == no:
		g.scene = partnerScene
	default:
		g.roster, _ = roster.Roster{}.Add(battle.NewMonster(g.partner(), partnerLevel))
		g.walker = field.Start()
		g.scene = walkScene
	}
	return true
}

func (g *Game) partner() *battle.Species {
	return battle.Starters[g.partners.Selected]
}

func (g *Game) drawPartner(c *canvas.Canvas) {
	c.Clear(colorSky)
	font.Font.Draw(c, "いっしょに歩く相棒を選んでください", 10, 10, colorOutline)
	g.partners.Draw(c, &font.Font, partnerBox)
	message := g.partner().Description
	if g.scene == confirmScene {
		message = g.partner().Name + "を相棒にしますか？"
		g.yesNo.Draw(c, &font.Font, yesNoBox)
	}
	messageBox.Draw(c, &font.Font, messageBox.Pages(&font.Font, message)[0])
}
