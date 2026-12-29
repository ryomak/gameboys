// Package game は、画面の進行を「入力を受けて状態を進める」Update と
// 「作業用バッファに描く」Draw に分けて持つ。ハードウェアには触れない。
package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/fusion"
	"github.com/ryomak/gameboys/monster/roster"
)

// Input は1フレーム分の入力。
type Input struct {
	Up, Down, Left, Right bool // 押している間 true
	Confirm, Cancel       bool // 押した瞬間だけ true
	Menu                  bool // START を押した瞬間だけ true。START は Confirm も true にする
}

type scene uint8

const (
	titleScene    scene = iota
	keptSaveScene       // 「はじめから」を選んでも、前のセーブがまだ残ることを知らせている
	partnerScene        // 相棒を選んでいる
	confirmScene        // 選んだ相棒でよいかを確かめている
	walkScene           // マップを歩いている
	battleScene         // 野生のモンスターか、ライバル、王者と戦っている
	sheetScene          // マップの上に、メニューか文章を出している
	endingScene         // 王者に勝ったあとの、エンディングを出している
)

// Game は画面の状態。
type Game struct {
	scene scene
	prev  Input // 前のフレームの入力
	art   *fieldArt
	looks []look

	pictures [2]picture // side で引く

	backup  Backup
	saveErr error // セーブを最後に読んだときの save.Decode のエラー。hasSave で調べる

	titles      text.Menu
	titleFrames uint32 // タイトルを出していたフレーム数。乱数の種にする
	rng         *math.Source

	partners text.Menu
	yesNo    text.Menu
	roster   roster.Roster
	bag      battle.Bag
	money    int
	record   fusion.Record // 見つけた種類と、試した合成

	walker   field.Walker
	heading  field.Direction // 最後に押した向き
	walkLeft int             // いまのマスに着くまでの残りの画素数
	asked    Input           // 歩いている途中に押された Menu と Confirm。マスに着いてから応える

	fight      *fight  // 最後に始めた戦闘
	challenger rivalID // 文章を読み終えたら戦うライバルか王者。いなければ noRival
	defeated   [rivalCount]bool

	sheets  []sheet    // 開いているメニュー。最後のものを操作する
	notices [][]string // sheets より先に読む文章。1つが1ページ

	partTwo    bool
	metMentors uint8
	endingPage int // エンディングの、いま出しているページ
}

// New は、b のセーブを読み、タイトル画面を出した状態を返す。
func New(b Backup) *Game {
	g := &Game{art: newFieldArt(), looks: newLooks(), backup: b}
	g.openTitle()
	return g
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
		changed = g.updateTitle(menu)
	case keptSaveScene:
		changed = g.updateKeptSave(menu)
	case partnerScene:
		changed = g.updatePartner(menu)
	case confirmScene:
		changed = g.updateConfirm(menu)
	case walkScene:
		changed = g.updateWalk(in)
	case battleScene:
		changed = g.updateBattle(menu)
	case sheetScene:
		changed = g.updateSheets(menu)
	case endingScene:
		changed = g.updateEnding(in)
	}
	g.prev = in
	return changed
}

// Draw は画面全体を描く。
func (g *Game) Draw(c *canvas.Canvas) {
	switch g.scene {
	case titleScene, keptSaveScene:
		g.drawTitle(c)
	case partnerScene, confirmScene:
		g.drawPartner(c)
	case walkScene:
		g.drawField(c)
	case battleScene:
		g.drawBattle(c)
	case sheetScene:
		g.drawSheets(c)
	case endingScene:
		g.drawEnding(c)
	}
}
