package battle

import (
	"reflect"
	"testing"

	"github.com/ryomak/gameboys/common/math"
)

// 補助の技のテストで使う技の番号。
const (
	attack = iota
	wait   // 相手の素早さを下げるだけの技。下限まで下がると何も起きない
	raiseAttack
	lowerAttack
	raiseDefense
	raiseSpeed
	poison
	numb
)

func versatile(speed int) Monster {
	m := fighter(Fire, speed)
	m.Moves = []Move{
		attack:       {Power: 10},
		wait:         {Stat: SpeedStat, StageChange: -1},
		raiseAttack:  {Stat: AttackStat, StageChange: 1},
		lowerAttack:  {Stat: AttackStat, StageChange: -1},
		raiseDefense: {Stat: DefenseStat, StageChange: 1},
		raiseSpeed:   {Stat: SpeedStat, StageChange: 1},
		poison:       {Inflicts: Poisoned},
		numb:         {Inflicts: Numbed},
	}
	return m
}

func use(player, enemy int) [2]Action {
	return [2]Action{{Index: player}, {Index: enemy}}
}

// turn は、受け付けられるはずの1ターンを進める。
func turn(t *testing.T, b Battle, actions [2]Action, seed uint32) (Battle, []Event) {
	t.Helper()
	next, events := b.Turn(actions, math.NewSource(seed))
	if len(events) == 0 {
		t.Fatalf("turn %+v was rejected", actions)
	}
	return next, events
}

func find(events []Event, kind EventKind, side Side) []Event {
	var found []Event
	for _, e := range events {
		if e.Kind == kind && e.Side == side {
			found = append(found, e)
		}
	}
	return found
}

func damageTo(t *testing.T, b Battle, actions [2]Action, side Side) int {
	t.Helper()
	_, events := turn(t, b, actions, 1)
	hits := find(events, Damaged, side)
	if len(hits) != 1 {
		t.Fatalf("side %d was hit %d times, want once", side, len(hits))
	}
	return hits[0].Damage
}

func TestStageMovesChangeDamageUntilLimit(t *testing.T) {
	for name, tc := range map[string]struct {
		setup   [2]Action
		attack  [2]Action
		hit     Side
		changed Side
		stat    Stat
		sign    int // 技でダメージが増えるなら 1、減るなら -1
		step    int
	}{
		"raise attack":  {use(raiseAttack, wait), use(attack, wait), Enemy, Player, AttackStat, 1, 1},
		"lower attack":  {use(lowerAttack, wait), use(wait, attack), Player, Enemy, AttackStat, -1, -1},
		"raise defense": {use(raiseDefense, wait), use(wait, attack), Player, Player, DefenseStat, -1, 1},
	} {
		t.Run(name, func(t *testing.T) {
			b := duel(versatile(2), versatile(1))
			last := damageTo(t, b, tc.attack, tc.hit)
			for i := 0; i < MaxStage; i++ {
				var events []Event
				b, events = turn(t, b, tc.setup, 1)
				want := Event{Kind: StageChanged, Side: tc.changed, Stat: tc.stat, StageChange: tc.step}
				if events[1] != want {
					t.Fatalf("events[1] = %+v, want %+v", events[1], want)
				}
				d := damageTo(t, b, tc.attack, tc.hit)
				if (d-last)*tc.sign <= 0 {
					t.Errorf("use %d: damage went from %d to %d", i+1, last, d)
				}
				last = d
			}
			b, events := turn(t, b, tc.setup, 1)
			if want := (Event{Kind: NoEffect, Side: tc.changed}); events[1] != want {
				t.Errorf("at the limit: events[1] = %+v, want %+v", events[1], want)
			}
			if d := damageTo(t, b, tc.attack, tc.hit); d != last {
				t.Errorf("at the limit: damage went from %d to %d", last, d)
			}
		})
	}
}

func TestRaisingAttackIncreasesDamageForEverySpecies(t *testing.T) {
	all := append(append([]*Species{}, Starters[:]...), GrasslandSpecies[:]...)
	for _, own := range all {
		for _, other := range all {
			for level := 1; level <= 100; level++ {
				user, target := alone(NewMonster(own, level)), alone(NewMonster(other, level))
				for _, move := range own.Moves {
					if move.Power == 0 {
						continue
					}
					last := 0
					for stage := MinStage; stage <= MaxStage; stage++ {
						user.Stages[AttackStat] = stage
						d := Damage(user, target, move, math.NewSource(1))
						if d <= last {
							t.Fatalf("%s Lv%d %s to %s: stage %d deals %d, one below deals %d",
								own.Name, level, move.Name, other.Name, stage, d, last)
						}
						last = d
					}
				}
			}
		}
	}
}

