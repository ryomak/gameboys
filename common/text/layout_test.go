package text

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// testFont は、ASCII を半角、使う日本語を全角で持つ。字形は左上の1画素だけ。
var testFont = newTestFont("あいうえおかきくけこ「」、。ー")

func newTestFont(wide string) *Font {
	var glyphs []byte
	dot := [GlyphHeight]uint16{0x8000}
	for r := rune(' '); r <= '~'; r++ {
		glyphs = AppendGlyph(glyphs, r, 6, dot)
	}
	for _, r := range sorted(wide) {
		glyphs = AppendGlyph(glyphs, r, 12, dot)
	}
	return &Font{Glyphs: string(glyphs)}
}

func TestWrap(t *testing.T) {
	const full = 12
	for name, tt := range map[string]struct {
		in    string
		width int
		want  []string
	}{
		"fits":                             {"あいう", 3 * full, []string{"あいう"}},
		"too long":                         {"あいうえお", 2 * full, []string{"あい", "うえ", "お"}},
		"width between characters":         {"あいう", 2*full + 11, []string{"あい", "う"}},
		"half and full width":              {"あ1い2う", 3 * full, []string{"あ1い2", "う"}},
		"comma moves with previous":        {"あいう、え", 3 * full, []string{"あい", "う、え"}},
		"period moves with previous":       {"あいう。え", 3 * full, []string{"あい", "う。え"}},
		"closing bracket moves":            {"「あい」う", 3 * full, []string{"「あ", "い」う"}},
		"consecutive closing marks":        {"あいう。」え", 4 * full, []string{"あい", "う。」え"}},
		"long vowel moves with previous":   {"あいうー", 3 * full, []string{"あい", "うー"}},
		"opening bracket is not left last": {"あい「う」", 3 * full, []string{"あい", "「う」"}},
		"number is not split":              {"あい120え", 3 * full, []string{"あい", "120え"}},
		"number longer than line":          {"12345", 3 * 6, []string{"123", "45"}},
		"mark after number at full width":  {"1234。", 4 * 6, []string{"123", "4。"}},
		"newline":                          {"あ\nいう", 3 * full, []string{"あ\n", "いう"}},
		"newline after full line":          {"あい\nう", 2 * full, []string{"あい\n", "う"}},
		"blank line":                       {"あ\n\nい", 3 * full, []string{"あ\n", "\n", "い"}},
		"empty":                            {"", 3 * full, nil},
		"narrower than a character":        {"あい", 5, []string{"あ", "い"}},
		"zero width":                       {"あ1", 0, []string{"あ", "1"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := testFont.Wrap(tt.in, tt.width); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Wrap(%q, %d) = %q, want %q", tt.in, tt.width, got, tt.want)
			}
		})
	}
}

func TestWrapKeepsWidthTextAndPunctuationAtAnyWidth(t *testing.T) {
	const s = "あいう、「えお」かき。くけこ12、あ「いう。」え345おーか\nきく、け。こ「あ」い"
	for width := 0; width <= 240; width++ {
		lines := testFont.Wrap(s, width)
		if got := strings.Join(lines, ""); got != s {
			t.Fatalf("width %d: joined lines = %q, want %q", width, got, s)
		}
		for _, line := range lines {
			if w := testFont.Width(line); w > width && utf8.RuneCountInString(strings.TrimSuffix(line, "\n")) > 1 {
				t.Errorf("width %d: line %q is %d wide", width, line, w)
			}
			// 4文字分あれば、この文章の「う。」え」のような並びも避けて折り返せる
			if width >= 48 && strings.IndexAny(line, "、。」ー") == 0 {
				t.Errorf("width %d: line starts with punctuation: %q", width, line)
			}
		}
	}
}

func TestPagesSplitsByRowsWithoutLosingLines(t *testing.T) {
	lines := []string{"あ", "い", "う", "え", "お"}
	for name, tt := range map[string]struct {
		lines []string
		rows  int
		want  [][]string
	}{
		"rest goes to next page": {lines, 2, [][]string{{"あ", "い"}, {"う", "え"}, {"お"}}},
		"exactly one page":       {lines, 5, [][]string{lines}},
		"fewer than rows":        {lines, 9, [][]string{lines}},
		"no room for a row":      {lines[:2], 0, [][]string{{"あ"}, {"い"}}},
		"no lines":               {nil, 3, nil},
	} {
		t.Run(name, func(t *testing.T) {
			if got := Pages(tt.lines, tt.rows); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Pages() = %q, want %q", got, tt.want)
			}
		})
	}
}
