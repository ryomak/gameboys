// Package play は、タイトルから結末までの画面の移り変わりを、入力と描画から独立して扱う。
package play

import (
	"strconv"

	"github.com/ryomak/gameboys/common/font"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/story/builtin"
	"github.com/ryomak/gameboys/story/engine"
)

// Input は1フレーム分の入力。どれも押した瞬間だけ true にする。
type Input struct {
	Up, Down, A, B, Start bool
}

// Screen は画面の種類。
type Screen uint8

const (
	ScreenTitle Screen = iota
	ScreenStages
	ScreenText
	ScreenChoices
	ScreenEnding
)

// Game は画面の状態。ゼロ値はタイトル画面。値は変わらず、Update が新しい Game を返す。
type Game struct {
	screen   Screen
	selected int // 舞台か選択肢の選択位置。読み返しの間も保つ

	state engine.State
	scene engine.Scene

	endingName string
	pages      [][]string // 本文か結末
	page       int
}

// Update は1フレーム進めた状態と、描き直しが要るかを返す。
// エラーのときは g をそのまま返す。
func (g Game) Update(in Input) (next Game, changed bool, err error) {
	switch {
	case g.screen == ScreenTitle:
		if in.Start {
			return Game{screen: ScreenStages}, true, nil
		}
		return g, false, nil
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
		return Game{}, nil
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

// open は、state の次に見せる場面か結末を開く。
func (g Game) open(state engine.State) (Game, error) {
	if state.Finished() {
		ending, err := builtin.Source{}.Ending(state)
		if err != nil {
			return g, err
		}
		pages := append(paginate(ending.Text), paginate(journeyText(state))...)
		return Game{screen: ScreenEnding, state: state, endingName: ending.Name, pages: pages}, nil
	}
	scene, err := builtin.Source{}.Scene(state)
	if err != nil {
		return g, err
	}
	return Game{screen: ScreenText, state: state, scene: scene, pages: paginate(scene.Text)}, nil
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
