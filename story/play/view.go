package play

import (
	"strconv"

	"github.com/ryomak/gameboys/story/background"
	"github.com/ryomak/gameboys/story/builtin"
	"github.com/ryomak/gameboys/story/engine"
)

// 描画側が用意する文字の領域。View の文章はこの中に収まる。
const (
	TextWidth = 216 // 見出し、本文、操作の案内の幅（ドット）
	TextRows  = 8   // 本文の行数

	MenuTextWidth  = builtin.ChoiceWidth
	LinesAboveMenu = 3 // Menu があるときの本文の行数

	WaitSteps = 6 // 待つ画面の絵の数
)

// View は1画面に出す内容。空の項目は出さない。
type View struct {
	Screen     Screen
	Heading    string
	Progress   string // Heading と同じ行の右端に出す
	Lines      []string
	Menu       []string
	Selected   int // Menu の選択位置。Menu がなければ 0
	Hint       string
	PageNumber string // Hint と同じ行の右端に出す
	Background background.ID
	WaitStep   int // 待つ画面の絵の番号。0 から WaitSteps-1 まで
}

// View は、いまの画面に出す内容を返す。
func (g Game) View() View {
	v := View{Screen: g.screen}
	switch g.screen {
	case ScreenTitle:
		v.Heading = "とびらの向こうの物語"
		v.Hint = "STARTではじめる"
	case ScreenStages:
		v.Heading = "物語の舞台"
		v.Lines = wrap(builtin.Stages()[g.selected].Description)
		v.Menu, v.Selected = g.menu(), g.selected
		v.Hint = "上下:えらぶ A:決める"
	case ScreenWaiting:
		v.Heading, v.Progress = g.sceneHeading()
		if g.state.Finished() {
			v.Progress = "結末"
		}
		v.Lines = []string{"物語のつづきを書いています。", "しばらくお待ちください。"}
		v.WaitStep = g.waitStep()
	case ScreenText:
		v.Heading, v.Progress = g.sceneHeading()
		v.Background = g.scene.Background
		v = g.withPage(v, "A:次へ")
	case ScreenChoices:
		v.Heading, v.Progress = g.sceneHeading()
		v.Background = g.scene.Background
		v.Lines = []string{"どうする？"}
		v.Menu, v.Selected = g.menu(), g.selected
		v.Hint = "上下:えらぶ A:決める B:読み返す"
	case ScreenEnding:
		v.Heading = "結末「" + g.endingName + "」"
		next := "A:次へ"
		if g.page == len(g.pages)-1 {
			next = "A:タイトルへ"
		}
		v = g.withPage(v, next)
	}
	return v
}

func (g Game) sceneHeading() (heading, progress string) {
	return g.state.Stage().Name, "場面 " + fraction(g.state.SceneNumber(), engine.SceneCount)
}

// withPage は、いまのページの文章と操作の案内を加えた v を返す。
func (g Game) withPage(v View, hint string) View {
	v.Lines = g.pages[g.page]
	v.Hint = hint
	if g.page > 0 {
		v.Hint += " B:前へ"
	}
	v.PageNumber = fraction(g.page+1, len(g.pages))
	return v
}

func fraction(n, of int) string { return strconv.Itoa(n) + "/" + strconv.Itoa(of) }
