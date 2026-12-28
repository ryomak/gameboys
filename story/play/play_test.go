package play_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/font"
	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/story/builtin"
	"github.com/ryomak/gameboys/story/engine"
	"github.com/ryomak/gameboys/story/play"
)

var (
	start = play.Input{Start: true}
	a     = play.Input{A: true}
	b     = play.Input{B: true}
	up    = play.Input{Up: true}
	down  = play.Input{Down: true}
)

// press は inputs を順に与える。描き直しの要否が、見た目の変化と一致することも確かめる。
func press(t *testing.T, g play.Game, inputs ...play.Input) play.Game {
	t.Helper()
	for _, in := range inputs {
		next, changed, err := g.Update(in)
		if err != nil {
			t.Fatal(err)
		}
		if visible := !reflect.DeepEqual(next.View(), g.View()); changed != visible {
			t.Fatalf("Update(%+v) の changed = %v, 見た目の変化 = %v: %+v", in, changed, visible, g.View())
		}
		checkFits(t, next.View())
		g = next
	}
	return g
}

func checkFits(t *testing.T, v play.View) {
	t.Helper()
	if len(v.Lines) > play.TextRows {
		t.Errorf("本文が %d 行ある", len(v.Lines))
	}
	if len(v.Menu) > 0 && len(v.Lines) > play.LinesAboveMenu {
		t.Errorf("選択肢の上に %d 行ある", len(v.Lines))
	}
	rows := append([]string{v.Heading + v.Progress, v.Hint + v.PageNumber}, v.Lines...)
	for _, row := range rows {
		checkRow(t, row, play.TextWidth)
	}
	for _, item := range v.Menu {
		checkRow(t, item, play.MenuTextWidth)
	}
}

func checkRow(t *testing.T, row string, width int) {
	t.Helper()
	if got := font.StringWidth(row); got > width {
		t.Errorf("幅が %d で、%d を超える: %q", got, width, row)
	}
	for _, r := range row {
		if r != '\n' && !font.Has(r) {
			t.Errorf("フォントにない文字 %q: %q", r, row)
		}
	}
}

func toChoices(t *testing.T, g play.Game) play.Game {
	t.Helper()
	for g.View().Screen == play.ScreenText {
		g = press(t, g, a)
	}
	if g.View().Screen != play.ScreenChoices {
		t.Fatalf("本文の次が選択肢ではない: %+v", g.View())
	}
	return g
}

// begin は、stage 番目（0から）の舞台の、最初の本文まで進める。
func begin(t *testing.T, g play.Game, stage int) play.Game {
	t.Helper()
	g = press(t, g, start)
	for i := 0; i < stage; i++ {
		g = press(t, g, down)
	}
	return press(t, g, a)
}

// finish は、choice が返す位置の選択肢を選び続けて結末まで進め、選んだ文章も返す。
func finish(t *testing.T, g play.Game, choice func() int) (play.Game, []string) {
	t.Helper()
	var chosen []string
	for g.View().Screen != play.ScreenEnding {
		g = toChoices(t, g)
		for i := choice(); i > 0; i-- {
			g = press(t, g, down)
		}
		v := g.View()
		chosen = append(chosen, v.Menu[v.Selected])
		g = press(t, g, a)
	}
	return g, chosen
}

func TestTitleStartsOnlyWithStart(t *testing.T) {
	g := press(t, play.Game{}, a, b, up, down, play.Input{})
	if got := g.View().Screen; got != play.ScreenTitle {
		t.Fatalf("START を押す前に画面 %v へ移った", got)
	}
	if got := press(t, g, start).View().Screen; got != play.ScreenStages {
		t.Fatalf("START の後の画面 %v", got)
	}
}

func TestSelectionMovesAndStopsAtBothEnds(t *testing.T) {
	for name, g := range map[string]play.Game{
		"舞台":  press(t, play.Game{}, start),
		"選択肢": toChoices(t, begin(t, play.Game{}, 0)),
	} {
		t.Run(name, func(t *testing.T) {
			for i, step := range []struct {
				in   play.Input
				want int
			}{{up, 0}, {down, 1}, {down, 2}, {down, 2}, {up, 1}, {up, 0}, {up, 0}} {
				g = press(t, g, step.in)
				if got := g.View().Selected; got != step.want {
					t.Fatalf("%d 回目の操作の後の選択位置 %d, want %d", i+1, got, step.want)
				}
			}
		})
	}
}

