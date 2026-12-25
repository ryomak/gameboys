package battle

import (
	"reflect"
	"testing"

	"github.com/ryomak/gameboys/common/math"
)

var elements = []Element{Fire, Grass, Earth, Wind, Water}

func fighter(e Element, speed int) Monster {
	return Monster{
		Species: &Species{Element: e},
		Level:   5,
		Stats:   Stats{MaxHP: 100, Attack: 20, Defense: 20, Speed: speed},
		HP:      100,
		Moves:   []Move{{Element: e, Power: 10}},
	}
}

func TestEveryElementHasStrongAndWeakOpponents(t *testing.T) {
	for _, own := range elements {
		var beats, losesTo int
		for _, other := range elements {
			if own.Against(other) == Strong {
				beats++
			}
			if other.Against(own) == Strong {
				losesTo++
			}
			if (own.Against(other) == Strong) != (other.Against(own) == Weak) {
				t.Errorf("affinity between %d and %d is not symmetric", own, other)
			}
		}
		if beats == 0 || losesTo == 0 {
			t.Errorf("element %d beats %d and loses to %d elements, want at least 1 each", own, beats, losesTo)
		}
	}
}

func TestDamageIsOrderedByAffinity(t *testing.T) {
	for _, power := range []int{1, 10, 40} {
		for _, e := range elements {
			// 乱数の揺れが最大に違っても、順序は入れ替わらない。
			lowest := map[Affinity]int{}
			highest := map[Affinity]int{}
			for _, target := range elements {
				a := e.Against(target)
				for seed := uint32(0); seed < 200; seed++ {
					d := Damage(fighter(e, 1), fighter(target, 1), Move{Element: e, Power: power}, math.NewSource(seed))
					if low, ok := lowest[a]; !ok || d < low {
						lowest[a] = d
					}
					highest[a] = max(highest[a], d)
				}
			}
			if lowest[Strong] <= highest[Normal] || lowest[Normal] <= highest[Weak] {
				t.Errorf("element %d power %d: lowest %v, highest %v", e, power, lowest, highest)
			}
		}
	}
}

func TestHigherLevelDealsMoreDamage(t *testing.T) {
	target := fighter(Fire, 1)
	for _, e := range elements { // 有利、普通、不利のどれでも成り立つ
		for seed := uint32(0); seed < 50; seed++ {
			sameStats, grown := 0, 0
			for level := 1; level <= 100; level++ {
				attacker := fighter(e, 1)
				attacker.Level = level
				d := Damage(attacker, target, attacker.Moves[0], math.NewSource(seed))
				if d <= sameStats {
					t.Fatalf("element %d level %d deals %d, level %d deals %d", e, level, d, level-1, sameStats)
				}
				sameStats = d

				g := Damage(NewMonster(&Hidaneko, level), target, Move{Element: e, Power: 10}, math.NewSource(seed))
				if g <= grown {
					t.Fatalf("grown monster: element %d level %d deals %d, level %d deals %d", e, level, g, level-1, grown)
				}
				grown = g
			}
		}
	}
}

func TestDamageIsAtLeastOne(t *testing.T) {
	attacker, target := fighter(Fire, 1), fighter(Water, 1)
	attacker.Level, attacker.Stats.Attack, target.Stats.Defense = 1, 1, 9999
	for seed := uint32(0); seed < 100; seed++ {
		if d := Damage(attacker, target, Move{Element: Fire, Power: 1}, math.NewSource(seed)); d < 1 {
			t.Fatalf("seed %d: damage = %d, want at least 1", seed, d)
		}
	}
}

func TestFasterSideActsFirstAndBothAct(t *testing.T) {
	for _, first := range []Side{Player, Enemy} {
		var b Battle
		b.Monsters[first] = fighter(Fire, 2)
		b.Monsters[first.Opponent()] = fighter(Fire, 1)

		next, events := b.Turn([2]int{}, math.NewSource(1))

		if len(events) != 4 {
			t.Fatalf("events = %+v, want 4", events)
		}
		second := first.Opponent()
		want := []Event{
			{Kind: MoveUsed, Side: first, Move: b.Monsters[first].Moves[0]},
			{Kind: Damaged, Side: second, Damage: events[1].Damage, HP: 100 - events[1].Damage},
			{Kind: MoveUsed, Side: second, Move: b.Monsters[second].Moves[0]},
			{Kind: Damaged, Side: first, Damage: events[3].Damage, HP: 100 - events[3].Damage},
		}
		if !reflect.DeepEqual(events, want) {
			t.Errorf("events = %+v, want %+v", events, want)
		}
		if next.Monsters[second].HP != events[1].HP || next.Monsters[first].HP != events[3].HP {
			t.Errorf("HP after turn does not match events: %+v", next)
		}
		if b.Monsters[Player].HP != 100 || b.Monsters[Enemy].HP != 100 {
			t.Error("Turn changed the battle it was called on")
		}
		if _, over := next.Winner(); over {
			t.Error("battle is over while both monsters stand")
		}
	}
}

