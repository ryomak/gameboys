package fusion

import (
	"fmt"
	"os"
	"reflect"
	"strings"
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
		{"higher stats in the forest", &battle.Kasagaeru, &battle.Nehorimogu, &battle.Kasagaeru},
		{"table with a cave species", &battle.Tsuyuimori, &battle.Watapoko, &battle.Mokuhitsuji},
		{"table within the cave", &battle.Kirayadori, &battle.Kodamamori, &battle.Sunafukuro},
		{"table from the grassland to the cave", &battle.Soyosuzume, &battle.Kirayadori, &battle.Sunafukuro},
		{"table from the cave to the forest", &battle.Kodamamori, &battle.Nehorimogu, &battle.Sunafukuro},
		{"stronger element in the cave", &battle.Hiuchigame, &battle.Kokedaruma, &battle.Hiuchigame},
		{"higher stats in the cave", &battle.Tsuyuimori, &battle.Kirayadori, &battle.Kirayadori},
		{"fire and water", &battle.Shizukurage, &battle.Hidaneko, &battle.Yugedanuki},
		{"forest wind and grass", &battle.Watapoko, &battle.Soramonga, &battle.Hanajishi},
		{"cave fire and earth", &battle.Hiuchigame, &battle.Tsuchikoron, &battle.Dokiwani},
		{"cave wind and water", &battle.Kodamamori, &battle.Kasagaeru, &battle.Nijitobi},
		{"table with a fusion species", &battle.Mokuhitsuji, &battle.Tsuchikoron, &battle.Okakujira},
		{"table with a fusion species the other way", &battle.Hidaneko, &battle.Sunafukuro, &battle.Noroshika},
		{"table with two fusion species", &battle.Sunafukuro, &battle.Yugedanuki, &battle.Noroshika},
		{"same species", &battle.Watapoko, &battle.Watapoko, &battle.Watapoko},
		{"stronger element", &battle.Hidaneko, &battle.Nemuridake, &battle.Hidaneko},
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

// reachable は、start の種類だけから始めて、合成を繰り返して手に入る種類を返す。start も含む。
func reachable(start ...*battle.Species) map[*battle.Species]bool {
	owned := map[*battle.Species]bool{}
	for _, s := range start {
		owned[s] = true
	}
	for before := 0; before != len(owned); {
		before = len(owned)
		for _, a := range battle.AllSpecies() {
			for _, b := range battle.AllSpecies() {
				if owned[a] && owned[b] {
					owned[Result(a, b)] = true
				}
			}
		}
	}
	return owned
}

// wildIn は、areas と、森に出る相棒候補を合わせた、野生の種類を返す。
func wildIn(areas ...[]*battle.Species) []*battle.Species {
	wild := append([]*battle.Species{}, battle.Starters[:]...)
	for _, area := range areas {
		wild = append(wild, area...)
	}
	return wild
}

func TestEverySpeciesIsReachableFromTheWildOnes(t *testing.T) {
	wild := wildIn(battle.GrasslandSpecies[:], battle.ForestSpecies[:], battle.CaveSpecies[:], battle.TowerSpecies[:])
	if len(wild) != 19 {
		t.Fatalf("starting with %d species, want the 19 wild ones", len(wild))
	}
	owned := reachable(wild...)
	for _, s := range battle.AllSpecies() {
		if !owned[s] {
			t.Errorf("%s cannot be obtained", s.Name)
		}
	}
}

func TestOnlyTheRainbowFishNeedsTheCave(t *testing.T) {
	owned := reachable(wildIn(battle.GrasslandSpecies[:], battle.ForestSpecies[:])...)
	for _, s := range battle.FusionSpecies {
		if want := s != &battle.Nijitobi; owned[s] != want {
			t.Errorf("%s: reachable without the cave = %v, want %v", s.Name, owned[s], want)
		}
	}
}

// 森へ行く前から合成を試せるよう、どの相棒でも、草原の種類との合成で新しい種類が生まれるようにする。
func TestEveryStarterCanMakeNewSpeciesInTheGrassland(t *testing.T) {
	for _, starter := range battle.Starters {
		owned := reachable(append(battle.GrasslandSpecies[:], starter)...)
		for _, s := range []*battle.Species{&battle.Mokuhitsuji, &battle.Sunafukuro, &battle.Okakujira} {
			if !owned[s] {
				t.Errorf("%s cannot be made when starting with %s", s.Name, starter.Name)
			}
		}
	}
}

// 仕様書の「結果の分布」の、表のすべての列と本文の組数が、実際の結果と一致することを確かめる。
// 決まった組からは親のどちらとも違う種類が、残りの規則からは親のどちらかが生まれるので、結果だけで見分ける。
func TestDocumentedDistributionMatchesTheResults(t *testing.T) {
	all := battle.AllSpecies()
	onlyFusion := map[*battle.Species]bool{}
	for _, s := range battle.FusionSpecies {
		onlyFusion[s] = true
	}
	pairs, fromTable := map[*battle.Species]int{}, map[*battle.Species]int{}
	total, tableTotal, wildPairs, wildToNew := 0, 0, 0, 0
	for i, a := range all {
		for _, b := range all[i:] {
			child := Result(a, b)
			pairs[child]++
			total++
			if child != a && child != b {
				fromTable[child]++
				tableTotal++
			}
			if !onlyFusion[a] && !onlyFusion[b] {
				wildPairs++
				if onlyFusion[child] {
					wildToNew++
				}
			}
		}
	}
	if total != 378 {
		t.Errorf("%d pairs, want 378", total)
	}
	doc, err := os.ReadFile("../docs/README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(doc), "### 結果の分布\n")
	if !found {
		t.Fatal("the document has no distribution")
	}
	section, _, _ = strings.Cut(section, "\n### ")
	for _, s := range all {
		if pairs[s] == 0 {
			t.Errorf("%s is never born", s.Name)
		}
		assertDocumented(t, section, fmt.Sprintf("| %s | %d | %d | %d |", s.Name, pairs[s], fromTable[s], pairs[s]-fromTable[s]))
	}
	assertDocumented(t, section, fmt.Sprintf("| 合計 | %d | %d | %d |", total, tableTotal, total-tableTotal))
	assertDocumented(t, section, fmt.Sprintf("野生の種類どうしの%d組では、%d組から", wildPairs, wildToNew))
}

func assertDocumented(t *testing.T, section, want string) {
	t.Helper()
	if !strings.Contains(section, want) {
		t.Errorf("the document lacks %q", want)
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

func TestChildDoesNotInheritMentorsOrTheirGrowth(t *testing.T) {
	a := battle.NewMonster(&battle.Hidaneko, 5).WithMentor(battle.Gou).GainExp(battle.ExpToNext(5))
	b := battle.NewMonster(&battle.Tsutamaru, 5).WithMentor(battle.Iwa).GainExp(battle.ExpToNext(5))
	child := Child(a, b, a.Moves[0], b.Moves[0])
	wild := battle.NewMonster(child.Species, child.Level)
	exp := battle.ExpToNext(child.Level)
	if child.Mentor != battle.NoMentor || child.Stats != wild.Stats || child.GainExp(exp).Stats != wild.GainExp(exp).Stats {
		t.Errorf("child inherited its parents' training: %+v", child)
	}
}
