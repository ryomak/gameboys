package game

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/fusion"
)

// almost は、あと1の経験値で次のレベルに上がる個体を返す。
func almost(s *battle.Species, level int) battle.Monster {
	return battle.NewMonster(s, level).GainExp(battle.ExpToNext(level) - 1)
}

// win は、弱った野生を先頭の技で倒す。
func win(t *testing.T, g *Game) string {
	t.Helper()
	choose(t, g, commandFight)
	choose(t, g, 0)
	return read(t, g)
}

func weakWild(level int) battle.Monster {
	return with(battle.NewMonster(&battle.Tsuchikoron, level), 1)
}

// knowsFour は、技が4つあり、次に learnset の index 番の技を覚える個体を返す。
func knowsFour(t *testing.T, s *battle.Species, index int) battle.Monster {
	t.Helper()
	m, ok := almost(s, s.Learnset[index].Level-1).Learn(s.Learnset[0].Move)
	if !ok || len(m.Moves) != battle.MaxMoves {
		t.Fatalf("moves = %+v", m.Moves)
	}
	return m
}

func assertContains(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("messages = %q, want %q", got, want)
		}
	}
}

func TestExpAndLevelUpAreToldAndKept(t *testing.T) {
	m := battle.NewMonster(&battle.Hidaneko, 5)
	g := newBattle(t, weakWild(2), m)
	left := battle.ExpToNext(5) - 20
	assertContains(t, win(t, g), "経験値を20得た", "次のレベルまで、あと"+strconv.Itoa(left))
	if got := g.roster.Party[0]; got.Level != 5 || got.Exp != 20 {
		t.Errorf("Lv%d with %d exp, want Lv5 with 20", got.Level, got.Exp)
	}

	g = newBattle(t, weakWild(2), almost(&battle.Hidaneko, 5))
	assertContains(t, win(t, g), "経験値を20得た", "レベル6に上がった", "最大HP84→90", "攻撃24→26", "防御19→21", "素早さ23→25")
	if got := g.roster.Party[0]; got.Level != 6 || got.Exp != 19 || got.Stats != battle.NewMonster(&battle.Hidaneko, 6).Stats {
		t.Errorf("kept %+v, want Lv6", got)
	}
	assertBackAt(t, g, meadow)
}

func TestFleeingAndLosingGiveNoExp(t *testing.T) {
	g := newBattle(t, weakWild(2), almost(&battle.Hidaneko, 5))
	choose(t, g, commandFlee)
	if got := read(t, g); strings.Contains(got, "経験値") || g.roster.Party[0].Level != 5 {
		t.Errorf("fleeing: messages %q, Lv%d", got, g.roster.Party[0].Level)
	}
	g = newBattle(t, battle.NewMonster(&battle.Soyosuzume, 50), with(almost(&battle.Hidaneko, 5), 1))
	var got string
	for g.scene == battleScene {
		got = win(t, g)
	}
	if strings.Contains(got, "経験値") || g.roster.Party[0].Level != 5 {
		t.Errorf("losing: messages %q, Lv%d", got, g.roster.Party[0].Level)
	}
}

func TestCatchingGivesExpButNotToTheCaughtMonster(t *testing.T) {
	g := newBattle(t, weakWild(3), battle.NewMonster(&battle.Tsutamaru, 30))
	g.fight.battle.Bag[battle.CatchBell] = battle.MaxItems
	var got string
	for g.scene == battleScene {
		choose(t, g, commandCatch)
		got = read(t, g)
	}
	assertContains(t, got, "手持ちに加わった", "ツタマルは\n経験値を30得た")
	if party := g.roster.Party; len(party) != 2 || party[0].Exp != 30 || party[1].Exp != 0 || party[1].Level != 3 {
		t.Errorf("party = %+v", party)
	}
}

