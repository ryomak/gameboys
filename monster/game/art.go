package game

import "github.com/ryomak/gameboys/common/canvas"

const (
	colorNone = iota // 透過色
	colorSky
	colorGrass
	colorTuft
	colorOutline
	colorBody
	colorEye
	colorWindow
	colorText
)

// Palette は色番号ごとの RGB（各 0〜255）。
var Palette = [...][3]uint8{
	colorNone:    {0, 0, 0},
	colorSky:     {136, 200, 248},
	colorGrass:   {120, 200, 80},
	colorTuft:    {64, 144, 56},
	colorOutline: {40, 32, 56},
	colorBody:    {232, 96, 88},
	colorEye:     {248, 248, 248},
	colorWindow:  {24, 32, 72},
	colorText:    {248, 248, 248},
}

var monster = newMonster()

func newMonster() canvas.Image {
	const (
		n = colorNone
		o = colorOutline
		b = colorBody
		e = colorEye
	)
	return canvas.Image{
		Width: 16, Height: 16, Transparent: colorNone,
		Pix: []uint8{
			n, n, o, n, n, n, n, n, n, n, n, n, n, o, n, n,
			n, o, b, o, n, n, n, n, n, n, n, n, o, b, o, n,
			n, o, b, b, o, n, n, n, n, n, n, o, b, b, o, n,
			n, o, b, b, b, o, o, o, o, o, o, b, b, b, o, n,
			n, n, o, b, b, b, b, b, b, b, b, b, b, o, n, n,
			n, o, b, b, b, b, b, b, b, b, b, b, b, b, o, n,
			n, o, b, b, e, e, b, b, b, b, e, e, b, b, o, n,
			o, b, b, b, e, o, b, b, b, b, o, e, b, b, b, o,
			o, b, b, b, e, o, b, b, b, b, o, e, b, b, b, o,
			o, b, b, b, b, b, b, b, b, b, b, b, b, b, b, o,
			o, b, b, b, b, o, b, b, b, b, o, b, b, b, b, o,
			n, o, b, b, b, b, o, o, o, o, b, b, b, b, o, n,
			n, o, b, b, b, b, b, b, b, b, b, b, b, b, o, n,
			n, n, o, b, b, b, b, b, b, b, b, b, b, o, n, n,
			n, o, b, b, b, o, o, o, o, o, o, b, b, b, o, n,
			n, o, o, o, o, n, n, n, n, n, n, o, o, o, o, n,
		},
	}
}
