package text

import (
	"strings"
	"unicode/utf8"
)

const (
	notAtLineStart = "、。，．・：；！？」』）］｝〉》】〕”’ー〜～…‥々ゝゞヽヾ" +
		"゛゜〻ぁぃぅぇぉっゃゅょゎァィゥェォッャュョヮヵヶ" + ",.:;!?)]}%％" +
		"｡､｣･ｰﾞﾟｧｨｩｪｫｬｭｮｯ"
	notAtLineEnd = "「『（［｛〈《【〔“‘" + "([{｢"
)

// Wrap は、f で描いたときに width 以下になるように s を行に分ける。決まりは WrapFunc と同じ。
func (f *Font) Wrap(s string, width int) []string {
	return WrapFunc(s, width, f.advance)
}

// WrapFunc は、1文字の幅を advance で測り、s を width 以下の行に分ける。行は s を切り分けたもので、つなぐと s に戻る。
// 改行は、その行の末尾に残る。空の s では行を返さない。
//
// 句読点や閉じ括弧は行の先頭に、開き括弧は行の末尾に置かず、半角の英数字の並びは途中で分けない。
// 幅が狭くて守れないときは、幅に収めることを優先する。1文字も入らない幅では1行に1文字ずつ置く。
func WrapFunc(s string, width int, advance func(rune) int) []string {
	var lines []string
	for s != "" {
		end := lineEnd(s, width, advance)
		lines = append(lines, s[:end])
		s = s[end:]
	}
	return lines
}

// lineEnd は、s の最初の行の終わりを返す。
func lineEnd(s string, width int, advance func(rune) int) int {
	used := 0
	for i, r := range s {
		if r == '\n' {
			return i + 1
		}
		used += advance(r)
		if used > width && i > 0 {
			return breakBefore(s, i)
		}
	}
	return len(s)
}

// breakBefore は、limit 以前で最も後ろの、行を分けてよい位置を返す。
func breakBefore(s string, limit int) int {
	if end := lastBreak(s, limit, true); end > 0 {
		return end
	}
	if end := lastBreak(s, limit, false); end > 0 {
		return end
	}
	return limit
}

func lastBreak(s string, limit int, keepWords bool) int {
	for end := limit; end > 0; {
		prev, size := utf8.DecodeLastRuneInString(s[:end])
		next, _ := utf8.DecodeRuneInString(s[end:])
		allowed := !strings.ContainsRune(notAtLineStart, next) && !strings.ContainsRune(notAtLineEnd, prev)
		if allowed && !(keepWords && isWord(prev) && isWord(next)) {
			return end
		}
		end -= size
	}
	return 0
}

func isWord(r rune) bool {
	return '0' <= r && r <= '9' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z'
}

// Pages は lines を rows 行ずつに分ける。rows が 1 より小さければ 1 行ずつに分ける。
func Pages(lines []string, rows int) [][]string {
	rows = max(rows, 1)
	var pages [][]string
	for len(lines) > rows {
		pages = append(pages, lines[:rows])
		lines = lines[rows:]
	}
	if len(lines) > 0 {
		pages = append(pages, lines)
	}
	return pages
}
