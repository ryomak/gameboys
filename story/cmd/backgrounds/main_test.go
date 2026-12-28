package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/story/background"
)

// 絵の描画手順を直したのに go generate を忘れると、ROM の絵は古いままになる。
func TestCommittedDataMatchesPictures(t *testing.T) {
	want, err := encode(pictures())
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../background/backgrounds.bin")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("backgrounds.bin が絵と合わない。story/ で go generate ./background を実行する")
	}
}

// 変換した絵を ROM 側で広げると、描いた通りの画素と色に戻る。
func TestDrawnPictureMatchesSource(t *testing.T) {
	for id, p := range pictures() {
		got := canvas.New()
		if !background.Draw(got, id) {
			t.Fatalf("Draw(%d) = false", id)
		}
		palette := background.Palette(id)
		for at, color := range p.render().Pix {
			if got.Pix[at] != background.FirstColor(id)+color {
				t.Fatalf("背景 %d の (%d, %d): 色 %d", id, at%canvas.Width, at/canvas.Width, got.Pix[at])
			}
		}
		for n, c := range p.colors {
			if want := uint16(c.r) | uint16(c.g)<<5 | uint16(c.b)<<10; palette[n] != want {
				t.Errorf("背景 %d の色 %d: %#x, want %#x", id, n, palette[n], want)
			}
		}
	}
}

func TestEncodeRejectsBrokenPictures(t *testing.T) {
	plain := picture{paint: func(painter) {}}
	fill := func(first picture) map[background.ID]picture {
		all := map[background.ID]picture{1: first}
		for id := background.ID(2); id.Valid(); id++ {
			all[id] = plain
		}
		return all
	}
	unlisted := fill(plain)
	delete(unlisted, 1)
	unlisted[background.None] = plain
	tests := map[string]map[background.ID]picture{
		"枚数が足りない":  {1: plain},
		"番号が一覧にない": unlisted,
		"色が範囲の外":   fill(picture{colors: [background.Colors]rgb{{32, 0, 0}}, paint: plain.paint}),
		"画素が8色の外":  fill(picture{paint: func(p painter) { p.SetPixel(1, 0, background.Colors) }}),
	}
	for name, all := range tests {
		if _, err := encode(all); err == nil {
			t.Errorf("%s: エラーにならない", name)
		}
	}
	if _, err := encode(fill(plain)); err != nil {
		t.Errorf("正しい絵でエラー: %v", err)
	}
}
