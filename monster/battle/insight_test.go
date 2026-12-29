package battle

import (
	"reflect"
	"slices"
	"testing"

	"github.com/ryomak/gameboys/common/math"
)

func observe(index int) [2]Action {
	return [2]Action{{Kind: Observe}, {Index: index}}
}

func TestObserveRival(t *testing.T) {
	player, enemy := fighter(Water, 1), fighter(Fire, 9)
	b := NewRivalBattle([]Monster{player}, []Monster{enemy}, Bag{})
	before := NewRivalBattle([]Monster{player}, []Monster{enemy}, Bag{})
	const trials = 10000
	success := 0
	for seed := uint32(0); seed < trials; seed++ {
		next, events := turn(t, b, observe(0), seed)
		if len(events) != 4 {
			t.Fatalf("seed %d: got %d events, want 4: %+v", seed, len(events), events)
		}
		if events[0].Kind != Observing || events[1].Kind != MoveUsed || events[2].Kind != Damaged {
			t.Fatalf("unexpected order: %+v", events)
		}
		want := InsightFailed
		if len(next.Insights) != 0 {
			success++
			want = MoveUnderstood
			if !slices.Equal(next.Insights, []Insight{{Member: 0, Move: enemy.Moves[0]}}) || next.Parties[Player].Current().Knows(enemy.Moves[0]) {
				t.Fatalf("unexpected record or immediate learning: %+v", next)
			}
		}
		if events[3] != (Event{Kind: want, Side: Player, Move: enemy.Moves[0]}) {
			t.Fatalf("seed %d: %+v", seed, events)
		}
	}
	t.Logf("%d successes in %d trials", success, trials)
	const expected = trials * 40 / 100
	const tolerance = trials * 2 / 100
	if diff := success - expected; diff < -tolerance || diff > tolerance {
		t.Errorf("got %d successes, want %d ± %d", success, expected, tolerance)
	}
	if !reflect.DeepEqual(b, before) {
		t.Fatalf("changed input: %+v", b)
	}
	next, events := turn(t, b, observe(0), 42)
	again, replay := turn(t, b, observe(0), 42)
	if !reflect.DeepEqual(next, again) || !slices.Equal(events, replay) {
		t.Fatal("same seed gave different results")
	}
}

func TestObserveFinalMoves(t *testing.T) {
	for _, s := range AllSpecies() {
		for i, lesson := range s.Learnset {
			if lesson.Move.Unobservable != (i == len(s.Learnset)-1) {
				t.Errorf("%s: unexpected restriction on %s", s.Name, lesson.Move.Name)
			}
		}
		enemy := NewMonster(s, 1)
		enemy.Moves = []Move{s.Learnset[len(s.Learnset)-1].Move}
		b := duel(fighter(Water, 1), enemy)
		for seed := uint32(0); seed < 100; seed++ {
			next, events := turn(t, b, observe(0), seed)
			if len(next.Insights) != 0 || len(find(events, MoveUnreadable, Player)) != 1 {
				t.Fatalf("%s: %+v", s.Name, events)
			}
		}
	}
}

func TestInsightsFollowMembers(t *testing.T) {
	m := fighter(Water, 1)
	enemy := versatile(9)
	enemy.Species.CatchRate = 60
	b := NewWildBattle([]Monster{m, m}, enemy, Bag{CatchBell: 1}, true)
	first, _ := turn(t, b, observe(wait), 0)
	repeat, events := turn(t, first, observe(wait), 0)
	if len(repeat.Insights) != 1 || len(find(events, MoveAlreadyKnown, Player)) != 1 {
		t.Fatalf("repeat: %+v %+v", repeat.Insights, events)
	}
	switched, _ := turn(t, repeat, [2]Action{{Kind: SwitchTo, Index: 1}, {Index: wait}}, 0)
	second, events := turn(t, switched, observe(wait), 0)
	want := []Insight{{Member: 0, Move: enemy.Moves[wait]}, {Member: 1, Move: enemy.Moves[wait]}}
	if !slices.Equal(second.Insights, want) || events[len(events)-1].Member != 1 {
		t.Fatalf("after switch: %+v %+v", second.Insights, events)
	}
	caught, _ := turn(t, second, [2]Action{{Kind: Catch}, {}}, 0)
	if !caught.Caught || !slices.Equal(caught.Insights, want) {
		t.Fatalf("after catch: %+v", caught)
	}
	caught.Insights[0].Member = 1
	if !slices.Equal(second.Insights, want) {
		t.Fatal("turns share insight storage")
	}
}

func TestObserveExceptions(t *testing.T) {
	m := fighter(Water, 1)
	known, events := turn(t, duel(m, m), observe(0), 0)
	if len(known.Insights) != 0 || len(find(events, MoveAlreadyKnown, Player)) != 1 {
		t.Fatalf("known move: %+v", events)
	}
	b := duel(m, fighter(Fire, 9))
	rng := math.NewSource(1)
	a := Action{Kind: Observe}
	next, events := b.Turn([2]Action{{}, a}, rng)
	if b.Check(Enemy, a) != NoSuchChoice || len(events) != 0 || !reflect.DeepEqual(b, next) || *rng != *math.NewSource(1) {
		t.Fatal("enemy observation not rejected cleanly")
	}
	b.Parties[Enemy].Members[0].Ailment = Numbed
	b.Parties[Enemy].Members[0].AilmentTurns = 2
	next, events = turn(t, b, observe(0), 0)
	if len(next.Insights) != 0 || len(events) != 2 || events[1].Kind != Immobilized {
		t.Fatalf("immobilized: %+v", events)
	}
	m.HP = 1
	b = NewBattle([]Monster{m, m}, []Monster{fighter(Fire, 9)})
	next, events = turn(t, b, observe(0), 0)
	if len(next.Insights) != 0 || events[len(events)-1].Kind != Fainted {
		t.Fatalf("fainted: %+v", events)
	}
}
