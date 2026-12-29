package game

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/roster"
)

// rivalSpots は、ライバルに話しかけられるマスと、向く方向。
var rivalSpots = [rivalCount]struct {
	at   field.Position
	face Input
}{
	nagi:  {field.Position{Map: field.Grassland, X: 27, Y: 12}, Input{Up: true}},
	shida: {field.Position{Map: field.Forest, X: 23, Y: 1}, Input{Left: true}},
	ruri:  {field.Position{Map: field.Cave, X: 18, Y: 2}, Input{Up: true}},

	champion: {field.Position{Map: field.Hall, X: 7, Y: 3}, Input{Up: true}},
	yomi:     {field.Position{Map: field.Tower, X: 1, Y: 4}, Input{Left: true}},
}

// meetRival は、id の前に立って話しかけ、返ってきた文章を読み終えた状態を返す。
func meetRival(t *testing.T, g *Game, id rivalID) string {
	t.Helper()
	g.walker.Position = rivalSpots[id].at
	play(t, g, release, rivalSpots[id].face, release, pressA, release)
	return hear(t, g)
}

func strongest() battle.Monster { return battle.NewMonster(&battle.Hidaneko, battle.MaxLevel) }

// fightRival は、1つ目の技を選び続けて決着まで進め、戦闘の間の文章を返す。
func fightRival(t *testing.T, g *Game) string {
	t.Helper()
	all := read(t, g)
	for n := 0; g.scene == battleScene; n++ {
		if n > 50 {
			t.Fatal("the battle never ends")
		}
		if g.fight.choice == chooseReplacement {
			party := g.fight.battle.Parties[battle.Player]
			for i := range party.Members {
				if party.CanSwitchTo(i) {
					choose(t, g, i)
					break
				}
			}
		} else {
			choose(t, g, commandFight)
			choose(t, g, 0)
		}
		all += read(t, g)
	}
	return all
}

func TestRivalTalksThenSendsEveryMonsterUntilDefeated(t *testing.T) {
	for id := nagi; id <= ruri; id++ {
		r := rivals[id]
		g := newWalk(t)
		g.roster = roster.Roster{Party: []battle.Monster{strongest()}}
		money := g.money
		assertContains(t, meetRival(t, g, id), r.name)
		if g.scene != battleScene {
			t.Fatalf("%s: no battle after the talk", r.name)
		}
		got := fightRival(t, g)
		at, levels := 0, 0
		for i, m := range r.team {
			verb := "が前に出た！"
			if i == 0 {
				verb = "を前に出した！"
			}
			next := strings.Index(got[at:], m.species.Name+verb)
			if next < 0 {
				t.Fatalf("%s: %s did not come out in turn: %q", r.name, m.species.Name, got)
			}
			at += next
			levels += m.level
			if !g.record.Found(m.species) {
				t.Errorf("%s was seen but is not in the dex", m.species.Name)
			}
		}
		assertContains(t, got, r.name+"に勝った！")
		if g.money != money+30*levels {
			t.Errorf("%s: money went from %d to %d", r.name, money, g.money)
		}
		hear(t, g)
		if g.scene != walkScene || g.walker.Position != rivalSpots[id].at {
			t.Fatalf("%s: scene %d at %+v after winning", r.name, g.scene, g.walker.Position)
		}

		if again := meetRival(t, g, id); again == "" || g.scene != walkScene {
			t.Errorf("%s: said %q, scene %d after being defeated", r.name, again, g.scene)
		}
	}
}

func TestCatchingAndFleeingAreRefusedAgainstARival(t *testing.T) {
	g := newWalk(t)
	meetRival(t, g, nagi)
	read(t, g)
	before := g.fight.battle
	for _, tt := range []struct {
		command int
		want    string
	}{{commandCatch, "捕まえられない"}, {commandFlee, "逃げられない"}} {
		choose(t, g, tt.command)
		assertContains(t, read(t, g), tt.want)
		if !reflect.DeepEqual(g.fight.battle, before) || g.scene != battleScene {
			t.Fatalf("command %d changed the battle", tt.command)
		}
	}
}

