// Package engine は、物語の状態と規則を、描画と物語の出どころから独立して扱う。
package engine

import (
	"errors"

	"github.com/ryomak/gameboys/story/background"
)

// ErrPending は、場面がまだ届いていないことを表す。
var ErrPending = errors.New("engine: 場面がまだ届いていない")

// Stage は物語の舞台。
type Stage struct {
	Name        string
	Description string
}

// Effect は、選択が状態に与える変化。
// Gain と Lose は物の名前で、空なら何も起きない。
type Effect struct {
	Health int32
	Trust  int32
	Gain   string
	Lose   string
}

// Choice は選択肢。
type Choice struct {
	Text   string
	Effect Effect
}

// Scene は1つの場面。選択肢が1つ以上要る。
type Scene struct {
	Text       string
	Choices    []Choice
	Background background.ID // 一覧にない番号なら、背景なしで表示する
}

// Source は場面を渡す側。物語の途中で別の Source に替えられる。
type Source interface {
	// Scene は s の次に見せる場面を返す。画面を止めないよう、待たずに戻る。
	// まだ用意できていなければ ErrPending を返し、呼び出し側は後でもう一度呼ぶ。
	// それ以外のエラーは、この Source から場面を得られないことを表す。
	Scene(s State) (Scene, error)
}
