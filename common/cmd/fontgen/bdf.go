package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const height = 12

// bitmap は1文字の点の並び。最上位ビットが左端。
type bitmap [height]uint16

// parseBDF は、全文字が width×12 ドットで揃った BDF を、文字コードごとの点の並びにする。
func parseBDF(r io.Reader, width int) (map[int]bitmap, error) {
	box := fmt.Sprintf("BBX %d %d 0 -2", width, height)
	digits := (width + 7) / 8 * 2

	chars := map[int]bitmap{}
	code, declared := -1, -1
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		key, value, _ := strings.Cut(line, " ")
		var err error
		switch key {
		case "CHARS":
			declared, err = strconv.Atoi(value)
		case "ENCODING":
			code, err = strconv.Atoi(value)
		case "BBX":
			if line != box {
				err = fmt.Errorf("想定外の大きさ: %s", line)
			}
		case "BITMAP":
			chars[code], err = parseBitmap(scanner, digits)
		}
		if err != nil {
			return nil, fmt.Errorf("文字 %X: %w", code, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(chars) != declared {
		return nil, fmt.Errorf("文字数が %d で、宣言の %d と違う", len(chars), declared)
	}
	return chars, nil
}

func parseBitmap(scanner *bufio.Scanner, digits int) (bitmap, error) {
	var glyph bitmap
	for y := range glyph {
		if !scanner.Scan() {
			return bitmap{}, io.ErrUnexpectedEOF
		}
		line := strings.TrimSpace(scanner.Text())
		if len(line) != digits {
			return bitmap{}, fmt.Errorf("行の桁数が違う: %q", line)
		}
		row, err := strconv.ParseUint(line, 16, 16)
		if err != nil {
			return bitmap{}, err
		}
		glyph[y] = uint16(row) << (16 - digits*4)
	}
	return glyph, nil
}
