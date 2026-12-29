package game

import (
	"strconv"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/font"
)

var (
	startBox  = window(164, 4, 72, 56)
	memberBox = window(100, 4, 136, 40)
	statusBox = window(4, 4, 232, 152)
)

func (g *Game) openStartMenu() {
	actions := [...]func(){g.openParty, g.openBag, g.openDex}
	g.open(sheet{
		box:    startBox,
		items:  fixed("手持ち", "道具", "図鑑"),
		prompt: func(int) string { return g.purse() },
		pick:   func(selected int) { actions[selected]() },
	})
}

func (g *Game) openParty() {
	g.open(sheet{
		box:    partyBox,
		items:  g.partyLines,
		prompt: func(int) string { return "だれにする？\n戦いは、上の元気な1匹から始まる" },
		pick:   g.openMember,
	})
}

func (g *Game) openMember(member int) {
	actions := [...]func(member int){g.openStatus, g.openReorder}
	g.open(sheet{
		box:    memberBox,
		items:  fixed("能力と技を見る", "並べ替える"),
		prompt: func(int) string { return g.roster.Party[member].Species.Name + "をどうする？" },
		pick:   func(selected int) { actions[selected](member) },
	})
}

func (g *Game) openStatus(member int) {
	g.open(sheet{paint: func(c *canvas.Canvas) { g.drawStatus(c, g.roster.Party[member]) }})
}

func (g *Game) openReorder(member int) {
	if len(g.roster.Party) == 1 {
		g.announce("並べ替える相手がいない")
		return
	}
	g.open(sheet{
		box:    partyBox,
		items:  g.partyLines,
		prompt: func(int) string { return g.roster.Party[member].Species.Name + "と、だれを入れ替える？" },
		pick: func(other int) {
			g.roster, _ = g.roster.Reorder(member, other)
			g.back(2)
		},
	})
}

func (g *Game) openBag() {
	g.open(sheet{
		box: partyBox,
		items: func() []string {
			lines := make([]string, len(battle.Items))
			for i, item := range battle.Items {
				lines[i] = padRight(item.Name(), allItemLetters) + " " + padLeft(g.bag[item], 2) + "個"
			}
			return lines
		},
		prompt: func(selected int) string { return battle.Items[selected].Description() + "\n" + g.purse() },
		pick:   func(selected int) { g.useItem(battle.Items[selected]) },
	})
}

func (g *Game) useItem(item battle.Item) {
	switch {
	case !item.UsableOutsideBattle():
		g.announce(item.Name() + "は、\n戦いの中で使う道具だ")
		return
	case g.bag[item] == 0:
		g.announce(item.Name() + "をもう持っていない")
		return
	}
	g.open(sheet{
		box:   partyBox,
		items: g.partyLines,
		prompt: func(int) string {
			return "だれに使う？\n" + item.Name() + "　あと" + strconv.Itoa(g.bag[item]) + "個"
		},
		pick: func(member int) {
			healed, ok := item.UseOn(g.roster.Party[member])
			if !ok {
				g.announce("いま使っても効果がない")
				return
			}
			g.roster = g.roster.WithMember(member, healed)
			g.bag[item]--
			g.announce(healed.Species.Name + "に" + item.Name() + "を使った！\nHPが回復した！")
			if g.bag[item] == 0 {
				g.back(1)
			}
		},
	})
}

// drawStatus は、m の能力と技を画面いっぱいに描く。
func (g *Game) drawStatus(c *canvas.Canvas, m battle.Monster) {
	g.drawProfile(c, m, statusLines(m))
}

// drawProfile は、m の絵と技を画面いっぱいに描き、絵の横に lines を添える。
func (g *Game) drawProfile(c *canvas.Canvas, m battle.Monster, lines []string) {
	g.drawPortrait(c, m.Species, lines, moveLines(m.Moves))
}

const (
	pictureX, pictureY = 12, 16
	belowPictureY      = 84
	// besideX は、絵の横の文章の左端。最も長い能力の行（150画素）が、枠の右の余白の手前に収まる。
	besideX = pictureX + pictureSize + 4
)

// drawPortrait は、s の絵を画面いっぱいの枠に描き、絵の横に beside、下に below を添える。
func (g *Game) drawPortrait(c *canvas.Canvas, s *battle.Species, beside, below []string) {
	statusBox.Draw(c, &font.Font, nil)
	c.FillRect(pictureX, pictureY, pictureSize, pictureSize, colorGrass)
	drawStanding(c, g.pictureOf(s, battle.Player), pictureX, pictureY)
	drawLines(c, beside, besideX, 10)
	drawLines(c, below, pictureX, belowPictureY)
}

func drawLines(c *canvas.Canvas, lines []string, x, y int) {
	for i, line := range lines {
		font.Font.Draw(c, line, x, y+i*text.LineHeight, colorText)
	}
}

func statusLines(m battle.Monster) []string {
	next := "次のレベルまで、あと" + strconv.Itoa(battle.ExpToNext(m.Level)-m.Exp)
	if m.Level >= battle.MaxLevel {
		next = "レベルは、もう上がらない"
	}
	return []string{
		nameAndElement(m.Species) + "Lv" + strconv.Itoa(m.Level),
		"HP " + strconv.Itoa(m.HP) + "/" + strconv.Itoa(m.Stats.MaxHP),
		"攻撃" + strconv.Itoa(m.Stats.Attack) + " 防御" + strconv.Itoa(m.Stats.Defense) + " 素早さ" + strconv.Itoa(m.Stats.Speed),
		next,
	}
}

func coins(n int) string {
	return strconv.Itoa(n) + "コイン"
}

func (g *Game) purse() string {
	return "お金　" + coins(g.money)
}
