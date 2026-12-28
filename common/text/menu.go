package text

import "github.com/ryomak/gameboys/common/canvas"

// Menu は、縦に並んだ項目から1つを選ぶ選択メニュー。
type Menu struct {
	Items    []string
	Selected int // 選んでいる項目の番号
}

// MenuInput は1フレーム分の入力。どれも、押した瞬間だけ true にする。
type MenuInput struct {
	Up, Down        bool
	Confirm, Cancel bool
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
	case in.Up && !in.Down:
		m.Selected = (m.Selected + len(m.Items) - 1) % len(m.Items)
	case in.Down && !in.Up:
		m.Selected = (m.Selected + 1) % len(m.Items)
	}
	return m, MenuOpen
}

const (
	markHeight = 9
	markIndent = 10
)

// Draw は b の枠に項目を1行ずつ描き、選んでいる項目の左に印を付ける。
func (m Menu) Draw(c *canvas.Canvas, f *Font, b Box) {
	b.Draw(c, f, nil)
	x, y := b.X+boxPaddingX, b.Y+boxPaddingY
	for i, item := range m.Items {
		f.Draw(c, item, x+markIndent, y+i*LineHeight, b.Ink)
	}
	// 印を文字にすると、ゲームごとのフォントに収録されず、欠けることがある。
	top := y + m.Selected*LineHeight + (GlyphHeight-markHeight)/2
	for row := 0; row < markHeight; row++ {
		c.FillRect(x, top+row, min(row, markHeight-1-row)+1, 1, b.Ink)
	}
}
