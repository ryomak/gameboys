package engine_test

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/ryomak/gameboys/story/engine"
)

var stage = engine.Stage{Name: "古い図書館", Description: "雨あがりの夜"}

// choose は、効果が effect の選択肢を1つ選んで進める。
func choose(t *testing.T, s engine.State, effect engine.Effect) engine.State {
	t.Helper()
	scene := engine.Scene{Text: "場面", Choices: []engine.Choice{{Text: "選ぶ", Effect: effect}}}
	next, err := s.Choose(scene, 0)
	if err != nil {
		t.Fatalf("Choose(%+v): %v", effect, err)
	}
	return next
}

// play は effects を順に選び、残りの場面は何も変えない選択で最後まで進める。
func play(t *testing.T, effects ...engine.Effect) engine.State {
	t.Helper()
	s := engine.New(stage)
	for _, e := range effects {
		s = choose(t, s, e)
	}
	for !s.Finished() {
		s = choose(t, s, engine.Effect{})
	}
	return s
}

func repeat(e engine.Effect, n int) []engine.Effect {
	effects := make([]engine.Effect, n)
	for i := range effects {
		effects[i] = e
	}
	return effects
}

func TestChooseReturnsNewStateAndKeepsOriginal(t *testing.T) {
	before := choose(t, engine.New(stage), engine.Effect{Gain: "ランプ"})
	after := choose(t, before, engine.Effect{Health: -2, Trust: 1, Gain: "鍵", Lose: "ランプ"})

	if after.Health() != engine.StartHealth-2 || after.Trust() != engine.StartTrust+1 {
		t.Errorf("after: health %d, trust %d", after.Health(), after.Trust())
	}
	if got := after.Items(); !slices.Equal(got, []string{"鍵"}) {
		t.Errorf("after: items %q", got)
	}
	if after.SceneNumber() != 3 {
		t.Errorf("after: scene %d, want 3", after.SceneNumber())
	}

	if before.Health() != engine.StartHealth || before.Trust() != engine.StartTrust {
		t.Errorf("before changed: health %d, trust %d", before.Health(), before.Trust())
	}
	if got := before.Items(); !slices.Equal(got, []string{"ランプ"}) {
		t.Errorf("before changed: items %q", got)
	}
	if before.SceneNumber() != 2 || len(before.Journey()) != 1 {
		t.Errorf("before changed: scene %d, journey %v", before.SceneNumber(), before.Journey())
	}
}

func TestBranchesFromSameStateAreIndependent(t *testing.T) {
	base := engine.New(stage)
	for _, item := range []string{"a", "b", "c"} {
		base = choose(t, base, engine.Effect{Gain: item})
	}
	left := choose(t, base, engine.Effect{Gain: "左"})
	right := choose(t, base, engine.Effect{Gain: "右"})

	if got := left.Items(); !slices.Equal(got, []string{"a", "b", "c", "左"}) {
		t.Errorf("left items %q", got)
	}
	if got := right.Items(); !slices.Equal(got, []string{"a", "b", "c", "右"}) {
		t.Errorf("right items %q", got)
	}
	if got := left.Journey()[3].Choice.Effect.Gain; got != "左" {
		t.Errorf("left journey was overwritten: %q", got)
	}
}

func TestReturnedSlicesDoNotExposeState(t *testing.T) {
	s := choose(t, engine.New(stage), engine.Effect{Gain: "鍵"})
	s.Items()[0] = "偽物"
	s.Journey()[0].Choice.Text = "偽物"

	if s.Items()[0] != "鍵" || s.Journey()[0].Choice.Text != "選ぶ" {
		t.Errorf("state changed from outside: %q, %+v", s.Items(), s.Journey())
	}
}

