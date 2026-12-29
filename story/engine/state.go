package engine

import (
	"errors"
	"slices"

	"github.com/ryomak/gameboys/common/util"
)

var (
	ErrFinished     = errors.New("engine: 物語はすでに結末を迎えている")
	ErrNoSuchChoice = errors.New("engine: その選択肢はない")
)

// Event は、これまでの出来事の1つ。どの場面で何を選んだかを残す。
type Event struct {
	Scene  string
	Choice Choice
}

// State は物語の途中の状態。New で作る。値は変わらず、Choose が新しい State を返す。
type State struct {
	stage   Stage
	health  int32
	trust   int32
	items   []string
	journey []Event
}

// New は、stage で始まる物語の最初の状態を返す。
func New(stage Stage) State {
	return State{stage: stage, health: StartHealth, trust: StartTrust}
}

// Resume は、途中まで進んだ物語の状態を返す。journey は、終えた場面の出来事を最初から順に並べたもの。
func Resume(stage Stage, health, trust int32, items []string, journey []Event) State {
	return State{stage: stage, health: health, trust: trust, items: slices.Clone(items), journey: slices.Clone(journey)}
}

func (s State) Stage() Stage  { return s.stage }
func (s State) Health() int32 { return s.health }
func (s State) Trust() int32  { return s.trust }

// Items は持ち物を、得た順に返す。
func (s State) Items() []string { return slices.Clone(s.items) }

// Journey は、これまでの出来事を最初から順に返す。
func (s State) Journey() []Event { return slices.Clone(s.journey) }

// SceneNumber は、いまの場面が何番目かを1から数えて返す。結末の後は SceneCount のまま。
func (s State) SceneNumber() int { return min(len(s.journey)+1, SceneCount) }

// Finished は、最後の場面の選択を終えたかどうかを返す。
func (s State) Finished() bool { return len(s.journey) >= SceneCount }

// Choose は scene の index 番目（0から）の選択肢を選んだ後の状態を返す。
// エラーのときは s をそのまま返す。
func (s State) Choose(scene Scene, index int) (State, error) {
	if s.Finished() {
		return s, ErrFinished
	}
	if index < 0 || index >= len(scene.Choices) {
		return s, ErrNoSuchChoice
	}
	choice := scene.Choices[index]
	return State{
		stage:   s.stage,
		health:  changeStat(s.health, choice.Effect.Health),
		trust:   changeStat(s.trust, choice.Effect.Trust),
		items:   changeItems(s.items, choice.Effect),
		journey: append(slices.Clone(s.journey), Event{Scene: scene.Text, Choice: choice}),
	}, nil
}

func changeStat(value, change int32) int32 {
	return util.Clamp(value+util.Clamp(change, -MaxChange, MaxChange), StatMin, StatMax)
}

// changeItems は、失う物を除いてから、得る物を加える。
func changeItems(items []string, effect Effect) []string {
	next := make([]string, 0, MaxItems)
	for _, item := range items {
		if item != effect.Lose {
			next = append(next, item)
		}
	}
	if effect.Gain == "" || slices.Contains(next, effect.Gain) || len(next) >= MaxItems {
		return next
	}
	return append(next, effect.Gain)
}
