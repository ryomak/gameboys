package battle

import (
	"testing"

	"github.com/ryomak/gameboys/common/math"
)

// picks は、相手が選んだ技の回数を、技の番号ごとに返す。
func picks(b Battle) []int {
	rng := math.NewSource(1)
	counts := make([]int, len(b.Parties[Enemy].Current().Moves))
	for i := 0; i < 1000; i++ {
		counts[b.RivalAction(rng).Index]++
	}
	return counts
}

func rivalWith(target Monster, moves ...Move) Battle {
	enemy := fighter(Fire, 5)
	enemy.Moves = moves
	return NewRivalBattle([]Monster{target}, []Monster{enemy}, Bag{})
}

func TestRivalPrefersStrongMovesAndAvoidsWeakOnes(t *testing.T) {
	target := fighter(Grass, 5)
	target.Stats.MaxHP, target.HP = 9999, 9999
	strong, normal, weak := Move{Element: Fire, Power: 10}, Move{Element: Fire + 3, Power: 10}, Move{Element: Earth, Power: 10}
	if strong.Element.Against(Grass) != Strong || normal.Element.Against(Grass) != Normal || weak.Element.Against(Grass) != Weak {
		t.Fatal("the test moves do not cover the three affinities")
	}
	got := picks(rivalWith(target, weak, normal, strong))
	if got[2] < 500 || got[2] <= got[1] || got[1] <= got[0] || got[0] == 0 {
		t.Errorf("weak, normal, strong were chosen %v times", got)
	}
}

func TestRivalPrefersTheMoveThatSurelyDefeats(t *testing.T) {
	finisher := Move{Element: Fire, Power: 200}
	others := []Move{{Element: Fire, Power: 1}, {Stat: AttackStat, StageChange: 1}, finisher}
	healthy, hurt := fighter(Fire, 5), fighter(Fire, 5)
	healthy.Stats.MaxHP, healthy.HP = 99999, 99999
	hurt.Stats.MaxHP, hurt.HP = 99999, 60
	before, after := picks(rivalWith(healthy, others...))[2], picks(rivalWith(hurt, others...))[2]
	if after < 600 || after <= before {
		t.Errorf("the finishing move was chosen %d times, and %d times against full HP", after, before)
	}
}

func TestRivalNeverUsesASupportMoveWithoutEffect(t *testing.T) {
	const attack, support = 0, 1
	for name, tt := range map[string]struct {
		move    Move
		useless func(b *Battle)
	}{
		"already ailing": {Move{Inflicts: Poisoned}, func(b *Battle) { b.Parties[Player].Members[0].Ailment = Numbed }},
		"cannot rise":    {Move{Stat: SpeedStat, StageChange: 1}, func(b *Battle) { b.Parties[Enemy].Members[0].Stages[SpeedStat] = MaxStage }},
		"cannot fall":    {Move{Stat: AttackStat, StageChange: -1}, func(b *Battle) { b.Parties[Player].Members[0].Stages[AttackStat] = MinStage }},
	} {
		b := rivalWith(fighter(Fire, 5), Move{Power: 1}, tt.move)
		if got := picks(b); got[support] == 0 || got[attack] == 0 {
			t.Errorf("%s: chosen %v times while it works", name, got)
		}
		tt.useless(&b)
		if got := picks(b); got[support] != 0 {
			t.Errorf("%s: chosen %d times without effect", name, got[support])
		}
	}
}

func TestRivalSendsNextUntilEveryoneIsDefeated(t *testing.T) {
	hero, weak := fighter(Fire, 9), fighter(Fire, 1)
	hero.Stats.Attack, weak.HP = 9999, 1
	gone := weak
	gone.HP = 0
	b := NewRivalBattle([]Monster{hero}, []Monster{weak, gone, weak}, Bag{})
	b, _ = turn(t, b, use(0, 0), 1)
	if b.Over() || !b.NeedsReplacement(Enemy) {
		t.Fatal("the battle ended, or no one is needed next, although one is left")
	}
	b, events := b.SendNext()
	if sent := find(events, Switched, Enemy); len(sent) != 1 || sent[0].Member != 2 {
		t.Fatalf("events = %+v, want the standing one", events)
	}
	if again, events := b.SendNext(); len(events) != 0 || again.Parties[Enemy].Active != 2 {
		t.Error("someone was sent although the current one stands")
	}
	b, _ = turn(t, b, use(0, 0), 1)
	if winner, decided := b.Winner(); !decided || winner != Player {
		t.Errorf("winner = %d, %v", winner, decided)
	}
}

func TestRivalBattleAllowsItemsButNotCatchingOrFleeing(t *testing.T) {
	hurt := fighter(Fire, 5)
	hurt.Stats.MaxHP, hurt.HP = 100, 10
	b := NewRivalBattle([]Monster{hurt}, []Monster{fighter(Fire, 5)}, Bag{CatchBell: 5, HealBerry: 1})
	for _, kind := range []ActionKind{Catch, Flee} {
		a := Action{Kind: kind}
		next, events := b.Turn([2]Action{a, {}}, math.NewSource(1))
		if b.Check(Player, a) != NotWild || len(events) != 0 || next.Bag != b.Bag {
			t.Errorf("action %d was not refused", kind)
		}
	}
	if got := b.Check(Player, Action{Kind: UseItem, Item: HealBerry}); got != Allowed {
		t.Errorf("using an item is refused with %d", got)
	}
}

func TestRivalPaysMoreThanTheWildForTheSameLevels(t *testing.T) {
	hero := NewMonster(&Hidaneko, 5)
	low, high := NewMonster(&Watapoko, 5), NewMonster(&Watapoko, 6)
	low.HP, high.HP = 0, 0
	b := NewRivalBattle([]Monster{hero}, []Monster{low, high}, Bag{})
	if got := b.Prize(); got != 330 {
		t.Errorf("prize = %d, want 30 for each of the 11 levels", got)
	}
	if wild := NewWildBattle([]Monster{hero}, low, Bag{}, true).Prize(); wild != 50 {
		t.Errorf("wild prize = %d, want 50", wild)
	}
	hero.HP = 0
	if got := NewRivalBattle([]Monster{hero}, []Monster{low}, Bag{}).Prize(); got != 0 {
		t.Errorf("prize = %d after losing", got)
	}
}

func TestTrainedMonsterKnowsTheLessonsOfItsLevelWhileThereIsRoom(t *testing.T) {
	for _, s := range AllSpecies() {
		first := s.Learnset[0].Level
		if m := NewTrainedMonster(s, first-1); len(m.Moves) != len(s.Moves) {
			t.Errorf("%s knows %d moves before the first lesson", s.Name, len(m.Moves))
		}
		m := NewTrainedMonster(s, MaxLevel)
		if len(m.Moves) != MaxMoves || !m.Knows(s.Learnset[0].Move) {
			t.Errorf("%s knows %+v at Lv%d", s.Name, m.Moves, m.Level)
		}
	}
}