func TestStatsStayInRange(t *testing.T) {
	for _, change := range []int32{1, 3, 4, 100, math.MaxInt32} {
		up, down := engine.New(stage), engine.New(stage)
		for !up.Finished() {
			up = choose(t, up, engine.Effect{Health: change, Trust: change})
			down = choose(t, down, engine.Effect{Health: -change, Trust: -change})
			for _, v := range []int32{up.Health(), up.Trust(), down.Health(), down.Trust()} {
				if v < engine.StatMin || v > engine.StatMax {
					t.Fatalf("change %d: stat %d is out of range", change, v)
				}
			}
		}
		if up.Health() != engine.StatMax || up.Trust() != engine.StatMax {
			t.Errorf("change %d: up reached health %d, trust %d", change, up.Health(), up.Trust())
		}
		if down.Health() != engine.StatMin || down.Trust() != engine.StatMin {
			t.Errorf("change %d: down reached health %d, trust %d", change, down.Health(), down.Trust())
		}
	}
}

func TestSingleChangeIsLimited(t *testing.T) {
	for _, change := range []int32{engine.MaxChange + 1, math.MaxInt32} {
		s := choose(t, engine.New(stage), engine.Effect{Health: -change, Trust: change})
		if s.Health() != engine.StartHealth-engine.MaxChange || s.Trust() != engine.StartTrust+engine.MaxChange {
			t.Errorf("change %d: health %d, trust %d", change, s.Health(), s.Trust())
		}
	}
	s := choose(t, engine.New(stage), engine.Effect{Trust: math.MinInt32})
	if s.Trust() != engine.StartTrust-engine.MaxChange {
		t.Errorf("MinInt32: trust %d", s.Trust())
	}
}

