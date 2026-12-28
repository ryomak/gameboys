package text

import (
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
)

func TestMenuMovesOneItemPerPressAndWrapsAround(t *testing.T) {
	m := Menu{Items: []string{"a", "b", "c"}}
	for i, step := range []struct {
		in   MenuInput
		want int
	}{
		{MenuInput{Down: true}, 1},
		{MenuInput{}, 1},
		{MenuInput{Down: true}, 2},
		{MenuInput{Down: true}, 0},
		{MenuInput{Up: true}, 2},
		{MenuInput{Up: true}, 1},
	} {
		next, result := m.Update(step.in)
		if next.Selected != step.want || result != MenuOpen {
			t.Fatalf("step %d: selected %d, result %d, want %d and open", i, next.Selected, result, step.want)
		}
		m = next
	}
}

func TestMenuReportsConfirmAndCancelWithoutMoving(t *testing.T) {
	m := Menu{Items: []string{"a", "b"}, Selected: 1}
	for in, want := range map[MenuInput]MenuResult{
		{Confirm: true}:           MenuConfirmed,
		{Confirm: true, Up: true}: MenuConfirmed,
		{Cancel: true}:            MenuCanceled,
		{Cancel: true, Up: true}:  MenuCanceled,
	} {
		if next, result := m.Update(in); result != want || next.Selected != 1 {
			t.Errorf("Update(%+v) = selected %d, result %d, want 1, %d", in, next.Selected, result, want)
		}
	}
}

func TestMenuDrawShowsWhichItemIsSelected(t *testing.T) {
	box := Box{X: 10, Y: 20, Width: 60, Height: 40, Border: 1, Fill: 2, Ink: ink}
	top := func(selected int) int {
		with, without := canvas.New(), canvas.New()
		// 文字のない項目なら、枠の中に描かれるのは印だけになる。
		Menu{Items: []string{"", ""}, Selected: selected}.Draw(with, &Font{}, box)
		box.Draw(without, &Font{}, nil)
		if with.Pix == without.Pix {
			t.Fatal("no mark is drawn")
		}
		return inked(with)[0].Y
	}
	if first, second := top(0), top(1); second-first != LineHeight {
		t.Errorf("mark moved from y=%d to y=%d, want one line", first, second)
	}
}
