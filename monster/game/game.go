// Package game は、画面の進行を「入力を受けて状態を進める」Update と
// 「作業用バッファに描く」Draw に分けて持つ。ハードウェアには触れない。
package game

import "github.com/ryomak/gameboys/common/canvas"

// Input は1フレーム分の入力。true は押している間を表す。
type Input struct {
	Up, Down, Left, Right bool
	Confirm               bool // 決定。押した瞬間だけ true
}

// Game は画面の状態。
type Game struct {
	title bool // タイトル画面を出している
	x, y  int  // モンスターの左上
}

// New は、タイトル画面を出し、モンスターを画面の中央に置いた状態を返す。
func New() *Game {
	return &Game{
		title: true,
		x:     (canvas.Width - monster.Width) / 2,
		y:     (canvas.Height - monster.Height) / 2,
	}
}

// Update は状態を1フレーム進め、描き直しが要るかを返す。
func (g *Game) Update(in Input) bool {
	if g.title {
		g.title = !in.Confirm
		return in.Confirm
	}
	x := move(g.x, in.Left, in.Right, monster.Width, canvas.Width)
	y := move(g.y, in.Up, in.Down, monster.Height, canvas.Height)
	changed := x != g.x || y != g.y
	g.x, g.y = x, y
	return changed
}

// move は1画素動かす。絵の半分が画面の外に出たところで止める。
func move(pos int, back, forward bool, size, limit int) int {
	if back {
		pos--
	}
	if forward {
		pos++
	}
	return min(max(pos, -size/2), limit-size/2)
}

const (
	horizonY  = 48
	tileSize  = 16
	tuftWidth = 3
)

// Draw は画面全体を描く。
func (g *Game) Draw(c *canvas.Canvas) {
	if g.title {
		drawTitle(c)
		return
	}
	c.FillRect(0, 0, canvas.Width, horizonY, colorSky)
	c.FillRect(0, horizonY, canvas.Width, canvas.Height-horizonY, colorGrass)
	for y := horizonY + tileSize/2; y < canvas.Height; y += tileSize {
		for x := tileSize / 2; x < canvas.Width; x += tileSize {
			c.FillRect(x, y, tuftWidth, 1, colorTuft)
		}
	}
	c.DrawImage(&monster, g.x, g.y)
}