func TestMoveIsLearnedWithoutAskingWhileThereIsRoom(t *testing.T) {
	want := battle.Hidaneko.Learnset[0]
	g := newBattle(t, weakWild(2), almost(&battle.Hidaneko, want.Level-1))
	assertContains(t, win(t, g), want.Move.Name+"を覚えた")
	if moves := g.roster.Party[0].Moves; len(moves) != 4 || moves[3] != want.Move {
		t.Fatalf("moves = %+v", moves)
	}
	assertBackAt(t, g, meadow)

	startBattle(t, g, weakWild(2))
	choose(t, g, commandFight)
	choose(t, g, 3)
	assertContains(t, read(t, g), "ヒダネコの"+want.Move.Name)
}

func TestFifthMoveReplacesTheChosenOneOrIsSkipped(t *testing.T) {
	for selected := 0; selected <= battle.MaxMoves; selected++ {
		m := knowsFour(t, &battle.Hidaneko, 1)
		move := battle.Hidaneko.Learnset[1].Move
		g := newBattle(t, weakWild(2), m)
		win(t, g)
		if g.scene != battleScene || g.fight.choice != chooseForget {
			t.Fatal("did not ask which move to forget")
		}
		choose(t, g, selected)
		want := append([]battle.Move(nil), m.Moves...)
		message := move.Name + "を覚えなかった"
		if selected < battle.MaxMoves {
			message = m.Moves[selected].Name + "を忘れて、" + move.Name + "を覚えた"
			want[selected] = move
		}
		assertContains(t, strings.ReplaceAll(read(t, g), "\n", ""), message)
		if got := g.roster.Party[0].Moves; !reflect.DeepEqual(got, want) {
			t.Errorf("choice %d: moves = %+v, want %+v", selected, got, want)
		}
		assertBackAt(t, g, meadow)
	}
}

func TestMashingAOrBNeverForgetsAMove(t *testing.T) {
	m := knowsFour(t, &battle.Hidaneko, 1)
	g := newBattle(t, weakWild(2), m)
	win(t, g)
	play(t, g, pressDown, release, pressB, release)
	if g.fight.choice != chooseForget || g.scene != battleScene {
		t.Fatal("B closed the choice")
	}
	play(t, g, pressA, release)
	read(t, g)
	if got := g.roster.Party[0].Moves; !reflect.DeepEqual(got, m.Moves) {
		t.Errorf("moves = %+v, want %+v", got, m.Moves)
	}
}

func TestLastAttackIsKeptAndTheChoiceStaysOpen(t *testing.T) {
	m := knowsFour(t, &battle.Hidaneko, 1)
	support := m.Moves[2]
	m.Moves = []battle.Move{m.Moves[0], support, support, support}
	g := newBattle(t, weakWild(2), m)
	win(t, g)
	choose(t, g, 0)
	assertContains(t, read(t, g), "忘れられない")
	if g.scene != battleScene || g.fight.choice != chooseForget {
		t.Fatal("the choice was closed")
	}
	choose(t, g, 1)
	read(t, g)
	if got := g.roster.Party[0].Moves; got[0] != m.Moves[0] || got[1] != battle.Hidaneko.Learnset[1].Move {
		t.Errorf("moves = %+v", got)
	}
}

func TestSeveralMovesAndMembersLearnInTurn(t *testing.T) {
	first := almost(&battle.Hidaneko, 6)
	first.Stats.Speed = 999 // 高いレベルの相手より先に倒す
	second := knowsFour(t, &battle.Tsutamaru, 1)
	g := newBattle(t, with(battle.NewMonster(&battle.Hidaneko, 50), 1), first, second)
	g.fight.battle.Parties[battle.Player].Members[1].Fought = true

	// 1匹目は、1回の戦闘で2つの技のレベルに届く。1つ目はそのまま覚え、2つ目から選ぶ。
	skills, vines := battle.Hidaneko.Learnset, battle.Tsutamaru.Learnset
	assertContains(t, win(t, g), "ヒダネコはレベル11に", "ツタマルはレベル", skills[0].Move.Name+"を覚えた", skills[1].Move.Name)
	choose(t, g, 2)
	assertContains(t, read(t, g), skills[1].Move.Name+"を覚えた", vines[1].Move.Name)
	choose(t, g, 2)
	assertContains(t, read(t, g), vines[1].Move.Name+"を覚えた")
	if got := g.roster.Party; got[0].Moves[2] != skills[1].Move || got[1].Moves[2] != vines[1].Move {
		t.Errorf("party = %+v", got)
	}
	assertBackAt(t, g, meadow)
}

