package game

import (
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
)

func render(g *Game) [canvas.Width * canvas.Height]uint8 {
	c := canvas.New()
	c.Clear(0xEE) // 前の画面が残っていても、描いた結果に影響しないことも確かめる
	g.Draw(c)
	return c.Pix
}

var (
	pressA    = Input{Confirm: true}
	pressB    = Input{Cancel: true}
	pressDown = Input{Down: true}
	release   = Input{}
)

// play は入力を順に渡す。描き直しが要らないと返したのに画面が変わったら失敗にする。
func play(t *testing.T, g *Game, inputs ...Input) {
	t.Helper()
	before := render(g)
	for i, in := range inputs {
		changed := g.Update(in)
		after := render(g)
		if !changed && after != before {
			t.Fatalf("input %d %+v: screen changed although Update() = false", i, in)
		}
		before = after
	}
}

// newWalk は、相棒を選び終えて町に立った状態を返す。
func newWalk(t *testing.T) *Game {
	t.Helper()
	g := New(&memory{})
	play(t, g, pressA, pressA, pressA)
	hear(t, g)
	return g
}

// hold は、in を押したまま、主人公が1マス歩き終えるか、動けないと分かるまで進める。
func hold(t *testing.T, g *Game, in Input) {
	t.Helper()
	play(t, g, in)
	for g.walkLeft > 0 {
		play(t, g, in)
	}
}

func TestTitleWaitsForConfirm(t *testing.T) {
	g := New(&memory{})
	title := render(g)
	play(t, g, Input{Up: true, Left: true}, pressB)
	if render(g) != title {
		t.Fatal("title screen changed without confirm")
	}
	play(t, g, pressA)
	if render(g) == title {
		t.Fatal("title screen is still shown after confirm")
	}
}

func TestOnlyTheChosenPartnerJoinsAndTheGameStartsInTown(t *testing.T) {
	for i, want := range battle.Starters {
		g := New(&memory{})
		play(t, g, pressA)
		for n := 0; n < i; n++ {
			play(t, g, pressDown, release)
		}
		play(t, g, pressA)
		if len(g.roster.Party) != 0 {
			t.Fatal("the partner joined before the choice was confirmed")
		}
		play(t, g, pressA)
		if party := g.roster.Party; len(party) != 1 || party[0].Species != want || len(g.roster.Storage) != 0 {
			t.Errorf("choice %d: roster = %+v, want only %s", i, g.roster, want.Name)
		}
		if g.walker.Map != field.Town {
			t.Errorf("choice %d: started on map %d, want the town", i, g.walker.Map)
		}
	}
}

func TestPartnerChoiceCanBeTakenBack(t *testing.T) {
	g := New(&memory{})
	title := render(g)
	play(t, g, pressA, pressDown)
	choosing := render(g)
	for name, back := range map[string][]Input{
		"cancel": {pressA, pressB}, "choose no": {pressA, pressDown, release, pressA},
	} {
		play(t, g, release)
		play(t, g, back...)
		if render(g) != choosing || len(g.roster.Party) != 0 {
			t.Fatalf("%s: did not return to the same choice", name)
		}
	}
	play(t, g, pressB)
	if render(g) != title {
		t.Fatal("cancel on the list did not return to the title")
	}
}

func TestHeldDirectionMovesTheMenuOnlyOnce(t *testing.T) {
	g := New(&memory{})
	play(t, g, pressA, pressDown)
	once := render(g)
	for i := 0; i < 100; i++ {
		play(t, g, pressDown)
	}
	if render(g) != once {
		t.Fatal("menu kept moving while the key was held")
	}
}

func TestTapWalksExactlyOneCell(t *testing.T) {
	g := newWalk(t)
	from := g.walker.Position
	play(t, g, Input{Right: true})
	for i := 0; i < 100; i++ {
		play(t, g, release)
	}
	from.X++
	if g.walker.Position != from {
		t.Fatalf("at %+v, want %+v", g.walker.Position, from)
	}
}

func TestBlockedStepNeedsNoRedraw(t *testing.T) {
	g := newWalk(t)
	g.walker.X, g.walker.Y = 1, 1
	hold(t, g, Input{Up: true})
	if g.Update(Input{Up: true}) {
		t.Fatal("Update() = true while pushing against a tree")
	}
	if g.walker.X != 1 || g.walker.Y != 1 {
		t.Fatalf("walked into a tree: %+v", g.walker.Position)
	}
}

