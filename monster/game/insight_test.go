package game

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
)

func observeMove(t *testing.T, m battle.Monster, move battle.Move, seed uint32) *Game {
	t.Helper()
	wild := weakWild(2)
	wild.Moves = []battle.Move{move}
	g := newBattle(t, wild, m)
	g.rng = math.NewSource(seed)
	play(t, g, Input{Left: true}, release, Input{Up: true}, release, pressA, release)
	return g
}

func TestObserveMessages(t *testing.T) {
	m := battle.NewMonster(&battle.Hidaneko, 5)
	for _, tc := range []struct {
		move   battle.Move
		seed   uint32
		result string
	}{
		{battle.Tsuchikoron.Moves[0], 1, "みやぶった"},
		{battle.Tsuchikoron.Moves[0], 20, "みやぶるのに失敗"},
		{battle.Hidaneko.Learnset[2].Move, 1, "覚えられない"},
		{m.Moves[0], 1, "もう覚えている"},
	} {
		g := observeMove(t, m, tc.move, tc.seed)
		got := read(t, g)
		_, after, ok := strings.Cut(got, "ツチコロンの"+tc.move.Name+"！")
		if !ok || !strings.Contains(after, tc.result) {
			t.Errorf("got %q, want enemy move then %q", got, tc.result)
		}
	}
}

func TestInsightAfterFleeing(t *testing.T) {
	move := battle.Tsuchikoron.Moves[0]
	g := observeMove(t, battle.NewMonster(&battle.Hidaneko, 5), move, 1)
	read(t, g)
	choose(t, g, commandFlee)
	assertContains(t, read(t, g), move.Name+"を覚えた")
	m := g.roster.Party[0]
	if len(m.Moves) != 4 || m.Moves[3] != move {
		t.Fatalf("expected %s as fourth move after fleeing, got %v", move.Name, m.Moves)
	}
	play(t, g, pressStart, release)
	pick(t, g, 0)
	pick(t, g, 0)
	pick(t, g, 0)
	assertStatusMoves(t, g, m.Moves)
	play(t, g, pressB, release, pressB, release, pressB, release, pressB, release)
	startBattle(t, g, weakWild(2))
	choose(t, g, commandFight)
	choose(t, g, 3)
	assertContains(t, read(t, g), "ヒダネコの"+move.Name)
}

func assertStatusMoves(t *testing.T, g *Game, moves []battle.Move) {
	t.Helper()
	got := render(g)
	names := make([]string, len(moves))
	for i, move := range moves {
		names[i] = move.Name
	}
	want := canvas.New()
	want.Clear(colorWindow)
	font.Font.Draw(want, strings.Join(names, "\n"), 0, 0, colorText)
	matches := func(top int) bool {
		for i, name := range names {
			width := font.Font.Width(name)
			for row := 0; row < text.GlyphHeight; row++ {
				offset := (i*text.LineHeight + row) * canvas.Width
				start := top*canvas.Width + pictureX + offset
				if !bytes.Equal(got[start:start+width], want.Pix[offset:offset+width]) {
					return false
				}
			}
		}
		return true
	}
	height := (len(names)-1)*text.LineHeight + text.GlyphHeight
	for top := pictureY + pictureSize; top+height <= statusBox.Y+statusBox.Height; top++ {
		if matches(top) {
			return
		}
	}
	t.Fatalf("status screen: expected moves %v", names)
}

func TestInsightAfterDefeat(t *testing.T) {
	move := battle.Tsuchikoron.Moves[0]
	g := observeMove(t, battle.NewMonster(&battle.Hidaneko, 5), move, 1)
	got := read(t, g)
	for i := 0; i < 100 && g.scene == battleScene; i++ {
		choose(t, g, commandObserve)
		got = read(t, g)
	}
	_, after, ok := strings.Cut(got, move.Name+"を覚えた")
	if !ok || !strings.Contains(after, "町に戻って") || !g.roster.Party[0].Knows(move) {
		t.Fatalf("defeat: %q", got)
	}
	assertBackAt(t, g, field.Start().Position)
}

func TestInsightAndLevelUpOfferSameMoveOnce(t *testing.T) {
	move := battle.Hidaneko.Learnset[1].Move
	g := observeMove(t, knowsFour(t, &battle.Hidaneko, 1), move, 1)
	assertContains(t, read(t, g), "みやぶった")
	win(t, g)
	choose(t, g, battle.MaxMoves)
	assertContains(t, read(t, g), "覚えなかった")
	assertBackAt(t, g, meadow)
}

func TestInsightAfterCatchProtectsLastAttack(t *testing.T) {
	m := battle.NewMonster(&battle.Hidaneko, 5)
	m.Moves = []battle.Move{m.Moves[0], m.Moves[2], battle.Hidaneko.Learnset[1].Move, battle.Tsuchikoron.Moves[2]}
	move := battle.Tsuchikoron.Learnset[1].Move
	g := observeMove(t, m, move, 1)
	assertContains(t, read(t, g), "みやぶった")
	choose(t, g, commandObserve)
	assertContains(t, read(t, g), "もうみやぶっている")
	g.fight.battle.Bag[battle.CatchBell] = battle.MaxItems
	for i := 0; i < battle.MaxItems && g.fight.choice == chooseCommand; i++ {
		choose(t, g, commandCatch)
		read(t, g)
	}
	if g.fight.choice != chooseForget {
		t.Fatal("missing move choice after capture")
	}
	choose(t, g, 0)
	assertContains(t, read(t, g), "攻撃の技がなくなってしまう", "忘れられない")
	choose(t, g, 1)
	read(t, g)
	if len(g.roster.Party) != 2 || g.roster.Party[0].Moves[1] != move {
		t.Fatal("replacement lost after capture")
	}
}
