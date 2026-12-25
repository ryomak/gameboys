package battle

import (
	"reflect"
	"testing"

	"github.com/ryomak/gameboys/common/math"
)

var fullBag = Bag{CatchBell: 5, HealBerry: 5, CureHerb: 5}

func catchable(rate, hp int) Monster {
	m := versatile(1)
	m.Species = &Species{Element: Fire, CatchRate: rate}
	m.HP = hp
	return m
}

func encounter(wild Monster) Battle {
	return NewWildBattle([]Monster{versatile(2), versatile(2)}, wild, fullBag, true)
}

func against(player Action) [2]Action {
	return [2]Action{player, {Index: attack}}
}

func TestCatchChanceRisesAsHPFalls(t *testing.T) {
	for _, s := range append(append([]*Species{}, Starters[:]...), GrasslandSpecies[:]...) {
		for level := 1; level <= 100; level++ {
			m := NewMonster(s, level)
			last := 0
			for ; m.HP > 0; m.HP-- {
				chance := CatchChance(m)
				if chance <= last || chance >= CatchChanceScale {
					t.Fatalf("%s Lv%d HP %d: chance = %d, one HP above %d", s.Name, level, m.HP, chance, last)
				}
				last = chance
			}
		}
	}
}

func TestEasierSpeciesHasHigherCatchChance(t *testing.T) {
	if hard, easy := CatchChance(catchable(30, 50)), CatchChance(catchable(60, 50)); hard >= easy {
		t.Errorf("chance = %d for rate 30 and %d for rate 60", hard, easy)
	}
}

func TestCatchSucceedsMoreOftenAsHPFalls(t *testing.T) {
	const trials = 10000
	rng := math.NewSource(1)
	last := 0
	for _, hp := range []int{100, 75, 50, 25, 1} {
		b := encounter(catchable(60, hp))
		caught := 0
		for i := 0; i < trials; i++ {
			next, _ := b.Turn(against(Action{Kind: Catch}), rng)
			if next.Caught {
				caught++
			}
		}
		expected := CatchChance(b.Parties[Enemy].Current().Monster) * trials / CatchChanceScale
		t.Logf("HP %3d%%: caught %d of %d, expected %d", hp, caught, trials, expected)
		if caught <= last {
			t.Errorf("HP %d: caught %d, with more HP %d", hp, caught, last)
		}
		if diff := caught - expected; diff < -200 || diff > 200 {
			t.Errorf("HP %d: caught %d, want about %d", hp, caught, expected)
		}
		last = caught
	}
}

// catchUntil は、捕獲の結果が want になるまで乱数の種を変えて1ターンを進める。
func catchUntil(t *testing.T, b Battle, want bool) (Battle, []Event) {
	t.Helper()
	for seed := uint32(0); seed < 1000; seed++ {
		if next, events := turn(t, b, against(Action{Kind: Catch}), seed); next.Caught == want {
			return next, events
		}
	}
	t.Fatalf("no seed gave caught = %v", want)
	return b, nil
}

func TestFailedCatchUsesBellAndOpponentActs(t *testing.T) {
	wild := catchable(50, 60)
	wild.Stats.Speed = 99 // 道具は、相手が速くても先に使う
	b := encounter(wild)
	next, events := catchUntil(t, b, false)

	if want := []Event{{Kind: ItemUsed, Side: Player, Item: CatchBell}, {Kind: BrokeFree, Side: Enemy}}; !reflect.DeepEqual(events[:2], want) {
		t.Errorf("events = %+v, want %+v first", events, want)
	}
	if len(find(events, MoveUsed, Enemy)) != 1 || next.Parties[Player].Current().HP >= 100 {
		t.Errorf("events = %+v, want the opponent to attack", events)
	}
	if next.Bag[CatchBell] != 4 || b.Bag[CatchBell] != 5 {
		t.Errorf("bells = %d after and %d before, want 4 and 5", next.Bag[CatchBell], b.Bag[CatchBell])
	}
	if next.Over() {
		t.Error("battle ended")
	}
	turn(t, next, use(attack, attack), 1)
}

func TestSuccessfulCatchEndsBattle(t *testing.T) {
	b := encounter(catchable(50, 60))
	next, events := catchUntil(t, b, true)

	if want := []Event{{Kind: ItemUsed, Side: Player, Item: CatchBell}, {Kind: Caught, Side: Enemy}}; !reflect.DeepEqual(events, want) {
		t.Errorf("events = %+v, want %+v", events, want)
	}
	if next.Bag[CatchBell] != 4 {
		t.Errorf("bells = %d, want 4", next.Bag[CatchBell])
	}
	if !reflect.DeepEqual(next.Parties, b.Parties) {
		t.Error("catching changed a monster")
	}
	assertOverWithoutWinner(t, next)
}

func TestFleeingAlwaysEndsBattleBeforeOpponentActs(t *testing.T) {
	wild := versatile(99)
	for seed := uint32(0); seed < 200; seed++ {
		next, events := turn(t, encounter(wild), against(Action{Kind: Flee}), seed)
		if want := []Event{{Kind: Fled, Side: Player}}; !reflect.DeepEqual(events, want) {
			t.Fatalf("events = %+v, want %+v", events, want)
		}
		assertOverWithoutWinner(t, next)
	}
}

func assertOverWithoutWinner(t *testing.T, b Battle) {
	t.Helper()
	if _, won := b.Winner(); won || !b.Over() {
		t.Errorf("won = %v, over = %v, want the battle over without a winner", won, b.Over())
	}
	if _, events := b.Turn(use(attack, attack), math.NewSource(1)); len(events) != 0 {
		t.Errorf("a finished battle went on: %+v", events)
	}
}

