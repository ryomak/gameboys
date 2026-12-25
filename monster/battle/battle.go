package battle

import "github.com/ryomak/gameboys/common/math"

// Side は戦闘のどちら側か。
type Side uint8

const (
	Player Side = iota
	Enemy
)

// Opponent は相手側を返す。
func (s Side) Opponent() Side {
	return 1 - s
}

// EventKind は出来事の種類。
type EventKind uint8

const (
	MoveUsed EventKind = iota // Side が Move を使った
	Damaged                   // Side が Damage を受け、残りが HP になった。Affinity は受けた技の相性
	Fainted                   // Side がひんしになった
	Won                       // Side が勝った
)

// Event は、画面が順に表示する出来事。Kind の説明にない項目はゼロ値になる。
type Event struct {
	Kind     EventKind
	Side     Side
	Move     Move
	Affinity Affinity
	Damage   int // 計算で出た値。受ける前の HP を超えることがある
	HP       int
}

// Battle は1対1の戦闘の状態。Monsters は Side で引く。
type Battle struct {
	Monsters [2]Monster
}

// Winner は勝った側を返す。決着していなければ false を返す。
func (b Battle) Winner() (Side, bool) {
	for _, s := range [...]Side{Player, Enemy} {
		if b.Monsters[s].Fainted() {
			return s.Opponent(), true
		}
	}
	return 0, false
}

// Turn は1ターンを進め、進めた後の状態と、起きた順の出来事を返す。b は変わらない。
// choices は、それぞれの側が使う技の Moves での番号。決着した後は何も起きない。
func (b Battle) Turn(choices [2]int, rng *math.Source) (Battle, []Event) {
	if _, over := b.Winner(); over {
		return b, nil
	}
	var events []Event
	first := b.firstSide(rng)
	for _, side := range [...]Side{first, first.Opponent()} {
		var acted []Event
		b, acted = b.act(side, b.Monsters[side].Moves[choices[side]], rng)
		events = append(events, acted...)
		if _, over := b.Winner(); over {
			break
		}
	}
	return b, events
}

// firstSide は先に行動する側を返す。素早さが同じなら乱数で決める。
func (b Battle) firstSide(rng *math.Source) Side {
	player, enemy := b.Monsters[Player].Stats.Speed, b.Monsters[Enemy].Stats.Speed
	switch {
	case player > enemy:
		return Player
	case player < enemy:
		return Enemy
	}
	return Side(rng.Intn(2))
}

func (b Battle) act(side Side, move Move, rng *math.Source) (Battle, []Event) {
	opponent := side.Opponent()
	target := b.Monsters[opponent]
	damage := Damage(b.Monsters[side], target, move, rng)
	target.HP = max(target.HP-damage, 0)
	b.Monsters[opponent] = target

	events := []Event{
		{Kind: MoveUsed, Side: side, Move: move},
		{
			Kind:     Damaged,
			Side:     opponent,
			Affinity: move.Element.Against(target.Species.Element),
			Damage:   damage,
			HP:       target.HP,
		},
	}
	if target.Fainted() {
		events = append(events, Event{Kind: Fainted, Side: opponent}, Event{Kind: Won, Side: side})
	}
	return b, events
}