func TestNewestOfTwoHeldDirectionsWins(t *testing.T) {
	g := newWalk(t)
	from := g.walker.Position
	hold(t, g, Input{Right: true})
	hold(t, g, Input{Right: true, Down: true})
	hold(t, g, Input{Right: true, Down: true})
	hold(t, g, Input{Right: true})
	from.X += 2
	from.Y += 2
	if g.walker.Position != from {
		t.Fatalf("at %+v, want %+v", g.walker.Position, from)
	}
}

func TestScreenStopsAtTheEdgesOfTheMap(t *testing.T) {
	const size = canvas.TileSize
	g := newWalk(t)
	for _, id := range []field.MapID{field.Town, field.Grassland, field.Forest, field.Cave, field.Hall, field.Tower} {
		m := id.Get()
		width, height := m.Size()
		right, bottom := width*size-canvas.Width, height*size-canvas.Height
		for name, tt := range map[string]struct{ x, y, cameraX, cameraY int }{
			"top left":     {1, 1, 0, 0},
			"top right":    {width - 2, 1, right, 0},
			"bottom left":  {1, height - 2, 0, bottom},
			"bottom right": {width - 2, height - 2, right, bottom},
		} {
			g.walker.Position = field.Position{Map: id, X: tt.x, Y: tt.y}
			want := canvas.New()
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					want.DrawTile(g.art.maps[id].at(x, y), x*size-tt.cameraX, y*size-tt.cameraY)
				}
			}
			// 主人公は木の葉に隠れることがあるので、主人公のマスでは、地面か主人公のどちらかが見えればよい。
			withHero := *want
			withHero.DrawImage(&g.art.hero[g.walker.Facing], tt.x*size-tt.cameraX, (tt.y-1)*size-tt.cameraY)
			ground, heroSeen := true, false
			for i, color := range render(g) {
				hero := color == withHero.Pix[i] && color != want.Pix[i]
				heroSeen = heroSeen || hero
				ground = ground && (hero || color == want.Pix[i])
			}
			if !ground || !heroSeen {
				t.Errorf("map %d %s: the screen does not stop at the edge of the map", id, name)
			}
		}
	}
}

// meet は、frames フレーム待って始め、草むらを往復して、出会った個体を順に返す。
func meet(t *testing.T, frames, count int) (met []battle.Monster) {
	t.Helper()
	g := New(&memory{})
	for i := 0; i < frames; i++ {
		g.Update(release)
	}
	play(t, g, pressA, pressA, pressA)
	hear(t, g)
	g.walker.Position = field.Position{Map: field.Grassland, X: 8, Y: 3}
	for in := (Input{Right: true}); len(met) < count; in.Left, in.Right = in.Right, in.Left {
		g.Update(in)
		for g.walkLeft > 0 {
			g.Update(in)
		}
		if g.scene != battleScene {
			continue
		}
		at := g.walker.Position
		if g.Update(Input{Right: true, Left: true}); g.walker.Position != at {
			t.Fatal("walked on before the battle was over")
		}
		met = append(met, g.fight.battle.Parties[battle.Enemy].Current().Monster)
		read(t, g)
		choose(t, g, commandFlee)
		read(t, g)
	}
	return met
}

func TestEncountersDependOnTimeSpentOnTheTitle(t *testing.T) {
	const count = 20
	a, again, b := meet(t, 100, count), meet(t, 100, count), meet(t, 101, count)
	differs := false
	for i := range a {
		if a[i].Species != again[i].Species || a[i].Level != again[i].Level {
			t.Fatal("the same time on the title gave different encounters")
		}
		differs = differs || a[i].Species != b[i].Species || a[i].Level != b[i].Level
	}
	if !differs {
		t.Error("a different time on the title gave the same encounters")
	}
}

func TestJourneyBeforeWalking(t *testing.T) {
	g := New(&memory{})
	play(t, g, pressA, pressA, pressA)
	play(t, g, pressDown, pressB)
	if len(g.notices) != 2 {
		t.Fatalf("intro takes %d pages, want 2", len(g.notices))
	}
	story := hear(t, g)
	assertContains(t, story, "鳴らない鈴", "ヨミをさがす旅")
	if g.scene != walkScene || g.walker != field.Start() {
		t.Fatal("expected to start walking in town after the introduction")
	}
}
