package game

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/fusion"
	"github.com/ryomak/gameboys/monster/roster"
)

func visitFusion(t *testing.T, r roster.Roster) *Game { return visit(t, 5, 11, r) }

// asked は、いま下の枠に出ている問いかけを返す。
func asked(g *Game) string {
	top := g.sheets[len(g.sheets)-1]
	return top.prompt(top.menu.Selected)
}

// breeders は、手持ちにヒダネコとソヨスズメ、預かり所にワタポコとツチコロンがいる状態を返す。
func breeders() roster.Roster {
	return roster.Roster{
		Party:   []battle.Monster{battle.NewMonster(&battle.Hidaneko, 7), battle.NewMonster(&battle.Soyosuzume, 3)},
		Storage: []battle.Monster{battle.NewMonster(&battle.Watapoko, 4), battle.NewMonster(&battle.Tsuchikoron, 2)},
	}
}

func TestFusingAnyTwoReplacesThemWithTheChild(t *testing.T) {
	r := breeders()
	for name, tt := range map[string]struct {
		first, second int // 2匹目の一覧には、1匹目が出ない
		a, b          roster.Parent
		place         string
	}{
		"party and storage": {0, 1, roster.Parent{Place: roster.InParty, Index: 0}, roster.Parent{Place: roster.InStorage, Index: 0}, "手持ち"},
		"storage and party": {2, 0, roster.Parent{Place: roster.InStorage, Index: 0}, roster.Parent{Place: roster.InParty, Index: 0}, "手持ち"},
		"both in party":     {1, 0, roster.Parent{Place: roster.InParty, Index: 1}, roster.Parent{Place: roster.InParty, Index: 0}, "手持ち"},
		"both in storage":   {3, 2, roster.Parent{Place: roster.InStorage, Index: 1}, roster.Parent{Place: roster.InStorage, Index: 0}, "預かり所"},
	} {
		t.Run(name, func(t *testing.T) {
			g := visitFusion(t, r)
			tt.a.Move, tt.b.Move = 2, 1
			for _, p := range []int{tt.first, tt.second, tt.a.Move, tt.b.Move} {
				pick(t, g, p)
			}
			if !reflect.DeepEqual(g.roster, r) {
				t.Fatal("the parents were gone before the confirmation")
			}
			pick(t, g, yes)
			hear(t, g)

			want, _ := r.Fuse(tt.a, tt.b)
			if !reflect.DeepEqual(g.roster, want) {
				t.Fatalf("roster = %+v, want %+v", g.roster, want)
			}
			newborn := want.Party
			if tt.place == "預かり所" {
				newborn = want.Storage
			}
			child := newborn[len(newborn)-1]
			lines := birthLines(child, roster.ChildPlace(tt.a, tt.b), child.Species != battle.Starters[0])
			assertContains(t, strings.Join(lines, "\n"), child.Species.Name, tt.place)
			screen := canvas.New()
			g.drawField(screen)
			g.drawProfile(screen, child, lines)
			if render(g) != screen.Pix {
				t.Error("the child's picture, name and moves are not shown")
			}
			play(t, g, pressA, release)
			if g.scene != walkScene {
				t.Error("did not return to the town")
			}
		})
	}
}

func TestEveryFusionSpeciesIsIntroducedAndListedInTheDex(t *testing.T) {
	for _, s := range battle.FusionSpecies {
		t.Run(s.Name, func(t *testing.T) {
			a, b := parentsOf(t, s)
			g := visitFusion(t, roster.Roster{Party: []battle.Monster{
				battle.NewMonster(a, 9), battle.NewMonster(b, 9), battle.NewMonster(&battle.Hidaneko, 9),
			}})
			for _, p := range []int{0, 0, 0, 0, yes} {
				pick(t, g, p)
			}
			hear(t, g)
			child := g.roster.Party[len(g.roster.Party)-1]
			if child.Species != s {
				t.Fatalf("%s was born", child.Species.Name)
			}
			lines := birthLines(child, roster.InParty, true)
			assertContains(t, strings.Join(lines, "\n"), s.Name, "はじめて見つけた")
			want := canvas.New()
			g.drawField(want)
			g.drawProfile(want, child, lines)
			if render(g) != want.Pix {
				t.Error("the newborn is not introduced")
			}
			closeSheets(t, g)

			openDexPage(t, g, dexSpecies)
			for i, listed := range allSpecies {
				if listed == s {
					assertContains(t, shownItems(g)[i], s.Name)
					pick(t, g, i)
				}
			}
			want = canvas.New()
			g.drawField(want)
			g.drawSpecies(want, s)
			if render(g) != want.Pix {
				t.Error("the picture and the description are not in the dex")
			}
		})
	}
}

// parentsOf は、合成すると child が生まれる、child ではない2種を返す。
func parentsOf(t *testing.T, child *battle.Species) (a, b *battle.Species) {
	t.Helper()
	for _, a := range allSpecies {
		for _, b := range allSpecies {
			if a != child && b != child && fusion.Result(a, b) == child {
				return a, b
			}
		}
	}
	t.Fatalf("no other species make %s", child.Name)
	return nil, nil
}

