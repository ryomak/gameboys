// Package font は、東雲フォントの12ドットの字形と文字幅を提供する。
//
// 字形のデータは font/source の元データから cmd/fontgen で作る。
// 出典とライセンスは font/README.md にある。
package font

import _ "embed"

//go:generate env GOWORK=off go -C ../cmd/fontgen run . -source ../../font/source -out ../../font

const (
	Height    = 12
	FullWidth = 12
	HalfWidth = 6

	bytesPerRune  = 2
	bytesPerGlyph = Height * 2

	missing = '〓'
)

// 文字列なら TinyGo が中身を ROM に置く。[]byte にすると RAM へ写される。
var (
	// runes は収録文字の符号位置。昇順のビッグエンディアン16ビット
	//go:embed runes.bin
	runes string

	// glyphs は runes と同じ並びの字形。1行がビッグエンディアン16ビットで、最上位ビットが左端
	//go:embed glyphs.bin
	glyphs string
)

// Glyph は1文字の字形。Lookup で得る。
type Glyph struct {
	rows string
}

// Row は上から y 行目の点の並びを返す。最上位ビットが左端。y は 0 以上 Height 未満。
func (g Glyph) Row(y int) uint16 {
	return uint16(g.rows[y*2])<<8 | uint16(g.rows[y*2+1])
}

// Lookup は r の字形を返す。収録していなければ「〓」の字形と false を返す。
func Lookup(r rune) (Glyph, bool) {
	i, ok := find(r)
	if !ok {
		i, _ = find(missing)
	}
	return Glyph{glyphs[i*bytesPerGlyph : (i+1)*bytesPerGlyph]}, ok
}

// Has は r の字形を収録しているかを返す。改行は字形を持たないので false になる。
func Has(r rune) bool {
	_, ok := find(r)
	return ok
}

// Width は r を描くときの横幅をドット数で返す。改行は 0、収録していない文字は「〓」の幅になる。
func Width(r rune) int {
	switch {
	case r == '\n' || r == '\r':
		return 0
	case r >= ' ' && r <= '~', r >= '｡' && r <= 'ﾟ':
		return HalfWidth
	default:
		return FullWidth
	}
}

// StringWidth は s を1行で描くときの横幅をドット数で返す。
func StringWidth(s string) int {
	width := 0
	for _, r := range s {
		width += Width(r)
	}
	return width
}

func find(r rune) (int, bool) {
	low, high := 0, len(runes)/bytesPerRune
	for low < high {
		mid := (low + high) / 2
		got := rune(runes[mid*2])<<8 | rune(runes[mid*2+1])
		switch {
		case got == r:
			return mid, true
		case got < r:
			low = mid + 1
		default:
			high = mid
		}
	}
	return 0, false
}
