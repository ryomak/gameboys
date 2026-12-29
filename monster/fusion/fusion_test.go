package fusion

import (
	"reflect"
	"testing"

	"github.com/ryomak/gameboys/monster/battle"
)

func TestEveryPairHasOneRegisteredResultInEitherOrder(t *testing.T) {
	registered := map[*battle.Species]bool{}
	for _, s := range battle.AllSpecies() {
		registered[s] = true
	}
	for _, a := range battle.AllSpecies() {
		for _, b := range battle.AllSpecies() {
			got := Result(a, b)
			if !registered[got] {
				t.Fatalf("%s and %s give %v, which is not registered", a.Name, b.Name, got)
			}
			if again, swapped := Result(a, b), Result(b, a); again != got || swapped != got {
				t.Errorf("%s and %s give %s, then %s, and %s when swapped", a.Name, b.Name, got.Name, again.Name, swapped.Name)
			}
		}
	}
}

func TestResultFollowsTheTableThenTheRule(t *testing.T) {
	for _, tc := range []struct {
		name       string
		a, b, want *battle.Species
	}{
		{"table", &battle.Soyosuzume, &battle.Tsuchikoron, &battle.Sunafukuro},
		{"table with a forest species", &battle.Kasagaeru, &battle.Watapoko, &battle.Mokuhitsuji},
		{"table across areas", &battle.Nehorimogu, &battle.Soyosuzume, &battle.Sunafukuro},
		{"table across areas the other way", &battle.Tsuchikoron, &battle.Soramonga, &battle.Sunafukuro},
		{"table within the forest", &battle.Soramonga, &battle.Nehorimogu, &battle.Sunafukuro},
		{"stronger element in the forest", &battle.Akarimushi, &battle.Nemuridake, &battle.Akarimushi},
		{"higher stats in the forest", &battle.Akarimushi, &battle.Nehorimogu, &battle.Nehorimogu},
		{"table with a cave species", &battle.Tsuyuimori, &battle.Watapoko, &battle.Mokuhitsuji},
		{"table within the cave", &battle.Kirayadori, &battle.Kodamamori, &battle.Sunafukuro},
		{"table from the grassland to the cave", &battle.Soyosuzume, &battle.Kirayadori, &battle.Sunafukuro},
		{"table from the cave to the forest", &battle.Kodamamori, &battle.Nehorimogu, &battle.Sunafukuro},
		{"stronger element in the cave", &battle.Tsuyuimori, &battle.Hiuchigame, &battle.Tsuyuimori},
		{"higher stats in the cave", &battle.Hiuchigame, &battle.Kirayadori, &battle.Hiuchigame},
		{"same species", &battle.Watapoko, &battle.Watapoko, &battle.Watapoko},
		{"stronger element", &battle.Shizukurage, &battle.Hidaneko, &battle.Shizukurage},
		{"stronger element with lower stats", &battle.Soyosuzume, &battle.Shizukurage, &battle.Soyosuzume},
		{"higher stats", &battle.Soyosuzume, &battle.Hidaneko, &battle.Hidaneko},
		{"higher stats in the same element", &battle.Soyosuzume, &battle.Sunafukuro, &battle.Sunafukuro},
	} {
		if got := Result(tc.a, tc.b); got != tc.want {
			t.Errorf("%s: %s and %s give %s, want %s", tc.name, tc.a.Name, tc.b.Name, got.Name, tc.want.Name)
		}
	}
}

func TestResultIsDecidedEvenWhenElementAndStatsTie(t *testing.T) {
	a, b := &battle.Species{Name: "ア"}, &battle.Species{Name: "イ"}
	if got := Result(a, b); got != a || Result(b, a) != got {
		t.Errorf("tied species give %s and %s", got.Name, Result(b, a).Name)
	}
}