func TestForecastNamesOnlyDiscoveredSpecies(t *testing.T) {
	r := breeders()
	r.Party = append(r.Party, battle.NewMonster(&battle.Hidaneko, 7))
	r.Storage = append(r.Storage, battle.NewMonster(&battle.Watapoko, 4))
	g := visitFusion(t, r)
	// forecast は、2匹を選んで確認の画面まで進み、どの画面の予告も want であることを確かめる。
	forecast := func(first, second int, want string) {
		t.Helper()
		pick(t, g, first)
		for n := 0; n < second; n++ {
			play(t, g, pressDown, release)
		}
		assertContains(t, asked(g), want)
		for n := 0; n < 3; n++ { // 相手の決定、1つ目の技、2つ目の技
			play(t, g, pressA, release)
			assertContains(t, asked(g), want)
		}
		assertContains(t, asked(g), "ヒダネコLv7", "ワタポコLv4")
	}
	forecast(0, 2, "生まれるのは　？ Lv5")
	pick(t, g, yes)
	hear(t, g)
	play(t, g, pressA, release, pressA, release)
	// 残りは、手持ちがソヨスズメ、ヒダネコ、モクヒツジ、預かり所がツチコロン、ワタポコ。
	forecast(1, 3, "生まれるのは　モクヒツジ Lv5")
}

func TestMetAndChosenSpeciesAreDiscovered(t *testing.T) {
	g := newWalk(t)
	for _, s := range allSpecies {
		if g.record.Found(s) != (s == battle.Starters[0]) {
			t.Errorf("at the start: Found(%s) = %v", s.Name, g.record.Found(s))
		}
	}
	g.walker.Position = meadow
	for in := (Input{Right: true}); g.scene != battleScene; in.Left, in.Right = in.Right, in.Left {
		hold(t, g, in)
	}
	if s := g.fight.battle.Parties[battle.Enemy].Current().Species; !g.record.Found(s) {
		t.Errorf("%s was met but is not discovered", s.Name)
	}
}

func TestDecliningTheFusionKeepsBoth(t *testing.T) {
	r := breeders()
	for name, decline := range map[string][]Input{
		"the first choice": {pressA, release},
		"B":                {pressB, release},
	} {
		g := visitFusion(t, r)
		for _, p := range []int{0, 1, 0, 0} {
			pick(t, g, p)
		}
		assertContains(t, asked(g), "ヒダネコLv7", "ワタポコLv4", "いなくなる")
		play(t, g, decline...)
		if !reflect.DeepEqual(g.roster, r) || g.scene != sheetScene {
			t.Errorf("%s: scene %d, roster %+v", name, g.scene, g.roster)
		}
		play(t, g, pressB, release, pressB, release, pressB, release, pressB, release)
		if g.scene != walkScene || !reflect.DeepEqual(g.roster, r) {
			t.Errorf("%s: B did not lead back to the town", name)
		}
	}
}

func TestTwoMonstersCannotBeFused(t *testing.T) {
	for name, r := range map[string]roster.Roster{
		"one":          {Party: party(1)},
		"two in party": {Party: party(2)},
		"one and one":  {Party: party(1), Storage: party(2)[1:]},
	} {
		g := visitFusion(t, r)
		assertContains(t, hear(t, g), "3匹以上", "合成できない")
		if g.scene != walkScene || !reflect.DeepEqual(g.roster, r) {
			t.Errorf("%s: scene %d, roster %+v", name, g.scene, g.roster)
		}
	}
}

func TestChildFightsWithAnInheritedMove(t *testing.T) {
	g := visitFusion(t, breeders())
	for _, p := range []int{0, 1, 0, 1, yes} { // しっぽびと、つゆはじきを受け継ぐ
		pick(t, g, p)
	}
	hear(t, g)
	play(t, g, pressA, release)

	startBattle(t, g, battle.NewMonster(&battle.Tsuchikoron, 4))
	choose(t, g, commandSwitch)
	choose(t, g, 1)
	read(t, g)
	choose(t, g, commandFight)
	choose(t, g, 0)
	assertContains(t, read(t, g), "モクヒツジのしっぽび")
}

// 預かり所がいっぱいでも、一覧のどこにいるかが分かり、左右で最後のページまで送れる。
func TestLongestFusionSheetsFit(t *testing.T) {
	big := battle.NewMonster(&battle.Shizukurage, battle.MaxLevel)
	r := roster.Roster{}
	for r.HasRoom() {
		r, _ = r.Add(big)
	}
	g := visitFusion(t, r)
	assertContains(t, asked(g), "手持ちの1/4")
	play(t, g, Input{Left: true}, release)
	assertContains(t, asked(g), "預かり中の27/30")
	for _, p := range []int{33, 32, 2, 2} {
		assertSheetFits(t, "fusion", g.sheets[len(g.sheets)-1])
		pick(t, g, p)
	}
	if pages := messageBox.Pages(&font.Font, asked(g)); len(pages) != 1 {
		t.Errorf("the confirmation has %d pages: %q", len(pages), pages)
	}
	for _, s := range allSpecies {
		for _, place := range []roster.Place{roster.InParty, roster.InStorage} {
			for _, line := range birthLines(battle.NewMonster(s, battle.MaxLevel), place, true) {
				if width := font.Font.Width(line); width > besideWidth {
					t.Errorf("%q is %d wide", line, width)
				}
			}
		}
	}
}
