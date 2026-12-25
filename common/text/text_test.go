package text

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ryomak/gameboys/common/font"
)

const novel = "「待って！」と、少女は言った。GBAの画面が、ゆっくりと明るくなる……。" +
	"（ここは、どこだろう？）古い図書館（としょかん）の奥で、ページがめくれる音がした。\n" +
	"\n" +
	"『きっと、あの本だ』——ｶﾞﾗｽの扉をあけると、12時の鐘が鳴りひびいた。人々は「あッ」とさけび、メーター（計器）を見た。"

func TestWrap(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		width int
		want  []string
	}{
		{"空", "", 48, nil},
		{"収まる", "あいう", 48, []string{"あいう"}},
		{"ちょうど", "あいうえ", 48, []string{"あいうえ"}},
		{"超える", "あいうえお", 48, []string{"あいうえ", "お"}},
		{"半角は半分の幅", "ABCDEFGHI", 48, []string{"ABCDEFGH", "I"}},
		{"半端な幅は残す", "Aあいうえ", 48, []string{"Aあいう", "え"}},
		{"句点の前の文字ごと送る", "あいうえ。お", 48, []string{"あいう", "え。お"}},
		{"閉じかっこと句点が続く", "あいう」。え", 36, []string{"あい", "う」。", "え"}},
		{"改行は行末に残る", "あ\nい", 48, []string{"あ\n", "い"}},
		{"ちょうどの幅の後の改行", "あいうえ\nお", 48, []string{"あいうえ\n", "お"}},
		{"空行と末尾の改行", "あ\n\nい\n", 48, []string{"あ\n", "\n", "い\n"}},
		{"CRLF", "あいうえ\r\nお", 48, []string{"あいうえ\r\n", "お"}},
		{"禁則文字だけの行は幅を優先する", "。。。。。", 48, []string{"。。。。", "。"}},
		{"1文字より狭い幅でも進む", "あい", 6, []string{"あ", "い"}},
		{"収録していない文字", "あ😀い", 24, []string{"あ😀", "い"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Wrap(tt.text, tt.width); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Wrap(%q, %d) = %q, want %q", tt.text, tt.width, got, tt.want)
			}
		})
	}
}

func TestWrapKeepsTextWidthAndLineHeads(t *testing.T) {
	const forbidden = "、。，．・：；？！」』】）〕］｝〉》ーッっャゃュゅョょ々,.!?)｡､｣ﾞﾟｯ"
	// 禁則文字が続くのは最長でも3つなので、5文字分の幅があれば必ず守れる。
	for width := 5 * font.FullWidth; width <= 240; width++ {
		lines := Wrap(novel, width)
		if got := strings.Join(lines, ""); got != novel {
			t.Fatalf("幅 %d: つなぐと元に戻らない: %q", width, got)
		}
		for _, line := range lines {
			if got := font.StringWidth(line); got > width {
				t.Errorf("幅 %d: %q の幅が %d", width, line, got)
			}
			if head, _ := utf8.DecodeRuneInString(line); strings.ContainsRune(forbidden, head) {
				t.Errorf("幅 %d: 行頭に禁則文字: %q", width, line)
			}
		}
	}
}

func TestPaginate(t *testing.T) {
	for rows := 1; rows <= 12; rows++ {
		pages := Paginate(novel, 120, rows)
		joined := ""
		for i, page := range pages {
			if len(page) == 0 || len(page) > rows {
				t.Errorf("%d 行の枠: %d ページ目が %d 行", rows, i, len(page))
			}
			joined += strings.Join(page, "")
		}
		if joined != novel {
			t.Errorf("%d 行の枠: つなぐと元に戻らない: %q", rows, joined)
		}
	}
	if got := Paginate("", 120, 3); len(got) != 0 {
		t.Errorf("空の文章が %d ページになる", len(got))
	}
	want := [][]string{{"あ", "い"}, {"う"}}
	if got := Paginate("あいう", 12, 2); !reflect.DeepEqual(got, want) {
		t.Errorf("Paginate = %q, want %q", got, want)
	}
}
