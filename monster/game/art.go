package game

// _ は空いた番号。後ろの番号を動かさないために残す。
const (
	colorNone = iota // 透過色
	colorSky
	colorGrass
	colorTuft
	colorOutline
	_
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
	_
	colorFlame
	colorDeepWater
	_
	_
	colorShell
	colorGauge
	colorHPHigh
	colorHPHalf
	colorHPLow
	colorMoss
	colorPine
	colorLilac
	colorViolet

	// モンスターの陰影の色。色ごとに、輪郭、暗部、中間、明部、つやの順に並べる。
	// 使い方は monster/docs/monster-art.md にある。
	colorRedLine
	colorRedDark
	colorRedMid
	colorRedLight
	colorRedShine

	colorYellowLine
	colorYellowDark
	colorYellowMid
	colorYellowLight
	colorYellowShine

	colorCreamLine
	colorCreamDark
	colorCreamMid
	colorCreamLight
	colorCreamShine

	colorBlueLine
	colorBlueDark
	colorBlueMid
	colorBlueLight
	colorBlueShine

	colorAquaLine
	colorAquaDark
	colorAquaMid
	colorAquaLight
	colorAquaShine

	colorGreenLine
	colorGreenDark
	colorGreenMid
	colorGreenLight
	colorGreenShine

	colorBrownLine
	colorBrownDark
	colorBrownMid
	colorBrownLight
	colorBrownShine

	colorPinkLine
	colorPinkDark
	colorPinkMid
	colorPinkLight
	colorPinkShine

	// 地形の陰影の色。並べ方はモンスターの色と同じ。使い方は monster/docs/terrain-art.md にある。
	colorMeadowLine
	colorMeadowDark
	colorMeadowMid
	colorMeadowLight
	colorMeadowShine

	colorSandLine
	colorSandDark
	colorSandMid
	colorSandLight
	colorSandShine

	colorCaveFloor
	colorCaveShade
	colorRock
	colorDeepRock
	colorCrystal

	// モンスターの陰影の色の続き。並べ方は上と同じ。
	colorVioletLine
	colorVioletDark
	colorVioletMid
	colorVioletLight
	colorVioletShine

	colorStoneLine
	colorStoneDark
	colorStoneMid
	colorStoneLight
	colorStoneShine

	colorCloudLine
	colorCloudDark
	colorCloudMid
	colorCloudLight
	colorCloudShine
)

// Palette は色番号ごとの RGB（各 0〜255）。
var Palette = [...][3]uint8{
	colorNone:    {0, 0, 0},
	colorSky:     {136, 200, 248},
	colorGrass:   {120, 200, 80},
	colorTuft:    {64, 144, 56},
	colorOutline: {40, 32, 56},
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
	colorFlame:     {224, 56, 40},
	colorDeepWater: {48, 88, 168},
	colorShell:     {168, 120, 80},
	colorGauge:     {80, 88, 128},
	colorHPHigh:    {104, 216, 104},
	colorHPHalf:    {248, 200, 64},
	colorHPLow:     {240, 80, 72},

	colorMoss:   {88, 168, 96},
	colorPine:   {32, 96, 72},
	colorLilac:  {192, 160, 232},
	colorViolet: {136, 96, 192},

	colorRedLine:  {96, 24, 40},
	colorRedDark:  {176, 48, 40},
	colorRedMid:   {232, 104, 40},
	colorRedLight: {248, 152, 64},
	colorRedShine: {248, 200, 120},

	colorYellowLine:  {144, 64, 16},
	colorYellowDark:  {216, 120, 24},
	colorYellowMid:   {248, 184, 40},
	colorYellowLight: {248, 224, 88},
	colorYellowShine: {248, 248, 184},

	colorCreamLine:  {104, 72, 72},
	colorCreamDark:  {192, 144, 120},
	colorCreamMid:   {232, 200, 160},
	colorCreamLight: {248, 232, 200},
	colorCreamShine: {248, 248, 232},

	colorBlueLine:  {24, 32, 104},
	colorBlueDark:  {40, 72, 168},
	colorBlueMid:   {56, 120, 216},
	colorBlueLight: {104, 176, 240},
	colorBlueShine: {200, 232, 248},

	colorAquaLine:  {16, 64, 104},
	colorAquaDark:  {40, 120, 160},
	colorAquaMid:   {88, 184, 208},
	colorAquaLight: {152, 224, 224},
	colorAquaShine: {224, 248, 240},

	colorGreenLine:  {16, 56, 48},
	colorGreenDark:  {32, 104, 56},
	colorGreenMid:   {64, 152, 64},
	colorGreenLight: {128, 200, 72},
	colorGreenShine: {192, 232, 120},

	colorBrownLine:  {64, 32, 32},
	colorBrownDark:  {112, 64, 40},
	colorBrownMid:   {160, 104, 56},
	colorBrownLight: {200, 144, 80},
	colorBrownShine: {232, 192, 128},

	colorPinkLine:  {120, 24, 72},
	colorPinkDark:  {192, 64, 112},
	colorPinkMid:   {232, 112, 152},
	colorPinkLight: {248, 168, 192},
	colorPinkShine: {248, 216, 224},

	colorMeadowLine:  {40, 104, 64},
	colorMeadowDark:  {80, 160, 72},
	colorMeadowMid:   {112, 192, 80},
	colorMeadowLight: {144, 208, 96},
	colorMeadowShine: {184, 232, 120},

	colorSandLine:  {144, 104, 64},
	colorSandDark:  {192, 152, 96},
	colorSandMid:   {224, 192, 136},
	colorSandLight: {240, 216, 168},
	colorSandShine: {248, 232, 200},

	colorCaveFloor: {144, 128, 136},
	colorCaveShade: {112, 96, 112},
	colorRock:      {104, 96, 128},
	colorDeepRock:  {64, 56, 88},
	colorCrystal:   {128, 232, 240},

	colorVioletLine:  {56, 32, 96},
	colorVioletDark:  {96, 64, 152},
	colorVioletMid:   {144, 104, 208},
	colorVioletLight: {184, 152, 240},
	colorVioletShine: {224, 208, 248},

	colorStoneLine:  {40, 40, 64},
	colorStoneDark:  {80, 80, 112},
	colorStoneMid:   {120, 120, 152},
	colorStoneLight: {168, 168, 192},
	colorStoneShine: {216, 216, 232},

	colorCloudLine:  {72, 80, 128},
	colorCloudDark:  {144, 160, 208},
	colorCloudMid:   {200, 216, 240},
	colorCloudLight: {232, 240, 248},
	colorCloudShine: {248, 248, 248},
}
