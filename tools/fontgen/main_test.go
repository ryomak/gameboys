package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// picture は、生成されたソースから r の字形を取り出し、# と . の絵にする。
func picture(t *testing.T, source []byte, r rune) string {
	t.Helper()
	for _, line := range strings.Split(string(source), "\n") {
		quoted, name, ok := strings.Cut(line, " + // ")
		if !ok || name != string(r) {
			continue
		}
		var data []byte
		for _, hex := range strings.Split(strings.Trim(quoted, "\t\""), `\x`)[1:] {
			var v byte
			if _, err := fmt.Sscanf(hex, "%x", &v); err != nil {
				t.Fatal(err)
			}
			data = append(data, v)
		}
		if got := rune(data[0])<<8 | rune(data[1]); got != r {
			t.Fatalf("code of %c = %U", r, got)
		}
		var b strings.Builder
		for i := 3; i < len(data); i += 2 {
			row := fmt.Sprintf("%08b%08b", data[i], data[i+1])[:data[2]]
			b.WriteString(strings.NewReplacer("0", ".", "1", "#").Replace(row) + "\n")
		}
		return b.String()
	}
	t.Fatalf("%c is not generated", r)
	return ""
}

func TestGenerateDrawsTheRequestedCharacters(t *testing.T) {
	source, err := generate(map[rune]token.Position{'口': {}, '〜': {}, '−': {}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "font.go", source, 0); err != nil {
		t.Fatal(err)
	}
	for r, want := range map[rune]string{
		'口': "" +
			"............\n" +
			"............\n" +
			".##########.\n" +
			".#........#.\n" +
			".#........#.\n" +
			".#........#.\n" +
			".#........#.\n" +
			".#........#.\n" +
			".#........#.\n" +
			".#........#.\n" +
			".##########.\n" +
			".#........#.\n" +
			"............\n",
		'1': "" +
			"......\n" +
			"......\n" +
			"..#...\n" +
			".##...\n" +
			"#.#...\n" +
			"..#...\n" +
			"..#...\n" +
			"..#...\n" +
			"..#...\n" +
			"..#...\n" +
			"..#...\n" +
			"......\n" +
			"......\n",
	} {
		if got := picture(t, source, r); got != want {
			t.Errorf("%c =\n%s\nwant\n%s", r, got, want)
		}
	}
	picture(t, source, '〜')
	picture(t, source, '−')
}

func TestGenerateReportsCharacterMissingFromFont(t *testing.T) {
	_, err := generate(map[rune]token.Position{'😀': {Filename: "town.go", Line: 12}})
	if err == nil || !strings.Contains(err.Error(), "town.go:12") || !strings.Contains(err.Error(), "😀") {
		t.Fatalf("err = %v, want the character and where it is used", err)
	}
}

func TestGenerateRejectsControlCharacter(t *testing.T) {
	if _, err := generate(map[rune]token.Position{'\t': {}}); err == nil {
		t.Fatal("no error for a tab")
	}
}

func TestReadBDFRejectsBrokenGlyph(t *testing.T) {
	const head = "STARTCHAR a\nENCODING 97\nBBX 6 13 0 -2\nBITMAP\n"
	for name, source := range map[string]string{
		"too few rows":  head + "00\nENDCHAR\n",
		"too many rows": head + strings.Repeat("00\n", 14) + "ENDCHAR\n",
		"not hex":       head + "zz\n",
		"other height":  strings.Replace(head, "13", "16", 1),
	} {
		if _, err := readBDF(strings.NewReader(source)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
