// Package text は、ビットマップフォントの文字と文章枠の描画、文章の折り返しとページ分け、選択メニューを提供する。
// ハードウェアには触れないので、通常の go test で確かめられる。
package text

const (
	GlyphHeight = 13
	// LineHeight は行の上端から次の行の上端まで。
	LineHeight = GlyphHeight + 3

	missingWidth = 12

	headerSize = 3
	recordSize = headerSize + GlyphHeight*2
)

// Font は収録した文字の字形。AppendGlyph で作ったデータを、文字コードの小さい順に並べて持つ。
//
// スライスではなく文字列で持つのは、TinyGo で IWRAM に写されず ROM に置かれるようにするため。
type Font struct {
	Glyphs string
}

// AppendGlyph は1文字分のデータを dst に足す。rows は上の行からで、最上位ビットが左端の画素になる。
// r は U+FFFF まで、width は 16 まで。
func AppendGlyph(dst []byte, r rune, width int, rows [GlyphHeight]uint16) []byte {
	dst = append(dst, byte(r>>8), byte(r), byte(width))
	for _, row := range rows {
		dst = append(dst, byte(row>>8), byte(row))
	}
	return dst
}

// Has は r が収録されているかを返す。
func (f *Font) Has(r rune) bool {
	return f.find(r) != ""
}

// Width は s を1行に描いたときの幅を返す。改行は幅を持たない。
func (f *Font) Width(s string) int {
	width := 0
	for _, r := range s {
		width += f.advance(r)
	}
	return width
}

func (f *Font) advance(r rune) int {
	if r == '\n' {
		return 0
	}
	if glyph := f.find(r); glyph != "" {
		return int(glyph[2])
	}
	return missingWidth
}

// find は r のデータを返す。収録されていなければ空文字列を返す。
func (f *Font) find(r rune) string {
	low, high := 0, len(f.Glyphs)/recordSize
	for low < high {
		mid := (low + high) / 2
		glyph := f.Glyphs[mid*recordSize : (mid+1)*recordSize]
		code := rune(glyph[0])<<8 | rune(glyph[1])
		switch {
		case code == r:
			return glyph
		case code < r:
			low = mid + 1
		default:
			high = mid
		}
	}
	return ""
}
