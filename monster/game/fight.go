package game

import (
	"strconv"
	"strings"

	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
)

// choice は、戦闘で選んでいるもの。
type choice uint8

const (
	chooseCommand choice = iota
	chooseMove
	chooseItem
	chooseTarget      // 道具を使う相手
	chooseSwitch      // 交代する相手
	chooseReplacement // 倒れた個体の代わり。必ず出すので、取り消せない
	chooseForget      // 新しい技のかわりに忘れる技。最後の項目は、覚えずに済ませる
	choiceCount
)

const (
	commandFight = iota
	commandCatch
	commandItem
	commandSwitch
	commandFlee
	commandObserve
)

// usableItems は、道具のメニューに並べる道具。捕まえる道具は「捕まえる」で使う。
var usableItems = [...]battle.Item{battle.HealBerry, battle.CureHerb}

const (
	nameLetters = 6 // 一覧の名前の欄の幅（文字数）。名前そのものは5文字までにする。理由は docs/README.md にある
	moveLetters = 8 // 技の名前の最大の文字数

	allItemLetters    = 7 // すべての道具の名前の最大の文字数。道具屋と START のメニューで使う
	battleItemLetters = 6 // usableItems の名前の最大の文字数。戦闘の道具のメニューで使う

	// barSteps は、HP の棒が満タンから空になるまでの更新の回数。
	// 1回の描き直しに約7フレームかかるので、増やすと文章を待つ時間が延びる。
	barSteps = 10
)

// fight は、戦闘の画面の状態。
type fight struct {
	battle battle.Battle
	rival  rivalID // 相手のライバル。野生との戦闘なら noRival
	pages  []page  // まだ送っていない文章。先頭を出している。なければ choice を選んでいる
	choice choice
	menus  [choiceCount]text.Menu

	lessons []lesson // 戦闘のあと、まだ覚えていない技。先頭から順に覚える

	bars       [2]int // HP の棒が示している値。shown の HP に少しずつ近づける
	barMembers [2]int // 棒がどの個体のものか
}

// newFight は、野生との戦闘を始める。
func newFight(b battle.Battle) *fight {
	return startFight(b, noRival, nameOf(battle.Enemy, b.Parties[battle.Enemy].Current(), noRival)+"が現れた！")
}

func newRivalFight(b battle.Battle, id rivalID) *fight {
	name := rivals[id].name
	return startFight(b, id, name+"が勝負をしかけてきた！\n"+name+"は"+
		b.Parties[battle.Enemy].Current().Species.Name+"を前に出した！")
}

func startFight(b battle.Battle, id rivalID, opening string) *fight {
	f := &fight{battle: b, rival: id, pages: tell(opening, b.Parties)}
	for side, p := range b.Parties {
		f.bars[side], f.barMembers[side] = p.Current().HP, p.Active
	}
	f.open(chooseCommand)
	return f
}

// shown は、いま画面に出す両者の手持ちを返す。
func (f *fight) shown() [2]battle.Party {
	if len(f.pages) > 0 {
		return f.pages[0].parties
	}
	return f.battle.Parties
}

func (f *fight) finished() bool {
	return f.battle.Over() && len(f.pages) == 0 && len(f.lessons) == 0
}

// enemyGone は、相手が捕まって、もう画面にいないかを返す。
func (f *fight) enemyGone() bool {
	if len(f.pages) > 0 {
		return f.pages[0].enemyGone
	}
	return f.battle.Caught
}

func (f *fight) update(in text.MenuInput, rng *math.Source) bool {
	if len(f.pages) > 0 {
		return f.updatePage(in.Confirm)
	}
	menu, result := f.menus[f.choice].Update(in)
	moved := menu.Selected != f.menus[f.choice].Selected
	f.menus[f.choice] = menu
	switch result {
	case text.MenuConfirmed:
		f.confirm(rng)
		return true
	case text.MenuCanceled:
		return f.cancel()
	}
	return moved
}

// updatePage は HP の棒を進める。動いている間の決定は、棒を動かし終えるだけで、文章は送らない。
func (f *fight) updatePage(confirm bool) bool {
	moving := f.moveBars(confirm)
	if moving || !confirm {
		return moving
	}
	f.pages = f.pages[1:]
	f.followSwitch()
	return true
}

