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

func TestMenuWithColumnsMovesWithinTheRowOrColumn(t *testing.T) {
	// 0 1
	// 2 3
	// 4
	m := Menu{Items: []string{"a", "b", "c", "d", "e"}, Columns: 2}
	up, down := MenuInput{Up: true}, MenuInput{Down: true}
	left, right := MenuInput{Left: true}, MenuInput{Right: true}
	for i, tt := range []struct {
		from int
		in   MenuInput
		want int
	}{
		{0, right, 1}, {1, right, 0}, {0, left, 1}, {3, left, 2},
		{0, down, 2}, {4, down, 0}, {0, up, 4},
		{3, down, 1}, {1, up, 3},
		{4, right, 4}, {4, left, 4},
	} {
		m.Selected = tt.from
		if got, _ := m.Update(tt.in); got.Selected != tt.want {
			t.Errorf("case %d: %+v from %d moved to %d, want %d", i, tt.in, tt.from, got.Selected, tt.want)
		}
	}
}

func TestSingleColumnMenuIgnoresLeftAndRight(t *testing.T) {
	m := Menu{Items: []string{"a", "b"}}
	for _, in := range []MenuInput{{Left: true}, {Right: true}} {
		if got, _ := m.Update(in); got.Selected != 0 {
			t.Errorf("%+v moved to %d", in, got.Selected)
		}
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

func TestMenuWithRowsShowsThePageOfTheSelectedItem(t *testing.T) {
	box := Box{X: 10, Y: 20, Width: 60, Height: 40, Border: 1, Fill: 2, Ink: ink}
	draw := func(m Menu) [canvas.Width * canvas.Height]uint8 {
		c := canvas.New()
		m.Draw(c, &Font{}, box)
		return c.Pix
	}
	// 収録されていない文字は四角になるので、文字数で項目を見分ける。
	m := Menu{Items: []string{"a", "bb", "ccc", "dddd", ""}, Rows: 2}
	for selected, page := range [][]string{{"a", "bb"}, {"a", "bb"}, {"ccc", "dddd"}, {"ccc", "dddd"}, {""}} {
		m.Selected = selected
		if draw(m) != draw(Menu{Items: page, Selected: selected % 2}) {
			t.Errorf("item %d is not shown as %q", selected, page)
		}
	}
	for _, tt := range []struct {
		from int
		in   MenuInput
		want int
	}{
		{1, MenuInput{Right: true}, 3}, {3, MenuInput{Right: true}, 4}, {4, MenuInput{Right: true}, 0},
		{0, MenuInput{Left: true}, 4}, {1, MenuInput{Down: true}, 2}, {0, MenuInput{Up: true}, 4},
	} {
		m.Selected = tt.from
		if got, _ := m.Update(tt.in); got.Selected != tt.want {
			t.Errorf("%+v from %d moved to %d, want %d", tt.in, tt.from, got.Selected, tt.want)
		}
	}
}
