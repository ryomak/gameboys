package game

import (
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
)

func render(g *Game) [canvas.Width * canvas.Height]uint8 {
	c := canvas.New()
	c.Clear(0xEE) // 前の画面が残っていても、描いた結果に影響しないことも確かめる
	g.Draw(c)
	return c.Pix
}

func TestHeldDirectionMovesMonsterOnScreen(t *testing.T) {
	for name, in := range map[string]Input{
		"up": {Up: true}, "down": {Down: true}, "left": {Left: true}, "right": {Right: true},
	} {
		t.Run(name, func(t *testing.T) {
			g := New()
			before := render(g)
			if !g.Update(in) {
				t.Fatal("Update() = false, want true when the monster moves")
			}
			if render(g) == before {
				t.Fatal("screen did not change")
			}
		})
	}
}

func TestNoRedrawNeededWhenNothingMoves(t *testing.T) {
	for name, in := range map[string]Input{
		"no input": {}, "opposite directions": {Up: true, Down: true, Left: true, Right: true},
	} {
		t.Run(name, func(t *testing.T) {
			g := New()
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
	for name, in := range map[string]Input{
		"top left": {Up: true, Left: true}, "bottom right": {Down: true, Right: true},
	} {
		t.Run(name, func(t *testing.T) {
			g := New()
			empty := *g
			empty.x = -monster.Width
			field := render(&empty)

			for i := 0; g.Update(in); i++ {
				if i > canvas.Width+canvas.Height {
					t.Fatal("monster never stops")
				}
			}
			if render(g) == field {
				t.Fatal("monster left the screen completely")
			}
		})
	}
}
