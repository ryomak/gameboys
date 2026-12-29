package game

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/roster"
)

// hallGate は、町の、王者の間への出入り口の手前。
var hallGate = field.Position{Map: field.Town, X: 12, Y: 1}

// newChallenger は、3人のライバルに勝った状態で町に立つ。
func newChallenger(t *testing.T) *Game {
	t.Helper()
	g := newWalk(t)
	g.roster = roster.Roster{Party: []battle.Monster{strongest()}}
	g.defeated[nagi], g.defeated[shida], g.defeated[ruri] = true, true, true
	return g
}

func TestTheHallOpensOnlyAfterDefeatingAllThreeRivals(t *testing.T) {
	for won := 0; won < 8; won++ {
		g := newWalk(t)
		var left []string
		for i, id := range []rivalID{nagi, shida, ruri} {
			g.defeated[id] = won&(1<<i) != 0
			if !g.defeated[id] {
				left = append(left, rivals[id].name)
			}
		}
		g.walker.Position = hallGate
		hold(t, g, Input{Up: true})
		if len(left) == 0 {
			if g.scene != walkScene || g.walker.Map != field.Hall {
				t.Errorf("could not enter the hall after defeating everyone")
			}
			continue
		}
		if len(g.notices) != 1 {
			t.Errorf("without %v: the reason takes %d pages, want 1", left, len(g.notices))
		}
		got := hear(t, g)
		assertContains(t, got, append(left, "進めない")...)
		for _, id := range []rivalID{nagi, shida, ruri} {
			if g.defeated[id] && strings.Contains(got, rivals[id].name) {
				t.Errorf("%s is already defeated but is still asked for: %q", rivals[id].name, got)
			}
		}
		if g.walker.Position != hallGate || g.scene != walkScene {
			t.Errorf("without %v: passed the gate", left)
		}
	}
}

func TestTalkingToDefeatedChampionKeepsWalking(t *testing.T) {
	g := newChallenger(t)
	g.defeated[champion], g.partTwo = true, true
	g.walker = field.Walker{Position: rivalSpots[champion].at, Facing: field.Up}
	play(t, g, pressA)
	checkWalkingAt(t, g, rivalSpots[champion].at)
}

func TestDefeatingTheChampionShowsTheEndingAndReturnsToTheTitle(t *testing.T) {
	g := newChallenger(t)
	meetRival(t, g, champion)
	assertContains(t, fightRival(t, g), rivals[champion].name+"に勝った！")
	hear(t, g)
	if g.scene != endingScene {
		t.Fatalf("scene %d after defeating the champion, want the ending", g.scene)
	}
	seen := render(g)
	play(t, g, pressB, Input{Down: true}, release)
	if render(g) != seen {
		t.Fatal("the ending moved on without A")
	}
	for n := 0; g.scene == endingScene; n++ {
		if n > 20 {
			t.Fatal("the ending never ends")
		}
		for i, color := range seen {
			if int(color) >= len(Palette) {
				t.Fatalf("page %d leaves (%d, %d) of the previous screen", n, i%canvas.Width, i/canvas.Width)
			}
		}
		play(t, g, pressA, release)
		now := render(g)
		if now == seen {
			t.Fatal("A did not turn the page of the ending")
		}
		seen = now
	}
	if seen != render(New(&memory{})) {
		t.Fatal("the ending did not return to the title")
	}
}

func TestANewGameAfterTheEndingKeepsNothing(t *testing.T) {
	g := newChallenger(t)
	g.roster.Storage = party(3)
	g.record = g.record.Try(&battle.Hidaneko, &battle.Kasagaeru)
	g.money, g.bag[battle.HealBerry] = 5000, 50
	meetRival(t, g, champion)
	fightRival(t, g)
	hear(t, g)
	for g.scene == endingScene {
		play(t, g, pressA, release)
	}
	play(t, g, pressA, pressA, pressA)
	hear(t, g)

	want := newWalk(t)
	want.titleFrames, want.rng = g.titleFrames, g.rng // 乱数の種は、タイトルを出していた時間で変わる
	if !reflect.DeepEqual(g, want) {
		t.Error("something is left from the previous game")
	}
	g.walker.Position = hallGate
	hold(t, g, Input{Up: true})
	assertContains(t, hear(t, g), "進めない")
}

