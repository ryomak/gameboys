// fontgen は、東雲フォントの BDF から common/font の ROM 用データを作る。
package main

import (
	"compress/gzip"
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"golang.org/x/text/encoding/japanese"
)

const (
	runesFile  = "runes.bin"
	glyphsFile = "glyphs.bin"
)

// aliases は、同じ JIS の文字に対応する別の符号位置。
// 変換表は Windows 系の符号位置だけを返すが、文章には両方が現れる。
var aliases = map[rune]rune{
	'〜': '～',
	'—': '―',
	'−': '－',
	'‖': '∥',
	'¢': '￠',
	'£': '￡',
	'¬': '￢',
	'¥': '￥',
}

func main() {
	source := flag.String("source", "../../font/source", "BDF を置いたディレクトリ")
	out := flag.String("out", "../../font", "出力先のディレクトリ")
	flag.Parse()

	runes, glyphs, err := generate(*source)
	if err != nil {
		log.Fatalf("fontgen: %v", err)
	}
	for name, data := range map[string][]byte{runesFile: runes, glyphsFile: glyphs} {
		if err := os.WriteFile(filepath.Join(*out, name), data, 0o644); err != nil {
			log.Fatalf("fontgen: %v", err)
		}
	}
	fmt.Printf("fontgen: %d 文字、%d バイト\n", len(runes)/2, len(runes)+len(glyphs))
}

func generate(source string) (runes, glyphs []byte, err error) {
	table, err := readTable(source)
	if err != nil {
		return nil, nil, err
	}
	return encode(table)
}

// readTable は、全フォントの字形を Unicode の文字ごとにまとめ、別名を足す。
func readTable(source string) (map[rune]bitmap, error) {
	fonts := []struct {
		file   string
		width  int
		toRune func(code int) (rune, bool, error)
	}{
		{"shnmk12.bdf.gz", 12, fromJISX0208},
		{"shnm6x12a.bdf.gz", 6, fromASCII},
		{"shnm6x12r.bdf.gz", 6, fromHalfwidthKana},
	}

	table := map[rune]bitmap{}
	for _, f := range fonts {
		chars, err := readFont(filepath.Join(source, f.file), f.width)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.file, err)
		}
		for code, glyph := range chars {
			r, ok, err := f.toRune(code)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f.file, err)
			}
			if !ok {
				continue
			}
			if _, exists := table[r]; exists {
				return nil, fmt.Errorf("%s: %U が重複している", f.file, r)
			}
			table[r] = glyph
		}
	}
	for alias, r := range aliases {
		glyph, ok := table[r]
		if !ok {
			return nil, fmt.Errorf("別名 %U の元になる %U がない", alias, r)
		}
		if _, exists := table[alias]; exists {
			return nil, fmt.Errorf("別名 %U は収録済み", alias)
		}
		table[alias] = glyph
	}
	return table, nil
}

// encode は、文字を符号位置の順に並べ、符号位置の一覧と字形のバイト列にする。
func encode(table map[rune]bitmap) (runes, glyphs []byte, err error) {
	order := make([]rune, 0, len(table))
	for r := range table {
		if r > 0xFFFF {
			return nil, nil, fmt.Errorf("%U は16ビットに収まらない", r)
		}
		order = append(order, r)
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	for _, r := range order {
		runes = binary.BigEndian.AppendUint16(runes, uint16(r))
		for _, row := range table[r] {
			glyphs = binary.BigEndian.AppendUint16(glyphs, row)
		}
	}
	return runes, glyphs, nil
}

func readFont(path string, width int) (map[int]bitmap, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	return parseBDF(r, width)
}

func fromJISX0208(code int) (rune, bool, error) {
	euc := []byte{byte(code>>8) | 0x80, byte(code) | 0x80}
	decoded, err := japanese.EUCJP.NewDecoder().Bytes(euc)
	if err != nil {
		return 0, false, err
	}
	runes := []rune(string(decoded))
	if len(runes) != 1 || runes[0] == '\uFFFD' {
		return 0, false, fmt.Errorf("JIS %04X を Unicode に変換できない", code)
	}
	return runes[0], true, nil
}

// JIS X 0201 では 5C と 7E が円記号と上線なので、英数字は Latin-1 のフォントから取る。
func fromASCII(code int) (rune, bool, error) {
	return rune(code), code >= 0x20 && code <= 0x7E, nil
}

func fromHalfwidthKana(code int) (rune, bool, error) {
	return rune(code) - 0xA1 + '｡', code >= 0xA1 && code <= 0xDF, nil
}
