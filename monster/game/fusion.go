package game

import (
	"strconv"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/fusion"
	"github.com/ryomak/gameboys/monster/roster"
)

func (g *Game) openFusion() {
	if !g.roster.CanFuse() {
		g.announce("手持ちと預かり所を合わせて、\n" + strconv.Itoa(roster.MinToFuse) + "匹以上いないと、合成できない")
		return
	}
	g.open(sheet{
		box:   partyBox,
		items: func() []string { return g.parentLines(g.parents()) },
		prompt: func(selected int) string {
			return "合成所だよ。1匹目はだれにする？\n" + g.whereabouts(g.parents()[selected])
		},
		pick: func(selected int) { g.openSecondParent(g.parents()[selected]) },
	})
}

func (g *Game) openSecondParent(a roster.Parent) {
	others := func() []roster.Parent {
		var others []roster.Parent
		for _, p := range g.parents() {
			if p != a {
				others = append(others, p)
			}
		}
		return others
	}
	g.open(sheet{
		box:   partyBox,
		items: func() []string { return g.parentLines(others()) },
		prompt: func(selected int) string {
			b := others()[selected]
			return nameAndLevel(g.monsterAt(a)) + "と、だれを合わせる？\n" + g.whereabouts(b) + "\n" + g.forecast(a, b)
		},
		pick: func(selected int) { g.openFirstMove(a, others()[selected]) },
	})
}

func (g *Game) openFirstMove(a, b roster.Parent) {
	note := func() string { return g.forecast(a, b) }
	g.openInheritance(a, note, func(move int) {
		g.openSecondMove(roster.Parent{Place: a.Place, Index: a.Index, Move: move}, b)
	})
}

// openSecondMove は、b から受け継ぐ技を選ぶメニューを開く。a の技は選び終えているものとする。
func (g *Game) openSecondMove(a, b roster.Parent) {
	note := func() string {
		return "1つ目は　" + g.monsterAt(a).Moves[a.Move].Name + "\n" + g.forecast(a, b)
	}
	g.openInheritance(b, note, func(move int) {
		g.confirmFusion(a, roster.Parent{Place: b.Place, Index: b.Index, Move: move})
	})
}

// openInheritance は、p から受け継ぐ技を選ぶメニューを開く。
func (g *Game) openInheritance(p roster.Parent, note func() string, pick func(move int)) {
	m := g.monsterAt(p)
	g.open(sheet{
		box:    partyBox,
		items:  fixed(moveLines(m.Moves)...),
		prompt: func(int) string { return m.Species.Name + "のどの技を受け継ぐ？\n" + note() },
		pick:   pick,
	})
}

func (g *Game) confirmFusion(a, b roster.Parent) {
	g.open(sheet{
		box:   restBox,
		items: fixed(yesNoItems...),
		// 技を選ぶ勢いで2匹を失わないよう、「いいえ」から選び始める。
		first: no,
		prompt: func(int) string {
			return nameAndLevel(g.monsterAt(a)) + "と" + nameAndLevel(g.monsterAt(b)) + "が\nいなくなる。合成する？\n" + g.forecast(a, b)
		},
		pick: func(selected int) {
			if selected == no {
				g.back(1)
				return
			}
			g.fuse(a, b)
		},
	})
}

// fuse は a と b を合成し、合成のメニューをすべて閉じて、生まれた1匹を紹介する。
func (g *Game) fuse(a, b roster.Parent) {
	parentA, parentB := g.monsterAt(a).Species, g.monsterAt(b).Species
	next, refusal := g.roster.Fuse(a, b)
	if refusal != roster.FusionAllowed {
		panic("game: fusion refused after the choice: " + strconv.Itoa(int(refusal)))
	}
	place := roster.ChildPlace(a, b)
	family := next.At(place)
	child := family[len(family)-1]
	lines := birthLines(child, place, !g.record.Found(child.Species))

	g.roster = next
	g.record = g.record.Try(parentA, parentB)
	g.back(len(g.sheets))
	g.open(sheet{paint: func(c *canvas.Canvas) { g.drawProfile(c, child, lines) }})
	g.announce(parentA.Name + "と" + parentB.Name + "が、\n光に包まれて、ひとつになった……！")
}

// birthLines は、生まれた1匹の絵の横に出す文章を返す。
func birthLines(child battle.Monster, place roster.Place, discovered bool) []string {
	joined := "手持ちに加わった"
	if place == roster.InStorage {
		joined = "預かり所に入った"
	}
	lines := []string{
		child.Species.Name + "が生まれた！",
		"（" + child.Species.Element.Name() + "）Lv" + strconv.Itoa(child.Level),
		joined,
	}
	if discovered {
		lines = append(lines, "はじめて見つけた！")
	}
	return lines
}

// forecast は、a と b から生まれる1匹の予告を返す。まだ見つけていない種類なら、名前を伏せる。
func (g *Game) forecast(a, b roster.Parent) string {
	ma, mb := g.monsterAt(a), g.monsterAt(b)
	name := "？"
	if s := fusion.Result(ma.Species, mb.Species); g.record.Found(s) {
		name = s.Name
	}
	return "生まれるのは　" + name + " Lv" + strconv.Itoa(fusion.ChildLevel(ma, mb))
}

// parents は、合成に使える全員を、手持ち、預かり所の順に返す。
func (g *Game) parents() []roster.Parent {
	var parents []roster.Parent
	for _, place := range [...]roster.Place{roster.InParty, roster.InStorage} {
		for i := range g.roster.At(place) {
			parents = append(parents, roster.Parent{Place: place, Index: i})
		}
	}
	return parents
}

func (g *Game) monsterAt(p roster.Parent) battle.Monster {
	return g.roster.At(p.Place)[p.Index]
}

func (g *Game) parentLines(parents []roster.Parent) []string {
	lines := make([]string, len(parents))
	for i, p := range parents {
		m := g.monsterAt(p)
		lines[i] = padRight(m.Species.Name, nameLetters) + "Lv" + padLeft(m.Level, 3) + " " +
			padRight(m.Species.Element.Name(), 2) + " " + placeName(p.Place)
	}
	return lines
}

// whereabouts は、一覧のどこを見ているかを返す。
func (g *Game) whereabouts(p roster.Parent) string {
	return placeName(p.Place) + "の" + strconv.Itoa(p.Index+1) + "/" + strconv.Itoa(len(g.roster.At(p.Place))) + "匹目"
}

func placeName(p roster.Place) string {
	if p == roster.InStorage {
		return "預かり中"
	}
	return "手持ち"
}

func nameAndLevel(m battle.Monster) string {
	return m.Species.Name + "Lv" + strconv.Itoa(m.Level)
}
