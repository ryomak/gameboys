package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
)

// listRows は、一度に見せる項目の数。partyBox に入る行の数に合わせる。
const listRows = 5

// sheet は、マップの上に開く画面1つ分。項目を選ぶメニューか、見せるだけの画面のどちらかになる。
// 見せるだけの画面は paint だけを持ち、ほかの項目は使わない。どちらかは viewOnly で分かる。
type sheet struct {
	box    text.Box
	items  func() []string           // 手持ちや道具が変わるたびに呼び直す
	prompt func(selected int) string // 下の枠に出す文章。1ページに収める
	pick   func(selected int)        // 決めたときにすること
	first  int                       // 開いたときに選んでおく項目

	menu text.Menu

	paint func(*canvas.Canvas) // 見せるだけの画面を描く
}

func (s sheet) viewOnly() bool {
	return s.paint != nil
}

// open は s を一番上に開く。
func (g *Game) open(s sheet) {
	if !s.viewOnly() {
		s.menu = text.Menu{Items: s.items(), Rows: listRows, Selected: s.first}
	}
	g.sheets = append(g.sheets, s)
	g.scene = sheetScene
}

// back は、上から count 枚のメニューを閉じる。
func (g *Game) back(count int) {
	left := len(g.sheets) - count
	clear(g.sheets[left:]) // 残すと、長い一覧の文字列が解放されず、GBA ではセーブのときにメモリが足りなくなる
	g.sheets = g.sheets[:left]
}

// announce は、A で送る文章を出す。messages の1つごとにページを改める。
func (g *Game) announce(messages ...string) {
	for _, m := range messages {
		g.notices = append(g.notices, messageBox.Pages(&font.Font, m)...)
	}
	g.scene = sheetScene
}

func (g *Game) updateSheets(in text.MenuInput) bool {
	changed := g.operate(in)
	if len(g.notices) == 0 && len(g.sheets) == 0 {
		g.scene = walkScene
		switch {
		case g.challenger != noRival:
			g.startRivalFight()
		case g.defeated[yomi], g.defeated[champion] && !g.partTwo:
			g.startEnding()
		}
	}
	return changed
}

func (g *Game) operate(in text.MenuInput) bool {
	if len(g.notices) > 0 {
		if in.Confirm {
			g.notices = g.notices[1:]
		}
		return in.Confirm
	}
	top := &g.sheets[len(g.sheets)-1]
	if top.viewOnly() {
		if in.Confirm || in.Cancel {
			g.back(1)
		}
		return in.Confirm || in.Cancel
	}
	before := top.menu.Selected
	menu, result := top.menu.Update(in)
	top.menu = menu
	switch result {
	case text.MenuConfirmed:
		top.pick(menu.Selected)
		g.refresh()
	case text.MenuCanceled:
		g.back(1)
	default:
		return menu.Selected != before
	}
	return true
}

// refresh は、開いているメニューの項目を作り直す。選ぶものがなくなったメニューは閉じる。
func (g *Game) refresh() {
	for i := range g.sheets {
		s := &g.sheets[i]
		if s.viewOnly() {
			continue
		}
		s.menu.Items = s.items()
		s.menu.Selected = max(min(s.menu.Selected, len(s.menu.Items)-1), 0)
	}
	if last := len(g.sheets) - 1; last >= 0 && !g.sheets[last].viewOnly() && len(g.sheets[last].menu.Items) == 0 {
		g.back(1)
	}
}

func (g *Game) drawSheets(c *canvas.Canvas) {
	g.drawField(c)
	var lines []string
	if len(g.sheets) > 0 {
		top := g.sheets[len(g.sheets)-1]
		switch {
		case !top.viewOnly():
			top.menu.Draw(c, &font.Font, top.box)
			lines = messageBox.Pages(&font.Font, top.prompt(top.menu.Selected))[0]
		case len(g.notices) == 0:
			top.paint(c)
			return
		}
	}
	if len(g.notices) > 0 {
		lines = g.notices[0]
	}
	box := messageBox
	if len(g.sheets) == 0 && g.walker.Ahead() == field.TowerTowa {
		box.Y = 4
	}
	box.Draw(c, &font.Font, lines)
}

func fixed(items ...string) func() []string {
	return func() []string { return items }
}

func (g *Game) partyLines() []string {
	return monsterLines(g.roster.Party)
}

func monsterLines(monsters []battle.Monster) []string {
	lines := make([]string, len(monsters))
	for i, m := range monsters {
		lines[i] = memberLine(battle.Combatant{Monster: m}, false)
	}
	return lines
}
