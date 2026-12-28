package builtin_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/font"
	"github.com/ryomak/gameboys/story/background"
	"github.com/ryomak/gameboys/story/builtin"
	"github.com/ryomak/gameboys/story/engine"
)

var source builtin.Source

func scene(t *testing.T, s engine.State) engine.Scene {
	t.Helper()
	got, err := source.Scene(s)
	if err != nil {
		t.Fatalf("場面%d: %v", s.SceneNumber(), err)
	}
	return got
}

func choose(t *testing.T, s engine.State, from engine.Scene, index int) engine.State {
	t.Helper()
	next, err := s.Choose(from, index)
	if err != nil {
		t.Fatalf("場面%d の選択 %d: %v", s.SceneNumber(), index, err)
	}
	return next
}

// outside は、内蔵ではない物語で effects を順に選び、number 番目の場面まで進めた状態を返す。
func outside(t *testing.T, stage engine.Stage, number int, effects ...engine.Effect) engine.State {
	t.Helper()
	s := engine.New(stage)
	for i := 0; s.SceneNumber() < number; i++ {
		var effect engine.Effect
		if i < len(effects) {
			effect = effects[i]
		}
		s = choose(t, s, engine.Scene{Text: "外の場面", Choices: []engine.Choice{{Text: "外の選択", Effect: effect}}}, 0)
	}
	return s
}

func repeat(effect engine.Effect) []engine.Effect {
	effects := make([]engine.Effect, engine.SceneCount)
	for i := range effects {
		effects[i] = effect
	}
	return effects
}

func checkText(t *testing.T, text string) {
	t.Helper()
	if strings.TrimSpace(text) == "" {
		t.Error("空の文章がある")
	}
	for _, r := range text {
		if r != '\n' && !font.Has(r) {
			t.Errorf("フォントにない文字 %q: %s", r, text)
		}
	}
}

func checkScene(t *testing.T, got engine.Scene) {
	t.Helper()
	checkText(t, got.Text)
	if !got.Background.Valid() {
		t.Errorf("背景の番号 %d が一覧にない: %s", got.Background, got.Text)
	}
	if len(got.Choices) != 3 {
		t.Fatalf("選択肢が %d 個: %s", len(got.Choices), got.Text)
	}
	for _, c := range got.Choices {
		checkText(t, c.Text)
		if width := font.StringWidth(c.Text); width > builtin.ChoiceWidth {
			t.Errorf("選択肢の幅が %d: %s", width, c.Text)
		}
		for _, change := range []int32{c.Effect.Health, c.Effect.Trust} {
			if change < -engine.MaxChange || change > engine.MaxChange {
				t.Errorf("変化が大きすぎる: %+v", c)
			}
		}
	}
	for i, c := range got.Choices {
		other := got.Choices[(i+1)%3]
		if c.Text == other.Text || c.Effect == other.Effect {
			t.Errorf("同じ選択肢か、同じ状態変化がある: %+v, %+v", c, other)
		}
	}
}

func TestStages(t *testing.T) {
	var names []string
	for _, stage := range builtin.Stages() {
		checkText(t, stage.Name)
		checkText(t, stage.Description)
		names = append(names, stage.Name)
	}
	if want := []string{"古い洋館の謎", "宇宙船の遭難", "魔法の王国"}; !slices.Equal(names, want) {
		t.Errorf("舞台 %q, want %q", names, want)
	}
}

