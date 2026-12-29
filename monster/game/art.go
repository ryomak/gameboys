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
	colorPath
	colorPebble
	colorWater
	colorWave
	colorTrunk
	colorRoof
	colorRoofLine
	colorWall
	colorPetal
	colorSkin
	colorHair
	colorShirt
	colorHat
	colorOrange
	colorRust
	colorFlame
	colorDeepWater
	colorMint
	colorTeal
	colorShell
	colorGauge
	colorHPHigh
	colorHPHalf
	colorHPLow
	colorMoss
	colorPine
	colorLilac
	colorViolet
	colorCaveFloor
	colorCaveShade
	colorRock
	colorDeepRock
	colorCrystal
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

	colorPath:     {224, 200, 144},
	colorPebble:   {192, 160, 104},
	colorWater:    {72, 136, 224},
	colorWave:     {152, 200, 248},
	colorTrunk:    {128, 80, 48},
	colorRoof:     {200, 88, 72},
	colorRoofLine: {144, 56, 56},
	colorWall:     {240, 224, 192},
	colorPetal:    {248, 152, 184},
	colorSkin:     {248, 208, 168},
	colorHair:     {96, 56, 40},
	colorShirt:    {56, 104, 184},
	colorHat:      {240, 208, 88},

	colorOrange:    {240, 136, 56},
	colorRust:      {200, 88, 40},
	colorFlame:     {224, 56, 40},
	colorDeepWater: {48, 88, 168},
	colorMint:      {168, 224, 200},
	colorTeal:      {96, 176, 160},
	colorShell:     {168, 120, 80},
	colorGauge:     {80, 88, 128},
	colorHPHigh:    {104, 216, 104},
	colorHPHalf:    {248, 200, 64},
	colorHPLow:     {240, 80, 72},

	colorMoss:   {88, 168, 96},
	colorPine:   {32, 96, 72},
	colorLilac:  {192, 160, 232},
	colorViolet: {136, 96, 192},

	colorCaveFloor: {144, 128, 136},
	colorCaveShade: {112, 96, 112},
	colorRock:      {104, 96, 128},
	colorDeepRock:  {64, 56, 88},
	colorCrystal:   {128, 232, 240},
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
