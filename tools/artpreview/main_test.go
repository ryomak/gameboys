package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/game"
)

func readImage(t *testing.T, path string) image.Image {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestTwoRunsWriteTheSameImages(t *testing.T) {
	first, second := filepath.Join(t.TempDir(), "new", "dir"), t.TempDir()
	for _, dir := range []string{first, second} {
		if err := run(dir); err != nil {
			t.Fatal(err)
		}
	}
	files, err := os.ReadDir(first)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		a, err := os.ReadFile(filepath.Join(first, file.Name()))
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(second, file.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a, b) {
			t.Errorf("%s: 2回の実行で違う画像になった", file.Name())
		}
	}
}

func TestEveryScreenIsWrittenInScreenSizeAndGBAColors(t *testing.T) {
	dir := t.TempDir()
	if err := run(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"title", "partner", "town", "grassland",
		"battle-message", "battle-command", "battle-moves3", "battle-moves4", "status",
	} {
		img := readImage(t, filepath.Join(dir, name+".png"))
		if size := img.Bounds().Size(); size != (image.Point{X: 240, Y: 160}) {
			t.Errorf("%s: 大きさが %v", name, size)
		}
		for y := 0; y < 160; y++ {
			for x := 0; x < 240; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				for _, v := range []uint8{uint8(r), uint8(g), uint8(b)} {
					if v&7 != v>>5 {
						t.Fatalf("%s (%d,%d): 色 %d は5bitで表せない", name, x, y, v)
					}
				}
			}
		}
	}
}

func TestScreensDifferFromEachOther(t *testing.T) {
	dir := t.TempDir()
	if err := run(dir); err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, scene := range game.PreviewScenes() {
		pix := string(readImage(t, filepath.Join(dir, scene.Name+".png")).(*image.Paletted).Pix)
		if other, ok := seen[pix]; ok {
			t.Errorf("%s と %s が同じ画面", scene.Name, other)
		}
		seen[pix] = scene.Name
	}
}

func TestWalkSheetsShowEveryUpdateOfOneCell(t *testing.T) {
	const frames = 5 // 歩く前と、1マス 16 画素を4画素ずつ進む4回
	dir := t.TempDir()
	if err := run(dir); err != nil {
		t.Fatal(err)
	}
	for d, name := range [field.DirectionCount]string{
		field.Down: "walk-down", field.Up: "walk-up", field.Left: "walk-left", field.Right: "walk-right",
	} {
		sheet := readImage(t, filepath.Join(dir, name+".png")).(*image.Paletted)
		if size := sheet.Bounds().Size(); size != (image.Point{X: frames * 240, Y: 160}) {
			t.Errorf("%s: 大きさが %v", name, size)
			continue
		}
		pictures := game.PreviewWalk(field.Direction(d))
		for i, p := range pictures {
			if !matches(sheet, p, i*240, 0) {
				t.Errorf("%s: %d 枚目が、その向きに歩く画面でない", name, i)
			}
			if i > 0 && bytes.Equal(p.Pix, pictures[i-1].Pix) {
				t.Errorf("%s: %d 枚目が前の画面と同じ", name, i)
			}
		}
	}
}

func TestMonsterSheetHasEverySpecies(t *testing.T) {
	dir := t.TempDir()
	if err := run(dir); err != nil {
		t.Fatal(err)
	}
	sheet := readImage(t, filepath.Join(dir, "monsters.png")).(*image.Paletted)
	for _, s := range battle.AllSpecies() {
		if !contains(sheet, game.PreviewMonster(s)) {
			t.Errorf("%s が写っていない", s.Name)
		}
	}
}

func contains(sheet *image.Paletted, p game.Picture) bool {
	for y := 0; y+p.Height <= sheet.Rect.Dy(); y++ {
		for x := 0; x+p.Width <= sheet.Rect.Dx(); x++ {
			if matches(sheet, p, x, y) {
				return true
			}
		}
	}
	return false
}

func matches(sheet *image.Paletted, p game.Picture, x, y int) bool {
	for row := 0; row < p.Height; row++ {
		start := (y+row)*sheet.Stride + x
		if !bytes.Equal(sheet.Pix[start:start+p.Width], p.Pix[row*p.Width:(row+1)*p.Width]) {
			return false
		}
	}
	return true
}