func TestHealBerryRestoresHPUpToMax(t *testing.T) {
	for _, tc := range []struct{ hp, want int }{{1, 1 + HealAmount}, {100 - HealAmount, 100}, {99, 100}} {
		hurt := versatile(2)
		hurt.HP = tc.hp
		b := NewWildBattle([]Monster{versatile(2), hurt}, versatile(9), fullBag, true)

		next, events := turn(t, b, against(Action{Kind: UseItem, Item: HealBerry, Index: 1}), 1)

		want := []Event{
			{Kind: ItemUsed, Side: Player, Item: HealBerry, Member: 1},
			{Kind: Healed, Side: Player, Member: 1, HP: tc.want},
		}
		if !reflect.DeepEqual(events[:2], want) {
			t.Errorf("HP %d: events = %+v, want %+v first", tc.hp, events, want)
		}
		if hp := next.Parties[Player].Members[1].HP; hp != tc.want {
			t.Errorf("HP went from %d to %d, want %d", tc.hp, hp, tc.want)
		}
		if next.Bag[HealBerry] != 4 || len(find(events, MoveUsed, Enemy)) != 1 {
			t.Errorf("berries = %d, events = %+v, want 4 left and the opponent to act", next.Bag[HealBerry], events)
		}
	}
}

func TestCureHerbEndsAilment(t *testing.T) {
	for move, ailment := range map[int]Ailment{poison: Poisoned, numb: Numbed} {
		b, _ := turn(t, encounter(versatile(1)), use(wait, move), 1)
		next, events := turn(t, b, [2]Action{{Kind: UseItem, Item: CureHerb}, {Index: wait}}, 1)
		want := []Event{
			{Kind: ItemUsed, Side: Player, Item: CureHerb},
			{Kind: Cured, Side: Player, Ailment: ailment},
		}
		if !reflect.DeepEqual(events[:2], want) {
			t.Errorf("events = %+v, want %+v first", events, want)
		}
		if next.Parties[Player].Current().Ailment != Healthy || len(find(events, AilmentHurt, Player)) != 0 || next.Bag[CureHerb] != 4 {
			t.Errorf("ailment %d was not cured: %+v", ailment, events)
		}
	}
}

func TestRefusedActionsDoNotUseTurnOrItem(t *testing.T) {
	hurt, fainted := versatile(1), versatile(1)
	hurt.HP, fainted.HP = 50, 0
	party := []Monster{hurt, versatile(1), fainted}
	wild := versatile(9)
	sick, _ := turn(t, NewWildBattle(party, wild, Bag{CatchBell: 1}, true), use(wait, poison), 1)
	stocked := NewWildBattle(party, wild, fullBag, true)
	trainer := NewBattle(party, []Monster{wild})
	trainer.Bag = fullBag

	for name, tc := range map[string]struct {
		battle Battle
		action Action
		want   Refusal
	}{
		"no bell":            {NewWildBattle(party, wild, Bag{}, true), Action{Kind: Catch}, OutOfItem},
		"no berry":           {sick, Action{Kind: UseItem, Item: HealBerry}, OutOfItem},
		"no herb":            {sick, Action{Kind: UseItem, Item: CureHerb}, OutOfItem},
		"storage is full":    {NewWildBattle(party, wild, fullBag, false), Action{Kind: Catch}, NoRoom},
		"catch in a match":   {trainer, Action{Kind: Catch}, NotWild},
		"flee from a match":  {trainer, Action{Kind: Flee}, NotWild},
		"heal at full HP":    {stocked, Action{Kind: UseItem, Item: HealBerry, Index: 1}, Useless},
		"heal fainted":       {stocked, Action{Kind: UseItem, Item: HealBerry, Index: 2}, Useless},
		"cure healthy":       {stocked, Action{Kind: UseItem, Item: CureHerb}, Useless},
		"bell on own member": {stocked, Action{Kind: UseItem, Item: CatchBell}, Useless},
		"no such member":     {stocked, Action{Kind: UseItem, Item: HealBerry, Index: 3}, NoSuchChoice},
		"negative member":    {stocked, Action{Kind: UseItem, Item: HealBerry, Index: -1}, NoSuchChoice},
		"no such item":       {stocked, Action{Kind: UseItem, Item: itemCount}, NoSuchChoice},
	} {
		if got := tc.battle.Check(Player, tc.action); got != tc.want {
			t.Errorf("%s: Check() = %d, want %d", name, got, tc.want)
		}
		rng := math.NewSource(1)
		next, events := tc.battle.Turn(against(tc.action), rng)
		if len(events) != 0 || !reflect.DeepEqual(next, tc.battle) || *rng != *math.NewSource(1) {
			t.Errorf("%s: turn went on: %+v", name, events)
		}
	}
	for _, a := range []Action{{Kind: Catch}, {Kind: UseItem, Item: HealBerry}, {Kind: Flee}} {
		if stocked.Check(Enemy, a) != NoSuchChoice {
			t.Errorf("the enemy can choose %+v", a)
		}
	}
}

func TestBagKeepsCountsWithinLimits(t *testing.T) {
	b, ok := Bag{}.Add(HealBerry, MaxItems)
	if !ok || b[HealBerry] != MaxItems {
		t.Fatalf("Add up to the limit = %v, %v", b, ok)
	}
	if after, ok := b.Add(HealBerry, 1); ok || after != b {
		t.Errorf("Add over the limit = %v, %v, want no change", after, ok)
	}
	if after, ok := b.Add(CureHerb, 1); !ok || after[CureHerb] != 1 || after[HealBerry] != MaxItems {
		t.Errorf("Add another item = %v, %v", after, ok)
	}
}