func TestLosingToTheChampionRestsInTownAndAllowsARematch(t *testing.T) {
	g := newChallenger(t)
	weak := battle.NewMonster(&battle.Hidaneko, 5)
	weak.HP = 1
	g.roster = roster.Roster{Party: []battle.Monster{weak}}
	meetRival(t, g, champion)
	got := fightRival(t, g)
	assertContains(t, got, "町に戻って")
	m := g.roster.Party[0]
	if g.scene != walkScene || g.walker != field.Start() || m.HP != m.Stats.MaxHP {
		t.Fatalf("scene %d at %+v with %d/%d HP", g.scene, g.walker, m.HP, m.Stats.MaxHP)
	}
	g.walker.Position = hallGate
	hold(t, g, Input{Up: true})
	if g.walker.Map != field.Hall {
		t.Fatal("cannot go back to the hall")
	}
	meetRival(t, g, champion)
	if g.scene != battleScene {
		t.Error("the champion does not accept a rematch")
	}
}

func TestNoElementIsStrongAgainstTheChampionsWholeTeam(t *testing.T) {
	team := rivals[champion].party()
	elements, supports := map[battle.Element]bool{}, map[battle.Move]bool{}
	for _, m := range team {
		elements[m.Species.Element] = true
		for _, move := range m.Moves {
			if move.Power == 0 {
				supports[battle.Move{Stat: move.Stat, StageChange: move.StageChange, Inflicts: move.Inflicts}] = true
			}
		}
	}
	if len(elements) != len(team) || len(supports) < 3 {
		t.Errorf("%d elements and %d kinds of support among %d monsters", len(elements), len(supports), len(team))
	}
	for _, s := range allSpecies {
		strong := 0
		for _, m := range team {
			if s.Element.Against(m.Species.Element) == battle.Strong {
				strong++
			}
		}
		if strong > 1 {
			t.Errorf("%s moves are strong against %d of the team", s.Element.Name(), strong)
		}
	}
}

func TestTheEndingShowsTheRecordOfTheJourney(t *testing.T) {
	g := newChallenger(t)
	g.roster.Party = party(4)
	g.record = g.record.Try(&battle.Watapoko, &battle.Hidaneko)
	for _, tc := range []struct {
		partTwo bool
		team    string
	}{
		{false, "王者に勝った仲間"},
		{true, "ヨミに勝った仲間"},
	} {
		g.partTwo = tc.partTwo
		lines := strings.Join(g.journey(), "\n")
		assertContains(t, lines, "冒険の記録", "見つけた種類　"+g.discovered(), "試した合成　1件", g.purse(), tc.team)
		for _, m := range g.roster.Party {
			assertContains(t, lines, nameAndElement(m.Species)+"Lv"+strconv.Itoa(m.Level))
		}
	}
}

func TestSecondEndingExplainsTheBellAndReturnsOnlyToTitle(t *testing.T) {
	g := newChallenger(t)
	g.partTwo = true
	assertContains(t, strings.Join(g.storyPages(), ""), "初めて鈴が鳴った", "水晶", "かけら", "産声")
	assertContains(t, strings.Join(g.farewellLines(), ""), "AかSTARTで、タイトルに戻る")
}

func TestEndingTextFitsTheScreen(t *testing.T) {
	for _, line := range append(endingStory[:], finalStory[:]...) {
		if pages := messageBox.Pages(&font.Font, line); len(pages) != 1 {
			t.Errorf("%q takes %d pages", line, len(pages))
		}
	}
	g := newChallenger(t)
	g.money = battle.MaxMoney
	for _, s := range allSpecies {
		m := battle.NewMonster(s, battle.MaxLevel)
		g.roster.Party = []battle.Monster{m, m, m, m}
		if got := statusBox.Pages(&font.Font, strings.Join(g.journey(), "\n")); len(got) != 1 {
			t.Errorf("the record with %s takes %d pages", s.Name, len(got))
		}
	}
}
