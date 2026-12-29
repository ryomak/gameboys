package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/fusion"
	"github.com/ryomak/gameboys/monster/roster"
)

const partnerLevel = 5

// startingMoney は、最初に持っているお金。
const startingMoney = 100

// startingBag は、最初に持っている道具。
var startingBag = battle.Bag{battle.CatchBell: 10, battle.HealBerry: 5, battle.CureHerb: 3}

var (
	partnerBox = window(4, 32, 136, 56)
	yesNoBox   = window(164, 32, 72, 40)
)

func newPartnerMenu() text.Menu {
	items := make([]string, len(battle.Starters))
	for i, s := range battle.Starters {
		items[i] = nameAndElement(s)
	}
	return text.Menu{Items: items}
}

const (
	yes = iota
	no
)

var yesNoItems = []string{yes: "はい", no: "いいえ"}

func (g *Game) updatePartner(in text.MenuInput) bool {
	before := g.partners.Selected
	var result text.MenuResult
	g.partners, result = g.partners.Update(in)
	switch result {
	case text.MenuConfirmed:
		g.yesNo = text.Menu{Items: yesNoItems}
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
		g.record = fusion.Record{}.Find(g.partner())
		g.bag = startingBag
		g.money = startingMoney
		g.walker = field.Start()
		g.announce(
			"小さいころ、合成所を作ったヨミに\n鈴をもらった。\nふっても、ふっても、鳴らない鈴。",
			"ある日、ヨミは姿を消した。\nこの鈴をにぎりしめて、\n相棒とヨミをさがす旅に出る。",
		)
	}
	return true
}

func (g *Game) partner() *battle.Species {
	return battle.Starters[g.partners.Selected]
}

func partnerConfirmation(s *battle.Species) string {
	return s.Name + "を相棒にしますか？"
}

func (g *Game) drawPartner(c *canvas.Canvas) {
	c.Clear(colorSky)
	font.Font.Draw(c, "いっしょに歩く相棒を選んでください", 10, 10, colorOutline)
	g.partners.Draw(c, &font.Font, partnerBox)
	message := g.partner().Description
	if g.scene == confirmScene {
		message = partnerConfirmation(g.partner())
		g.yesNo.Draw(c, &font.Font, yesNoBox)
	}
	messageBox.Draw(c, &font.Font, messageBox.Pages(&font.Font, message)[0])
}