// 3の10乗通りのすべての選び方で遊ぶ。
func TestEveryRouteReachesAnEnding(t *testing.T) {
	kinds := []engine.Ending{
		engine.EndingFallen, engine.EndingSacrifice, engine.EndingBond,
		engine.EndingAlone, engine.EndingTreasure, engine.EndingReturn,
	}
	for _, stage := range builtin.Stages() {
		stage := stage
		t.Run(stage.Name, func(t *testing.T) {
			t.Parallel()
			texts := map[int]map[string]bool{}
			names := map[engine.Ending]map[string]bool{}
			routes := 0
			checked := map[string]bool{}

			var visit func(s engine.State)
			visit = func(s engine.State) {
				if s.Finished() {
					routes++
					ending, err := source.Ending(s)
					if err != nil {
						t.Fatal(err)
					}
					kind, _ := s.Ending()
					if names[kind] == nil {
						names[kind] = map[string]bool{}
					}
					names[kind][ending.Name] = true
					if !checked[ending.Text] {
						checked[ending.Text] = true
						checkText(t, ending.Name)
						checkText(t, ending.Text)
					}
					return
				}
				got := scene(t, s)
				if key := fmt.Sprint(got); !checked[key] {
					checked[key] = true
					checkScene(t, got)
				}
				number := s.SceneNumber()
				if texts[number] == nil {
					texts[number] = map[string]bool{}
				}
				texts[number][got.Text] = true
				for i := range got.Choices {
					visit(choose(t, s, got, i))
				}
			}
			visit(engine.New(stage))

			if routes != 59049 {
				t.Errorf("結末に着いた道が %d 通り", routes)
			}
			for number := 2; number <= engine.SceneCount; number++ {
				if len(texts[number]) < 3 {
					t.Errorf("場面%d の文章が %d 通りしかない", number, len(texts[number]))
				}
			}
			all := map[string]bool{}
			for _, kind := range kinds {
				if len(names[kind]) != 1 {
					t.Errorf("結末 %s の名前が %v", kind, names[kind])
				}
				for name := range names[kind] {
					all[name] = true
				}
			}
			if len(all) != len(kinds) {
				t.Errorf("結末の名前が重なっている: %v", all)
			}
		})
	}
}

// 値が上限や下限に張り付いて状態が同じになっても、次の場面の文章で違いが分かる。
func TestEveryChoiceLeadsToDifferentScene(t *testing.T) {
	for _, stage := range builtin.Stages() {
		for number := 1; number < engine.SceneCount; number++ {
			for _, change := range []int32{-3, 0, 3} {
				s := outside(t, stage, number, repeat(engine.Effect{Health: change, Trust: change})...)
				got := scene(t, s)
				next := map[string]bool{}
				for i := range got.Choices {
					next[scene(t, choose(t, s, got, i)).Text] = true
				}
				if len(next) != 3 {
					t.Errorf("%s の場面%d（変化 %d）: 次の文章が %d 通り", stage.Name, number, change, len(next))
				}
			}
		}
	}
}

// 舞台ごとに違う背景を使い、同じ舞台の中でも場面によって替わる。
func TestBackgroundsFollowStageAndScene(t *testing.T) {
	owner := map[background.ID]string{}
	for _, stage := range builtin.Stages() {
		used := map[background.ID]bool{}
		for number := 1; number <= engine.SceneCount; number++ {
			id := scene(t, outside(t, stage, number)).Background
			used[id] = true
			if other, ok := owner[id]; ok && other != stage.Name {
				t.Errorf("背景 %d を %s と %s が使っている", id, other, stage.Name)
			}
			owner[id] = stage.Name
		}
		if len(used) < 3 {
			t.Errorf("%s の背景が %d 種類しかない", stage.Name, len(used))
		}
	}
}

func TestTakesOverFromAnyScene(t *testing.T) {
	var gains []engine.Effect
	for i := 0; i < engine.MaxItems; i++ {
		gains = append(gains, engine.Effect{Gain: fmt.Sprint("外の物", i)})
	}
	states := map[string][]engine.Effect{
		"変化なし":     nil,
		"体力も信頼も下限": repeat(engine.Effect{Health: -3, Trust: -3}),
		"体力も信頼も上限": repeat(engine.Effect{Health: 3, Trust: 3}),
		"持ち物が上限":   gains,
	}
	for _, stage := range builtin.Stages() {
		for name, effects := range states {
			for number := 1; number <= engine.SceneCount; number++ {
				for start := 0; start < 27; start++ {
					s := outside(t, stage, number, effects...)
					pick := start
					for played := 0; !s.Finished(); played++ {
						got := scene(t, s)
						checkScene(t, got)
						bridged := strings.Contains(got.Text, "「外の選択」")
						if want := played == 0 && number > 1; bridged != want {
							t.Fatalf("%s、%s、場面%d から %d 場面後: つなぎの有無 %v, want %v", stage.Name, name, number, played, bridged, want)
						}
						s = choose(t, s, got, pick%3)
						pick = pick/3 + start
					}
					if len(s.Journey()) != engine.SceneCount {
						t.Fatalf("%d 場面で終わった", len(s.Journey()))
					}
					ending, err := source.Ending(s)
					if err != nil {
						t.Fatal(err)
					}
					checkText(t, ending.Text)
				}
			}
		}
	}
}

