package game

import (
	"image"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
)

func render(g *Game) [canvas.Width * canvas.Height]uint8 {
	c := canvas.New()
	c.Clear(0xEE) // 前の画面が残っていても、描いた結果に影響しないことも確かめる
	g.Draw(c)
	return c.Pix
}

// newField は、タイトルで決定を押して始めた状態を返す。
func newField() *Game {
	g := New()
	g.Update(Input{Confirm: true})
	return g
}

func TestTitleWaitsForConfirmThenStartsField(t *testing.T) {
	g := New()
	title := render(g)
	if g.Update(Input{Up: true, Left: true}) || render(g) != title {
		t.Fatal("title screen changed without confirm")
	}
	if !g.Update(Input{Confirm: true}) {
		t.Fatal("Update() = false, want true when the game starts")
	}
	if render(g) == title {
		t.Fatal("title screen is still shown after confirm")
	}
}

// visibleMonster は、モンスターのいない画面と違う画素を囲む範囲を返す。
func visibleMonster(g *Game) image.Rectangle {
	field := render(&Game{x: -monster.Width})
	var visible image.Rectangle
	for i, color := range render(g) {
		if color != field[i] {
			x, y := i%canvas.Width, i/canvas.Width
			visible = visible.Union(image.Rect(x, y, x+1, y+1))
		}
	}
	return visible
}

func TestHeldDirectionMovesMonsterOnePixelPerFrame(t *testing.T) {
	for name, tt := range map[string]struct {
		in   Input
		move image.Point
	}{
		"up":        {Input{Up: true}, image.Pt(0, -1)},
		"down":      {Input{Down: true}, image.Pt(0, 1)},
		"left":      {Input{Left: true}, image.Pt(-1, 0)},
		"right":     {Input{Right: true}, image.Pt(1, 0)},
		"up right":  {Input{Up: true, Right: true}, image.Pt(1, -1)},
		"down left": {Input{Down: true, Left: true}, image.Pt(-1, 1)},
	} {
		t.Run(name, func(t *testing.T) {
			g := newField()
			want := visibleMonster(g)
			for frame := 1; frame <= 3; frame++ {
				if !g.Update(tt.in) {
					t.Fatal("Update() = false, want true when the monster moves")
				}
				want = want.Add(tt.move)
				if got := visibleMonster(g); got != want {
					t.Fatalf("frame %d: monster at %v, want %v", frame, got, want)
				}
			}
		})
	}
}

func TestNoRedrawNeededWhenNothingMoves(t *testing.T) {
	for name, in := range map[string]Input{
		"no input": {}, "opposite directions": {Up: true, Down: true, Left: true, Right: true},
	} {
		t.Run(name, func(t *testing.T) {
			g := newField()
			before := render(g)
			if g.Update(in) {
				t.Fatal("Update() = true, want false")
			}
			if render(g) != before {
				t.Fatal("screen changed although Update() reported no change")
			}
		})
	}
}

func TestMonsterStopsHalfOutsideTheScreen(t *testing.T) {
	const half = 8 // 絵は 16x16
	for name, tt := range map[string]struct {
		in   Input
		want image.Rectangle
	}{
		"top left":     {Input{Up: true, Left: true}, image.Rect(0, 0, half, half)},
		"bottom right": {Input{Down: true, Right: true}, image.Rect(canvas.Width-half, canvas.Height-half, canvas.Width, canvas.Height)},
	} {
		t.Run(name, func(t *testing.T) {
			g := newField()
			for i := 0; g.Update(tt.in); i++ {
				if i > canvas.Width+canvas.Height {
					t.Fatal("monster never stops")
				}
			}
			if got := visibleMonster(g); got != tt.want {
				t.Fatalf("visible part = %v, want %v", got, tt.want)
			}
		})
	}
}
