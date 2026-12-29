package main

import "math"

// 宇宙船は、青みのある金属の色に、場所ごとの明かりの色を合わせる。

func shipCorridor() picture {
	return picture{
		colors: [8]rgb{{1, 1, 3}, {4, 4, 7}, {7, 7, 11}, {11, 11, 15}, {16, 16, 19}, {12, 2, 3}, {22, 4, 4}, {30, 13, 9}},
		paint: func(p painter) {
			for i := 0; i < 7; i++ {
				corridorFrame(p, i)
			}
			p.FillRect(106, 64, 29, 32, 1)
			p.FillRect(119, 64, 2, 32, 0)
			for i := 0; i < 4; i++ {
				scale := math.Pow(0.68, float64(i))
				y := 80 - int(56*scale)
				half := int(34 * scale)
				p.FillRect(120-half-2, y-1, half*2+4, max(3, int(9*scale)), 5)
				p.FillRect(120-half, y, half*2, max(2, int(6*scale)), 6)
				p.FillRect(120-half+2, y+1, half*2-4, max(1, int(3*scale)), 7)
			}
		},
	}
}

// corridorFrame は、奥へ小さくなる通路の、手前から i 番目の区切りを描く。
func corridorFrame(p painter, i int) {
	at := func(n float64) (halfW, halfH int) {
		scale := math.Pow(0.68, n)
		return int(132 * scale), int(94 * scale)
	}
	octagon := func(w, h int) []point {
		cut := w / 3
		return []point{
			{120 - w + cut, 80 - h}, {120 + w - cut, 80 - h}, {120 + w, 80 - h + cut}, {120 + w, 80 + h - cut},
			{120 + w - cut, 80 + h}, {120 - w + cut, 80 + h}, {120 - w, 80 + h - cut}, {120 - w, 80 - h + cut},
		}
	}
	w, h := at(float64(i))
	far := float64(i) * 0.22
	p.polygonShade(func(x, y int) float64 {
		switch {
		case y > 80+h*2/3:
			return 3 - far
		case y < 80-h*2/3:
			return 1.2 - far*0.5
		default:
			return 2.2 - far
		}
	}, octagon(w, h)...)
	rimW, rimH := at(float64(i) + 0.62)
	p.polygon(uint8(max(2, 4-i/2)), octagon(rimW, rimH)...)
	rimW, rimH = at(float64(i) + 0.74)
	p.polygon(0, octagon(rimW, rimH)...)
}

func shipCockpit() picture {
	return picture{
		colors: [8]rgb{{1, 1, 4}, {3, 4, 10}, {6, 6, 16}, {13, 8, 21}, {10, 19, 21}, {7, 9, 12}, {13, 16, 18}, {28, 22, 9}},
		paint: func(p painter) {
			nebula(p, 0, 0, width, 112, 150, 44)
			stars(p, 31, 90, 0, 112, 6)
			for _, x := range []int{0, 76, 156, 232} {
				slant := (x - 118) / 8
				p.polygon(5, point{x, 0}, point{x + 8, 0}, point{x + 8 + slant, 112}, point{x + slant, 112})
				p.line(x+1, 0, x+1+slant, 112, 1, 6)
			}
			p.FillRect(0, 14, width, 8, 5)
			p.FillRect(0, 21, width, 1, 6)
			cockpitConsole(p)
		},
	}
}

func cockpitConsole(p painter) {
	p.polygon(5, point{0, 100}, point{60, 110}, point{180, 110}, point{240, 100}, point{240, 160}, point{0, 160})
	p.line(0, 100, 60, 110, 2, 6)
	p.line(60, 110, 180, 110, 2, 6)
	p.line(180, 110, 240, 100, 2, 6)
	for _, x := range []int{14, 92, 170} {
		p.FillRect(x, 118, 56, 24, 6)
		p.FillRect(x+2, 120, 52, 20, 0)
		for i := 0; i < 48; i++ {
			y := 130 + int(6*math.Sin(float64(i+x)/5)*math.Cos(float64(i)/11))
			p.SetPixel(x+4+i, y, 4)
			p.SetPixel(x+4+i, 137, 1)
		}
	}
	for x := 8; x < width; x += 9 {
		color := uint8(4)
		if x%4 == 0 {
			color = 7
		}
		p.FillRect(x, 148, 5, 3, color)
	}
	p.polygon(0, point{98, 160}, point{102, 134}, point{138, 134}, point{142, 160})
	p.line(102, 134, 138, 134, 1, 6)
}

