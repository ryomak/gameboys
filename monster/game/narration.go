package game

import (
	"strconv"
	"strings"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/font"
)

// page は、A で送るまで出しておく文章と、そのとき画面に出す両者の手持ち。
type page struct {
	lines     []string
	parties   [2]battle.Party
	enemyGone bool // 捕まえた相手は、絵を出さない
}

// tell は、文章を枠に収まるページに分ける。
func tell(message string, parties [2]battle.Party) []page {
	var pages []page
	for _, lines := range messageBox.Pages(&font.Font, message) {
		pages = append(pages, page{lines: lines, parties: parties})
	}
	return pages
}

// narrate は、parties から始まる出来事を、起きた順のページにする。
// 送る回数を減らすため、1つの行動とその結果を1ページにまとめる。rival は相手のライバル。
func narrate(parties [2]battle.Party, events []battle.Event, rival rivalID) []page {
	var pages []page
	for len(events) > 0 {
		n := 1
		for n < len(events) && !startsPage(events[n]) {
			n++
		}
		var lines []string
		for _, e := range events[:n] {
			parties[e.Side] = after(parties[e.Side], e)
			if line := describe(e, parties, rival); line != "" {
				lines = append(lines, line)
			}
		}
		added := tell(strings.Join(lines, "\n"), parties)
		for i := range added {
			added[i].enemyGone = events[0].Kind == battle.Caught
		}
		pages = append(pages, added...)
		events = events[n:]
	}
	return pages
}

// startsPage は、前の出来事と分けて出すかを返す。
func startsPage(e battle.Event) bool {
	switch e.Kind {
	case battle.Damaged, battle.Fainted, battle.StageChanged, battle.AilmentStarted,
		battle.NoEffect, battle.Healed, battle.Cured:
		return false
	case battle.AilmentEnded:
		return e.Ailment != battle.Poisoned // どくは、HP が減る文章のすぐあとに治る
	}
	return true
}

// after は、出来事のあとの手持ちを返す。画面に出る HP、異常、場の個体だけを追う。
func after(p battle.Party, e battle.Event) battle.Party {
	p.Members = append([]battle.Combatant(nil), p.Members...)
	current := &p.Members[p.Active]
	switch e.Kind {
	case battle.Damaged, battle.AilmentHurt:
		current.HP = e.HP
	case battle.Fainted, battle.AilmentEnded:
		current.Ailment = battle.Healthy
	case battle.AilmentStarted:
		current.Ailment = e.Ailment
	case battle.Switched:
		p.Active = e.Member
	case battle.Healed:
		p.Members[e.Member].HP = e.HP
	case battle.Cured:
		p.Members[e.Member].Ailment = battle.Healthy
	}
	return p
}

func nameOf(side battle.Side, m battle.Combatant, rival rivalID) string {
	switch {
	case side == battle.Player:
		return m.Species.Name
	case rival != noRival:
		return rivals[rival].name + "の" + m.Species.Name
	}
	return "野生の" + m.Species.Name
}

// describe は、出来事を1文にする。言うことがなければ空を返す。parties は、出来事のあとの手持ち。
func describe(e battle.Event, parties [2]battle.Party, rival rivalID) string {
	party := parties[e.Side]
	name := nameOf(e.Side, party.Current(), rival)
	switch e.Kind {
	case battle.Observing:
		return name + "は相手の動きをよく見ている"
	case battle.MoveUnderstood:
		return name + "は" + e.Move.Name + "をみやぶった！"
	case battle.InsightFailed:
		return e.Move.Name + "をみやぶるのに失敗した"
	case battle.MoveUnreadable:
		return e.Move.Name + "はみやぶることができない。\nこの技は覚えられない"
	case battle.MoveAlreadyKnown:
		if party.Current().Knows(e.Move) {
			return e.Move.Name + "はもう覚えている"
		}
		return e.Move.Name + "はもうみやぶっている"
	case battle.MoveUsed:
		return name + "の" + e.Move.Name + "！"
	case battle.Damaged:
		return affinityLine(e.Affinity)
	case battle.Fainted:
		return name + "は倒れた！"
	case battle.Won:
		if e.Side == battle.Enemy {
			return "戦えるモンスターがいない……"
		}
		if rival != noRival {
			return rivals[rival].name + "に勝った！"
		}
		return nameOf(battle.Enemy, parties[battle.Enemy].Current(), rival) + "に勝った！"
	case battle.Switched:
		return name + "が前に出た！"
	case battle.StageChanged:
		if e.StageChange < 0 {
			return name + "の" + e.Stat.Name() + "が下がった！"
		}
		return name + "の" + e.Stat.Name() + "が上がった！"
	case battle.NoEffect:
		return name + "には効果がなかった"
	case battle.ItemUsed:
		if e.Item == battle.CatchBell {
			return e.Item.Name() + "を鳴らした！"
		}
		return party.Members[e.Member].Species.Name + "に" + e.Item.Name() + "を使った！"
	case battle.Healed:
		return "HPが回復した！"
	case battle.Cured:
		return e.Ailment.Name() + "が治った！"
	case battle.Caught:
		return name + "を捕まえた！"
	case battle.BrokeFree:
		return name + "は抜け出した！"
	case battle.Fled:
		return "うまく逃げきれた！"
	case battle.AilmentStarted:
		return name + ailmentStartLine(e.Ailment)
	case battle.AilmentHurt:
		return name + "は" + e.Ailment.Name() + "で弱った！"
	case battle.AilmentEnded:
		return name + "の" + e.Ailment.Name() + "が治った！"
	case battle.Immobilized:
		return name + "はしびれて動けない！"
	}
	panic("game: no message for event kind " + strconv.Itoa(int(e.Kind)))
}

func ailmentStartLine(a battle.Ailment) string {
	if a == battle.Numbed {
		return "はしびれた！"
	}
	return "は" + a.Name() + "になった！"
}

func affinityLine(a battle.Affinity) string {
	switch a {
	case battle.Strong:
		return "有利な技だ！　よく効いた！"
	case battle.Weak:
		return "不利な技だ……　あまり効かない"
	}
	return ""
}

// refusalText は、行動 a を選べない理由を文章にする。
func refusalText(r battle.Refusal, a battle.Action, party battle.Party) string {
	switch r {
	case battle.NotWild:
		if a.Kind == battle.Catch {
			return "相手のモンスターは、捕まえられない"
		}
		return "この勝負からは、逃げられない"
	case battle.NoRoom:
		return "手持ちも預かり所もいっぱいで、捕まえられない"
	case battle.OutOfItem:
		return a.Item.Name() + "をもう持っていない"
	case battle.Useless:
		return "いま使っても効果がない"
	case battle.NoSuchChoice:
		if a.Kind == battle.SwitchTo {
			return cannotSwitchText(party.Members[a.Index])
		}
	}
	panic("game: no message for refusal " + strconv.Itoa(int(r)) + " of action kind " + strconv.Itoa(int(a.Kind)))
}

func cannotSwitchText(m battle.Combatant) string {
	if m.Fainted() {
		return m.Species.Name + "は倒れていて戦えない"
	}
	return m.Species.Name + "はもう前に出ている"
}
