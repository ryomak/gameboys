package game

import "github.com/ryomak/gameboys/common/canvas"

// drawing は、文字で書いた絵。1文字が1画素で、左上から行ごとに並べる。
//
// パッケージ変数に置くと IWRAM に写されることがあるので、呼ばれるたびに返す関数で書く。
// 文字列は ROM に残り、色番号に直した絵だけがヒープ（EWRAM）に置かれる。
type drawing struct {
	width, height int
	colors        *symbolColors
	dots          string
}

// symbolColors は、1つの絵の中での、文字ごとの色番号。'.' は透過色なので書かない。
type symbolColors [128]uint8

// pixels は、絵を色番号に直す。
func (d drawing) pixels() []uint8 {
	pix := make([]uint8, len(d.dots))
	d.decode(pix)
	return pix
}

// decode は、絵を色番号に直して pix に書く。書き間違えた絵は、直したときに止めて知らせる。
func (d drawing) decode(pix []uint8) {
	if len(d.dots) != d.width*d.height || len(pix) != len(d.dots) {
		panic("drawing: the size does not match the dots")
	}
	for i := range pix {
		symbol := d.dots[i]
		if symbol == '.' {
			pix[i] = colorNone
			continue
		}
		pix[i] = d.colors[symbol]
		if pix[i] == colorNone {
			panic("drawing: no color for " + string(rune(symbol)))
		}
	}
}

func (d drawing) image() canvas.Image {
	return canvas.Image{Width: d.width, Height: d.height, Transparent: colorNone, Pix: d.pixels()}
}

// mirror は、img の左右を返す。
//
// GBA には割り算の命令がない。画素ごとに剰余で横の位置を求めると、とても遅いので、行ごとに回す。
func mirror(img canvas.Image) {
	for start := 0; start < len(img.Pix); start += img.Width {
		row := img.Pix[start : start+img.Width]
		for left, right := 0, len(row)-1; left < right; left, right = left+1, right-1 {
			row[left], row[right] = row[right], row[left]
		}
	}
}