// 合成で生まれた個体は、覚えるレベルより先に、親から受け継いだ技を持っていることがある。
func TestInheritedMoveIsNotLearnedAgain(t *testing.T) {
	lesson := battle.Hidaneko.Learnset[2]
	parent, ok := battle.NewMonster(&battle.Hidaneko, lesson.Level).Learn(lesson.Move)
	if !ok {
		t.Fatal("could not learn")
	}
	other := battle.NewMonster(&battle.Soyosuzume, 5)
	full := fusion.Child(parent, other, lesson.Move, other.Moves[0])
	roomy := fusion.Child(parent, parent, lesson.Move, parent.Moves[0])
	roomy.Moves = roomy.Moves[:battle.MaxMoves-1]
	for name, child := range map[string]battle.Monster{"four moves": full, "room for a move": roomy} {
		if child.Species != &battle.Hidaneko || child.Level > lesson.Level {
			t.Fatalf("%s: child = %+v", name, child)
		}
		grown := almost(child.Species, lesson.Level-1)
		grown.Moves = child.Moves
		g := newBattle(t, weakWild(2), grown)
		if got := win(t, g); !strings.Contains(got, "に上がった") || strings.Contains(got, lesson.Move.Name+"を覚え") {
			t.Errorf("%s: messages = %q", name, got)
		}
		if got := g.roster.Party[0]; got.Level != lesson.Level || !reflect.DeepEqual(got.Moves, child.Moves) {
			t.Errorf("%s: Lv%d with %+v, want Lv%d with %+v", name, got.Level, got.Moves, lesson.Level, child.Moves)
		}
		assertBackAt(t, g, meadow)
	}
}

func TestMaxLevelBattleEndsNormally(t *testing.T) {
	m := battle.NewMonster(&battle.Hidaneko, battle.MaxLevel)
	g := newBattle(t, weakWild(50), m)
	assertContains(t, win(t, g), "これ以上レベルが上がらない")
	if got := g.roster.Party[0]; !reflect.DeepEqual(got, m) {
		t.Errorf("became %+v, want %+v", got, m)
	}
	assertBackAt(t, g, meadow)
}

// 名前と数値が最大の長さでも、1つの文章は1ページに収まる。
func TestLongestGrowthTextsFit(t *testing.T) {
	for _, s := range allSpecies {
		top := battle.NewMonster(s, battle.MaxLevel)
		before := battle.NewMonster(s, battle.MaxLevel-1)
		f := newFight(battle.NewBattle([]battle.Monster{top}, []battle.Monster{top}))
		texts := []string{expText(before, before, 9999), expText(top, top, 9999), levelUpText(before, top)}
		for _, message := range texts {
			if pages := messageBox.Pages(&font.Font, message); len(pages) != 1 {
				t.Errorf("%q takes %d pages", message, len(pages))
			}
		}
		moves := append(s.MovesLearned(0, battle.MaxLevel), s.Moves...)
		for _, move := range moves {
			for selected := 0; selected <= battle.MaxMoves; selected++ {
				four := top
				four.Moves = moves[:battle.MaxMoves]
				f.setMember(0, four)
				f.pages, f.lessons = nil, []lesson{{move: move}}
				f.study()
				if len(f.pages) != 1 {
					t.Errorf("%s: asking takes %d pages", move.Name, len(f.pages))
				}
				f.pages = nil
				f.forget(selected)
				if len(f.pages) != 1 {
					t.Errorf("%s: choice %d takes %d pages", move.Name, selected, len(f.pages))
				}
			}
		}
	}
}