func TestFaintedSideDoesNotActAndBattleEnds(t *testing.T) {
	for _, first := range []Side{Player, Enemy} {
		second := first.Opponent()
		var b Battle
		b.Monsters[first] = fighter(Fire, 2)
		b.Monsters[second] = fighter(Grass, 1)
		b.Monsters[second].HP = 1

		next, events := b.Turn([2]int{}, math.NewSource(1))

		want := []Event{
			{Kind: MoveUsed, Side: first, Move: b.Monsters[first].Moves[0]},
			{Kind: Damaged, Side: second, Affinity: Strong, Damage: events[1].Damage, HP: 0},
			{Kind: Fainted, Side: second},
			{Kind: Won, Side: first},
		}
		if !reflect.DeepEqual(events, want) {
			t.Errorf("events = %+v, want %+v", events, want)
		}
		if next.Monsters[second].HP != 0 || next.Monsters[first].HP != 100 {
			t.Errorf("HP = %d and %d, want 0 and 100", next.Monsters[second].HP, next.Monsters[first].HP)
		}
		if winner, over := next.Winner(); !over || winner != first {
			t.Errorf("Winner() = %v, %v, want %v, true", winner, over, first)
		}
		if after, events := next.Turn([2]int{}, math.NewSource(1)); len(events) != 0 || !reflect.DeepEqual(after, next) {
			t.Errorf("a finished battle went on: %+v", events)
		}
	}
}

func TestSpeedTieIsDecidedByRandomness(t *testing.T) {
	b := Battle{Monsters: [2]Monster{fighter(Fire, 1), fighter(Fire, 1)}}
	count := map[Side]int{}
	for seed := uint32(0); seed < 1000; seed++ {
		_, events := b.Turn([2]int{}, math.NewSource(seed))
		count[events[0].Side]++
	}
	if count[Player] < 300 || count[Enemy] < 300 {
		t.Errorf("first actors = %v, want about half each", count)
	}
}

// play は、決まった選び方で決着まで進め、すべての出来事と最後の状態を返す。
func play(t *testing.T, b Battle, seed uint32) (Battle, []Event) {
	t.Helper()
	rng := math.NewSource(seed)
	var all []Event
	for turn := 0; turn < 100; turn++ {
		var events []Event
		b, events = b.Turn([2]int{turn % 2, (turn + 1) % 2}, rng)
		all = append(all, events...)
		if _, over := b.Winner(); over {
			return b, all
		}
	}
	t.Fatal("battle did not end in 100 turns")
	return b, all
}

func TestSameSeedGivesSameBattleForEveryPair(t *testing.T) {
	for _, own := range Starters {
		for _, wild := range GrasslandSpecies {
			differs := false
			var before []Event
			for seed := uint32(0); seed < 20; seed++ {
				start := func() Battle {
					return Battle{Monsters: [2]Monster{NewMonster(own, 5), NewMonster(wild, 5)}}
				}
				b1, e1 := play(t, start(), seed)
				b2, e2 := play(t, start(), seed)
				if !reflect.DeepEqual(e1, e2) || !reflect.DeepEqual(b1, b2) {
					t.Fatalf("%s vs %s, seed %d: results differ", own.Name, wild.Name, seed)
				}
				differs = differs || seed > 0 && !reflect.DeepEqual(e1, before)
				before = e1
			}
			if !differs {
				t.Errorf("%s vs %s: every seed gave the same battle", own.Name, wild.Name)
			}
		}
	}
}

func TestChosenMoveIsUsed(t *testing.T) {
	b := Battle{Monsters: [2]Monster{NewMonster(&Hidaneko, 5), NewMonster(&Soyosuzume, 5)}}
	for choice, want := range Hidaneko.Moves {
		_, events := b.Turn([2]int{choice, 0}, math.NewSource(1))
		var used []Move
		var affinity Affinity
		for i, e := range events {
			if e.Kind == MoveUsed && e.Side == Player {
				used = append(used, e.Move)
				affinity = events[i+1].Affinity
			}
		}
		if len(used) != 1 || used[0] != want || affinity != want.Element.Against(Wind) {
			t.Errorf("choice %d: used %+v with affinity %d, want %+v", choice, used, affinity, want)
		}
	}
}

func TestSpeciesDataIsUsable(t *testing.T) {
	names := map[string]bool{}
	for _, s := range append(append([]*Species{}, Starters[:]...), GrasslandSpecies[:]...) {
		if s.Name == "" || s.Description == "" || names[s.Name] {
			t.Errorf("%q: name must be unique, and name and description must not be empty", s.Name)
		}
		names[s.Name] = true
		if len(s.Moves) == 0 {
			t.Errorf("%s has no moves", s.Name)
		}
		m := NewMonster(s, 5)
		if m.HP <= 0 || m.HP != m.Stats.MaxHP || m.Stats.Attack <= 0 || m.Stats.Defense <= 0 || m.Stats.Speed <= 0 {
			t.Errorf("%s has unusable stats: %+v", s.Name, m)
		}
	}
}
