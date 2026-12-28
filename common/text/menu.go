package text

import "github.com/ryomak/gameboys/common/canvas"

// Menu は、並んだ項目から1つを選ぶ選択メニュー。
type Menu struct {
	Items    []string
	Selected int // 選んでいる項目の番号
	Columns  int // 横に並べる数。左上から行ごとに並べる。0 なら縦1列
}

// MenuInput は1フレーム分の入力。どれも、押した瞬間だけ true にする。
type MenuInput struct {
	Up, Down, Left, Right bool
	Confirm, Cancel       bool
}

// MenuResult は、入力を受けたあとのメニューの状態。
type MenuResult uint8

const (
	MenuOpen      MenuResult = iota // まだ選んでいる
	MenuConfirmed                   // Selected の項目に決めた
	MenuCanceled                    // 選ぶのをやめた
)

// Update は、入力を受けたあとのメニューと、その結果を返す。端の項目の次は、反対の端に移る。
func (m Menu) Update(in MenuInput) (Menu, MenuResult) {
	switch {
	case in.Confirm:
		return m, MenuConfirmed
	case in.Cancel:
		return m, MenuCanceled
	case in.Up != in.Down:
		m.Selected = m.vertical(in.Down)
	case in.Left != in.Right:
		m.Selected = m.horizontal(in.Right)
	}
	return m, MenuOpen
}

// vertical は、同じ列の隣の項目を返す。
func (m Menu) vertical(forward bool) int {
	column := m.Selected % m.columns()
	rows := (len(m.Items) - column + m.columns() - 1) / m.columns()
	return next(m.Selected/m.columns(), rows, forward)*m.columns() + column
}

// horizontal は、同じ行の隣の項目を返す。
func (m Menu) horizontal(forward bool) int {
	column := m.Selected % m.columns()
	start := m.Selected - column
	return start + next(column, min(m.columns(), len(m.Items)-start), forward)
}

func (m Menu) columns() int {
	return max(m.Columns, 1)
}

func next(i, count int, forward bool) int {
	if forward {
		return (i + 1) % count
	}
	return (i + count - 1) % count
}

const (
	markHeight = 9
	markIndent = 10
)

// Draw は b の枠に項目を描き、選んでいる項目の左に印を付ける。
func (m Menu) Draw(c *canvas.Canvas, f *Font, b Box) {
	b.Draw(c, f, nil)
	columnWidth := (b.Width - 2*boxPaddingX) / m.columns()
	position := func(i int) (x, y int) {
		return b.X + boxPaddingX + i%m.columns()*columnWidth, b.Y + boxPaddingY + i/m.columns()*LineHeight
	}
	for i, item := range m.Items {
		x, y := position(i)
		f.Draw(c, item, x+markIndent, y, b.Ink)
	}
	// 印を文字にすると、ゲームごとのフォントに収録されず、欠けることがある。
	x, top := position(m.Selected)
	top += (GlyphHeight - markHeight) / 2
	for row := 0; row < markHeight; row++ {
		c.FillRect(x, top+row, min(row, markHeight-1-row)+1, 1, b.Ink)
	}
}