// moveBars は、棒を shown の HP に近づけ、動いたかを返す。finish なら一度に合わせる。
func (f *fight) moveBars(finish bool) bool {
	moved := false
	for side, p := range f.shown() {
		m := p.Current()
		step := (m.Stats.MaxHP + barSteps - 1) / barSteps
		if finish {
			step = m.Stats.MaxHP
		}
		before := f.bars[side]
		f.bars[side] += min(max(m.HP-before, -step), step)
		moved = moved || f.bars[side] != before
	}
	return moved
}

// followSwitch は、場の個体が替わった側の棒を、替わった個体の HP にする。
func (f *fight) followSwitch() {
	for side, p := range f.shown() {
		if p.Active != f.barMembers[side] {
			f.bars[side], f.barMembers[side] = p.Current().HP, p.Active
		}
	}
}

func (f *fight) open(c choice) {
	f.choice = c
	f.menus[c] = f.newMenu(c)
}

func (f *fight) newMenu(c choice) text.Menu {
	party := f.battle.Parties[battle.Player]
	switch c {
	case chooseCommand:
		return text.Menu{Columns: 2, Items: []string{
			commandFight: "戦う", commandCatch: "捕まえる",
			commandItem: "道具", commandSwitch: "交代",
			commandFlee: "逃げる", commandObserve: "みやぶる",
		}}
	case chooseMove:
		return text.Menu{Items: moveLines(party.Current().Moves)}
	case chooseForget:
		// 文章を送る勢いで技を忘れないよう、「覚えない」から選び始める。
		moves := f.member(f.lessons[0].member).Moves
		return text.Menu{Items: append(moveLines(moves), "新しい技を覚えない"), Selected: len(moves)}
	case chooseItem:
		items := make([]string, len(usableItems))
		for i, item := range usableItems {
			items[i] = padRight(item.Name(), battleItemLetters) + " " + padLeft(f.battle.Bag[item], 2) + "個"
		}
		return text.Menu{Items: items}
	}
	items := make([]string, len(party.Members))
	for i, m := range party.Members {
		items[i] = memberLine(m, i == party.Active)
	}
	return text.Menu{Items: items}
}

func (f *fight) cancel() bool {
	switch f.choice {
	case chooseMove, chooseItem, chooseSwitch:
		f.choice = chooseCommand
	case chooseTarget:
		f.choice = chooseItem
	case chooseForget:
		menu := &f.menus[chooseForget]
		before := menu.Selected
		menu.Selected = len(menu.Items) - 1
		return menu.Selected != before
	default:
		return false
	}
	return true
}

func (f *fight) confirm(rng *math.Source) {
	selected := f.menus[f.choice].Selected
	switch f.choice {
	case chooseCommand:
		f.command(selected, rng)
	case chooseMove:
		f.act(battle.Action{Kind: battle.UseMove, Index: selected}, rng)
	case chooseItem:
		item := usableItems[selected]
		if f.battle.Bag[item] == 0 {
			f.refuse(battle.OutOfItem, battle.Action{Kind: battle.UseItem, Item: item})
			return
		}
		f.open(chooseTarget)
	case chooseTarget:
		item := usableItems[f.menus[chooseItem].Selected]
		f.act(battle.Action{Kind: battle.UseItem, Item: item, Index: selected}, rng)
	case chooseSwitch:
		f.act(battle.Action{Kind: battle.SwitchTo, Index: selected}, rng)
	case chooseReplacement:
		f.replace(selected)
	case chooseForget:
		f.forget(selected)
	}
}

func (f *fight) command(selected int, rng *math.Source) {
	switch selected {
	case commandFight:
		f.open(chooseMove)
	case commandCatch:
		f.act(battle.Action{Kind: battle.Catch, Item: battle.CatchBell}, rng)
	case commandItem:
		f.open(chooseItem)
	case commandSwitch:
		f.open(chooseSwitch)
	case commandObserve:
		f.act(battle.Action{Kind: battle.Observe}, rng)
	case commandFlee:
		f.act(battle.Action{Kind: battle.Flee}, rng)
	}
}

