package background_test

import (
	"math"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/story/background"
)

// uiColors は、graphics.InitMode4Palette が文字と枠に使う色番号の数。
const uiColors = 30

func TestListCoversEveryValidID(t *testing.T) {
	list := background.List()
	if len(list) != background.Count {
		t.Fatalf("一覧が %d 個, want %d", len(list), background.Count)
	}
	names := map[string]bool{}
	for i, info := range list {
		if info.ID != background.ID(i+1) || !info.ID.Valid() {
			t.Errorf("%d 番目の番号が %d", i+1, info.ID)
		}
		if info.Mood == "" || strings.Contains(info.Mood, "\n") || names[info.Name] {
			t.Errorf("説明がないか、名前が重なっている: %+v", info)
		}
		names[info.Name] = true
	}
}

func TestUnlistedIDIsRejectedAndDrawsNothing(t *testing.T) {
	for _, id := range []background.ID{background.None, -1, background.ID(background.Count + 1), 256, 257, math.MaxInt32, math.MinInt32} {
		if id.Valid() {
			t.Errorf("%d が有効とされた", id)
		}
		c := canvas.New()
		c.Clear(99)
		before := *c
		if background.Draw(c, id) {
			t.Errorf("Draw(%d) = true", id)
		}
		if *c != before {
			t.Errorf("Draw(%d) が絵を変えた", id)
		}
	}
}

// どの背景も、文字や枠、ほかの背景と色番号を分け合わない。
func TestBackgroundsUseTheirOwnColors(t *testing.T) {
	owner := map[uint8]background.ID{}
	for _, info := range background.List() {
		c := canvas.New()
		if !background.Draw(c, info.ID) {
			t.Fatalf("Draw(%d) = false", info.ID)
		}
		used := map[uint8]bool{}
		for _, color := range c.Pix {
			used[color] = true
			used[color|background.DimBit] = true
		}
		if len(used) < 10 {
			t.Errorf("%s: %d 色しか使っていない", info.Name, len(used))
		}
		for color := range used {
			if color < uiColors {
				t.Errorf("%s: 文字や枠の色 %d を使っている", info.Name, color)
			}
			if other, taken := owner[color]; taken {
				t.Errorf("%s: 色 %d が背景 %d と重なる", info.Name, color, other)
			}
			owner[color] = info.ID
			if first := background.FirstColor(info.ID); color < first || int(color) >= int(first)+background.PaletteLen {
				t.Errorf("%s: 色 %d がパレットの外にある", info.Name, color)
			}
		}
	}
}

// 本文の白と案内の水色が、暗くした背景のどの色の上でも読める。基準は WCAG の比。
func TestTextIsReadableOnDimmedColors(t *testing.T) {
	const white, cyan = 0x7FFF, 0x7FE0
	for _, info := range background.List() {
		palette := background.Palette(info.ID)
		for i, color := range palette[background.DimBit:] {
			if got := contrast(white, color); got < 7 {
				t.Errorf("%s の色 %d: 白との比 %.1f", info.Name, i, got)
			}
			if got := contrast(cyan, color); got < 4.5 {
				t.Errorf("%s の色 %d: 水色との比 %.1f", info.Name, i, got)
			}
		}
	}
}

func contrast(light, dark uint16) float64 {
	return (luminance(light) + 0.05) / (luminance(dark) + 0.05)
}

func luminance(color uint16) float64 {
	channel := func(shift int) float64 {
		v := float64(color>>shift&31) / 31
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(0) + 0.7152*channel(5) + 0.0722*channel(10)
}
