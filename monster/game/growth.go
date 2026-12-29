package game

import (
	"slices"
	"strconv"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/roster"
)

// lesson は、手持ちの member 番が覚えようとしている技。
type lesson struct {
	member int
	move   battle.Move
}

// wrapUp は、終わった戦闘の文章に、捕まえた個体の行き先、得たお金、負けたあとの話のどれかと、手持ちの成長を続ける。
func (f *fight) wrapUp(place roster.Place, prize int) {
	switch place {
	case roster.InParty:
		f.conclude("手持ちに加わった！")
	case roster.InStorage:
		f.conclude("手持ちがいっぱいなので、預かり所に送った")
	}
	if prize > 0 {
		f.conclude(coins(prize) + "を手に入れた！")
	}
	if !f.lost() && !f.battle.Fled {
		f.shareExp()
	}
	for _, insight := range f.battle.Insights {
		l := lesson{member: insight.Member, move: insight.Move}
		if !slices.Contains(f.lessons, l) {
			f.lessons = append(f.lessons, l)
		}
	}
	f.study()
}

func (f *fight) lost() bool {
	winner, decided := f.battle.Winner()
	return decided && winner == battle.Enemy
}

// say は、いまの手持ちを見せながら出す文章を、最後に加える。
func (f *fight) say(message string) {
	pages := tell(message, f.battle.Parties)
	for i := range pages {
		pages[i].enemyGone = f.battle.Caught
	}
	f.pages = append(f.pages, pages...)
}

func (f *fight) member(index int) battle.Monster {
	return f.battle.Parties[battle.Player].Members[index].Monster
}

// setMember は、手持ちを複製してから書き換える。前のページが、変わる前の手持ちを見せているため。
func (f *fight) setMember(index int, m battle.Monster) {
	party := &f.battle.Parties[battle.Player]
	party.Members = append([]battle.Combatant(nil), party.Members...)
	party.Members[index].Monster = m
}

// shareExp は、戦った個体に経験値を入れ、覚える技を lessons に並べる。
func (f *fight) shareExp() {
	shared := false
	for i := range f.battle.Parties[battle.Player].Members {
		exp := f.battle.ExpFor(i)
		if exp == 0 {
			continue
		}
		shared = true
		before := f.member(i)
		after := before.GainExp(exp)
		f.say(expText(before, after, exp))
		f.setMember(i, after)
		if after.Level == before.Level {
			continue
		}
		f.say(levelUpText(before, after))
		for _, move := range after.Species.MovesLearned(before.Level, after.Level) {
			// 合成で受け継いだ技は、覚えるレベルより先に持っていることがある。
			if !after.Knows(move) {
				f.lessons = append(f.lessons, lesson{member: i, move: move})
			}
		}
	}
	if !shared {
		f.say("戦ったモンスターが倒れたので、\n経験値は入らなかった")
	}
}

// study は、lessons の技を順に覚えさせる。忘れる技を選ぶ必要があれば、そこで止まる。
func (f *fight) study() {
	for len(f.lessons) > 0 {
		l := f.lessons[0]
		m := f.member(l.member)
		learned, ok := m.Learn(l.move)
		if !ok {
			f.say(m.Species.Name + "は、新しい技\n" + l.move.Name + "を覚えられる。\nでも、技は4つまでしか持てない")
			f.open(chooseForget)
			return
		}
		f.setMember(l.member, learned)
		f.say(m.Species.Name + "は\n" + l.move.Name + "を覚えた！")
		f.lessons = f.lessons[1:]
	}
	if f.lost() {
		f.conclude("町に戻って休んだ。\nみんな元気になった！")
	}
}

// forget は、selected 番の技を忘れて新しい技を覚えさせる。技の数と同じ番号なら、覚えずに済ませる。
func (f *fight) forget(selected int) {
	l := f.lessons[0]
	m := f.member(l.member)
	if selected == len(m.Moves) {
		f.say(m.Species.Name + "は\n" + l.move.Name + "を覚えなかった")
	} else {
		learned, ok := m.ReplaceMove(selected, l.move)
		if !ok {
			f.say("攻撃の技がなくなってしまうので、\n" + m.Moves[selected].Name + "は忘れられない")
			return
		}
		f.setMember(l.member, learned)
		f.say(m.Species.Name + "は" + m.Moves[selected].Name + "を忘れて、\n" + l.move.Name + "を覚えた！")
	}
	f.lessons = f.lessons[1:]
	f.study()
}

// forgetPrompt は、忘れる技を選ぶ間に出す文章。
func (f *fight) forgetPrompt() []string {
	l := f.lessons[0]
	return []string{f.member(l.member).Species.Name + "はどの技を忘れる？", "新しい技", moveLine(l.move)}
}

func expText(before, after battle.Monster, exp int) string {
	name := before.Species.Name
	if before.Level >= battle.MaxLevel {
		return name + "は、もう\nこれ以上レベルが上がらない"
	}
	gained := name + "は\n経験値を" + strconv.Itoa(exp) + "得た！"
	if after.Level > before.Level {
		return gained
	}
	return gained + "\n次のレベルまで、あと" + strconv.Itoa(battle.ExpToNext(after.Level)-after.Exp)
}

func levelUpText(before, after battle.Monster) string {
	change := func(name string, from, to int) string {
		return name + strconv.Itoa(from) + "→" + strconv.Itoa(to)
	}
	b, a := before.Stats, after.Stats
	return before.Species.Name + "はレベル" + strconv.Itoa(after.Level) + "に上がった！\n" +
		change("最大HP", b.MaxHP, a.MaxHP) + "　" + change("攻撃", b.Attack, a.Attack) + "\n" +
		change("防御", b.Defense, a.Defense) + "　" + change("素早さ", b.Speed, a.Speed)
}
