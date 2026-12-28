package roster

import (
	"reflect"
	"testing"

	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/monster/battle"
)

func party(index, move int) Parent  { return Parent{Place: InParty, Index: index, Move: move} }
func stored(index, move int) Parent { return Parent{Place: InStorage, Index: index, Move: move} }

func TestFusionReplacesTwoParentsWithOneChild(t *testing.T) {
	r := Roster{Party: numbered(3, 10), Storage: numbered(3, 20)}
	for _, tc := range []struct {
		name           string
		a, b           Parent
		party, storage []int
	}{
		{"both in party", party(0, 0), party(2, 0), []int{11, 11}, []int{20, 21, 22}},
		{"party and storage", party(1, 0), stored(1, 0), []int{10, 12, 16}, []int{20, 22}},
		{"both in storage", stored(0, 0), stored(2, 0), []int{10, 11, 12}, []int{21, 21}},
	} {
		for _, parents := range [][2]Parent{{tc.a, tc.b}, {tc.b, tc.a}} {
			got, refusal := r.Fuse(parents[0], parents[1])
			if refusal != FusionAllowed {
				t.Fatalf("%s: refused with %d", tc.name, refusal)
			}
			assertLevels(t, got, tc.party, tc.storage)
		}
	}
	assertLevels(t, r, []int{10, 11, 12}, []int{20, 21, 22})
}

func TestFusionWorksWhenTheRosterIsFullAndLeavesAFighter(t *testing.T) {
	full := Roster{Party: numbered(MaxParty, 1), Storage: numbered(MaxStorage, 1)}
	for i := range full.Party {
		full.Party[i].HP = 0
	}
	got, refusal := full.Fuse(party(0, 0), party(1, 0))
	if refusal != FusionAllowed || len(got.Party) != MaxParty-1 || len(got.Storage) != MaxStorage || !canFight(got.Party) {
		t.Errorf("refusal = %d, %d in party, %d in storage", refusal, len(got.Party), len(got.Storage))
	}
	got, refusal = full.Fuse(stored(0, 0), stored(MaxStorage-1, 0))
	if refusal != FusionAllowed || len(got.Party) != MaxParty || len(got.Storage) != MaxStorage-1 {
		t.Errorf("refusal = %d, %d in party, %d in storage", refusal, len(got.Party), len(got.Storage))
	}
}

func TestFusionNeedsThreeMonsters(t *testing.T) {
	for _, tc := range []struct {
		party, storage int
		a, b           Parent
		want           FusionRefusal
	}{
		{2, 0, party(0, 0), party(1, 0), TooFewMonsters},
		{1, 1, party(0, 0), stored(0, 0), TooFewMonsters},
		{3, 0, party(0, 0), party(1, 0), FusionAllowed},
		{2, 1, party(0, 0), party(1, 0), FusionAllowed},
		{1, 2, party(0, 0), stored(1, 0), FusionAllowed},
		{1, 2, stored(0, 0), stored(1, 0), FusionAllowed},
	} {
		r := Roster{Party: numbered(tc.party, 1), Storage: numbered(tc.storage, 50)}
		got, refusal := r.Fuse(tc.a, tc.b)
		if refusal != tc.want || r.CanFuse() != (tc.want == FusionAllowed) {
			t.Errorf("%d and %d: refusal = %d, CanFuse = %v, want %d", tc.party, tc.storage, refusal, r.CanFuse(), tc.want)
		}
		if refusal != FusionAllowed {
			if !reflect.DeepEqual(got, r) {
				t.Errorf("%d and %d: refused but changed to %+v", tc.party, tc.storage, got)
			}
			continue
		}
		if len(got.Party) < 1 || len(got.Party)+len(got.Storage) != 2 {
			t.Errorf("%d and %d: became %d and %d", tc.party, tc.storage, len(got.Party), len(got.Storage))
		}
	}
}

func TestInvalidFusionIsRefusedWithoutChange(t *testing.T) {
	moves := len(battle.Hidaneko.Moves)
	for name, tc := range map[string]struct {
		a, b Parent
		want FusionRefusal
	}{
		"same party member":     {party(1, 0), party(1, 1), SameMonster},
		"same stored monster":   {stored(1, 0), stored(1, 0), SameMonster},
		"first lacks the move":  {party(0, moves), party(1, 0), NoSuchMove},
		"second lacks the move": {party(0, 0), stored(0, moves), NoSuchMove},
		"negative move":         {party(0, -1), party(1, 0), NoSuchMove},
		"nobody in party":       {party(3, 0), party(1, 0), NoSuchMonster},
		"nobody in storage":     {party(0, 0), stored(3, 0), NoSuchMonster},
		"negative index":        {party(-1, 0), party(1, 0), NoSuchMonster},
		"nowhere":               {Parent{}, party(1, 0), NoSuchMonster},
	} {
		r := Roster{Party: numbered(3, 1), Storage: numbered(3, 50)}
		got, refusal := r.Fuse(tc.a, tc.b)
		if refusal != tc.want || r.CheckFusion(tc.a, tc.b) != tc.want {
			t.Errorf("%s: refusal = %d, want %d", name, refusal, tc.want)
		}
		if want := (Roster{Party: numbered(3, 1), Storage: numbered(3, 50)}); !reflect.DeepEqual(got, want) || !reflect.DeepEqual(r, want) {
			t.Errorf("%s: the roster changed", name)
		}
	}
}

func TestInheritedMovesWorkInBattle(t *testing.T) {
	bird, beetle := battle.NewMonster(&battle.Soyosuzume, 9), battle.NewMonster(&battle.Tsuchikoron, 9)
	r := Roster{Party: []battle.Monster{bird, beetle, battle.NewMonster(&battle.Hidaneko, 9)}}
	fused, refusal := r.Fuse(party(0, 1), party(1, 1))
	if refusal != FusionAllowed {
		t.Fatalf("refused with %d", refusal)
	}
	child := fused.Party[len(fused.Party)-1]
	child.Stats.Speed = 1000 // 先に動かし、最初の出来事を child の技にする
	b := battle.NewBattle([]battle.Monster{child}, []battle.Monster{battle.NewMonster(&battle.Tsutamaru, 50)})
	for _, inherited := range []battle.Move{bird.Moves[1], beetle.Moves[1]} {
		index := -1
		for i, m := range child.Moves {
			if m == inherited {
				index = i
			}
		}
		if index < 0 {
			t.Fatalf("%s was not inherited: %+v", inherited.Name, child.Moves)
		}
		_, events := b.Turn([2]battle.Action{{Index: index}, {Index: 2}}, math.NewSource(1))
		if len(events) < 2 || events[0].Move != inherited || events[1].Kind != battle.Damaged || events[1].Damage < 1 {
			t.Errorf("%s did not deal damage: %+v", inherited.Name, events)
		}
	}
}