func TestItemsChangeLaterScenes(t *testing.T) {
	tests := []struct {
		stage  int
		item   string
		number int
	}{
		{0, "燭台", 2}, {0, "燭台", 7}, {0, "家族の写真", 3}, {0, "日記", 6}, {0, "日記", 9}, {0, "銀の鍵", 8}, {0, "オルゴール", 7},
		{1, "工具箱", 2}, {1, "予備の酸素", 7}, {1, "航海日誌", 6}, {1, "航海日誌", 9}, {1, "青い結晶", 8},
		{2, "光る種", 10}, {2, "銀の笛", 7}, {2, "王の手紙", 6}, {2, "王の手紙", 9}, {2, "約束の指輪", 8}, {2, "魔法の杖", 7},
	}
	for _, tt := range tests {
		stage := builtin.Stages()[tt.stage]
		t.Run(fmt.Sprint(stage.Name, tt.item, tt.number), func(t *testing.T) {
			with := scene(t, outside(t, stage, tt.number, engine.Effect{Gain: tt.item}))
			// 別の物を持たせて、つなぎの文章の条件をそろえる。
			without := scene(t, outside(t, stage, tt.number, engine.Effect{Gain: "外の物"}))
			if with.Text == without.Text && slices.Equal(with.Choices, without.Choices) {
				t.Error("持っていても、場面が変わらない")
			}
		})
	}
}

// 相手の心がはなれて別の場面になっても、とびらを開ける物は使える。
func TestDoorItemsStayUsefulWhenTrustIsLow(t *testing.T) {
	tests := []struct {
		stage int
		item  string
	}{{0, "銀の鍵"}, {2, "約束の指輪"}}
	for _, tt := range tests {
		t.Run(tt.item, func(t *testing.T) {
			got := scene(t, outside(t, builtin.Stages()[tt.stage], 8, engine.Effect{Trust: -3, Gain: tt.item}))
			checkScene(t, got)
			usable := slices.ContainsFunc(got.Choices, func(c engine.Choice) bool { return c.Effect.Lose == tt.item })
			if !strings.Contains(got.Text, tt.item) || !usable {
				t.Errorf("%s に触れないか、使う選択肢がない: %+v", tt.item, got)
			}
		})
	}
}

func TestSaysSoWhenPocketsAreFull(t *testing.T) {
	for _, stage := range builtin.Stages() {
		empty := engine.New(stage)
		first := scene(t, empty)
		gained := first.Choices[0].Effect.Gain
		if gained == "" {
			t.Fatalf("%s の最初の選択肢で物を得られない", stage.Name)
		}
		notice := "荷物がいっぱいで、" + gained + "は"
		if text := scene(t, choose(t, empty, first, 0)).Text; strings.Contains(text, notice) {
			t.Errorf("%s: 持てたのに、持てないと書かれている", stage.Name)
		}

		for number := 6; number <= 9; number++ {
			var gains []engine.Effect
			for i := 0; i < engine.MaxItems; i++ {
				gains = append(gains, engine.Effect{Gain: fmt.Sprint("外の物", i)})
			}
			full := outside(t, stage, number, gains...)
			got := scene(t, full)
			for i, c := range got.Choices {
				if c.Effect.Gain == "" {
					continue
				}
				if text := scene(t, choose(t, full, got, i)).Text; !strings.Contains(text, "荷物がいっぱいで、"+c.Effect.Gain+"は") {
					t.Errorf("%s の場面%d: %s を持てないことが書かれていない", stage.Name, number, c.Effect.Gain)
				}
			}
		}
	}
}

func TestErrors(t *testing.T) {
	stage := builtin.Stages()[0]
	if _, err := source.Ending(engine.New(stage)); !errors.Is(err, builtin.ErrUnfinished) {
		t.Errorf("途中の結末: err %v", err)
	}
	if _, err := source.Scene(outside(t, engine.Stage{Name: "知らない町"}, 3)); !errors.Is(err, builtin.ErrUnknownStage) {
		t.Errorf("知らない舞台: err %v", err)
	}
	s := outside(t, stage, engine.SceneCount)
	s = choose(t, s, scene(t, s), 0)
	if _, err := source.Scene(s); !errors.Is(err, engine.ErrFinished) {
		t.Errorf("結末の後の場面: err %v", err)
	}
}
