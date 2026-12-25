package text

import "github.com/ryomak/gameboys/common/canvas"

// Draw は左上を (x, y) に合わせて s を描く。改行で次の行の先頭に移る。画面外の部分は描かない。
// 収録されていない文字は、見て気づけるように四角で描く。
func (f *Font) Draw(c *canvas.Canvas, s string, x, y int, color uint8) {
	left := x
	for _, r := range s {
		if r == '\n' {
			x = left
			y += LineHeight
			continue
		}
		x += f.DrawRune(c, r, x, y, color)
	}
}

// DrawRune は1文字を描き、次の文字までの幅を返す。
func (f *Font) DrawRune(c *canvas.Canvas, r rune, x, y int, color uint8) int {
	glyph := f.find(r)
	if glyph == "" {
		drawFrame(c, x, y, missingWidth-1, GlyphHeight-1, color)
		return missingWidth
	}
	for row := 0; row < GlyphHeight; row++ {
		bits := uint16(glyph[headerSize+row*2])<<8 | uint16(glyph[headerSize+row*2+1])
		for px := x; bits != 0; px++ {
			if bits&0x8000 != 0 {
				c.SetPixel(px, y+row, color)
			}
			bits <<= 1
		}
	}
	return int(glyph[2])
}

const (
	boxPaddingX = 6
	boxPaddingY = 5
)

// Box は文章枠。大きさは枠線を含む。
type Box struct {
	X, Y, Width, Height int
	Border, Fill, Ink   uint8
}

// Pages は、枠に収まるように s を折り返し、枠の行数ごとに分ける。
func (b Box) Pages(f *Font, s string) [][]string {
	rows := (b.Height - 2*boxPaddingY + LineHeight - GlyphHeight) / LineHeight
	return Pages(f.Wrap(s, b.Width-2*boxPaddingX), rows)
}

// Draw は枠と、Pages で分けた1ページ分の行を描く。
func (b Box) Draw(c *canvas.Canvas, f *Font, lines []string) {
	c.FillRect(b.X, b.Y, b.Width, b.Height, b.Fill)
	drawFrame(c, b.X, b.Y, b.Width, b.Height, b.Border)
	for i, line := range lines {
		f.Draw(c, line, b.X+boxPaddingX, b.Y+boxPaddingY+i*LineHeight, b.Ink)
	}
}

func drawFrame(c *canvas.Canvas, x, y, width, height int, color uint8) {
	c.FillRect(x, y, width, 1, color)
	c.FillRect(x, y+height-1, width, 1, color)
	c.FillRect(x, y, 1, height, color)
	c.FillRect(x+width-1, y, 1, height, color)
}
