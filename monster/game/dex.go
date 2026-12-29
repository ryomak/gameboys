package game

import (
	"strconv"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/fusion"
)

var dexBox = window(116, 4, 120, 40)

func (g *Game) openDex() {
	actions := [...]func(){g.openSpeciesList, g.openFusionList}
	g.open(sheet{
		box:   dexBox,
		items: fixed("見つけた種類", "試した合成"),
		prompt: func(int) string {
			return "見つけた種類　" + g.discovered() + "\n試した合成　" + g.fusionCount()
		},
		pick: func(selected int) { actions[selected]() },
	})
}

func (g *Game) openSpeciesList() {
	all := battle.AllSpecies()
	g.open(sheet{
		box: partyBox,
		items: func() []string {
			lines := make([]string, len(all))
			for i, s := range all {
				lines[i] = padLeft(i+1, 2) + " " + g.speciesLine(s)
			}
			return lines
		},
		prompt: func(selected int) string {
			hint := "まだ見つけていない"
			if g.record.Found(all[selected]) {
				hint = "Aで、絵と説明を見る"
			}
			return "見つけた種類　" + g.discovered() + "\n" + hint
		},
		pick: func(selected int) {
			if !g.record.Found(all[selected]) {
				g.announce("まだ見つけていない種類だ")
				return
			}
			g.openSpecies(all[selected])
		},
	})
}

// speciesLine は、一覧に出す s の名前と属性を返す。まだ見つけていなければ、どちらも伏せる。
func (g *Game) speciesLine(s *battle.Species) string {
	if !g.record.Found(s) {
		return "？"
	}
	return nameAndElement(s)
}

func nameAndElement(s *battle.Species) string {
	return s.Name + "（" + s.Element.Name() + "）"
}

func (g *Game) openSpecies(s *battle.Species) {
	g.open(sheet{paint: func(c *canvas.Canvas) { g.drawSpecies(c, s) }})
}

func (g *Game) openFusionList() {
	tried := g.record.TriedPairs()
	if len(tried) == 0 {
		g.announce("まだ合成を試していない。\n町の合成所で試せる")
		return
	}
	lines := make([]string, len(tried))
	for i, p := range tried {
		lines[i] = p.A.Name + "＋" + p.B.Name + "→" + fusion.Result(p.A, p.B).Name
	}
	g.open(sheet{
		box:   partyBox,
		items: fixed(lines...),
		prompt: func(selected int) string {
			return "試した合成　" + strconv.Itoa(selected+1) + "/" + g.fusionCount() + "\nAで、生まれた種類を見る"
		},
		pick: func(selected int) { g.openSpecies(fusion.Result(tried[selected].A, tried[selected].B)) },
	})
}

// discovered は、見つけた種類の数と、全体の数を返す。
func (g *Game) discovered() string {
	all := battle.AllSpecies()
	found := 0
	for _, s := range all {
		if g.record.Found(s) {
			found++
		}
	}
	return strconv.Itoa(found) + "/" + strconv.Itoa(len(all))
}

func (g *Game) fusionCount() string {
	return strconv.Itoa(len(g.record.TriedPairs())) + "件"
}

// drawSpecies は、s の絵、名前、属性、説明を画面いっぱいに描く。
func (g *Game) drawSpecies(c *canvas.Canvas, s *battle.Species) {
	g.drawPortrait(c, s, []string{s.Name, "属性　" + s.Element.Name()}, descriptionLines(s))
}

func descriptionLines(s *battle.Species) []string {
	return font.Font.Wrap(s.Description, statusBox.Width-2*(pictureX-statusBox.X))
}
