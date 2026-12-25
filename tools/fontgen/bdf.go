package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/ryomak/gameboys/common/text"
)

type glyph struct {
	width int
	rows  [text.GlyphHeight]uint16
}

// readBDF は、フォントの文字コードごとの字形を読む。
// 使うフォントに合わせ、字形の枠が文字の幅と text.GlyphHeight に等しいものだけを受け付ける。
func readBDF(r io.Reader) (map[int]glyph, error) {
	glyphs := map[int]glyph{}
	var (
		code    int
		current glyph
		row     = -1 // 読んだ字形の行数。字形の外では -1
	)
	lines := bufio.NewScanner(r)
	for number := 1; lines.Scan(); number++ {
		line := strings.TrimSpace(lines.Text())
		keyword, value, _ := strings.Cut(line, " ")
		var err error
		switch {
		case keyword == "ENDCHAR":
			if row != text.GlyphHeight {
				err = fmt.Errorf("glyph %d has %d rows, want %d", code, row, text.GlyphHeight)
			}
			glyphs[code] = current
			row = -1
		case row >= text.GlyphHeight:
			err = fmt.Errorf("glyph %d has too many rows", code)
		case row >= 0:
			current.rows[row], err = parseRow(line)
			row++
		case keyword == "ENCODING":
			code, err = strconv.Atoi(value)
		case keyword == "BBX":
			var height, x, y int
			_, err = fmt.Sscanf(value, "%d %d %d %d", &current.width, &height, &x, &y)
			if err == nil && (current.width > 16 || height != text.GlyphHeight || x != 0) {
				err = fmt.Errorf("unsupported bounding box %q", value)
			}
		case keyword == "BITMAP":
			row = 0
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", number, err)
		}
	}
	return glyphs, lines.Err()
}

// parseRow は、左詰めの16進数の1行を、最上位ビットが左端になる16bitにする。
func parseRow(hex string) (uint16, error) {
	bits, err := strconv.ParseUint(hex, 16, 16)
	if err != nil {
		return 0, err
	}
	return uint16(bits << (16 - 4*len(hex))), nil
}
