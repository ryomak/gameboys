// Package play は、タイトルから結末までの画面の移り変わりを、入力と描画から独立して扱う。
package play

import (
	"errors"
	"strconv"

	"github.com/ryomak/gameboys/common/font"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/story/builtin"
	"github.com/ryomak/gameboys/story/engine"
)

// Input は、前の Update からの入力。キーは押した瞬間だけ true にする。
type Input struct {
	Up, Down, A, B, Start bool

	Frames int // 前の Update からたったフレーム数。待つ画面の動きに使う
}

// Source は、場面に加えて結末も渡す物語の出どころ。
type Source interface {
	engine.Source
	// Ending は、終わった物語の結末を返す。エラーの意味は Scene と同じ。
	Ending(s engine.State) (builtin.Ending, error)
}

// Screen は画面の種類。
type Screen uint8

const (
	ScreenTitle Screen = iota
	ScreenStages
	ScreenWaiting // 場面か結末が届くのを待つ
	ScreenText
	ScreenChoices
	ScreenEnding
)

// waitStepFrames は、待つ画面の絵が1つ進むまでのフレーム数。
const waitStepFrames = 16

// Game は画面の状態。ゼロ値はタイトル画面で、内蔵の物語だけで遊ぶ。
// 値は変わらず、Update が新しい Game を返す。
type Game struct {
	begin func() Source // 新しいプレイの出どころを返す。nil なら内蔵の物語だけで遊ぶ
	story Source        // このプレイの出どころ。nil なら結末まで内蔵の物語で進める

	screen   Screen
	selected int // 舞台か選択肢の選択位置。読み返しの間も保つ

	state engine.State
	scene engine.Scene

	endingName string
	pages      [][]string // 本文か結末
	page       int

	waited int // 待つ画面を出してからのフレーム数
}

// New はタイトル画面を返す。begin は、舞台が決まるたびに、そのプレイの出どころを返す。
// 出どころが使えなくなると、そのプレイは結末まで内蔵の物語で進める。
func New(begin func() Source) Game {
	return Game{begin: begin}
}

// Update は、キーを受け付け、in.Frames の分だけ時間を進めた状態と、描き直しが要るかを返す。
// エラーのときは g をそのまま返す。
func (g Game) Update(in Input) (next Game, changed bool, err error) {
	switch {
	case g.screen == ScreenTitle:
		if in.Start {
			return Game{begin: g.begin, screen: ScreenStages}, true, nil
		}
		return g, false, nil
	case g.screen == ScreenWaiting:
		return g.wait(in.Frames)
	case in.A:
		next, err = g.advance()
		return next, err == nil, err
	case in.B:
		return g.back()
	case in.Up:
		return g.selectItem(g.selected - 1)
	case in.Down:
		return g.selectItem(g.selected + 1)
	default:
		return g, false, nil
	}
}

// advance は A を押したときの次の状態を返す。
func (g Game) advance() (Game, error) {
	switch g.screen {
	case ScreenStages:
		if g.begin != nil {
			g.story = g.begin()
		}
		return g.open(engine.New(builtin.Stages()[g.selected]))
	case ScreenChoices:
		state, err := g.state.Choose(g.scene, g.selected)
		if err != nil {
			return g, err
		}
		return g.open(state)
	}
	if g.page < len(g.pages)-1 {
		g.page++
		return g, nil
	}
	if g.screen == ScreenEnding {
		return Game{begin: g.begin}, nil
	}
	g.screen = ScreenChoices
	return g, nil
}

// back は B を押したときの次の状態を返す。選択肢からは、本文の最後のページに戻る。
func (g Game) back() (Game, bool, error) {
	switch {
	case g.screen == ScreenChoices:
		g.screen = ScreenText
	case g.page > 0:
		g.page--
	default:
		return g, false, nil
	}
	return g, true, nil
}

func (g Game) selectItem(index int) (Game, bool, error) {
	if index < 0 || index >= len(g.menu()) {
		return g, false, nil
	}
	g.selected = index
	return g, true, nil
}

// wait は、場面か結末が届いていれば開き、届いていなければ絵を動かす。
func (g Game) wait(frames int) (next Game, changed bool, err error) {
	next, err = g.open(g.state)
	if err != nil {
		return g, false, err
	}
	if next.screen == ScreenWaiting {
		next.waited = g.waited + frames
		return next, next.waitStep() != g.waitStep(), nil
	}
	return next, true, nil
}

func (g Game) waitStep() int { return g.waited / waitStepFrames % WaitSteps }

// open は、state の次に見せる場面か結末を開く。まだ届いていなければ、待つ画面にする。
func (g Game) open(state engine.State) (Game, error) {
	if g.story != nil {
		next, err := g.load(g.story, state)
		if err == nil {
			return next, nil
		}
		if errors.Is(err, engine.ErrPending) {
			return Game{begin: g.begin, story: g.story, screen: ScreenWaiting, state: state}, nil
		}
		// 途中で戻すと話のつじつまが崩れるので、このプレイではもう使わない。
		g.story = nil
	}
	return g.load(builtin.Source{}, state)
}

// load は、state の次に見せる場面か結末を source から読んで開く。
func (g Game) load(source Source, state engine.State) (Game, error) {
	next := Game{begin: g.begin, story: g.story, state: state}
	if state.Finished() {
		ending, err := source.Ending(state)
		if err != nil {
			return g, err
		}
		next.screen = ScreenEnding
		next.endingName = ending.Name
		next.pages = append(paginate(ending.Text), paginate(journeyText(state))...)
		return next, nil
	}
	scene, err := source.Scene(state)
	if err != nil {
		return g, err
	}
	next.screen = ScreenText
	next.scene = scene
	next.pages = paginate(scene.Text)
	return next, nil
}

func (g Game) menu() []string {
	var items []string
	switch g.screen {
	case ScreenStages:
		for _, stage := range builtin.Stages() {
			items = append(items, stage.Name)
		}
	case ScreenChoices:
		for _, choice := range g.scene.Choices {
			items = append(items, choice.Text)
		}
	}
	return items
}

func journeyText(state engine.State) string {
	s := "選んだ道のり\n"
	for i, event := range state.Journey() {
		number := strconv.Itoa(i + 1)
		if i+1 < 10 {
			number = " " + number
		}
		s += number + " " + event.Choice.Text + "\n"
	}
	return s
}

func wrap(s string) []string { return text.WrapFunc(s, TextWidth, font.Width) }

func paginate(s string) [][]string { return text.Pages(wrap(s), TextRows) }
