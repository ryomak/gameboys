package roster

import (
	"reflect"
	"testing"

	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/monster/battle"
)

// numbered は、レベルで見分けられる n 匹を返す。
func numbered(n, firstLevel int) []battle.Monster {
	monsters := make([]battle.Monster, n)
	for i := range monsters {
		monsters[i] = battle.NewMonster(&battle.Hidaneko, firstLevel+i)
	}
	return monsters
}

func levels(monsters []battle.Monster) []int {
	got := []int{}
	for _, m := range monsters {
		got = append(got, m.Level)
	}
	return got
}

func assertLevels(t *testing.T, r Roster, party, storage []int) {
	t.Helper()
	if got := levels(r.Party); !reflect.DeepEqual(got, party) {
		t.Errorf("party levels = %v, want %v", got, party)
	}
	if got := levels(r.Storage); !reflect.DeepEqual(got, storage) {
		t.Errorf("storage levels = %v, want %v", got, storage)
	}
}

// catch は、弱った野生を捕まえるまで戦い、最後の状態を返す。
func catch(t *testing.T, r Roster, wild battle.Monster) battle.Battle {
	t.Helper()
	b := battle.NewWildBattle(r.Party, wild, battle.Bag{battle.CatchBell: battle.MaxItems}, r.HasRoom())
	rng := math.NewSource(1)
	for !b.Over() {
		var events []battle.Event
		b, events = b.Turn([2]battle.Action{{Kind: battle.Catch}, {Index: len(wild.Moves) - 1}}, rng)
		if len(events) == 0 {
			t.Fatal("catching was refused")
		}
	}
	if !b.Caught {
		t.Fatal("battle ended without a catch")
	}
	return b
}

func TestCaughtMonsterGoesToPartyThenStorage(t *testing.T) {
	for size := 1; size <= MaxParty; size++ {
		wild := battle.NewMonster(&battle.Tsuchikoron, 7)
		wild.HP = 3
		wild.Moves = wild.Moves[1:] // 種類の初期の技と違っても、そのまま残る
		r := Roster{Party: numbered(size, 20)}

		after, place := r.AfterBattle(catch(t, r, wild))

		wantPlace, got := InParty, after.Party
		if size == MaxParty {
			wantPlace, got = InStorage, after.Storage
		}
		if place != wantPlace || len(got) == 0 || !reflect.DeepEqual(got[len(got)-1], wild) {
			t.Errorf("party of %d: place = %d, kept %+v, want %+v", size, place, got, wild)
		}
		if len(after.Party)+len(after.Storage) != size+1 || len(r.Party) != size {
			t.Errorf("party of %d: became %d and %d in storage", size, len(after.Party), len(after.Storage))
		}
	}
}

func TestAfterBattleKeepsHPAndAddsNothingWithoutCatch(t *testing.T) {
	r := Roster{Party: numbered(2, 5), Storage: numbered(1, 50)}
	b := battle.NewWildBattle(r.Party, battle.NewMonster(&battle.Tsuchikoron, 5), battle.Bag{}, r.HasRoom())
	rng := math.NewSource(1)
	b, _ = b.Turn([2]battle.Action{{Index: 0}, {Index: 0}}, rng)
	b, _ = b.Turn([2]battle.Action{{Kind: battle.Flee}, {}}, rng)

	after, place := r.AfterBattle(b)

	if place != Nowhere {
		t.Errorf("place = %d, want nowhere", place)
	}
	assertLevels(t, after, []int{5, 6}, []int{50})
	if hp := after.Party[0].HP; hp >= r.Party[0].HP || hp != b.Parties[battle.Player].Members[0].HP {
		t.Errorf("HP = %d, want the HP at the end of the battle", hp)
	}
}

func TestFullRosterRefusesCatchBeforeUsingItem(t *testing.T) {
	almost := Roster{Party: numbered(MaxParty, 1), Storage: numbered(MaxStorage-1, 1)}
	full, place := almost.Add(battle.NewMonster(&battle.Watapoko, 9))
	if place != InStorage || !almost.HasRoom() || full.HasRoom() {
		t.Fatalf("place = %d, room before %v and after %v", place, almost.HasRoom(), full.HasRoom())
	}
	if after, place := full.Add(battle.NewMonster(&battle.Watapoko, 9)); place != Nowhere || !reflect.DeepEqual(after, full) {
		t.Error("a full roster accepted a monster")
	}
	b := battle.NewWildBattle(full.Party, battle.NewMonster(&battle.Watapoko, 9), battle.Bag{battle.CatchBell: 1}, full.HasRoom())
	if got := b.Check(battle.Player, battle.Action{Kind: battle.Catch}); got != battle.NoRoom {
		t.Errorf("Check() = %d, want NoRoom", got)
	}
	if !(Roster{Party: numbered(MaxParty-1, 1), Storage: full.Storage}).HasRoom() {
		t.Error("no room although the party has a place")
	}
}

