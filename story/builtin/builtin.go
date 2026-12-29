// Package builtin は、ROM に入れる物語を提供する。外につながらなくても、どの場面からでも結末まで進められる。
//
// 場面は表ではなく関数で組み立てる。文章は文字列の定数なので ROM に残り、
// 表をパッケージ変数に置いたときのように IWRAM を使うことがない。
package builtin

import (
	"errors"
	"slices"
	"strings"

	"github.com/ryomak/gameboys/story/background"
	"github.com/ryomak/gameboys/story/engine"
)

// ChoiceWidth は選択肢1つの表示幅の上限（ドット）。全角16文字で、1行に収まる。
const ChoiceWidth = 192

var (
	ErrUnknownStage = errors.New("builtin: その舞台の物語はない")
	ErrUnfinished   = errors.New("builtin: 物語がまだ終わっていない")
)

// Source は内蔵の物語。状態だけから場面を決めるので、途中から使い始めても、場面を何度求めてもよい。
type Source struct{}

var _ engine.Source = Source{}

// Ending は結末の名前と文章。
type Ending struct {
	Name string
	Text string
}

// tale は1つの舞台の物語。
type tale struct {
	// page は number 番目の場面を返す。
	page func(number int, p past) page
	// handover は、別の物語から number 番目の場面へ移るときの文章を返す。
	handover func(number int) string
	ending   func(kind engine.Ending, p past) Ending
}

// page は1つの場面。options は慎重、大胆、意外の順に並べる。
type page struct {
	background background.ID
	text       string
	options    [3]option
}

type option struct {
	text   string
	effect engine.Effect
	// result は選んだ後の出来事。次の場面か結末の冒頭に出す。
	result string
}

// past は、場面を決めるときに見る、これまでの状態。
type past struct {
	engine.State
}

func (p past) has(item string) bool { return slices.Contains(p.Items(), item) }

func (p past) chose(text string) bool {
	return slices.ContainsFunc(p.Journey(), func(e engine.Event) bool { return e.Choice.Text == text })
}

// distant は、相手の心がはなれているかを返す。
func (p past) distant() bool { return p.Trust() <= 3 }

// worn は、力尽きかけているかを返す。
func (p past) worn() bool { return p.Health() <= 2 }

// Stages は、内蔵の物語がある舞台を返す。
func Stages() []engine.Stage {
	return []engine.Stage{
		{Name: mansionName, Description: "霧の丘の洋館。止まった時計と、影のない少女の秘密をさぐる。"},
		{Name: shipName, Description: "漂流する貨物船。人工知能と力を合わせ、地球へ帰る道をさがす。"},
		{Name: kingdomName, Description: "色をなくした王国。小さな竜と旅をして、かれた泉をよみがえらせる。"},
	}
}

func find(stage engine.Stage) (tale, error) {
	switch stage.Name {
	case mansionName:
		return tale{mansionPage, mansionHandover, mansionEnding}, nil
	case shipName:
		return tale{shipPage, shipHandover, shipEnding}, nil
	case kingdomName:
		return tale{kingdomPage, kingdomHandover, kingdomEnding}, nil
	default:
		return tale{}, ErrUnknownStage
	}
}

// Scene は s の次に見せる場面を返す。直前の選択が内蔵の物語のものでなければ、つなぎの文章から始める。
func (Source) Scene(s engine.State) (engine.Scene, error) {
	t, err := find(s.Stage())
	if err != nil {
		return engine.Scene{}, err
	}
	if s.Finished() {
		return engine.Scene{}, engine.ErrFinished
	}

	lead := ""
	if journey := s.Journey(); len(journey) > 0 {
		var ours bool
		if lead, ours = t.lastResult(s); !ours {
			lead = paragraphs(
				"「"+journey[len(journey)-1].Choice.Text+"」。そう決めて動きだした、そのときだった。",
				t.handover(s.SceneNumber()),
				when(len(s.Items()) > 0, "手もとの持ち物だけは、さっきまでと変わらない。"),
			)
		}
	}

	current := t.page(s.SceneNumber(), past{s})
	choices := make([]engine.Choice, 0, len(current.options))
	for _, o := range current.options {
		choices = append(choices, engine.Choice{Text: o.text, Effect: o.effect})
	}
	return engine.Scene{Text: paragraphs(lead, current.text), Choices: choices, Background: current.background}, nil
}

// Ending は、終わった物語の結末を返す。種類は engine の判定に従う。
func (Source) Ending(s engine.State) (Ending, error) {
	t, err := find(s.Stage())
	if err != nil {
		return Ending{}, err
	}
	kind, ok := s.Ending()
	if !ok {
		return Ending{}, ErrUnfinished
	}
	result, _ := t.lastResult(s)
	ending := t.ending(kind, past{s})
	return Ending{Name: ending.Name, Text: paragraphs(result, ending.Text)}, nil
}

// lastResult は、直前に選んだ選択肢の結果を返す。内蔵の物語の選択肢でなければ false を返す。
func (t tale) lastResult(s engine.State) (string, bool) {
	journey := s.Journey()
	last := journey[len(journey)-1].Choice
	before := replay(s.Stage(), journey[:len(journey)-1])
	for _, o := range t.page(before.SceneNumber(), past{before}).options {
		if o.text != last.Text || o.effect != last.Effect {
			continue
		}
		gain := o.effect.Gain
		leftBehind := gain != "" && !slices.Contains(s.Items(), gain)
		return paragraphs(o.result, when(leftBehind, "けれど荷物がいっぱいで、"+gain+"は置いていくしかなかった。")), true
	}
	return "", false
}

// replay は、journey の選択をやり直した状態を返す。
func replay(stage engine.Stage, journey []engine.Event) engine.State {
	s := engine.New(stage)
	for _, e := range journey {
		// 終わる前の道のりから1つずつ選ぶので、エラーにはならない。
		s, _ = s.Choose(engine.Scene{Text: e.Scene, Choices: []engine.Choice{e.Choice}}, 0)
	}
	return s
}

// paragraphs は、空でない段落を改行でつなぐ。
func paragraphs(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(s string) bool { return s == "" }), "\n")
}

func when(condition bool, text string) string {
	if condition {
		return text
	}
	return ""
}

// pick は、condition が成り立てば yes を、そうでなければ no を返す。
func pick[T any](condition bool, yes, no T) T {
	if condition {
		return yes
	}
	return no
}