// nebula は、(cx, cy) を中心にうず巻くもやを、色番号 0〜4 で塗る。
func nebula(p painter, x, y, w, h, cx, cy int) {
	p.shade(x, y, w, h, func(px, py int) float64 {
		dx, dy := float64(px-cx), float64(py-cy)*1.7
		d := math.Hypot(dx, dy)
		swirl := math.Sin(math.Atan2(dy, dx)*2+d/19) + 0.5*math.Sin(dx/13+dy/21)
		return max(0, min(4, 4.6-d/27+swirl*0.8))
	})
}

func stars(p painter, seed uint32, count, y, h int, bright uint8) {
	scatter(seed, count, 0, y, width, h, func(px, py, roll int) {
		p.SetPixel(px, py, bright)
		if roll < 24 {
			p.FillRect(px-1, py, 3, 1, bright)
			p.FillRect(px, py-1, 1, 3, bright)
		}
	})
}

func shipEngine() picture {
	return picture{
		colors: [8]rgb{{2, 1, 2}, {5, 4, 6}, {9, 8, 10}, {14, 12, 13}, {18, 6, 2}, {25, 12, 3}, {29, 20, 6}, {29, 27, 17}},
		paint: func(p painter) {
			p.vertical(0, 0, width, height, 1.4, 0.6)
			for x := 10; x < width; x += 26 {
				p.FillRect(x, 0, 2, 130, 0)
			}
			for i, y := range []int{34, 58, 98} {
				pipe(p, 0, y, 88, 12-i*2)
				pipe(p, 152, y+6, 88, 12-i*2)
			}
			uprightPipe(p, 26, 13)
			uprightPipe(p, 204, 15)
			reactor(p)
			p.shade(0, 138, width, 22, func(x, y int) float64 {
				return 2.6 - math.Abs(float64(x-120))/70 - float64((x/10+y/5)%2)*0.6
			})
			p.FillRect(0, 137, width, 2, 3)
		},
	}
}

func pipe(p painter, x, y, w, thick int) {
	p.shade(x, y, w, thick, func(_, py int) float64 {
		return min(3, 3.2-math.Abs(float64(py-y)-float64(thick)*0.3)/float64(thick)*3.6)
	})
	for joint := x + 14; joint < x+w; joint += 30 {
		p.FillRect(joint, y-2, 5, thick+4, 2)
		p.FillRect(joint, y-2, 1, thick+4, 3)
	}
}

func uprightPipe(p painter, x, thick int) {
	p.shade(x, 0, thick, 138, func(px, _ int) float64 {
		return min(3, 3.2-math.Abs(float64(px-x)-float64(thick)*0.3)/float64(thick)*3.6)
	})
	for y := 26; y < 138; y += 42 {
		p.FillRect(x-2, y, thick+4, 5, 2)
		p.FillRect(x-2, y, thick+4, 1, 3)
	}
}

func reactor(p painter) {
	p.polygon(1, point{78, 138}, point{88, 0}, point{152, 0}, point{162, 138})
	p.FillRect(90, 22, 60, 106, 0)
	p.shade(94, 24, 52, 102, func(x, y int) float64 {
		wave := math.Sin(float64(y)/7+math.Sin(float64(x)/6)*1.4) * 0.5
		return max(4, min(7, 7.2-math.Abs(float64(x-120))/9+wave))
	})
	for y := 34; y < 126; y += 22 {
		p.FillRect(86, y, 68, 6, 2)
		p.FillRect(86, y, 68, 1, 3)
	}
	p.FillRect(80, 14, 80, 10, 2)
	p.FillRect(80, 14, 80, 2, 3)
	p.FillRect(76, 126, 88, 12, 2)
	p.FillRect(76, 126, 88, 2, 3)
}

