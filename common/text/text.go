// Package text は、文章を枠に収まる行とページに分ける。
package text

import (
	"unicode/utf8"

	"github.com/ryomak/gameboys/common/font"
)

// isLineHeadForbidden は、r が行頭に置けない文字かを返す。
// 文字列からの検索は1文字ごとに全体をなめて GBA では遅いので、switch で判定する。
func isLineHeadForbidden(r rune) bool {
	switch r {
	case '、', '。', '，', '．', '・', '：', '；', '？', '！',
		'）', '〕', '］', '｝', '〉', '》', '」', '』', '】', '”', '’',
		'ー', 'ヽ', 'ヾ', 'ゝ', 'ゞ', '々', '゛', '゜', '〜', '～',
		'ぁ', 'ぃ', 'ぅ', 'ぇ', 'ぉ', 'っ', 'ゃ', 'ゅ', 'ょ', 'ゎ',
		'ァ', 'ィ', 'ゥ', 'ェ', 'ォ', 'ッ', 'ャ', 'ュ', 'ョ', 'ヮ', 'ヵ', 'ヶ',
		',', '.', ':', ';', '?', '!', ')', ']', '}', '%',
		'｡', '､', '｣', '･', 'ｰ', 'ﾞ', 'ﾟ',
		'ｧ', 'ｨ', 'ｩ', 'ｪ', 'ｫ', 'ｬ', 'ｭ', 'ｮ', 'ｯ':
		return true
	}
	return false
}

// Wrap は s を width ドット以下の行に分ける。行をつなぐと s に戻る。
//
// 改行は、それが終わらせた行の末尾に残る。行頭に置けない文字は、直前の文字ごと次の行へ送る。
// 行頭に置けない文字だけで1行が埋まるときは、幅を優先してそのまま折り返す。
// width が1文字より狭いときは、1行に1文字ずつ置く。
func Wrap(s string, width int) []string {
	var lines []string
	for len(s) > 0 {
		end := lineEnd(s, width)
		lines = append(lines, s[:end])
		s = s[end:]
	}
	return lines
}

// Paginate は s を width ドット以下、rows 行以下のページに分ける。全ページの行をつなぐと s に戻る。
// rows は 1 以上。
func Paginate(s string, width, rows int) [][]string {
	if rows < 1 {
		panic("text: 1ページの行数が 1 未満")
	}
	var pages [][]string
	lines := Wrap(s, width)
	for len(lines) > 0 {
		n := min(rows, len(lines))
		pages = append(pages, lines[:n])
		lines = lines[n:]
	}
	return pages
}

// lineEnd は、s の1行目が終わるバイト位置を返す。
func lineEnd(s string, width int) int {
	used := 0
	breakAt := 0 // 禁則を守って折り返せる、いちばん後ろの位置
	for i, r := range s {
		if i > 0 && !isLineHeadForbidden(r) && r != '\n' && r != '\r' {
			breakAt = i
		}
		used += font.Width(r)
		if used > width && i > 0 {
			if breakAt > 0 {
				return breakAt
			}
			return i
		}
		if r == '\n' {
			return i + utf8.RuneLen(r)
		}
	}
	return len(s)
}
