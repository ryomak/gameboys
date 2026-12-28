// Package game は、画面の進行を「入力を受けて状態を進める」Update と
// 「作業用バッファに描く」Draw に分けて持つ。ハードウェアには触れない。
package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/roster"
)

// Input は1フレーム分の入力。
type Input struct {
	Up, Down, Left, Right bool // 押している間 true
	Confirm, Cancel       bool // 押した瞬間だけ true
}

type scene uint8

const (
	titleScene   scene = iota
	partnerScene       // 相棒を選んでいる
	confirmScene       // 選んだ相棒でよいかを確かめている
	walkScene          // マップを歩いている
	battleScene        // 野生のモンスターと戦っている
)

// Game は画面の状態。
type Game struct {
	scene scene
	prev  Input // 前のフレームの入力
	art   *fieldArt
	looks []look

	titleFrames uint32 // タイトルを出していたフレーム数。乱数の種にする
	rng         *math.Source

	partners text.Menu
	yesNo    text.Menu
	roster   roster.Roster
	bag      battle.Bag

	walker   field.Walker
	heading  field.Direction // 最後に押した向き
	walkLeft int             // いまのマスに着くまでの残りの画素数

	fight *fight // 最後に始めた戦闘
}

// New は、タイトル画面を出した状態を返す。
func New() *Game {
	return &Game{art: newFieldArt(), looks: newLooks()}
}

// Update は状態を1フレーム進め、描き直しが要るかを返す。
func (g *Game) Update(in Input) bool {
	menu := text.MenuInput{
		Up: in.Up && !g.prev.Up, Down: in.Down && !g.prev.Down,
		Left: in.Left && !g.prev.Left, Right: in.Right && !g.prev.Right,
		Confirm: in.Confirm, Cancel: in.Cancel,
	}
	changed := false
	switch g.scene {
	case titleScene:
		changed = g.updateTitle(in)
	case partnerScene:
		changed = g.updatePartner(menu)
	case confirmScene:
		changed = g.updateConfirm(menu)
	case walkScene:
		changed = g.updateWalk(in)
	case battleScene:
		changed = g.updateBattle(menu)
	}
	g.prev = in
	return changed
}

// Draw は画面全体を描く。
func (g *Game) Draw(c *canvas.Canvas) {
	switch g.scene {
	case titleScene:
		drawTitle(c)
	case partnerScene, confirmScene:
		g.drawPartner(c)
	case walkScene:
		g.drawField(c)
	case battleScene:
		g.drawBattle(c)
	}
}
