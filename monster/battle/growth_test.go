package battle

import (
	"reflect"
	"testing"

	"github.com/ryomak/gameboys/common/math"
)

func everySpecies() []*Species {
	return append(append([]*Species{}, Starters[:]...), GrasslandSpecies[:]...)
}

func TestLevelRisesExactlyAtTheNeededExp(t *testing.T) {
	for _, s := range everySpecies() {
		for level := 1; level < MaxLevel; level++ {
			m := NewMonster(s, level)
			need := ExpToNext(level)
			if got := m.GainExp(need - 1); got.Level != level || got.Stats != m.Stats || got.Exp != need-1 {
				t.Fatalf("%s Lv%d: one short gives Lv%d", s.Name, level, got.Level)
			}
			got := m.GainExp(need)
			if got.Level != level+1 || got.Exp != 0 {
				t.Fatalf("%s Lv%d: exact exp gives Lv%d with %d left", s.Name, level, got.Level, got.Exp)
			}
			if split := m.GainExp(need - 1).GainExp(1); !reflect.DeepEqual(split, got) {
				t.Fatalf("%s Lv%d: exp gained in two parts gives %+v, want %+v", s.Name, level, split, got)
			}
			before, after := m.Stats, got.Stats
			if after.MaxHP < before.MaxHP || after.Attack < before.Attack || after.Defense < before.Defense ||
				after.Speed < before.Speed || after == before {
				t.Fatalf("%s Lv%d: stats went from %+v to %+v", s.Name, level, before, after)
			}
		}
	}
}

func TestOneGainCanRaiseTwoLevels(t *testing.T) {
	m := NewMonster(&Hidaneko, 5)
	m.HP = 10
	two := ExpToNext(5) + ExpToNext(6)
	if got := m.GainExp(two - 1); got.Level != 6 {
		t.Errorf("one short of two levels gives Lv%d, want 6", got.Level)
	}
	got, want := m.GainExp(two+3), NewMonster(&Hidaneko, 7)
	if got.Level != 7 || got.Exp != 3 || got.Stats != want.Stats {
		t.Errorf("got %+v, want Lv7 with 3 exp", got)
	}
	if gained := got.Stats.MaxHP - m.Stats.MaxHP; got.HP != 10+gained {
		t.Errorf("HP = %d, want 10 plus the %d gained", got.HP, gained)
	}
}

func TestNothingChangesAtMaxLevel(t *testing.T) {
	top := NewMonster(&Hidaneko, MaxLevel)
	if got := top.GainExp(1 << 20); !reflect.DeepEqual(got, top) {
		t.Errorf("GainExp() = %+v, want %+v", got, top)
	}
	if got := NewMonster(&Hidaneko, MaxLevel-1).GainExp(1 << 20); !reflect.DeepEqual(got, top) {
		t.Errorf("reaching the top gives %+v, want %+v", got, top)
	}
}

func TestMovesAreLearnedOnlyWhileThereIsRoom(t *testing.T) {
	m := NewMonster(&Hidaneko, 5)
	first, second := Hidaneko.Learnset[0].Move, Hidaneko.Learnset[1].Move
	four, ok := m.Learn(first)
	if !ok || len(four.Moves) != MaxMoves || four.Moves[3] != first {
		t.Fatalf("moves = %+v, %v", four.Moves, ok)
	}
	if got, ok := four.Learn(second); ok || !reflect.DeepEqual(got, four) {
		t.Error("a fifth move was learned")
	}
	got, ok := four.ReplaceMove(1, second)
	if want := []Move{m.Moves[0], second, m.Moves[2], first}; !ok || !reflect.DeepEqual(got.Moves, want) {
		t.Errorf("moves = %+v, want %+v", got.Moves, want)
	}
	if four.Moves[1] != m.Moves[1] || !reflect.DeepEqual(NewMonster(&Hidaneko, 5), m) {
		t.Error("learning changed another monster")
	}
}

func TestLastAttackCannotBeForgotten(t *testing.T) {
	hit, support := Move{Name: "a", Power: 1}, Move{Name: "b", Inflicts: Numbed}
	m := Monster{Moves: []Move{support, hit, support, support}}
	if got, ok := m.ReplaceMove(1, support); ok || !reflect.DeepEqual(got, m) {
		t.Error("the last attack was replaced with a support move")
	}
	if _, ok := m.ReplaceMove(1, hit); !ok {
		t.Error("the last attack could not be replaced with another attack")
	}
	if _, ok := m.ReplaceMove(0, support); !ok {
		t.Error("a support move could not be replaced")
	}
}

