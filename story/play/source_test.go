package play_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/story/builtin"
	"github.com/ryomak/gameboys/story/engine"
	"github.com/ryomak/gameboys/story/play"
)

// outside は、外から届く物語の代わり。ready の間だけ場面を返し、err があれば失敗する。
type outside struct {
	ready bool
	err   error
	asked int
}

var gain = engine.Effect{Health: -1, Trust: 1, Gain: "外の鍵"}

func (o *outside) Scene(engine.State) (engine.Scene, error) {
	o.asked++
	if o.err != nil {
		return engine.Scene{}, o.err
	}
	if !o.ready {
		return engine.Scene{}, engine.ErrPending
	}
	return engine.Scene{Text: "外の場面", Choices: []engine.Choice{{Text: "外の選択", Effect: gain}, {Text: "ほかの選択"}}}, nil
}

func (o *outside) Ending(s engine.State) (builtin.Ending, error) {
	if _, err := o.Scene(s); err != nil {
		return builtin.Ending{}, err
	}
	return builtin.Ending{Name: "外の結末", Text: "外のおわり"}, nil
}

func newGame(o *outside) play.Game {
	return play.New(func() play.Source { return o })
}

func frames(n int) play.Input { return play.Input{Frames: n} }

func text(v play.View) string { return strings.Join(v.Lines, "") }

func TestWaitingKeepsMovingUntilSceneArrives(t *testing.T) {
	o := &outside{}
	g := begin(t, newGame(o), 0)
	if got := g.View().Screen; got != play.ScreenWaiting {
		t.Fatalf("届く前の画面 %v", got)
	}
	steps := map[int]bool{}
	for range 300 {
		in := frames(1)
		in.A, in.B, in.Start, in.Down = true, true, true, true
		g = press(t, g, in)
		if g.View().Screen != play.ScreenWaiting {
			t.Fatalf("届く前に画面 %v へ移った", g.View().Screen)
		}
		steps[g.View().WaitStep] = true
	}
	if len(steps) != play.WaitSteps {
		t.Errorf("動いた絵は %d 個, want %d", len(steps), play.WaitSteps)
	}

	o.ready = true
	g = press(t, g, play.Input{A: true, Frames: 1})
	if v := g.View(); v.Screen != play.ScreenText || text(v) != "外の場面" {
		t.Fatalf("届いた後 %+v", v)
	}
}

func TestOutsideStoryReachesEndingTwice(t *testing.T) {
	g := newGame(&outside{ready: true})
	for range 2 {
		var chosen []string
		g, chosen = finish(t, begin(t, g, 1), func() int { return 0 })
		if len(chosen) != engine.SceneCount || slices.ContainsFunc(chosen, func(s string) bool { return s != "外の選択" }) {
			t.Fatalf("選んだもの %q", chosen)
		}
		if v := g.View(); v.Heading != "結末「外の結末」" || text(v) != "外のおわり" {
			t.Fatalf("結末 %+v", v)
		}
		for g.View().Screen == play.ScreenEnding {
			g = press(t, g, a)
		}
		if g.View().Screen != play.ScreenTitle {
			t.Fatalf("結末の次の画面 %v", g.View().Screen)
		}
	}
}

// どの場面で使えなくなっても、それまでの状態を引き継いだ内蔵の物語で、結末まで進む。
func TestSwitchesToBuiltinForTheRestOfThePlay(t *testing.T) {
	stage := builtin.Stages()[0]
	for lostAt := 1; lostAt <= engine.SceneCount+1; lostAt++ {
		for _, waits := range []bool{false, true} {
			o := &outside{ready: true}
			state := engine.New(stage)
			g := press(t, newGame(o), start)
			for n := 1; n <= lostAt; n++ {
				if n == lostAt {
					o.ready = false
					if !waits {
						o.err = errors.New("つながらない")
					}
				}
				g = press(t, g, a) // 舞台か、直前の選択を決める
				if n == lostAt {
					break
				}
				g = toChoices(t, g)
				scene, err := o.Scene(state)
				if err != nil {
					t.Fatal(err)
				}
				if state, err = state.Choose(scene, 0); err != nil {
					t.Fatal(err)
				}
			}
			if waits {
				g = press(t, g, frames(1))
				o.err = errors.New("待ち時間の上限")
				g = press(t, g, frames(1))
			}

			// 切り替えた後に使えるようになっても、もう尋ねない。
			o.ready, o.err = true, nil
			asked := o.asked
			var shown strings.Builder
			for v := g.View(); v.Screen == play.ScreenText; v = g.View() {
				shown.WriteString(text(v))
				g = press(t, g, a)
			}
			if state.Finished() {
				want, err := builtin.Source{}.Ending(state)
				if err != nil {
					t.Fatal(err)
				}
				if got := g.View().Heading; got != "結末「"+want.Name+"」" {
					t.Errorf("見出し %q, want %q", got, want.Name)
				}
				continue
			}
			want, err := builtin.Source{}.Scene(state)
			if err != nil {
				t.Fatal(err)
			}
			if got := shown.String(); got != want.Text {
				t.Errorf("%d 場面目の本文 %q, want %q", lostAt, got, want.Text)
			}
			g, chosen := finish(t, g, func() int { return 0 })
			if got := lostAt - 1 + len(chosen); got != engine.SceneCount {
				t.Errorf("全部で %d 場面", got)
			}
			var ending strings.Builder
			for g.View().Screen == play.ScreenEnding {
				ending.WriteString(text(g.View()))
				g = press(t, g, a)
			}
			if got := strings.Count(ending.String(), "外の選択"); got != lostAt-1 {
				t.Errorf("道のりに残った外の選択 %d, want %d", got, lostAt-1)
			}
			if o.asked != asked {
				t.Errorf("切り替えた後に %d 回尋ねた", o.asked-asked)
			}
			if g = begin(t, g, 0); text(g.View()) != "外の場面" {
				t.Errorf("次のプレイが外の物語ではない: %+v", g.View())
			}
		}
	}
}
