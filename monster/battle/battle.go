package battle

import "github.com/ryomak/gameboys/common/math"

// Side は戦闘のどちら側か。
type Side uint8

const (
	Player Side = iota
	Enemy
)

var sides = [...]Side{Player, Enemy}

// Opponent は相手側を返す。
func (s Side) Opponent() Side {
	return 1 - s
}

// Combatant は、戦闘に参加している個体と、戦闘の間だけ続く状態。
type Combatant struct {
	Monster
	Stages       Stages
	Ailment      Ailment
	AilmentTurns int  // Ailment が治るまでに、場で迎えるターンの終わりの回数
	Faltered     bool // 前に技を使おうとしたとき、しびれで動けなかった
	Fought       bool // 一度でも場に出た。倒れても変わらない
}

// Party は、片方の側の手持ち。
type Party struct {
	Members []Combatant
	Active  int // 場にいる個体の Members での番号
}

// Current は、場にいる個体を返す。
func (p Party) Current() Combatant {
	return p.Members[p.Active]
}

// CanSwitchTo は、index 番の個体を場に出せるかを返す。
// 場にいる個体と、ひんしの個体は出せない。
func (p Party) CanSwitchTo(index int) bool {
	return index >= 0 && index < len(p.Members) && index != p.Active && !p.Members[index].Fainted()
}

func (p Party) defeated() bool {
	for _, m := range p.Members {
		if !m.Fainted() {
			return false
		}
	}
	return true
}

func newParty(monsters []Monster) Party {
	p := Party{Members: make([]Combatant, len(monsters))}
	for i, m := range monsters {
		p.Members[i].Monster = m
	}
	for i, m := range monsters {
		if !m.Fainted() {
			p.Active = i
			p.Members[i].Fought = true
			break
		}
	}
	return p
}

// ActionKind は、1ターンの行動の種類。
type ActionKind uint8

const (
	UseMove  ActionKind = iota // 場の個体の Moves の Index 番の技を使う
	SwitchTo                   // 手持ちの Index 番の個体と交代する
	Catch                      // CatchBell で野生の相手を捕まえようとする
	UseItem                    // Item を、手持ちの Index 番の個体に使う
	Flee                       // 野生との戦闘から逃げる。必ず成功する
	Observe                    // 相手が使う技をみやぶろうとする
)

// Action は、1ターンの行動。
type Action struct {
	Kind  ActionKind
	Index int
	Item  Item // UseItem で使う道具
}

// Refusal は、行動を選べない理由。
type Refusal uint8

const (
	Allowed      Refusal = iota
	NoSuchChoice         // ない技や道具、CanSwitchTo が false の交代など、選択肢にないものを指している
	NotWild              // 野生との戦闘でないので、捕まえることも逃げることもできない
	NoRoom               // 手持ちも預かり所もいっぱいで、捕まえても入らない
	OutOfItem            // 道具の個数が 0
	Useless              // 道具を使っても効果がない
)

// Insight は、Player の手持ちの Member 番の個体がこの戦闘でみやぶった技。
type Insight struct {
	Member int
	Move   Move
}

// Battle は戦闘の状態。場に出るのは1匹ずつ。Parties は Side で引く。
type Battle struct {
	Parties  [2]Party
	Insights []Insight
	Bag      Bag  // Player の道具
	Wild     bool // 野生との戦闘か
	HasRoom  bool // 捕まえた個体の入る所があるか
	Caught   bool // Enemy の場の個体を捕まえて終わった
	Fled     bool // Player が逃げて終わった
}

// NewBattle は、それぞれの手持ちで始める戦闘を返す。手持ちは1匹以上。
// ひんしでない最初の個体が場に出る。
func NewBattle(player, enemy []Monster) Battle {
	return Battle{Parties: [2]Party{Player: newParty(player), Enemy: newParty(enemy)}}
}

// NewWildBattle は、野生の1匹との戦闘を返す。
// hasRoom は、捕まえた個体の入る所が、手持ちか預かり所にあるか。
func NewWildBattle(player []Monster, wild Monster, bag Bag, hasRoom bool) Battle {
	b := NewBattle(player, []Monster{wild})
	b.Bag, b.Wild, b.HasRoom = bag, true, hasRoom
	return b
}