func TestDepositWithdrawAndSwapMoveMonsters(t *testing.T) {
	r := Roster{Party: numbered(3, 1), Storage: numbered(2, 50)}

	deposited, ok := r.Deposit(1)
	if !ok {
		t.Fatal("Deposit was refused")
	}
	assertLevels(t, deposited, []int{1, 3}, []int{50, 51, 2})

	withdrawn, ok := r.Withdraw(0)
	if !ok {
		t.Fatal("Withdraw was refused")
	}
	assertLevels(t, withdrawn, []int{1, 2, 3, 50}, []int{51})

	swapped, ok := r.Swap(2, 1)
	if !ok {
		t.Fatal("Swap was refused")
	}
	assertLevels(t, swapped, []int{1, 2, 51}, []int{50, 3})

	assertLevels(t, r, []int{1, 2, 3}, []int{50, 51})
}

func TestRestedHealsTheWholeParty(t *testing.T) {
	r := Roster{Party: numbered(3, 1), Storage: numbered(1, 50)}
	want := Roster{Party: numbered(3, 1), Storage: numbered(1, 50)}
	r.Party[0].HP, r.Party[1].HP = 0, 1
	if got := r.Rested(); !reflect.DeepEqual(got, want) {
		t.Errorf("Rested() = %+v, want %+v", got, want)
	}
	if r.Party[0].HP != 0 || r.Party[1].HP != 1 {
		t.Error("Rested() changed the original")
	}
}

func TestMovesThatBreakRosterAreRefused(t *testing.T) {
	fainted := battle.NewMonster(&battle.Hidaneko, 5)
	fainted.HP = 0
	small := Roster{Party: numbered(1, 1), Storage: numbered(1, 50)}
	big := Roster{Party: numbered(MaxParty, 1), Storage: numbered(MaxStorage, 1)}
	lastStanding := Roster{Party: []battle.Monster{fainted, numbered(1, 1)[0]}, Storage: []battle.Monster{fainted}}

	for name, tc := range map[string]struct {
		before Roster
		move   func(Roster) (Roster, bool)
	}{
		"deposit the last one":          {small, func(r Roster) (Roster, bool) { return r.Deposit(0) }},
		"deposit the last standing one": {lastStanding, func(r Roster) (Roster, bool) { return r.Deposit(1) }},
		"swap the last standing one":    {lastStanding, func(r Roster) (Roster, bool) { return r.Swap(1, 0) }},
		"deposit into full storage":     {big, func(r Roster) (Roster, bool) { return r.Deposit(0) }},
		"withdraw into full party":      {big, func(r Roster) (Roster, bool) { return r.Withdraw(0) }},
		"deposit nobody":                {small, func(r Roster) (Roster, bool) { return r.Deposit(1) }},
		"deposit negative":              {small, func(r Roster) (Roster, bool) { return r.Deposit(-1) }},
		"withdraw nobody":               {small, func(r Roster) (Roster, bool) { return r.Withdraw(1) }},
		"swap nobody in party":          {small, func(r Roster) (Roster, bool) { return r.Swap(1, 0) }},
		"swap nobody in storage":        {small, func(r Roster) (Roster, bool) { return r.Swap(0, 1) }},
	} {
		if after, ok := tc.move(tc.before); ok || !reflect.DeepEqual(after, tc.before) {
			t.Errorf("%s: was accepted", name)
		}
	}
	if _, ok := small.Swap(0, 0); !ok {
		t.Error("could not swap the only party member for a standing one")
	}
	if _, ok := big.Swap(0, 0); !ok {
		t.Error("could not swap when both are full")
	}
}

func TestReorderSwapsTwoPartyMembers(t *testing.T) {
	r := Roster{Party: numbered(3, 1), Storage: numbered(1, 50)}
	got, ok := r.Reorder(0, 2)
	if !ok {
		t.Fatal("Reorder was refused")
	}
	assertLevels(t, got, []int{3, 2, 1}, []int{50})
	assertLevels(t, r, []int{1, 2, 3}, []int{50})
	if _, ok := r.Reorder(0, 3); ok {
		t.Error("reordered with nobody")
	}
}