func TestLearnsetIsUsable(t *testing.T) {
	for _, s := range everySpecies() {
		if s.ExpYield < 1 {
			t.Errorf("%s gives no exp", s.Name)
		}
		names := map[string]bool{}
		for _, m := range s.Moves {
			names[m.Name] = true
		}
		if len(s.Moves)+len(s.Learnset) <= MaxMoves {
			t.Errorf("%s never has to choose a move to forget", s.Name)
		}
		var all []Move
		last := 1
		for _, l := range s.Learnset {
			if l.Level <= last || l.Level > MaxLevel || names[l.Move.Name] {
				t.Errorf("%s: %q at Lv%d is out of order, too high or repeated", s.Name, l.Move.Name, l.Level)
			}
			if l.Move.Power == 0 && l.Move.StageChange == 0 && l.Move.Inflicts == Healthy {
				t.Errorf("%s: %q does nothing", s.Name, l.Move.Name)
			}
			if got := s.MovesLearned(l.Level-1, l.Level); !reflect.DeepEqual(got, []Move{l.Move}) {
				t.Errorf("%s: Lv%d teaches %+v, want %q", s.Name, l.Level, got, l.Move.Name)
			}
			if got := s.MovesLearned(l.Level, l.Level); len(got) != 0 {
				t.Errorf("%s: learned %+v without a level up", s.Name, got)
			}
			names[l.Move.Name], last = true, l.Level
			all = append(all, l.Move)
		}
		if got := s.MovesLearned(1, MaxLevel); !reflect.DeepEqual(got, all) {
			t.Errorf("%s: learned %+v, want %+v", s.Name, got, all)
		}
	}
}

func TestExpGoesToStandingMonstersThatFought(t *testing.T) {
	weak := NewMonster(&Hidaneko, 5)
	weak.HP = 1
	strong := NewMonster(&Tsutamaru, 30)
	party := []Monster{weak, strong, strong, strong}
	wild := NewMonster(&Tsuchikoron, 3)
	b := NewWildBattle(party, wild, Bag{}, true)
	b, _ = turn(t, b, use(1, 0), 1) // 先頭が倒れる
	if !b.NeedsReplacement(Player) {
		t.Fatal("the first monster did not faint")
	}
	b, _ = b.Replace(Player, 1)
	b, _ = turn(t, b, [2]Action{{Kind: SwitchTo, Index: 2}, {}}, 1)
	if b.ExpFor(2) != 0 {
		t.Error("exp is given before the battle ends")
	}
	fled, _ := turn(t, b, [2]Action{{Kind: Flee}, {}}, 1)
	for !b.Over() {
		b, _ = turn(t, b, use(0, 0), 1)
	}
	want := []int{0, Tsuchikoron.ExpYield * 3, Tsuchikoron.ExpYield * 3, 0}
	for i := range party {
		if got := b.ExpFor(i); got != want[i] {
			t.Errorf("member %d gets %d, want %d", i, got, want[i])
		}
		if got := fled.ExpFor(i); got != 0 {
			t.Errorf("member %d gets %d for fleeing", i, got)
		}
	}
}

func TestCatchingGivesTheSameExpAndLosingGivesNone(t *testing.T) {
	wild := NewMonster(&Watapoko, 4)
	wild.HP = 1
	b := NewWildBattle([]Monster{NewMonster(&Tsutamaru, 5)}, wild, Bag{CatchBell: MaxItems}, true)
	rng := math.NewSource(1)
	for !b.Over() {
		b, _ = b.Turn([2]Action{{Kind: Catch}, {Index: 2}}, rng)
	}
	if got, want := b.ExpFor(0), Watapoko.ExpYield*4; !b.Caught || got != want {
		t.Errorf("caught %v with %d exp, want %d", b.Caught, got, want)
	}

	weak := NewMonster(&Hidaneko, 5)
	weak.HP = 1
	lost, _ := turn(t, duel(weak, NewMonster(&Soyosuzume, 50)), use(0, 0), 1)
	if got := lost.ExpFor(0); !lost.Over() || got != 0 {
		t.Errorf("losing gives %d exp", got)
	}
}