func TestLosingToARivalRestsInTownAndAllowsARematch(t *testing.T) {
	g := newWalk(t)
	g.roster.Party[0].HP = 1
	g.roster.Party[0].Stats.Speed = 1
	money := g.money
	meetRival(t, g, nagi)
	read(t, g)
	for n := 0; g.scene == battleScene; n++ {
		if n > 50 {
			t.Fatal("the battle never ends")
		}
		choose(t, g, commandFight)
		choose(t, g, 2)
		read(t, g)
	}
	m := g.roster.Party[0]
	if g.walker.Map != field.Town || m.HP != m.Stats.MaxHP || g.money != money {
		t.Fatalf("on map %d with %d/%d HP and %d coins", g.walker.Map, m.HP, m.Stats.MaxHP, g.money)
	}
	meetRival(t, g, nagi)
	if g.scene != battleScene {
		t.Error("the rival does not accept a rematch")
	}
}

// 最後の1匹どうしがどくで同時に倒れたら、負けになり、もう一度挑める。
func TestFaintingTogetherWithTheRivalsLastIsALoss(t *testing.T) {
	g := newWalk(t)
	meetRival(t, g, nagi)
	read(t, g)
	me, foe := &g.fight.battle.Parties[battle.Player], &g.fight.battle.Parties[battle.Enemy]
	foe.Members[0].HP, foe.Active = 0, 1
	for _, c := range []*battle.Combatant{&me.Members[0], &foe.Members[1]} {
		support := c.Moves[2]
		c.Moves = []battle.Move{support}
		c.HP, c.Ailment, c.AilmentTurns = 1, battle.Poisoned, 4
	}
	choose(t, g, commandFight)
	choose(t, g, 0)
	got := read(t, g)
	assertContains(t, got, "町に戻って")
	if strings.Contains(got, "ナギに勝った") || g.defeated[nagi] || g.walker.Map != field.Town {
		t.Errorf("not treated as a loss: %q", got)
	}
}

// 控えを残して同時に倒れたら、相手の次の1匹が見えてから、代わりを選ぶ。
func TestFaintingTogetherSendsTheRivalsNextFirst(t *testing.T) {
	g := newWalk(t)
	g.roster = roster.Roster{Party: party(2)}
	meetRival(t, g, nagi)
	read(t, g)
	for side := range g.fight.battle.Parties {
		c := &g.fight.battle.Parties[side].Members[0]
		c.Moves = c.Moves[2:3]
		c.HP, c.Ailment, c.AilmentTurns = 1, battle.Poisoned, 4
	}
	choose(t, g, commandFight)
	choose(t, g, 0)
	assertContains(t, read(t, g), "ナギのツチコロンが前に出た")
	if g.fight.choice != chooseReplacement {
		t.Fatal("no replacement was asked for")
	}
	choose(t, g, 1)
	read(t, g)
	if g.fight.choice != chooseCommand || g.fight.battle.Parties[battle.Enemy].Active != 1 {
		t.Error("the battle did not go on")
	}
}

func TestTheWayOnOpensOnlyAfterDefeatingTheRivalOfTheArea(t *testing.T) {
	for _, tt := range []struct {
		gate field.Position
		out  Input
		id   rivalID
		to   field.MapID
	}{
		{field.Position{Map: field.Grassland, X: 28, Y: 12}, Input{Right: true}, nagi, field.Forest},
		{field.Position{Map: field.Grassland, X: 28, Y: 13}, Input{Right: true}, nagi, field.Forest},
		{field.Position{Map: field.Forest, X: 23, Y: 1}, Input{Up: true}, shida, field.Cave},
		{field.Position{Map: field.Forest, X: 24, Y: 1}, Input{Up: true}, shida, field.Cave},
	} {
		g := newWalk(t)
		g.roster = roster.Roster{Party: []battle.Monster{strongest()}}
		for id := nagi; id < tt.id; id++ {
			g.defeated[id] = true
		}
		g.walker.Position = tt.gate
		play(t, g, tt.out, release)
		assertContains(t, hear(t, g), rivals[tt.id].name, "進めない")
		if g.scene != walkScene || g.walker.Position != tt.gate {
			t.Fatalf("passed the gate at %+v", tt.gate)
		}

		meetRival(t, g, tt.id)
		fightRival(t, g)
		hear(t, g)
		g.walker.Position = tt.gate
		hold(t, g, tt.out)
		if g.walker.Map != tt.to {
			t.Errorf("still on map %d after defeating %s", g.walker.Map, rivals[tt.id].name)
		}
	}
}