func TestRaisingSpeedChangesOrder(t *testing.T) {
	b := duel(versatile(10), versatile(12))
	b, events := turn(t, b, use(raiseSpeed, attack), 1)
	if events[0].Side != Enemy {
		t.Fatal("the slower side acted first")
	}
	if _, events = turn(t, b, use(attack, attack), 1); events[0].Side != Player {
		t.Error("the raised side did not act first")
	}
}

func TestPoisonHurtsEveryTurnAndEnds(t *testing.T) {
	b, events := turn(t, duel(versatile(2), versatile(1)), use(poison, wait), 1)
	if len(find(events, AilmentStarted, Enemy)) != 1 {
		t.Fatalf("events = %+v, want poison to start", events)
	}
	for i := 1; ; i++ {
		hurt := find(events, AilmentHurt, Enemy)
		wantHP := 100 - 12*i // 最大 HP 100 の 1/8
		if len(hurt) != 1 || hurt[0].Damage != 12 || hurt[0].HP != wantHP || b.Parties[Enemy].Current().HP != wantHP {
			t.Fatalf("turn %d: hurt = %+v, want 12 damage and %d HP", i, hurt, wantHP)
		}
		if ended := len(find(events, AilmentEnded, Enemy)) == 1; ended != (i == 4) {
			t.Fatalf("turn %d: ended = %v", i, ended)
		}
		if i == 4 {
			break
		}
		b, events = turn(t, b, use(wait, wait), 1)
	}
	next, events := turn(t, b, use(wait, wait), 1)
	if next.Parties[Enemy].Current().HP != 52 || len(find(events, AilmentHurt, Enemy)) != 0 {
		t.Errorf("poison went on after it ended: %+v", events)
	}
}

func TestPoisonHurtsAtLeastOne(t *testing.T) {
	weak := versatile(1)
	weak.Stats.MaxHP, weak.HP = 5, 5
	b, _ := turn(t, duel(versatile(2), weak), use(poison, wait), 1)
	if hp := b.Parties[Enemy].Current().HP; hp != 4 {
		t.Errorf("HP = %d, want 4", hp)
	}
}

func TestNumbSometimesStopsMovesAndEnds(t *testing.T) {
	stopped, moved := 0, 0
	for seed := uint32(0); seed < 200; seed++ {
		rng := math.NewSource(seed)
		b, events := duel(versatile(2), versatile(1)).Turn(use(numb, wait), rng)
		for i := 1; i <= 4; i++ {
			failed, used := len(find(events, Immobilized, Enemy)), len(find(events, MoveUsed, Enemy))
			if failed+used != 1 {
				t.Fatalf("seed %d turn %d: failed %d times and moved %d times", seed, i, failed, used)
			}
			stopped, moved = stopped+failed, moved+used
			if ended := len(find(events, AilmentEnded, Enemy)) == 1; ended != (i == 4) {
				t.Fatalf("seed %d turn %d: ended = %v", seed, i, ended)
			}
			b, events = b.Turn(use(wait, wait), rng)
		}
		if len(find(events, MoveUsed, Enemy)) != 1 {
			t.Fatalf("seed %d: could not move after numbness ended", seed)
		}
	}
	if stopped < 100 || moved < 100 {
		t.Errorf("stopped %d times and moved %d times, want both often", stopped, moved)
	}
}

func TestRepeatedNumbNeverStopsTwiceInARow(t *testing.T) {
	for seed := uint32(0); seed < 200; seed++ {
		rng := math.NewSource(seed)
		b := duel(versatile(2), versatile(1))
		failedBefore := false
		for i := 0; i < 50; i++ {
			var events []Event
			b, events = b.Turn(use(numb, wait), rng)
			failed := len(find(events, Immobilized, Enemy)) == 1
			if failed && failedBefore {
				t.Fatalf("seed %d turn %d: stopped twice in a row", seed, i)
			}
			failedBefore = failed
		}
	}
}

