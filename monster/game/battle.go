package game

import (
	"strconv"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
)

var (
	promptBox  = window(4, 100, 96, 56)
	commandBox = window(100, 100, 136, 56)
	partyBox   = window(4, 4, 232, 96)
	fourMoves  = window(4, 89, 232, 70) // messageBox に入らない4行の技のメニュー
)

func (g *Game) updateBattle(in text.MenuInput) bool {
	wasOver := g.fight.battle.Over()
	changed := g.fight.update(in, g.rng)
	if !wasOver && g.fight.battle.Over() {
		// ここでは行き先を文章にするだけ。手持ちには、成長と技の選択が終わってから settle で一度だけ映す。
		_, place := g.roster.AfterBattle(g.fight.battle)
		g.fight.wrapUp(place, g.prize())
	}
	if g.fight.finished() {
		g.settle()
		g.scene = walkScene
		return true
	}
	return changed
}

// settle は、終わった戦闘の結果を手持ち、道具、お金に映す。負けていたら、全員を回復して町に戻す。
func (g *Game) settle() {
	b := g.fight.battle
	g.roster, _ = g.roster.AfterBattle(b)
	g.bag = b.Bag
	g.money += g.prize()
	if g.fight.lost() {
		g.roster = g.roster.Rested()
		g.walker = field.Start()
	}
}

// prize は、終わった戦闘で得るお金を返す。持てる上限を超える分は入らない。
func (g *Game) prize() int {
	return min(g.fight.battle.Prize(), battle.MaxMoney-g.money)
}

func (g *Game) drawBattle(c *canvas.Canvas) {
	f := g.fight
	c.FillRect(0, 0, canvas.Width, horizon, colorSky)
	c.FillRect(0, horizon, canvas.Width, canvas.Height-horizon, colorGrass)
	if len(f.pages) > 0 || !f.choice.usesPartyBox() {
		for side, p := range f.shown() {
			drawPatch(c, battle.Side(side))
			g.drawCombatant(c, battle.Side(side), p.Current())
		}
	}
	if len(f.pages) > 0 {
		messageBox.Draw(c, &font.Font, f.pages[0].lines)
		return
	}
	menu := f.menus[f.choice]
	switch f.choice {
	case chooseCommand:
		name := f.battle.Parties[battle.Player].Current().Species.Name
		bells := strconv.Itoa(f.battle.Bag[battle.CatchBell])
		promptBox.Draw(c, &font.Font, []string{name + "は", "どうする？", "すず " + bells + "個"})
		menu.Draw(c, &font.Font, commandBox)
	case chooseMove:
		menu.Draw(c, &font.Font, moveBox(len(menu.Items)))
	case chooseItem:
		promptBox.Draw(c, &font.Font, []string{"どれを使う？"})
		menu.Draw(c, &font.Font, commandBox)
	case chooseForget:
		menu.Draw(c, &font.Font, partyBox)
		messageBox.Draw(c, &font.Font, f.forgetPrompt())
	default:
		menu.Draw(c, &font.Font, partyBox)
		messageBox.Draw(c, &font.Font, []string{partyPrompt(f.choice)})
	}
}

// usesPartyBox は、partyBox で選ぶかを返す。partyBox は両者より狭いので、その間は両者を描かない。
func (c choice) usesPartyBox() bool {
	switch c {
	case chooseTarget, chooseSwitch, chooseReplacement, chooseForget:
		return true
	}
	return false
}

func moveBox(moves int) text.Box {
	if moves == battle.MaxMoves {
		return fourMoves
	}
	return messageBox
}

func partyPrompt(c choice) string {
	switch c {
	case chooseTarget:
		return "だれに使う？"
	case chooseReplacement:
		return "次はだれが戦う？"
	}
	return "だれと交代する？"
}

const horizon = 40

// standings は、モンスターの絵の場所（pictureSize 四方）と、名前と HP の枠の置き場所。
// 数値の理由は docs/README.md の「戦闘の画面」にある。
var standings = [2]struct{ x, y, panelX, panelY int }{
	battle.Player: {x: 0, y: 23, panelX: 66, panelY: 46},
	battle.Enemy:  {x: 176, y: 2, panelX: 66, panelY: 2},
}

// drawPatch は、side の足元の丸い地面を、絵の場所の幅で描く。
func drawPatch(c *canvas.Canvas, side battle.Side) {
	at := standings[side]
	for i, inset := range [...]int{14, 6, 2, 0, 0, 2, 6, 14} {
		c.FillRect(at.x+inset, at.y+pictureSize-6+i, pictureSize-2*inset, 1, colorTuft)
	}
}

const (
	panelWidth, panelHeight = 108, 42
	panelPadding            = 4
	gaugeWidth              = panelWidth - 2*panelPadding
)

func (g *Game) drawCombatant(c *canvas.Canvas, side battle.Side, m battle.Combatant) {
	at, hp := standings[side], g.fight.bars[side]
	gone := side == battle.Enemy && g.fight.enemyGone()
	if hp > 0 && !gone {
		drawStanding(c, g.pictureOf(m.Species, side), at.x, at.y)
	}

	panel := window(at.panelX, at.panelY, panelWidth, panelHeight)
	panel.Draw(c, &font.Font, nil)
	x, y := panel.X+panelPadding, panel.Y+panelPadding
	font.Font.Draw(c, m.Species.Name, x, y, colorText)
	level := "Lv" + strconv.Itoa(m.Level)
	font.Font.Draw(c, level, x+gaugeWidth-font.Font.Width(level), y, colorText)
	font.Font.Draw(c, "HP "+strconv.Itoa(hp)+"/"+strconv.Itoa(m.Stats.MaxHP), x, y+21, colorText)
	ailment := m.Ailment.Name()
	font.Font.Draw(c, ailment, x+gaugeWidth-font.Font.Width(ailment), y+21, colorHPHalf)

	c.FillRect(x, y+15, gaugeWidth, 4, colorGauge)
	c.FillRect(x, y+15, (hp*gaugeWidth+m.Stats.MaxHP-1)/m.Stats.MaxHP, 4, hpColor(hp, m.Stats.MaxHP))
}

func hpColor(hp, maxHP int) uint8 {
	switch {
	case hp*5 <= maxHP:
		return colorHPLow
	case hp*2 <= maxHP:
		return colorHPHalf
	}
	return colorHPHigh
}
