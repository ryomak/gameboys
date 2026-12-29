package game

import "github.com/ryomak/gameboys/common/canvas"

// drawing は、文字で書いた絵。1文字が1画素で、左上から行ごとに並べる。
//
// パッケージ変数に置くと IWRAM に写されることがあるので、呼ばれるたびに返す関数で書く。
// 文字列は ROM に残り、起動時に直した絵だけがヒープ（EWRAM）に置かれる。
type drawing struct {
	width, height int
	colors        *symbolColors
	dots          string
}

// symbolColors は、1つの絵の中での、文字ごとの色番号。'.' は透過色なので書かない。
type symbolColors [128]uint8

// pixels は、絵を色番号に直す。書き間違えた絵は、起動時に止めて知らせる。
func (d drawing) pixels() []uint8 {
	if len(d.dots) != d.width*d.height {
		panic("drawing: the size does not match the dots")
	}
	pix := make([]uint8, len(d.dots))
	for i := range pix {
		symbol := d.dots[i]
		if symbol == '.' {
			continue // make が 0（colorNone）で埋めている
		}
		pix[i] = d.colors[symbol]
		if pix[i] == colorNone {
			panic("drawing: no color for " + string(rune(symbol)))
		}
	}
	return pix
}

func (d drawing) image() canvas.Image {
	return canvas.Image{Width: d.width, Height: d.height, Transparent: colorNone, Pix: d.pixels()}
}

// mirrored は、左右を返した絵を返す。
//
// GBA には割り算の命令がない。画素ごとに剰余で横の位置を求めると、起動が数秒延びるので、行ごとに回す。
func mirrored(img canvas.Image) canvas.Image {
	pix := make([]uint8, len(img.Pix))
	for start := 0; start < len(pix); start += img.Width {
		for x := 0; x < img.Width; x++ {
			pix[start+x] = img.Pix[start+img.Width-1-x]
		}
	}
	img.Pix = pix
	return img
}