func TestSecondAilmentDoesNotReplaceFirst(t *testing.T) {
	b, _ := turn(t, duel(versatile(2), versatile(1)), use(poison, wait), 1)
	for _, move := range []int{numb, poison, wait} {
		var events []Event
		b, events = turn(t, b, use(move, wait), 1)
		if move != wait && events[1] != (Event{Kind: NoEffect, Side: Enemy}) {
			t.Errorf("move %d: events[1] = %+v, want no effect", move, events[1])
		}
	}
	// かけ直しで延びず、最初にかかってから4回で治る。
	if c := b.Parties[Enemy].Current(); c.Ailment != Healthy || c.HP != 52 {
		t.Errorf("ailment %d with %d HP, want healthy with 52 HP", c.Ailment, c.HP)
	}
}

func TestSwitchUsesTurnAndNewMonsterIsHit(t *testing.T) {
	b := NewBattle([]Monster{versatile(1), versatile(1)}, []Monster{versatile(9)})
	b, _ = turn(t, b, use(raiseAttack, poison), 1)
	hpBefore := b.Parties[Player].Members[0].HP

	next, events := turn(t, b, [2]Action{{Kind: SwitchTo, Index: 1}, {Kind: UseMove, Index: attack}}, 1)

	if want := (Event{Kind: Switched, Side: Player, Member: 1, HP: 100}); events[0] != want {
		t.Errorf("events[0] = %+v, want %+v", events[0], want)
	}
	if len(find(events, MoveUsed, Player)) != 0 {
		t.Error("the switching side also used a move")
	}
	party := next.Parties[Player]
	if party.Active != 1 || party.Members[1].HP >= 100 || party.Members[0].HP != hpBefore {
		t.Errorf("party after switch = %+v", party)
	}
	if b.Parties[Player].Active != 0 || b.Parties[Player].Members[1].HP != 100 {
		t.Error("Turn changed the battle it was called on")
	}

	back, events := turn(t, next, [2]Action{{Kind: SwitchTo, Index: 0}, {Kind: UseMove, Index: wait}}, 1)
	returned := back.Parties[Player].Current()
	if returned.Stages[AttackStat] != 0 {
		t.Errorf("attack stage = %d after switching, want 0", returned.Stages[AttackStat])
	}
	// 異常は交代で治らず、控えの間は HP も減らない。
	if hurt := find(events, AilmentHurt, Player); len(hurt) != 1 || hurt[0].HP != hpBefore-12 {
		t.Errorf("poison after returning = %+v, want %d HP", hurt, hpBefore-12)
	}
}

func TestInvalidActionsAreRejected(t *testing.T) {
	fainted := versatile(1)
	fainted.HP = 0
	b := NewBattle([]Monster{versatile(1), fainted, versatile(1)}, []Monster{versatile(1)})
	for name, a := range map[string]Action{
		"active":          {Kind: SwitchTo, Index: 0},
		"fainted":         {Kind: SwitchTo, Index: 1},
		"negative member": {Kind: SwitchTo, Index: -1},
		"no such member":  {Kind: SwitchTo, Index: 3},
		"no such move":    {Kind: UseMove, Index: 8},
		"negative move":   {Kind: UseMove, Index: -1},
	} {
		rng := math.NewSource(1)
		next, events := b.Turn([2]Action{a, {}}, rng)
		if len(events) != 0 || !reflect.DeepEqual(next, b) || *rng != *math.NewSource(1) {
			t.Errorf("%s: turn went on: %+v", name, events)
		}
	}
	if next, events := b.Replace(Player, 2); len(events) != 0 || !reflect.DeepEqual(next, b) {
		t.Error("Replace worked while the active monster stands")
	}
}

func TestFaintedMonsterIsReplacedAndBattleGoesOn(t *testing.T) {
	for _, loser := range sides {
		weak := versatile(1)
		weak.HP = 1
		var parties [2][]Monster
		parties[loser] = []Monster{weak, versatile(1), weak}
		parties[loser.Opponent()] = []Monster{versatile(9)}
		b := NewBattle(parties[Player], parties[Enemy])

		b, events := turn(t, b, use(attack, attack), 1)
		if len(find(events, Fainted, loser)) != 1 || len(find(events, MoveUsed, loser)) != 0 {
			t.Fatalf("events = %+v, want side %d to faint before acting", events, loser)
		}
		if _, over := b.Winner(); over || !b.NeedsReplacement(loser) || b.NeedsReplacement(loser.Opponent()) {
			t.Fatal("battle is not waiting for the loser's next monster")
		}
		if _, events := b.Turn(use(attack, attack), math.NewSource(1)); len(events) != 0 {
			t.Error("turn went on without a replacement")
		}
		if _, events := b.Replace(loser, 0); len(events) != 0 {
			t.Error("the fainted monster was sent out again")
		}

		waiting := b
		b, events = b.Replace(loser, 1)
		if want := []Event{{Kind: Switched, Side: loser, Member: 1, HP: 100}}; !reflect.DeepEqual(events, want) {
			t.Errorf("events = %+v, want %+v", events, want)
		}
		if !waiting.NeedsReplacement(loser) {
			t.Error("Replace changed the battle it was called on")
		}
		if _, events = turn(t, b, use(attack, attack), 1); len(find(events, MoveUsed, loser)) != 1 {
			t.Error("the replacement did not act")
		}
	}
}