// 相棒は1匹しか選べないので、どの相棒で始めても、草原の種類との合成で全部に届く必要がある。
func TestEveryStarterCanReachEveryFusionSpecies(t *testing.T) {
	for _, starter := range battle.Starters {
		owned := map[*battle.Species]bool{starter: true}
		for _, s := range battle.GrasslandSpecies {
			owned[s] = true
		}
		for grew := true; grew; {
			grew = false
			for a := range owned {
				for b := range owned {
					if s := Result(a, b); !owned[s] {
						owned[s], grew = true, true
					}
				}
			}
		}
		for _, s := range battle.FusionSpecies {
			if !owned[s] {
				t.Errorf("%s cannot be made when starting with %s", s.Name, starter.Name)
			}
		}
	}
}

// everyMove は、s が覚えうるすべての技を持つ個体を返す。技を1つずつ選ぶ組を総当たりするため。
func everyMove(s *battle.Species, level int) battle.Monster {
	m := battle.NewMonster(s, level)
	m.Moves = append(s.MovesLearned(0, battle.MaxLevel), s.Moves...)
	return m
}

func TestChildKeepsBothMovesAndCanAlwaysAttack(t *testing.T) {
	for _, sa := range battle.AllSpecies() {
		for _, sb := range battle.AllSpecies() {
			a, b := everyMove(sa, 5), everyMove(sb, 8)
			for _, ma := range a.Moves {
				for _, mb := range b.Moves {
					child := Child(a, b, ma, mb)
					seen := map[battle.Move]bool{}
					attacks := 0
					for _, m := range child.Moves {
						if seen[m] {
							t.Errorf("%s and %s: %s twice", sa.Name, sb.Name, m.Name)
						}
						seen[m] = true
						if m.Power > 0 {
							attacks++
						}
					}
					if !seen[ma] || !seen[mb] || len(child.Moves) > battle.MaxMoves || attacks == 0 {
						t.Errorf("%s with %s and %s with %s: moves %+v", sa.Name, ma.Name, sb.Name, mb.Name, child.Moves)
					}
				}
			}
		}
	}
}

func TestSharedMoveIsMergedAndSpeciesMovesFillTheRest(t *testing.T) {
	own := battle.Watapoko.Moves
	taught := battle.Hidaneko.Moves[0]
	parent, ok := battle.NewMonster(&battle.Watapoko, 5).Learn(taught)
	if !ok {
		t.Fatal("could not learn")
	}
	for _, tc := range []struct {
		name string
		a, b battle.Move
		want []battle.Move
	}{
		{"two different moves", taught, own[2], []battle.Move{taught, own[2], own[0], own[1]}},
		{"the same foreign move", taught, taught, []battle.Move{taught, own[0], own[1], own[2]}},
		{"the same own move", own[1], own[1], []battle.Move{own[1], own[0], own[2]}},
	} {
		if got := Child(parent, parent, tc.a, tc.b).Moves; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: moves = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestChildLevelIsTheFlooredAverageWithFullHP(t *testing.T) {
	for _, tc := range []struct{ a, b, want int }{{5, 8, 6}, {8, 5, 6}, {1, 1, 1}, {1, 2, 1}, {50, 50, 50}, {50, 49, 49}} {
		a, b := battle.NewMonster(&battle.Soyosuzume, tc.a), battle.NewMonster(&battle.Tsuchikoron, tc.b)
		a.HP, b.HP, a.Exp = 0, 1, 11
		got := Child(a, b, a.Moves[0], b.Moves[0])
		want := battle.NewMonster(&battle.Sunafukuro, tc.want)
		want.Moves = got.Moves
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Lv%d and Lv%d give %+v, want %+v", tc.a, tc.b, got, want)
		}
	}
}

func TestRepeatedFusionNeverExceedsAnOrdinaryMonster(t *testing.T) {
	const level = 10
	for _, first := range battle.AllSpecies() {
		m := battle.NewMonster(first, level)
		for i := 0; i < 50; i++ {
			other := battle.NewMonster(battle.AllSpecies()[i%len(battle.AllSpecies())], level)
			m = Child(m, other, m.Moves[0], other.Moves[0])
			if ordinary := battle.NewMonster(m.Species, level); m.Level != level || m.Stats != ordinary.Stats || m.HP != ordinary.HP {
				t.Fatalf("after %d fusions: %+v, want the stats of %+v", i+1, m, ordinary)
			}
		}
	}
}
