// backgrounds は、物語の背景を描き、ROM 用のデータに変換する。
//
// 絵の元データは、このディレクトリの mansion.go、ship.go、kingdom.go にある描画手順。
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/story/background"
)

func main() {
	out := flag.String("out", "backgrounds.bin", "ROM 用データの出力先")
	preview := flag.String("preview", "", "確認用の PNG を書き出すディレクトリ。空なら書き出さない")
	flag.Parse()

	if err := run(*out, *preview); err != nil {
		log.Fatal(err)
	}
}

func run(out, preview string) error {
	data, err := encode(pictures())
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return fmt.Errorf("ROM 用データの書き出し: %w", err)
	}
	if preview == "" {
		return nil
	}
	for id, p := range pictures() {
		path := filepath.Join(preview, fmt.Sprintf("%02d.png", id))
		if err := writePNG(path, p); err != nil {
			return fmt.Errorf("確認用の PNG の書き出し: %w", err)
		}
	}
	return nil
}

// picture は1枚の絵。colors は暗い順でなくてもよいが、ぼかしは番号の隣り合う色の間で作る。
type picture struct {
	colors [background.Colors]rgb
	paint  func(p painter)
}

// rgb は GBA の色。各成分は 0〜31。
type rgb struct{ r, g, b uint8 }

// pictures は、背景の番号ごとの絵を返す。
func pictures() map[background.ID]picture {
	return map[background.ID]picture{
		background.MansionHall:      mansionHall(),
		background.MansionRoom:      mansionRoom(),
		background.MansionStairs:    mansionStairs(),
		background.MansionClockwork: mansionClockwork(),

		background.ShipCorridor: shipCorridor(),
		background.ShipCockpit:  shipCockpit(),
		background.ShipEngine:   shipEngine(),
		background.ShipSpace:    shipSpace(),
		background.ShipCargo:    shipCargo(),

		background.KingdomMeadow: kingdomMeadow(),
		background.KingdomCastle: kingdomCastle(),
		background.KingdomForest: kingdomForest(),
		background.KingdomCave:   kingdomCave(),
		background.KingdomSpring: kingdomSpring(),
	}
}

func (p picture) render() *canvas.Canvas {
	c := canvas.New()
	p.paint(painter{c})
	return c
}

// encode は、絵を background パッケージが読む並び（番号順）に変換する。
func encode(all map[background.ID]picture) ([]byte, error) {
	if len(all) != background.Count {
		return nil, fmt.Errorf("絵が %d 枚あり、一覧の %d と合わない", len(all), background.Count)
	}
	data := make([]byte, 0, len(all)*background.RecordSize)
	for id := background.ID(1); id.Valid(); id++ {
		p, ok := all[id]
		if !ok {
			return nil, fmt.Errorf("背景 %d の絵がない", id)
		}
		for _, c := range p.colors {
			if c.r > 31 || c.g > 31 || c.b > 31 {
				return nil, fmt.Errorf("背景 %d: 色 %v が範囲の外にある", id, c)
			}
			data = binary.LittleEndian.AppendUint16(data, uint16(c.r)|uint16(c.g)<<5|uint16(c.b)<<10)
		}
		pix := p.render().Pix
		for i, c := range pix {
			if c >= background.Colors {
				return nil, fmt.Errorf("背景 %d: 画素 %d が8色の外にある", id, i)
			}
		}
		for i := 0; i < len(pix); i += 8 {
			for n := i; n < i+4; n++ {
				data = append(data, pix[n]|pix[n+4]<<4)
			}
		}
	}
	return data, nil
}

func writePNG(path string, p picture) error {
	palette := make(color.Palette, 0, background.Colors)
	for _, c := range p.colors {
		palette = append(palette, color.RGBA{c.r<<3 | c.r>>2, c.g<<3 | c.g>>2, c.b<<3 | c.b>>2, 255})
	}
	img := image.NewPaletted(image.Rect(0, 0, canvas.Width, canvas.Height), palette)
	copy(img.Pix, p.render().Pix[:])

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
