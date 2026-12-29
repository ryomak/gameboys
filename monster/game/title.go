package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/save"
)

const (
	titleName     = "モンスターのぼうけん"
	titleStart    = "はじめから"
	titleContinue = "つづきから"
	titleTop      = 38
	titleMenuY    = 112
)

const (
	brokenSaveText  = "セーブデータが壊れていて、\n続きから遊べない。\n「はじめから」で始められる。"
	versionSaveText = "この版では読めないセーブデータだ。\n「はじめから」で始めて、\n次にセーブすると上書きされる。"
	keptSaveText    = "いまのセーブは、まだ消えない。\n次にメニューからセーブすると、\n上書きされて消える。"
)

// openTitle は、セーブを読んでタイトルを出す。「つづきから」は、正しいセーブがあるときだけ並べる。
func (g *Game) openTitle() {
	_, g.saveErr = save.Decode(g.readBackup())
	items := []string{titleStart}
	if g.hasSave() {
		items = []string{titleContinue, titleStart}
	}
	g.titles = text.Menu{Items: items}
	g.scene = titleScene
}

func (g *Game) updateTitle(in text.MenuInput) bool {
	g.titleFrames++
	before := g.titles.Selected
	var result text.MenuResult
	g.titles, result = g.titles.Update(in)
	if result != text.MenuConfirmed {
		return g.titles.Selected != before
	}
	switch {
	case g.titles.Items[g.titles.Selected] == titleContinue:
		g.resume()
	case g.hasSave():
		g.scene = keptSaveScene
	default:
		g.choosePartner()
	}
	return true
}

// updateKeptSave は、「はじめから」を選んでも前のセーブがまだ残ることを知らせている間の操作を受ける。
func (g *Game) updateKeptSave(in text.MenuInput) bool {
	switch {
	case in.Confirm:
		g.choosePartner()
	case in.Cancel:
		g.scene = titleScene
	}
	return in.Confirm || in.Cancel
}

func (g *Game) choosePartner() {
	g.rng = math.NewSource(g.titleFrames)
	g.partners = newPartnerMenu()
	g.scene = partnerScene
}

func (g *Game) resume() {
	d, err := save.Decode(g.readBackup())
	if err != nil {
		g.openTitle()
		return
	}
	g.rng = math.NewSource(g.titleFrames)
	g.restore(d)
}

func (g *Game) drawTitle(c *canvas.Canvas) {
	nameY, menuY := 16, titleMenuY
	message := ""
	switch g.saveErr {
	case save.ErrBroken:
		message = brokenSaveText
	case save.ErrVersion:
		message = versionSaveText
	}
	if message != "" { // 下の文章に重ならないよう、上に詰める
		nameY, menuY = 20, 70
	}
	if g.scene == keptSaveScene {
		message = keptSaveText
	}

	c.Clear(colorSky)
	font.Font.Draw(c, titleName, (canvas.Width-font.Font.Width(titleName))/2, nameY, colorOutline)
	if message == "" {
		x := (canvas.Width - len(battle.Starters)*pictureSize) / 2
		for _, s := range battle.Starters {
			drawStanding(c, g.pictureOf(s, battle.Enemy), x, titleTop)
			x += pictureSize
		}
	}
	if g.scene == titleScene {
		g.titles.Draw(c, &font.Font, window(78, menuY, 84, 8+text.LineHeight*len(g.titles.Items)))
	}
	if message != "" {
		messageBox.Draw(c, &font.Font, messageBox.Pages(&font.Font, message)[0])
	}
}
