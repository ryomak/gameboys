package canvas

import (
	"math"
	"testing"
)

const background = 9

// expectPixels は、painted が色を返した画素だけが変わり、残りは背景のままであることを確かめる。
func expectPixels(t *testing.T, c *Canvas, painted func(x, y int) (uint8, bool)) {
	t.Helper()
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			want, ok := painted(x, y)
			if !ok {
				want = background
			}
			if got := c.Pix[y*Width+x]; got != want {
				t.Fatalf("(%d,%d) = %d, want %d", x, y, got, want)
			}
		}
	}
}

func newFilled() *Canvas {
	c := New()
	c.Clear(background)
	return c
}

func TestClearFillsEveryPixel(t *testing.T) {
	expectPixels(t, newFilled(), func(x, y int) (uint8, bool) { return 0, false })
}

func TestSetPixelChangesOnlyThatPixel(t *testing.T) {
	for _, p := range [][2]int{{0, 0}, {1, 0}, {101, 7}, {239, 159}} {
		c := newFilled()
		c.SetPixel(p[0], p[1], 5)
		expectPixels(t, c, func(x, y int) (uint8, bool) { return 5, x == p[0] && y == p[1] })
	}
}

func TestSetPixelOutsideIsIgnored(t *testing.T) {
	c := newFilled()
	for _, p := range [][2]int{{-1, 5}, {Width, 5}, {5, -1}, {5, Height}, {math.MinInt, 0}, {0, math.MaxInt}} {
		c.SetPixel(p[0], p[1], 5)
	}
	expectPixels(t, c, func(x, y int) (uint8, bool) { return 0, false })
}

func TestFillRectDrawsOnlyVisiblePart(t *testing.T) {
	tests := []struct {
		name                   string
		x, y, w, h             int
		left, top, right, down int // 塗られるはずの範囲（right と down は含まない）
	}{
		{"inside at odd x", 3, 2, 5, 4, 3, 2, 8, 6},
		{"single pixel", 7, 7, 1, 1, 7, 7, 8, 8},
		{"across top left", -3, -2, 5, 4, 0, 0, 2, 2},
		{"across bottom right", 237, 158, 10, 10, 237, 158, 240, 160},
		{"larger than screen", -5, -5, 500, 500, 0, 0, 240, 160},
		{"left of screen", -5, 0, 5, 5, 0, 0, 0, 0},
		{"right of screen", 240, 0, 5, 5, 0, 0, 0, 0},
		{"above screen", 0, -5, 5, 5, 0, 0, 0, 0},
		{"below screen", 0, 160, 5, 5, 0, 0, 0, 0},
		{"zero width", 5, 5, 0, 5, 0, 0, 0, 0},
		{"negative size", 5, 5, -3, -3, 0, 0, 0, 0},
		{"huge size", 238, 158, math.MaxInt, math.MaxInt, 238, 158, 240, 160},
		{"extreme negative", math.MinInt, math.MinInt, -1, -1, 0, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newFilled()
			c.FillRect(tt.x, tt.y, tt.w, tt.h, 5)
			expectPixels(t, c, func(x, y int) (uint8, bool) {
				return 5, x >= tt.left && x < tt.right && y >= tt.top && y < tt.down
			})
		})
	}
}

func TestDrawImageClipsAndKeepsBackgroundUnderTransparentPixels(t *testing.T) {
	const transparent = 7
	img := &Image{
		Width: 3, Height: 2, Transparent: transparent,
		Pix: []uint8{
			1, transparent, 0,
			transparent, 4, 5,
		},
	}
	for _, p := range [][2]int{
		{11, 21}, {-1, -1}, {-2, 5}, {238, 159}, {239, -1}, {-1, 159},
		{-3, 0}, {240, 0}, {0, -2}, {0, 160}, {math.MinInt, 0}, {math.MaxInt, 0},
	} {
		c := newFilled()
		c.DrawImage(img, p[0], p[1])
		expectPixels(t, c, func(x, y int) (uint8, bool) {
			ix, iy := x-p[0], y-p[1]
			if ix < 0 || ix >= img.Width || iy < 0 || iy >= img.Height {
				return 0, false
			}
			v := img.Pix[iy*img.Width+ix]
			return v, v != transparent
		})
	}
}

func TestDrawTileMatchesDrawImage(t *testing.T) {
	pix := make([]uint8, TileSize*TileSize)
	for i := range pix {
		pix[i] = uint8(i%251 + 1)
	}
	tile := NewTile(pix)
	img := Image{Width: TileSize, Height: TileSize, Pix: pix}
	for name, at := range map[string][2]int{
		"inside": {20, 30}, "top left": {-4, -5}, "bottom right": {Width - 12, Height - 3},
		"left of screen": {-TileSize, 0}, "right of screen": {Width, 0},
		"one word on the left": {-12, 8}, "two words on the right": {Width - 8, -6},
		"above screen": {0, -TileSize}, "below screen": {0, Height},
	} {
		t.Run(name, func(t *testing.T) {
			got, want := New(), New()
			got.DrawTile(&tile, at[0], at[1])
			want.DrawImage(&img, at[0], at[1])
			if got.Pix != want.Pix {
				t.Fatalf("DrawTile at %v differs from DrawImage", at)
			}
		})
	}
}
