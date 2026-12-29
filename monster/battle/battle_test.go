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

func alone(m Monster) Combatant {
	return Combatant{Monster: m}
}

// duel は、手持ちが1匹ずつの戦闘を返す。
func duel(player, enemy Monster) Battle {
	return NewBattle([]Monster{player}, []Monster{enemy})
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
					d := Damage(alone(fighter(e, 1)), alone(fighter(target, 1)), Move{Element: e, Power: power}, math.NewSource(seed))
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
				d := Damage(alone(attacker), alone(target), attacker.Moves[0], math.NewSource(seed))
				if d <= sameStats {
					t.Fatalf("element %d level %d deals %d, level %d deals %d", e, level, d, level-1, sameStats)
				}
				sameStats = d

				g := Damage(alone(NewMonster(&Hidaneko, level)), alone(target), Move{Element: e, Power: 10}, math.NewSource(seed))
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
		if d := Damage(alone(attacker), alone(target), Move{Element: Fire, Power: 1}, math.NewSource(seed)); d < 1 {
			t.Fatalf("seed %d: damage = %d, want at least 1", seed, d)
		}
	}
}

func TestFasterSideActsFirstAndBothAct(t *testing.T) {
	for _, first := range []Side{Player, Enemy} {
		var fighters [2]Monster
		fighters[first] = fighter(Fire, 2)
		fighters[first.Opponent()] = fighter(Fire, 1)
		b := duel(fighters[Player], fighters[Enemy])

		next, events := b.Turn([2]Action{}, math.NewSource(1))

		if len(events) != 4 {
			t.Fatalf("events = %+v, want 4", events)
		}
		second := first.Opponent()
		want := []Event{
			{Kind: MoveUsed, Side: first, Move: b.Parties[first].Current().Moves[0]},
			{Kind: Damaged, Side: second, Damage: events[1].Damage, HP: 100 - events[1].Damage},
			{Kind: MoveUsed, Side: second, Move: b.Parties[second].Current().Moves[0]},
			{Kind: Damaged, Side: first, Damage: events[3].Damage, HP: 100 - events[3].Damage},
		}
		if !reflect.DeepEqual(events, want) {
			t.Errorf("events = %+v, want %+v", events, want)
		}
		if next.Parties[second].Current().HP != events[1].HP || next.Parties[first].Current().HP != events[3].HP {
			t.Errorf("HP after turn does not match events: %+v", next)
		}
		if b.Parties[Player].Current().HP != 100 || b.Parties[Enemy].Current().HP != 100 {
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
		var fighters [2]Monster
		fighters[first] = fighter(Fire, 2)
		fighters[second] = fighter(Grass, 1)
		fighters[second].HP = 1
		b := duel(fighters[Player], fighters[Enemy])

		next, events := b.Turn([2]Action{}, math.NewSource(1))

		want := []Event{
			{Kind: MoveUsed, Side: first, Move: b.Parties[first].Current().Moves[0]},
			{Kind: Damaged, Side: second, Affinity: Strong, Damage: events[1].Damage, HP: 0},
			{Kind: Fainted, Side: second},
			{Kind: Won, Side: first},
		}
		if !reflect.DeepEqual(events, want) {
			t.Errorf("events = %+v, want %+v", events, want)
		}
		if next.Parties[second].Current().HP != 0 || next.Parties[first].Current().HP != 100 {
			t.Errorf("HP = %d and %d, want 0 and 100", next.Parties[second].Current().HP, next.Parties[first].Current().HP)
		}
		if winner, over := next.Winner(); !over || winner != first {
			t.Errorf("Winner() = %v, %v, want %v, true", winner, over, first)
		}
		if after, events := next.Turn([2]Action{}, math.NewSource(1)); len(events) != 0 || !reflect.DeepEqual(after, next) {
			t.Errorf("a finished battle went on: %+v", events)
		}
	}
}

func TestSpeedTieIsDecidedByRandomness(t *testing.T) {
	b := duel(fighter(Fire, 1), fighter(Fire, 1))
	count := map[Side]int{}
	for seed := uint32(0); seed < 1000; seed++ {
		_, events := b.Turn([2]Action{}, math.NewSource(seed))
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
		b, events = b.Turn([2]Action{{Index: turn % 2}, {Index: (turn + 1) % 2}}, rng)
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
					return duel(NewMonster(own, 5), NewMonster(wild, 5))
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
	b := duel(NewMonster(&Hidaneko, 5), NewMonster(&Soyosuzume, 5))
	for choice, want := range Hidaneko.Moves {
		_, events := b.Turn([2]Action{{Index: choice}, {}}, math.NewSource(1))
		var used []Move
		var affinity Affinity
		for i, e := range events {
			if e.Kind == MoveUsed && e.Side == Player {
				used = append(used, e.Move)
				affinity = events[i+1].Affinity
			}
		}
		wantAffinity := Normal
		if want.Power > 0 {
			wantAffinity = want.Element.Against(Wind)
		}
		if len(used) != 1 || used[0] != want || affinity != wantAffinity {
			t.Errorf("choice %d: used %+v with affinity %d, want %+v", choice, used, affinity, want)
		}
	}
}

func TestSpeciesDataIsUsable(t *testing.T) {
	names := map[string]bool{}
	for _, s := range AllSpecies() {
		if s.Name == "" || s.Description == "" || names[s.Name] {
			t.Errorf("%q: name must be unique, and name and description must not be empty", s.Name)
		}
		names[s.Name] = true
		attacks, supports := 0, 0
		for _, m := range s.Moves {
			if m.Power > 0 {
				attacks++
			} else if m.StageChange != 0 || m.Inflicts != Healthy {
				supports++
			}
		}
		if attacks == 0 || supports == 0 || attacks+supports != len(s.Moves) {
			t.Errorf("%s has %d attacks and %d supports in %d moves", s.Name, attacks, supports, len(s.Moves))
		}
		if s.CatchRate < 1 || s.CatchRate > 100 {
			t.Errorf("%s has catch rate %d, want 1 to 100", s.Name, s.CatchRate)
		}
		m := NewMonster(s, 5)
		if m.HP <= 0 || m.HP != m.Stats.MaxHP || m.Stats.Attack <= 0 || m.Stats.Defense <= 0 || m.Stats.Speed <= 0 {
			t.Errorf("%s has unusable stats: %+v", s.Name, m)
		}
	}
}

func TestRegisteredSpeciesAreEitherWildOrOnlyForFusion(t *testing.T) {
	seen := map[*Species]bool{}
	for _, group := range [][]*Species{Starters[:], GrasslandSpecies[:], ForestSpecies[:], CaveSpecies[:], TowerSpecies[:], FusionSpecies[:]} {
		for _, s := range group {
			if seen[s] {
				t.Errorf("%s is listed twice", s.Name)
			}
			seen[s] = true
		}
	}
	wild := len(seen) - len(FusionSpecies)
	if wild != 19 || len(FusionSpecies) != 8 {
		t.Errorf("%d wild species and %d only for fusion, want 19 and 8", wild, len(FusionSpecies))
	}
	all := AllSpecies()
	if len(all) != 27 {
		t.Errorf("%d registered species, want 27", len(all))
	}
	for _, s := range all {
		if !seen[s] {
			t.Errorf("%s is neither wild nor for fusion", s.Name)
		}
	}
}

func TestEveryElementHasThreeWildSpecies(t *testing.T) {
	count := map[Element]int{}
	for _, group := range [][]*Species{Starters[:], GrasslandSpecies[:], ForestSpecies[:], CaveSpecies[:], TowerSpecies[:]} {
		for _, s := range group {
			count[s.Element]++
		}
	}
	for e := Fire; e < elementCount; e++ {
		if count[e] < 3 {
			t.Errorf("%s has %d wild species, want at least 3", e.Name(), count[e])
		}
	}
}

func TestTowerSpecies(t *testing.T) {
	seen := map[Element]bool{}
	for _, s := range TowerSpecies {
		if seen[s.Element] {
			t.Errorf("%s repeats a tower element", s.Name)
		}
		seen[s.Element] = true
		if len(s.Learnset) != 3 {
			t.Errorf("%s has %d level-up moves, want 3", s.Name, len(s.Learnset))
		}
		if len(s.Moves) != 3 || len(s.MovesLearned(22, MaxLevel)) != 3 {
			t.Errorf("%s should start with three moves and learn three more after capture at level 22", s.Name)
		}
	}
	if len(seen) != 3 {
		t.Errorf("got %d tower elements, want 3", len(seen))
	}
}