func shipSpace() picture {
	return picture{
		colors: [8]rgb{{0, 0, 3}, {2, 3, 9}, {4, 7, 15}, {6, 14, 18}, {13, 22, 17}, {8, 9, 12}, {15, 16, 19}, {27, 26, 22}},
		paint: func(p painter) {
			nebula(p, 0, 0, width, height, 76, 58)
			stars(p, 77, 150, 0, height, 7)
			p.ball(196, 46, 20, 20, func(d float64, x, y int) float64 {
				return max(5, 6.4-math.Hypot(float64(x-188), float64(y-38))/20)
			})
			shipHull(p)
		},
	}
}

// shipHull は、折れたアンテナの立つ外壁を描く。
func shipHull(p painter) {
	top := func(x int) int { return 134 - x/9 }
	for x := 0; x < width; x++ {
		y := top(x)
		p.shade(x, y, 1, height-y, func(_, py int) float64 { return max(5, 5.9-float64(py-y)/40) })
		p.FillRect(x, y, 1, 2, 6)
		if x%38 == 0 {
			p.FillRect(x, y+2, 1, height-y, 0)
		}
	}
	for x := 20; x < width; x += 38 {
		p.FillRect(x, top(x)+14, 10, 5, 0)
		p.FillRect(x+1, top(x)+15, 8, 3, 7)
	}
	p.line(150, top(150), 150, 78, 3, 6)
	p.line(150, 78, 172, 92, 2, 5)
	p.line(142, 118, 150, 98, 1, 5)
	p.line(158, 116, 150, 98, 1, 5)
	p.ellipse(176, 95, 9, 5, 6)
	p.ellipse(177, 94, 6, 3, 5)
}

func shipCargo() picture {
	return picture{
		colors: [8]rgb{{1, 1, 4}, {2, 4, 9}, {4, 8, 14}, {6, 13, 20}, {10, 20, 25}, {20, 27, 28}, {8, 7, 8}, {13, 11, 11}},
		paint: func(p painter) {
			p.vertical(0, 0, width, 118, 0.3, 1.2)
			for x := 0; x < width; x += 30 {
				p.FillRect(x, 0, 4, 118, 0)
				p.FillRect(x+4, 0, 1, 118, 1)
			}
			p.vertical(0, 118, width, 42, 1.4, 0.4)
			p.glow(120, 80, 116, 84, 2, 3)
			crate(p, 6, 84, 40)
			crate(p, 14, 52, 32)
			crate(p, 38, 104, 34)
			crate(p, 194, 80, 42)
			crate(p, 172, 108, 30)
			crystals(p)
		},
	}
}

func crate(p painter, x, y, size int) {
	p.FillRect(x, y, size, size, 6)
	p.FillRect(x, y, size, 2, 7)
	p.FillRect(x, y, 2, size, 7)
	p.line(x+3, y+3, x+size-4, y+size-4, 2, 7)
	p.line(x+size-4, y+3, x+3, y+size-4, 2, 7)
	p.FillRect(x, y+size-1, size, 1, 0)
	p.FillRect(x+size-1, y, 1, size, 0)
}

func crystals(p painter) {
	for _, c := range []struct{ x, base, tip, half, lean int }{
		{96, 138, 70, 10, -14}, {146, 138, 62, 11, 16}, {108, 142, 44, 12, -6}, {134, 142, 50, 11, 8}, {121, 146, 26, 14, 0},
	} {
		tip := point{c.x + c.lean, c.tip}
		shoulder := c.tip + (c.base-c.tip)/4
		mid := c.x + c.lean*3/4
		p.polygonShade(func(_, y int) float64 { return 2.6 + float64(c.base-y)/90 },
			tip, point{mid + c.half, shoulder}, point{c.x + c.half, c.base}, point{c.x, c.base}, point{mid, shoulder + 6})
		p.polygonShade(func(_, y int) float64 { return 3.6 + float64(c.base-y)/90 },
			tip, point{mid - c.half, shoulder}, point{c.x - c.half, c.base}, point{c.x, c.base}, point{mid, shoulder + 6})
		p.line(tip.x, tip.y, mid, shoulder+6, 1, 5)
		p.line(mid, shoulder+6, c.x, c.base, 1, 5)
	}
	scatter(9, 26, 70, 136, 100, 16, func(x, y, roll int) {
		p.polygon(uint8(3+roll%3), point{x, y - 4}, point{x + 3, y + 2}, point{x - 2, y + 2})
	})
}