func TestItems(t *testing.T) {
	full := engine.New(stage)
	var held []string
	for i := 0; i < engine.MaxItems; i++ {
		held = append(held, fmt.Sprint("物", i))
		full = choose(t, full, engine.Effect{Gain: held[i]})
	}

	tests := []struct {
		name   string
		effect engine.Effect
		want   []string
	}{
		{"持っている物を得ても増えない", engine.Effect{Gain: held[0]}, held},
		{"持っていない物を失っても変わらない", engine.Effect{Lose: "ない物"}, held},
		{"上限のときは新しい物を得られない", engine.Effect{Gain: "新しい物"}, held},
		{"上限でも、失う物と入れ替えられる", engine.Effect{Gain: "新しい物", Lose: held[0]}, append(slices.Clone(held[1:]), "新しい物")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := choose(t, full, tt.effect).Items(); !slices.Equal(got, tt.want) {
				t.Errorf("items %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStoryEndsAfterTenthChoice(t *testing.T) {
	tests := []struct {
		name   string
		effect engine.Effect
	}{
		{"変化なし", engine.Effect{}},
		{"体力が途中で0になる", engine.Effect{Health: -3}},
		{"体力と信頼が上がり続ける", engine.Effect{Health: 3, Trust: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := engine.New(stage)
			for i := 1; i <= 10; i++ {
				if s.Finished() || s.SceneNumber() != i {
					t.Fatalf("before choice %d: finished %v, scene %d", i, s.Finished(), s.SceneNumber())
				}
				if ending, ok := s.Ending(); ok {
					t.Fatalf("before choice %d: already ended with %q", i, ending)
				}
				s = choose(t, s, tt.effect)
			}
			if _, ok := s.Ending(); !ok || !s.Finished() || s.SceneNumber() != 10 {
				t.Fatalf("after choice 10: ending %v, finished %v, scene %d", ok, s.Finished(), s.SceneNumber())
			}

			scene := engine.Scene{Choices: []engine.Choice{{Text: "11場面目", Effect: engine.Effect{Trust: -1, Gain: "鍵"}}}}
			after, err := s.Choose(scene, 0)
			if !errors.Is(err, engine.ErrFinished) {
				t.Errorf("choice 11: err %v, want ErrFinished", err)
			}
			if len(after.Journey()) != 10 || after.Trust() != s.Trust() || len(after.Items()) != 0 {
				t.Errorf("choice 11 changed the state: %+v", after)
			}
		})
	}
}

func TestEndings(t *testing.T) {
	hurt, heal := engine.Effect{Health: -1}, engine.Effect{Health: 1}
	befriend, betray := engine.Effect{Trust: 3}, engine.Effect{Trust: -3}
	treasures := []engine.Effect{{Gain: "地図"}, {Gain: "鍵"}, {Gain: "本"}}

	tests := []struct {
		name    string
		effects []engine.Effect
		want    engine.Ending
	}{
		{"何も変えない", nil, engine.EndingReturn},
		{"体力を使い切る", repeat(engine.Effect{Health: -3, Trust: 3}, 10), engine.EndingFallen},
		{"体力が0になっても、最後に回復していれば力尽きない", append(repeat(engine.Effect{Health: -3}, 9), heal), engine.EndingReturn},
		{"信頼を得る", []engine.Effect{befriend}, engine.EndingBond},
		{"傷を重ねて信頼を得る", append(repeat(hurt, 3), befriend), engine.EndingSacrifice},
		{"最終状態が同じでも、傷が少なければ絆の結末", []engine.Effect{{Health: -3}, befriend}, engine.EndingBond},
		{"信頼を失う", append([]engine.Effect{betray}, treasures...), engine.EndingAlone},
		{"持ち物を集める", treasures, engine.EndingTreasure},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := play(t, tt.effects...).Ending()
			if !ok || got != tt.want {
				t.Errorf("ending %q (%v), want %q", got, ok, tt.want)
			}
		})
	}
}

func TestJourneyKeepsChoicesInOrderAndRestartClearsIt(t *testing.T) {
	s := engine.New(stage)
	var want []string
	for i := 1; !s.Finished(); i++ {
		scene := engine.Scene{Text: fmt.Sprint("場面", i), Choices: []engine.Choice{
			{Text: fmt.Sprint(i, "の左")},
			{Text: fmt.Sprint(i, "の右"), Effect: engine.Effect{Health: -1, Trust: 1, Gain: "鍵"}},
		}}
		picked := i % 2
		want = append(want, scene.Text+scene.Choices[picked].Text)
		var err error
		if s, err = s.Choose(scene, picked); err != nil {
			t.Fatal(err)
		}
	}

	var got []string
	for _, e := range s.Journey() {
		got = append(got, e.Scene+e.Choice.Text)
	}
	if len(got) != 10 || !slices.Equal(got, want) {
		t.Errorf("journey %q, want %q", got, want)
	}

	again := engine.New(s.Stage())
	if again.Stage() != stage || again.Health() != engine.StartHealth || again.Trust() != engine.StartTrust ||
		len(again.Items()) != 0 || len(again.Journey()) != 0 || again.SceneNumber() != 1 || again.Finished() {
		t.Errorf("restarted state is not initial: %+v", again)
	}
}

func TestChooseRejectsMissingChoice(t *testing.T) {
	s := engine.New(stage)
	scene := engine.Scene{Choices: []engine.Choice{{Text: "進む"}, {Text: "戻る"}}}
	for _, index := range []int{-1, 2} {
		next, err := s.Choose(scene, index)
		if !errors.Is(err, engine.ErrNoSuchChoice) {
			t.Errorf("index %d: err %v, want ErrNoSuchChoice", index, err)
		}
		if next.SceneNumber() != 1 || len(next.Journey()) != 0 {
			t.Errorf("index %d advanced the story", index)
		}
	}
}

// script は、決まった効果の場面を渡し続ける。
type script engine.Effect

func (e script) Scene(s engine.State) (engine.Scene, error) {
	return engine.Scene{
		Text:    fmt.Sprint(s.Stage().Name, s.SceneNumber()),
		Choices: []engine.Choice{{Text: "進む", Effect: engine.Effect(e)}},
	}, nil
}

// broken は、途中で場面を渡せなくなる。
type broken struct{ script }

func (b broken) Scene(s engine.State) (engine.Scene, error) {
	if s.SceneNumber() > 4 {
		return engine.Scene{}, errors.New("つながらない")
	}
	return b.script.Scene(s)
}

func TestSourceCanBeReplacedMidStory(t *testing.T) {
	var source engine.Source = broken{script{Gain: "外の鍵"}}
	s := engine.New(stage)
	for !s.Finished() {
		scene, err := source.Scene(s)
		if err != nil {
			source = script{Trust: 1}
			continue
		}
		if s, err = s.Choose(scene, 0); err != nil {
			t.Fatal(err)
		}
	}

	if len(s.Journey()) != 10 || !slices.Equal(s.Items(), []string{"外の鍵"}) || s.Trust() != engine.StatMax {
		t.Errorf("state was not carried over: %+v", s)
	}
}
