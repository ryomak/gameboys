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
)

// Action は、1ターンの行動。
type Action struct {
	Kind  ActionKind
	Index int
}

// Battle は戦闘の状態。場に出るのは1匹ずつ。Parties は Side で引く。
type Battle struct {
	Parties [2]Party
}

// NewBattle は、それぞれの手持ちで始める戦闘を返す。手持ちは1匹以上。
// ひんしでない最初の個体が場に出る。
func NewBattle(player, enemy []Monster) Battle {
	return Battle{Parties: [2]Party{Player: newParty(player), Enemy: newParty(enemy)}}
}

// Winner は勝った側を返す。決着していなければ false を返す。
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
	_, over := b.Winner()
	return !over && b.Parties[side].Current().Fainted()
}

// Turn は1ターンを進め、進めた後の状態と、起きた順の出来事を返す。b は変わらない。
// 次のときはターンを進めず、b と空の出来事を返す。
//   - 決着している
//   - どちらかの側が、ひんしの個体の代わりを出していない
//   - どちらかの行動が、ない技か、CanSwitchTo が false の交代を指している
func (b Battle) Turn(actions [2]Action, rng *math.Source) (Battle, []Event) {
	if _, over := b.Winner(); over {
		return b, nil
	}
	for _, s := range sides {
		if b.NeedsReplacement(s) || !b.Parties[s].accepts(actions[s]) {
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

func (p Party) accepts(a Action) bool {
	if a.Kind == SwitchTo {
		return p.CanSwitchTo(a.Index)
	}
	return a.Index >= 0 && a.Index < len(p.Current().Moves)
}

func (b Battle) clone() Battle {
	for _, s := range sides {
		b.Parties[s].Members = append([]Combatant(nil), b.Parties[s].Members...)
	}
	return b
}
