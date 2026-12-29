package game

import (
	"testing"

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
	for i := 0; i < endingPages; i++ {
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