func TestRivalLinesFitOnOnePage(t *testing.T) {
	for id := nagi; id < rivalCount; id++ {
		r := rivals[id]
		lines := append(append(append([]string{}, r.challenge...), r.defeat...), r.farewell...)
		for _, line := range append(lines, gateGuide[:]...) {
			if pages := messageBox.Pages(&font.Font, line); len(pages) != 1 {
				t.Errorf("%q takes %d pages", line, len(pages))
			}
		}
		f := newRivalFight(battle.NewRivalBattle([]battle.Monster{strongest()}, r.party(), battle.Bag{}), id)
		if len(f.pages) != 1 {
			t.Errorf("%s: the opening takes %d pages", r.name, len(f.pages))
		}
	}
}

func TestRivalsGiveCluesBeforeBattle(t *testing.T) {
	for id, clue := range map[rivalID]string{
		nagi: "風の便り", shida: "合成の記録", ruri: "星の形の水晶", champion: "話せない",
	} {
		talk := meetRival(t, newWalk(t), id)
		assertContains(t, talk, "ヨミ", clue)
	}
}

func TestPartTwoRematchesInAnyOrder(t *testing.T) {
	cases := map[rivalID]struct {
		role, clue string
		level      int
	}{
		nagi:  {"旅の案内人", "風にまじって", 20},
		shida: {"合成所の研究者", "産声", 22},
		ruri:  {"水晶の職人", "落石", 24},
	}
	for _, order := range [][3]rivalID{
		{nagi, shida, ruri}, {nagi, ruri, shida},
		{shida, nagi, ruri}, {shida, ruri, nagi},
		{ruri, nagi, shida}, {ruri, shida, nagi},
	} {
		g := newChallenger(t)
		g.defeated[champion], g.partTwo = true, true
		for i, id := range order {
			tc := cases[id]
			g.roster.Party[0] = battle.NewMonster(&battle.Soyosuzume, battle.MaxLevel)
			before := meetRival(t, g, id)
			assertContains(t, before, rivals[id].name, tc.role)
			if g.scene != battleScene || strings.Contains(before, tc.clue) {
				t.Fatalf("expected a rematch before the clue: %q", before)
			}
			money := g.money
			for _, m := range g.fight.battle.Parties[battle.Enemy].Members {
				if m.Level < tc.level-1 || m.Level > tc.level+1 {
					t.Errorf("%s Lv%d", m.Species.Name, m.Level)
				}
				money += 30 * m.Level
			}
			fightRival(t, g)
			after := hear(t, g)
			assertContains(t, after, "ヨミ", tc.clue)
			if g.money != money {
				t.Fatalf("got %d coins, want %d", g.money, money)
			}
			assertContains(t, saveGame(t, g), "セーブした")
			g = New(g.backup)
			play(t, g, pressA, release)
			if g.blocked(field.Hall) {
				t.Fatalf("hall blocked after loading wins %v", order[:i+1])
			}
			if g.blocked(field.Tower) {
				t.Fatalf("tower blocked after loading wins %v", order[:i+1])
			}
			for _, won := range order[:i+1] {
				again := meetRival(t, g, won)
				if again == "" || (won == id && again == after) {
					t.Fatalf("%s: unexpected farewell after loading: %q", rivals[won].name, again)
				}
				if g.scene != walkScene {
					t.Fatalf("%s: scene %d after revisiting, want walking", rivals[won].name, g.scene)
				}
				if g.money != money {
					t.Fatalf("%s: got %d coins after revisiting, want %d", rivals[won].name, g.money, money)
				}
			}
		}
	}
}

func TestPartTwoLossAllowsRetry(t *testing.T) {
	for _, id := range []rivalID{nagi, shida, ruri} {
		g := newChallenger(t)
		g.defeated[champion], g.partTwo = true, true
		g.roster.Party = party(2)
		g.roster.Party[0].HP, g.roster.Party[1].HP = 1, 0
		money := g.money
		before := meetRival(t, g, id)
		fightRival(t, g)
		checkWalkingAt(t, g, field.Start().Position)
		if g.money != money || g.blocked(field.Tower) || !reflect.DeepEqual(g.roster, g.roster.Rested()) {
			t.Fatal("did not recover in part two with the same money")
		}
		if meetRival(t, g, id) != before || g.scene != battleScene {
			t.Fatal("cannot retry")
		}
	}
}
