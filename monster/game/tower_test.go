package game

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
)

func checkWalkingAt(t *testing.T, g *Game, want field.Position) {
	t.Helper()
	if g.scene != walkScene || g.walker.Position != want {
		t.Fatalf("scene %d at %+v, want walking at %+v", g.scene, g.walker.Position, want)
	}
}

func TestWestRoadOpensInPartTwo(t *testing.T) {
	g := newChallenger(t)
	for _, y := range []int{6, 7} {
		gate := field.Position{Map: field.Town, X: 1, Y: y}
		g.walker.Position = gate
		hold(t, g, Input{Left: true})
		assertContains(t, hear(t, g), "星の塔", "王者", "進めない")
		checkWalkingAt(t, g, gate)
	}
	meetRival(t, g, champion)
	fightRival(t, g)
	hear(t, g)
	for i, pages := 0, g.endingPages(); i < pages; i++ {
		play(t, g, pressStart, release)
	}
	checkWalkingAt(t, g, field.Start().Position)
	g.walker = field.Walker{Position: field.Position{Map: field.Town, X: 17, Y: 6}, Facing: field.Up}
	play(t, g, pressA)
	assertContains(t, hear(t, g), "西", "星の塔")
	for _, y := range []int{6, 7} {
		gate := field.Position{Map: field.Town, X: 1, Y: y}
		g.walker.Position = gate
		hold(t, g, Input{Left: true})
		checkWalkingAt(t, g, field.Position{Map: field.Tower, X: 13, Y: y})
		hold(t, g, Input{Right: true})
		checkWalkingAt(t, g, gate)
	}
}

func TestTowerBattleAfterReload(t *testing.T) {
	for _, lose := range []bool{false, true} {
		g := newChallenger(t)
		g.defeated[champion], g.partTwo = true, true
		g.walker.Position = field.Position{Map: field.Tower, X: 13, Y: 7}
		if lose {
			g.roster.Party[0] = with(battle.NewMonster(&battle.Hidaneko, 5), 1)
		}
		g.bag[battle.CatchBell] = 20
		saveGame(t, g)
		g = New(g.backup)
		play(t, g, pressA, release)
		checkWalkingAt(t, g, field.Position{Map: field.Tower, X: 13, Y: 7})
		for n := 0; n < 300 && g.scene == walkScene; n++ {
			hold(t, g, Input{Left: n%2 == 0, Right: n%2 != 0})
		}
		if g.scene != battleScene {
			t.Fatal("no tower encounter")
		}
		wild := g.fight.battle.Parties[battle.Enemy].Current()
		if !g.record.Found(wild.Species) {
			t.Fatalf("%s absent from dex", wild.Species.Name)
		}
		if lose {
			fightRival(t, g)
			checkWalkingAt(t, g, field.Start().Position)
			if m := g.roster.Party[0]; m.HP != m.Stats.MaxHP {
				t.Fatal("party did not recover")
			}
			for i := 0; i < 9; i++ {
				hold(t, g, Input{Left: true})
			}
			if g.walker.Map != field.Tower {
				t.Fatal("tower closed after defeat")
			}
		} else {
			read(t, g)
			for n := 0; n < 20 && g.scene == battleScene; n++ {
				choose(t, g, commandCatch)
				read(t, g)
			}
			if len(g.roster.Party) != 2 || g.roster.Party[1].Species != wild.Species {
				t.Fatalf("failed to catch %s", wild.Species.Name)
			}
		}
	}
}

func TestTowaAtTowerEntrance(t *testing.T) {
	g := newChallenger(t)
	g.defeated[champion], g.partTwo = true, true
	g.walker = field.Walker{Position: field.Position{Map: field.Tower, X: 11, Y: 6}, Facing: field.Left}
	before := render(g)
	play(t, g, pressA, release)
	during := render(g)
	const row = canvas.TileSize * canvas.Width
	if !slices.Equal(before[6*row:7*row], during[6*row:7*row]) {
		t.Error("dialogue covers Towa")
	}
	assertContains(t, hear(t, g), "トワ", "弟子", "ヨミ", "止められ", "奥")
}

func TestYomiRequiresEveryRematch(t *testing.T) {
	for won := 0; won < 8; won++ {
		g := newChallenger(t)
		g.defeated[champion], g.partTwo = true, true
		for i, id := range []rivalID{nagiRematch, shidaRematch, ruriRematch} {
			g.defeated[id] = won&(1<<i) != 0
		}
		got := meetRival(t, g, yomi)
		if won == 7 {
			assertContains(t, got, "ヨミ", "別れ", "すべてのモンスター", "1つ", "鈴", "水晶")
			if g.scene != battleScene {
				t.Fatal("no final battle")
			}
			team := g.fight.battle.Parties[battle.Enemy].Members
			elements := map[battle.Element]bool{}
			for _, m := range team {
				if m.Level < 26 || m.Level > 28 {
					t.Errorf("level %d", m.Level)
				}
				elements[m.Species.Element] = true
			}
			if len(team) != 4 || len(elements) != 4 {
				t.Fatal("want four different elements")
			}
			continue
		}
		checkWalkingAt(t, g, rivalSpots[yomi].at)
		for _, id := range []rivalID{nagiRematch, shidaRematch, ruriRematch} {
			if strings.Contains(got, rivals[id].name) == g.defeated[id] {
				t.Errorf("won %d: %s", won, got)
			}
		}
	}
}

func TestYomiCanBeChallengedAgainAfterLosing(t *testing.T) {
	g := newChallenger(t)
	g.partTwo = true
	for id := champion; id <= ruriRematch; id++ {
		g.defeated[id] = true
	}
	weak := battle.NewMonster(&battle.Hidaneko, 5)
	g.roster.Party = []battle.Monster{with(weak, 1), with(weak, 0)}
	for i := 0; i < 2; i++ {
		meetRival(t, g, yomi)
		if g.scene != battleScene {
			t.Fatal("cannot retry")
		}
		fightRival(t, g)
		checkWalkingAt(t, g, field.Start().Position)
		if !g.partTwo || !reflect.DeepEqual(g.roster, g.roster.Rested()) {
			t.Fatal("did not recover in part two")
		}
	}
}