func TestChosenStageAndChoiceDecideTheNextText(t *testing.T) {
	stage := builtin.Stages()[1]
	g := begin(t, play.Game{}, 1)
	if got := g.View().Heading; got != stage.Name {
		t.Fatalf("見出し %q, want %q", got, stage.Name)
	}

	s := engine.New(stage)
	first, err := builtin.Source{}.Scene(s)
	if err != nil {
		t.Fatal(err)
	}
	if s, err = s.Choose(first, 2); err != nil {
		t.Fatal(err)
	}
	second, err := builtin.Source{}.Scene(s)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{first.Text, second.Text} {
		var text strings.Builder
		pages := 0
		for ; g.View().Screen == play.ScreenText; g = press(t, g, a) {
			text.WriteString(strings.Join(g.View().Lines, ""))
			pages++
		}
		if text.String() != want {
			t.Fatalf("本文 %q, want %q", text.String(), want)
		}
		if pages < 2 {
			t.Fatalf("本文が %d ページしかなく、ページ送りを確かめられない", pages)
		}
		g = press(t, g, down, down, a)
	}
}

// 背景は場面の本文と選択肢で同じものが出て、場面の外では出ない。
func TestSceneShowsItsBackground(t *testing.T) {
	stage := builtin.Stages()[1]
	scene, err := builtin.Source{}.Scene(engine.New(stage))
	if err != nil {
		t.Fatal(err)
	}
	g := begin(t, play.Game{}, 1)
	if got := g.View().Background; got != scene.Background {
		t.Errorf("本文の背景 %d, want %d", got, scene.Background)
	}
	g = toChoices(t, g)
	if got := g.View().Background; got != scene.Background {
		t.Errorf("選択肢の背景 %d, want %d", got, scene.Background)
	}
	ending, _ := finish(t, g, func() int { return 0 })
	for name, outside := range map[string]play.Game{"タイトル": {}, "舞台の選択": press(t, play.Game{}, start), "結末": ending} {
		if got := outside.View().Background; got.Valid() {
			t.Errorf("%sに背景 %d が出る", name, got)
		}
	}
}

func TestReviewKeepsSelectionAndStory(t *testing.T) {
	choices := press(t, toChoices(t, begin(t, play.Game{}, 0)), down)
	before := choices.View()

	g := press(t, choices, b)
	if g.View().Screen != play.ScreenText {
		t.Fatalf("B の後の画面 %v", g.View().Screen)
	}
	for i := 0; i < 20; i++ { // 最初のページより前には戻らない
		g = press(t, g, b)
	}
	if first := begin(t, play.Game{}, 0).View(); !reflect.DeepEqual(g.View(), first) {
		t.Fatalf("最初のページまで戻れない: %+v", g.View())
	}
	g = toChoices(t, g)
	if !reflect.DeepEqual(g.View(), before) {
		t.Fatalf("読み返した後 %+v, want %+v", g.View(), before)
	}
	if got, want := press(t, g, a).View(), press(t, choices, a).View(); !reflect.DeepEqual(got, want) {
		t.Fatalf("読み返すと次の場面が変わった: %+v, want %+v", got, want)
	}
}

func TestEndingShowsNameAndWholeJourneyThenRestartsFresh(t *testing.T) {
	random := math.NewSource(1)
	for stage := range builtin.Stages() {
		for route := 0; route < 100; route++ {
			first := begin(t, play.Game{}, stage)
			g, chosen := finish(t, first, func() int { return random.Intn(3) })
			if len(chosen) != engine.SceneCount {
				t.Fatalf("%d 回の選択で終わった", len(chosen))
			}

			var text strings.Builder
			for g.View().Screen == play.ScreenEnding {
				v := g.View()
				if !strings.HasPrefix(v.Heading, "結末「") || v.Heading == "結末「」" {
					t.Fatalf("結末の名前がない: %q", v.Heading)
				}
				text.WriteString(strings.Join(v.Lines, ""))
				g = press(t, g, a)
			}
			_, journey, found := strings.Cut(text.String(), "選んだ道のり\n")
			if !found {
				t.Fatalf("道のりがない: %q", text.String())
			}
			lines := strings.Split(strings.TrimSpace(journey), "\n")
			if len(lines) != len(chosen) {
				t.Fatalf("道のりが %d 行: %q", len(lines), journey)
			}
			for i, line := range lines {
				if !strings.HasSuffix(line, chosen[i]) {
					t.Errorf("道のりの %d 番目 %q, want %q", i+1, line, chosen[i])
				}
			}

			if !reflect.DeepEqual(g.View(), play.Game{}.View()) {
				t.Fatalf("結末の次がタイトルではない: %+v", g.View())
			}
			if again := begin(t, g, stage); !reflect.DeepEqual(again, first) {
				t.Fatalf("2回目に前回の状態が残っている: %+v", again)
			}
		}
	}
}
