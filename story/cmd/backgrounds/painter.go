package main

import (
	"math"

	"github.com/ryomak/gameboys/common/canvas"
)

const (
	width  = canvas.Width
	height = canvas.Height
)

// painter は、ドット絵を描く道具。色は 0〜7 の番号で、画面の外は描かない。
type painter struct{ *canvas.Canvas }

type point struct{ x, y int }

// bayer は、隣り合う2色を網目に混ぜて中間の明るさを作るための表。
var bayer = [4][4]float64{
	{0, 8, 2, 10},
	{12, 4, 14, 6},
	{3, 11, 1, 9},
	{15, 7, 13, 5},
}

// blend は、level の小数部分に応じて、level の前後の色番号のどちらかを選ぶ。
func blend(x, y int, level float64) uint8 {
	threshold := (bayer[y&3][x&3] + 0.5) / 16
	return uint8(max(0, math.Floor(level+threshold)))
}

// shade は、範囲の各点を level が返す明るさで塗る。
func (p painter) shade(x, y, w, h int, level func(x, y int) float64) {
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			p.SetPixel(px, py, blend(px, py, level(px, py)))
		}
	}
}

// vertical は、上が from、下が to になるぼかしを塗る。
func (p painter) vertical(x, y, w, h int, from, to float64) {
	p.shade(x, y, w, h, func(_, py int) float64 {
		return from + (to-from)*float64(py-y)/float64(h)
	})
}

// polygon は、points を順に結んだ形を塗る。
func (p painter) polygon(color uint8, points ...point) {
	p.within(points, func(x, y int) { p.SetPixel(x, y, color) })
}

// polygonShade は、points を順に結んだ形を level の明るさで塗る。
func (p painter) polygonShade(level func(x, y int) float64, points ...point) {
	p.within(points, func(x, y int) { p.SetPixel(x, y, blend(x, y, level(x, y))) })
}

func (p painter) within(points []point, visit func(x, y int)) {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if inside(points, float64(x)+0.5, float64(y)+0.5) {
				visit(x, y)
			}
		}
	}
}

func inside(points []point, x, y float64) bool {
	in := false
	for i, a := range points {
		b := points[(i+1)%len(points)]
		ax, ay, bx, by := float64(a.x), float64(a.y), float64(b.x), float64(b.y)
		if (ay > y) != (by > y) && x < (bx-ax)*(y-ay)/(by-ay)+ax {
			in = !in
		}
	}
	return in
}

// ellipse は、中心 (cx, cy)、半径 rx と ry の楕円を塗る。
func (p painter) ellipse(cx, cy, rx, ry int, color uint8) {
	p.ball(cx, cy, rx, ry, func(float64, int, int) float64 { return float64(color) })
}

// ball は楕円を塗る。level には、中心を 0、ふちを 1 とする距離と座標を渡す。
func (p painter) ball(cx, cy, rx, ry int, level func(distance float64, x, y int) float64) {
	for y := cy - ry; y <= cy+ry; y++ {
		for x := cx - rx; x <= cx+rx; x++ {
			d := math.Hypot(float64(x-cx)/(float64(rx)+0.5), float64(y-cy)/(float64(ry)+0.5))
			if d <= 1 {
				p.SetPixel(x, y, blend(x, y, level(d, x, y)))
			}
		}
	}
}

// ring は、太さ thick の円の輪を描く。
func (p painter) ring(cx, cy, radius, thick int, color uint8) {
	for y := cy - radius; y <= cy+radius; y++ {
		for x := cx - radius; x <= cx+radius; x++ {
			d := math.Hypot(float64(x-cx), float64(y-cy))
			if d <= float64(radius)+0.3 && d > float64(radius-thick)+0.3 {
				p.SetPixel(x, y, color)
			}
		}
	}
}

// line は、太さ thick の直線を引く。
func (p painter) line(x0, y0, x1, y1, thick int, color uint8) {
	steps := max(abs(x1-x0), abs(y1-y0), 1)
	for i := 0; i <= steps; i++ {
		x := x0 + int(math.Round(float64((x1-x0)*i)/float64(steps)))
		y := y0 + int(math.Round(float64((y1-y0)*i)/float64(steps)))
		p.FillRect(x-thick/2, y-thick/2, thick, thick, color)
	}
}

// glow は、中心に近い点ほど色番号を大きくして、明かりに照らされたように見せる。
// limit より大きい番号の色は変えない。strength は中心で加える段数。
func (p painter) glow(cx, cy, rx, ry int, strength float64, limit uint8) {
	for y := max(0, cy-ry); y <= min(height-1, cy+ry); y++ {
		for x := max(0, cx-rx); x <= min(width-1, cx+rx); x++ {
			d := math.Hypot(float64(x-cx)/float64(rx), float64(y-cy)/float64(ry))
			now := p.Pix[y*width+x]
			if d < 1 && now <= limit {
				p.SetPixel(x, y, min(limit, blend(x, y, float64(now)+strength*(1-d))))
			}
		}
	}
}

// gear は、中心に穴のある歯車を塗る。
func (p painter) gear(cx, cy, radius, teeth int, turn float64, face, edge uint8) {
	for y := cy - radius - 5; y <= cy+radius+5; y++ {
		for x := cx - radius - 5; x <= cx+radius+5; x++ {
			dx, dy := float64(x-cx), float64(y-cy)
			d := math.Hypot(dx, dy)
			angle := math.Atan2(dy, dx) + turn
			reach := float64(radius)
			if math.Sin(angle*float64(teeth)) > 0 {
				reach += max(3, float64(radius)/8)
			}
			spoke := math.Abs(math.Sin(angle*2.5))*d < float64(radius)/9
			rim := d > float64(radius)*0.72
			hub := d < float64(radius)*0.28 && d > float64(radius)*0.1
			switch {
			case d > reach || !(rim || hub || spoke):
			case d > reach-1.5 || rim && d < float64(radius)*0.72+1.2:
				p.SetPixel(x, y, edge)
			default:
				p.SetPixel(x, y, face)
			}
		}
	}
}

// scatter は、毎回同じになる乱数で count 個の点を選び、visit に渡す。
// roll は 0〜255 の値で、点ごとに大きさや色を変えるのに使う。
func scatter(seed uint32, count, x, y, w, h int, visit func(x, y, roll int)) {
	next := func(n int) int {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		return int(seed>>8) % n
	}
	for i := 0; i < count; i++ {
		px, py := x+next(w), y+next(h)
		visit(px, py, next(256))
	}
}

func abs(n int) int { return max(n, -n) }
