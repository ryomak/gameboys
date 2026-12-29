// artpreview は、monster の画面と絵を PNG に書き出す開発用の道具。
// 絵の大きさと色数の表を、Markdown で標準出力に出す。
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/game"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("artpreview: ")
	out := flag.String("out", "", "PNG を書き出すディレクトリ。なければ作る")
	flag.Parse()
	if *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*out); err != nil {
		log.Fatal(err)
	}
	printArt(os.Stdout)
}

func run(out string) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for _, scene := range game.PreviewScenes() {
		if err := write(out, scene.Name, grid([]game.Picture{scene}, 1)); err != nil {
			return err
		}
	}

	var cards []game.Picture
	for _, s := range battle.AllSpecies() {
		cards = append(cards, game.PreviewMonster(s))
	}
	if err := write(out, "monsters", grid(cards, 4)); err != nil {
		return err
	}

	for d, name := range [field.DirectionCount]string{
		field.Down: "walk-down", field.Up: "walk-up", field.Left: "walk-left", field.Right: "walk-right",
	} {
		frames := game.PreviewWalk(field.Direction(d))
		if err := write(out, name, grid(frames, len(frames))); err != nil {
			return err
		}
	}
	return nil
}

// grid は、同じ大きさの絵を columns 列に並べた1枚を返す。
func grid(pictures []game.Picture, columns int) *image.Paletted {
	width, height := pictures[0].Width, pictures[0].Height
	rows := (len(pictures) + columns - 1) / columns
	sheet := image.NewPaletted(image.Rect(0, 0, width*columns, height*rows), gbaPalette())
	for i, p := range pictures {
		left, top := i%columns*width, i/columns*height
		for y := 0; y < height; y++ {
			copy(sheet.Pix[(top+y)*sheet.Stride+left:], p.Pix[y*width:(y+1)*width])
		}
	}
	return sheet
}

// gbaPalette は、game.Palette を GBA で表示される色に丸める。
func gbaPalette() color.Palette {
	colors := make(color.Palette, len(game.Palette))
	for i, c := range game.Palette {
		colors[i] = color.RGBA{R: gbaLevel(c[0]), G: gbaLevel(c[1]), B: gbaLevel(c[2]), A: 255}
	}
	return colors
}

// gbaLevel は、下位3bitを捨てた5bitの明るさを、mGBA の画面と同じ式で8bitに戻す。
func gbaLevel(v uint8) uint8 {
	return v&^7 | v>>5
}

func write(dir, name string, img image.Image) error {
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		return err
	}
	if err := png.Encode(file, img); err != nil {
		file.Close()
		return fmt.Errorf("%s: %w", file.Name(), err)
	}
	return file.Close()
}

func printArt(w io.Writer) {
	fmt.Fprintln(w, "| 絵 | 大きさ | 色数 |")
	fmt.Fprintln(w, "|---|---|---|")
	for _, p := range game.PreviewArt() {
		fmt.Fprintf(w, "| %s | %dx%d | %d |\n", p.Name, p.Width, p.Height, colorCount(p))
	}
}

// colorCount は、透過色を除いて、画面で見分けられる色の数を返す。
func colorCount(p game.Picture) int {
	palette, used := gbaPalette(), map[color.Color]bool{}
	for _, c := range p.Pix {
		if c != p.Transparent {
			used[palette[c]] = true
		}
	}
	return len(used)
}
