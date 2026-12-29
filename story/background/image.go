package background

import (
	_ "embed"
	"unsafe"

	"github.com/ryomak/gameboys/common/canvas"
)

// 1つの背景は8色で、文字の下に敷く暗い色を同じ数だけ持つ。合わせて16色で、パレット1本になる。
//
// 背景ごとに別のパレットを割り当てて最初にすべて書いておくので、背景を替えるときに色を書き換えない。
// 最初の2本（0〜31）は文字と枠の色（graphics.InitMode4Palette）が使う。
const (
	Colors     = 8
	DimBit     = 8 // 色番号のこのビットを立てると、同じ色の暗いほうになる
	PaletteLen = 16

	firstPalette = 2
)

// ROM のデータは、背景ごとに、8色（リトルエンディアンの15ビット）、画素の順に並ぶ。
// 画素は8つを4バイトに詰める。n バイト目は、下位4ビットが n 番目、上位4ビットが n+4 番目の画素。
// 4画素を32ビットの演算1回で取り出せるので、画面1枚を短い時間で広げられる。
const (
	colorBytes = Colors * 2
	pixelBytes = canvas.Width * canvas.Height / 2
	RecordSize = colorBytes + pixelBytes
)

// 文字列なら TinyGo が中身を ROM に置く。[]byte にすると RAM へ写される。
//
//go:embed backgrounds.bin
var data string

// Draw は id の絵を c の全体に描く。一覧にない番号なら、何も描かずに false を返す。
func Draw(c *canvas.Canvas, id ID) bool {
	if !id.Valid() {
		return false
	}
	const lowNibbles = 0x0F0F0F0F
	base := uint32(FirstColor(id)) * 0x01010101
	pixels := record(id)[colorBytes:]
	// canvas.Canvas は、Pix を4バイト境界に置くことを約束している。
	words := unsafe.Slice((*uint32)(unsafe.Pointer(&c.Pix)), len(c.Pix)/4)
	for len(pixels) >= 4 && len(words) >= 2 {
		packed := uint32(pixels[0]) | uint32(pixels[1])<<8 | uint32(pixels[2])<<16 | uint32(pixels[3])<<24
		words[0] = base | packed&lowNibbles
		words[1] = base | packed>>4&lowNibbles
		pixels, words = pixels[4:], words[2:]
	}
	return true
}

// FirstColor は、id の背景が使う最初の色番号を返す。id は有効な番号に限る。
func FirstColor(id ID) uint8 {
	return uint8((firstPalette + int(id) - 1) * PaletteLen)
}

// Palette は、FirstColor(id) から並べる16色を返す。id は有効な番号に限る。
func Palette(id ID) [PaletteLen]uint16 {
	var palette [PaletteLen]uint16
	colors := record(id)
	for i := 0; i < Colors; i++ {
		color := uint16(colors[i*2]) | uint16(colors[i*2+1])<<8
		palette[i] = color
		palette[i|DimBit] = dim(color)
	}
	return palette
}

func record(id ID) string {
	start := (int(id) - 1) * RecordSize
	return data[start : start+RecordSize]
}

// dim は、白い文字が読める暗さまで落とした色を返す。
func dim(color uint16) uint16 {
	var dimmed uint16
	for shift := 0; shift < 15; shift += 5 {
		dimmed |= (color >> shift & 31 * 3 / 8) << shift
	}
	return dimmed
}