func TestBattleIsLostWhenWholePartyFaints(t *testing.T) {
	weak := versatile(1)
	weak.HP = 1
	b := NewBattle([]Monster{weak, weak}, []Monster{versatile(9)})
	b, _ = turn(t, b, use(attack, attack), 1)
	b, _ = b.Replace(Player, 1)
	b, events := turn(t, b, use(attack, attack), 1)
	if last := events[len(events)-1]; last != (Event{Kind: Won, Side: Enemy}) {
		t.Errorf("last event = %+v, want the enemy to win", last)
	}
	if winner, over := b.Winner(); !over || winner != Enemy || b.NeedsReplacement(Player) {
		t.Error("battle is not lost")
	}
}

func TestBothFaintFromPoisonAtOnce(t *testing.T) {
	weak := versatile(1)
	weak.HP = 1
	for name, tc := range map[string]struct {
		player, enemy int // 控えの数
		winner        Side
		over          bool
	}{
		"no reserves":     {0, 0, Enemy, true},
		"player reserves": {1, 0, Player, true},
		"enemy reserves":  {0, 1, Enemy, true},
		"both reserves":   {1, 1, 0, false},
	} {
		party := func(reserves int) []Monster {
			return append([]Monster{weak}, []Monster{versatile(1)}[:reserves]...)
		}
		b, events := turn(t, NewBattle(party(tc.player), party(tc.enemy)), use(poison, poison), 1)
		if len(find(events, Fainted, Player)) != 1 || len(find(events, Fainted, Enemy)) != 1 {
			t.Fatalf("%s: events = %+v, want both to faint", name, events)
		}
		if winner, over := b.Winner(); winner != tc.winner || over != tc.over {
			t.Errorf("%s: Winner() = %v, %v", name, winner, over)
		}
		wins := len(find(events, Won, Player)) + len(find(events, Won, Enemy))
		if (wins == 1) != tc.over {
			t.Errorf("%s: %d wins recorded", name, wins)
		}
		if tc.over {
			continue
		}
		b, _ = b.Replace(Enemy, 1)
		b, _ = b.Replace(Player, 1)
		turn(t, b, use(attack, attack), 1)
	}
}

func TestBattleStartsWithFirstStandingMonster(t *testing.T) {
	fainted := versatile(1)
	fainted.HP = 0
	b := NewBattle([]Monster{fainted, versatile(1)}, []Monster{versatile(1)})
	if b.Parties[Player].Active != 1 {
		t.Errorf("active = %d, want 1", b.Parties[Player].Active)
	}
	turn(t, b, use(attack, attack), 1)
}

func TestRandomBattlesAlwaysEnd(t *testing.T) {
	for seed := uint32(0); seed < 300; seed++ {
		rng, pick := math.NewSource(seed), math.NewSource(seed+1000)
		b := NewBattle(
			[]Monster{NewMonster(&Hidaneko, 5), NewMonster(&Shizukurage, 5), NewMonster(&Tsutamaru, 5), NewMonster(&Watapoko, 5)},
			[]Monster{NewMonster(&Soyosuzume, 5), NewMonster(&Tsuchikoron, 5), NewMonster(&Watapoko, 5)},
		)
		over := false
		for step := 0; step < 5000 && !over; step++ {
			for _, s := range sides {
				b, _ = b.Replace(s, pick.Intn(4))
			}
			var actions [2]Action
			for s := range actions {
				actions[s] = Action{Kind: ActionKind(pick.Intn(2)), Index: pick.Intn(4)}
			}
			b, _ = b.Turn(actions, rng)
			_, over = b.Winner()
		}
		if !over {
			t.Fatalf("seed %d: battle did not end", seed)
		}
	}
}