// Over は、戦闘が終わったかを返す。勝ち負けのほか、捕まえたときと逃げたときも終わる。
func (b Battle) Over() bool {
	_, won := b.Winner()
	return won || b.Caught || b.Fled
}

// Winner は勝った側を返す。勝ち負けが決まっていなければ false を返す。
// 両者の全員が同時にひんしになったときは、相手側の勝ちとする。
func (b Battle) Winner() (Side, bool) {
	for _, s := range sides {
		if b.Parties[s].defeated() {
			return s.Opponent(), true
		}
	}
	return 0, false
}

// NeedsReplacement は、side が Replace で次の個体を出すまでターンを進められないかを返す。
func (b Battle) NeedsReplacement(side Side) bool {
	return !b.Over() && b.Parties[side].Current().Fainted()
}

// Turn は1ターンを進め、進めた後の状態と、起きた順の出来事を返す。b は変わらない。
// 次のときはターンを進めず、b と空の出来事を返す。
//   - 戦闘が終わっている
//   - どちらかの側が、ひんしの個体の代わりを出していない
//   - どちらかの行動について、Check が Allowed を返さない
func (b Battle) Turn(actions [2]Action, rng *math.Source) (Battle, []Event) {
	if b.Over() {
		return b, nil
	}
	for _, s := range sides {
		if b.NeedsReplacement(s) || b.Check(s, actions[s]) != Allowed {
			return b, nil
		}
	}
	p := progress{Battle: b.clone(), rng: rng}
	p.run(actions)
	return p.Battle, p.events
}

// Replace は、ひんしになった個体の代わりに、手持ちの index 番の個体を場に出す。ターンは使わない。b は変わらない。
// NeedsReplacement か CanSwitchTo が false なら、b と空の出来事を返す。
func (b Battle) Replace(side Side, index int) (Battle, []Event) {
	if !b.NeedsReplacement(side) || !b.Parties[side].CanSwitchTo(index) {
		return b, nil
	}
	p := progress{Battle: b.clone()}
	p.switchTo(side, index)
	return p.Battle, p.events
}

// Check は、side が行動 a を選べるかを返す。選べないときは、その理由を返す。
// 捕まえる、道具を使う、逃げる、みやぶる、を選べるのは Player だけ。
func (b Battle) Check(side Side, a Action) Refusal {
	party := b.Parties[side]
	switch {
	case a.Kind == UseMove:
		return allowedIf(a.Index >= 0 && a.Index < len(party.Current().Moves), NoSuchChoice)
	case a.Kind == SwitchTo:
		return allowedIf(party.CanSwitchTo(a.Index), NoSuchChoice)
	case side != Player:
		return NoSuchChoice
	case a.Kind == Observe:
		return Allowed
	case a.Kind == Catch:
		return b.checkCatch()
	case a.Kind == UseItem:
		return b.checkItem(party, a)
	case a.Kind == Flee:
		return allowedIf(b.Wild, NotWild)
	}
	return NoSuchChoice
}

func (b Battle) checkCatch() Refusal {
	switch {
	case !b.Wild:
		return NotWild
	case !b.HasRoom:
		return NoRoom
	}
	return allowedIf(b.Bag[CatchBell] > 0, OutOfItem)
}

func (b Battle) checkItem(party Party, a Action) Refusal {
	switch {
	case a.Item >= itemCount || a.Index < 0 || a.Index >= len(party.Members):
		return NoSuchChoice
	case b.Bag[a.Item] == 0:
		return OutOfItem
	}
	return allowedIf(a.Item.useful(party.Members[a.Index]), Useless)
}

func allowedIf(ok bool, otherwise Refusal) Refusal {
	if ok {
		return Allowed
	}
	return otherwise
}

func (b Battle) clone() Battle {
	b.Insights = append([]Insight(nil), b.Insights...)
	for _, s := range sides {
		b.Parties[s].Members = append([]Combatant(nil), b.Parties[s].Members...)
	}
	return b
}
