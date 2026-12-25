package font

import (
	"strings"
	"testing"
)

func picture(g Glyph, width int) string {
	var b strings.Builder
	for y := 0; y < Height; y++ {
		for x := 0; x < width; x++ {
			if g.Row(y)&(0x8000>>x) != 0 {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestHas(t *testing.T) {
	for _, r := range "ABCxyz019 ~\\!あんがぱゃアンヴー漢字龍熙、。「」！？…〜～—―−－ｱﾝﾞ｡　" {
		if !Has(r) {
			t.Errorf("Has(%q) = false", r)
		}
	}
	for _, r := range []rune{'😀', '한', 'é', '\n', '\t', 0, 0x7F, -1, 0xFFFD, 0x10FFFF, 0x20000 + 'あ', 0x10000 + 'A'} {
		if Has(r) {
			t.Errorf("Has(%#x) = true", r)
		}
	}
}

func TestLookupPicture(t *testing.T) {
	tests := []struct {
		r    rune
		want string
	}{
		{'L', "" +
			"......\n" +
			"#.....\n" +
			"#.....\n" +
			"#.....\n" +
			"#.....\n" +
			"#.....\n" +
			"#.....\n" +
			"#.....\n" +
			"#.....\n" +
			"#####.\n" +
			"......\n" +
			"......\n"},
		{'語', "" +
			".###........\n" +
			"....######..\n" +
			"####..#.....\n" +
			"....#####...\n" +
			".###.#..#...\n" +
			".....#..#...\n" +
			".##########.\n" +
			"............\n" +
			"####.#####..\n" +
			"#..#.#...#..\n" +
			"#..#.#...#..\n" +
			"####.#####..\n"},
		{'ｶ', "" +
			"..#...\n" +
			"..#...\n" +
			"..#...\n" +
			"######\n" +
			"..#..#\n" +
			"..#..#\n" +
			"..#..#\n" +
			"..#..#\n" +
			".#...#\n" +
			".#...#\n" +
			"#..##.\n" +
			"......\n"},
	}
	for _, tt := range tests {
		g, ok := Lookup(tt.r)
		if got := picture(g, Width(tt.r)); !ok || got != tt.want {
			t.Errorf("Lookup(%q) = %v\n%s", tt.r, ok, got)
		}
	}
}

func TestLookupFallsBackForAnyMissingRune(t *testing.T) {
	want, ok := Lookup('〓')
	if !ok {
		t.Fatal("〓 がない")
	}
	for r := rune(-1); r <= 0x110000; r++ {
		g, ok := Lookup(r)
		for y := 0; y < Height; y++ {
			g.Row(y)
		}
		if !ok && g != want {
			t.Fatalf("Lookup(%#x) が 〓 でない", r)
		}
	}
}

func TestStringWidth(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{"", 0},
		{"GBA", 18},
		{"物語", 24},
		{"GBAの物語。", 18 + 48},
		{"ｶﾞ", 12},
		{"あ\r\n", 12},
		{"😀", 12},
		{"\xff", 12},
	}
	for _, tt := range tests {
		if got := StringWidth(tt.s); got != tt.want {
			t.Errorf("StringWidth(%q) = %d, want %d", tt.s, got, tt.want)
		}
	}
}
