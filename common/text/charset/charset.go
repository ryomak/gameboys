// Package charset は、ゲームのソースから画面に出しうる文字を集める。
// 開発用の道具とテストから使う。ゲーム本体からは使わない。
package charset

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

// Collect は、dir 以下の Go ソースの文字列と文字のリテラルに出てくる文字と、最初に見つけた位置を返す。
// 改行、テスト、生成されたファイル、import のパスは対象にしない。
func Collect(dir string) (map[rune]token.Position, error) {
	found := map[rune]token.Position{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		return collectFile(path, found)
	})
	return found, err
}

func collectFile(path string, found map[rune]token.Position) error {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, path, nil, parser.ParseComments)
	if err != nil {
		return err
	}
	if ast.IsGenerated(file) {
		return nil
	}
	ast.Inspect(file, func(node ast.Node) bool {
		if _, ok := node.(*ast.ImportSpec); ok {
			return false
		}
		literal, ok := node.(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING && literal.Kind != token.CHAR {
			return true
		}
		var value string
		if value, err = strconv.Unquote(literal.Value); err != nil {
			return false
		}
		for _, r := range value {
			if _, seen := found[r]; !seen && r != '\n' {
				found[r] = files.Position(literal.Pos())
			}
		}
		return true
	})
	return err
}