// act は、player の行動でターンを進める。選べない行動なら、理由を出して選び直しに戻る。
func (f *fight) act(player battle.Action, rng *math.Source) {
	if refusal := f.battle.Check(battle.Player, player); refusal != battle.Allowed {
		f.refuse(refusal, player)
		return
	}
	next, events := f.battle.Turn([2]battle.Action{battle.Player: player, battle.Enemy: f.enemyAction(rng)}, rng)
	if next.NeedsReplacement(battle.Enemy) {
		// 自分も倒れていたら、相手の次の1匹を見てから代わりを選べるよう、相手を先に出す。
		sent, more := next.SendNext()
		next, events = sent, append(events, more...)
	}
	f.advance(next, events)
}

// enemyAction は、相手の行動を決める。野生は、持っている技から同じ確率で選ぶ。
func (f *fight) enemyAction(rng *math.Source) battle.Action {
	if f.rival != noRival {
		return f.battle.RivalAction(rng)
	}
	wild := f.battle.Parties[battle.Enemy].Current()
	return battle.Action{Kind: battle.UseMove, Index: rng.Intn(len(wild.Moves))}
}

func (f *fight) replace(index int) {
	if !f.battle.Parties[battle.Player].CanSwitchTo(index) {
		f.refuse(battle.NoSuchChoice, battle.Action{Kind: battle.SwitchTo, Index: index})
		return
	}
	next, events := f.battle.Replace(battle.Player, index)
	f.advance(next, events)
}

// advance は、戦闘を next に進め、起きたことを文章で出す。
func (f *fight) advance(next battle.Battle, events []battle.Event) {
	f.pages = narrate(f.battle.Parties, events, f.rival)
	f.battle = next
	f.followSwitch()
	if next.NeedsReplacement(battle.Player) {
		f.open(chooseReplacement)
		return
	}
	f.open(chooseCommand)
}

func (f *fight) refuse(r battle.Refusal, a battle.Action) {
	f.pages = tell(refusalText(r, a, f.battle.Parties[battle.Player]), f.battle.Parties)
}

// conclude は、戦闘の最後の文章に message を続ける。枠に入りきらなければ、次のページに送る。
func (f *fight) conclude(message string) {
	rest, last := f.pages[:len(f.pages)-1], f.pages[len(f.pages)-1]
	pages := tell(strings.Join(last.lines, "")+"\n"+message, last.parties)
	for i := range pages {
		pages[i].enemyGone = last.enemyGone
	}
	f.pages = append(rest, pages...)
}

func moveLines(moves []battle.Move) []string {
	lines := make([]string, len(moves))
	for i, m := range moves {
		lines[i] = moveLine(m)
	}
	return lines
}

func moveLine(m battle.Move) string {
	return padRight(m.Name, moveLetters) + " " + padRight(m.Element.Name(), 2) + " " + moveNote(m)
}

// moveNote は、技の効き目を短く表す。
func moveNote(m battle.Move) string {
	switch {
	case m.Power > 0:
		return "威力" + strconv.Itoa(m.Power)
	case m.StageChange > 0:
		return "自分" + m.Stat.Name() + "+" + strconv.Itoa(m.StageChange)
	case m.StageChange < 0:
		return "相手" + m.Stat.Name() + strconv.Itoa(m.StageChange)
	}
	return "相手" + m.Inflicts.Name()
}

func memberLine(m battle.Combatant, active bool) string {
	line := padRight(m.Species.Name, nameLetters) + "Lv" + padLeft(m.Level, 3) +
		" " + padLeft(m.HP, 3) + "/" + padLeft(m.Stats.MaxHP, 3) + " "
	switch {
	case m.Fainted():
		return line + "倒れた"
	case m.Ailment != battle.Healthy:
		return line + m.Ailment.Name()
	case active:
		return line + "戦闘中"
	}
	return line
}

// padRight は、全角の文字だけの s の後ろに空白を足し、letters 文字の幅にする。
func padRight(s string, letters int) string {
	for range s {
		letters--
	}
	for ; letters > 0; letters-- {
		s += "　"
	}
	return s
}

// padLeft は、数の前に空白を足し、digits 桁の幅にする。
func padLeft(n, digits int) string {
	s := strconv.Itoa(n)
	for len(s) < digits {
		s = " " + s
	}
	return s
}
