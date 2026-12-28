package main

import "math"

// 洋館は、紫の夜の色に、金属とろうそくの金を合わせる。

func mansionHall() picture {
	return picture{
		colors: [8]rgb{{2, 1, 5}, {5, 3, 9}, {8, 5, 13}, {12, 8, 17}, {17, 13, 21}, {14, 8, 4}, {22, 15, 6}, {28, 26, 20}},
		paint: func(p painter) {
			p.vertical(0, 0, width, 116, 1, 2.4)
			for x := 0; x < width; x += 16 {
				p.FillRect(x, 0, 2, 108, 1)
			}
			p.FillRect(0, 104, width, 2, 5)
			p.shade(0, 116, width, 44, func(x, y int) float64 {
				depth := float64(y - 106)
				column := math.Floor(float64(x-120)/depth*2 + 100)
				row := math.Floor(120 / depth)
				return 0.6 + math.Mod(column+row, 2)*1.4
			})
			hallWindow(p, 20)
			hallWindow(p, 188)
			hallStairs(p)
			grandfatherClock(p, 104)
			p.glow(119, 46, 60, 60, 0.8, 4)
		},
	}
}

func hallWindow(p painter, x int) {
	p.ellipse(x+16, 40, 18, 18, 0)
	p.FillRect(x-2, 40, 37, 52, 0)
	p.ball(x+16, 40, 15, 15, func(float64, int, int) float64 { return 3.4 })
	p.vertical(x+1, 40, 31, 49, 3.4, 4.2)
	p.FillRect(x+15, 25, 2, 64, 0)
	p.FillRect(x+1, 48, 31, 2, 0)
	p.FillRect(x+1, 68, 31, 2, 0)
	p.FillRect(x-4, 90, 41, 3, 5)
}

func hallStairs(p painter) {
	for i := 0; i < 9; i++ {
		x, y := 156+i*10, 136-i*8
		p.FillRect(x, y, width-x, 8, 1)
		p.FillRect(x, y, width-x, 2, 3)
		p.FillRect(x+3, y-20, 2, 20, 5)
	}
	p.line(154, 114, 240, 45, 3, 6)
	p.FillRect(150, 108, 7, 34, 5)
	p.ellipse(153, 106, 5, 5, 6)
}

// grandfatherClock は、十二時で止まった柱時計を描く。
func grandfatherClock(p painter, x int) {
	p.polygon(5, point{x - 2, 28}, point{x + 15, 16}, point{x + 32, 28})
	p.FillRect(x, 28, 31, 110, 5)
	p.FillRect(x+2, 30, 2, 106, 6)
	p.FillRect(x-3, 134, 37, 8, 5)
	p.FillRect(x-3, 134, 37, 2, 6)
	p.ellipse(x+15, 45, 13, 13, 6)
	p.ellipse(x+15, 45, 11, 11, 7)
	for i := 0; i < 12; i++ {
		angle := float64(i) * math.Pi / 6
		p.SetPixel(x+15+int(math.Round(9*math.Sin(angle))), 45+int(math.Round(9*math.Cos(angle))), 0)
	}
	p.FillRect(x+15, 37, 2, 9, 0)
	p.FillRect(x+7, 64, 18, 62, 0)
	p.FillRect(x+15, 64, 1, 40, 6)
	p.ellipse(x+15, 106, 6, 6, 6)
	p.ellipse(x+13, 104, 2, 2, 7)
}

func mansionRoom() picture {
	return picture{
		colors: [8]rgb{{3, 1, 3}, {7, 3, 4}, {11, 5, 5}, {16, 8, 6}, {22, 13, 7}, {28, 21, 10}, {7, 9, 15}, {13, 16, 21}},
		paint: func(p painter) {
			p.vertical(0, 0, width, 120, 1, 1.8)
			p.vertical(0, 120, width, 40, 2, 0.8)
			for y := 124; y < height; y += 9 {
				p.FillRect(0, y, width, 1, 0)
			}
			bookshelf(p)
			roomWindow(p)
			candleTable(p)
			p.glow(188, 70, 110, 80, 1.8, 4)
			candle(p, 188, 74)
		},
	}
}

func bookshelf(p painter) {
	p.FillRect(6, 0, 84, 132, 0)
	p.FillRect(6, 0, 4, 132, 2)
	p.FillRect(86, 0, 4, 132, 2)
	for shelf := 0; shelf < 5; shelf++ {
		y := 20 + shelf*27
		x := 11
		scatter(uint32(shelf*77+5), 16, 0, 0, 5, 7, func(w, h, roll int) {
			w += 3
			if x+w > 85 {
				return
			}
			p.FillRect(x, y-16-h/2, w, 16+h/2, uint8(1+roll%4))
			p.FillRect(x, y-12, w, 1, 0)
			x += w + 1
		})
		p.FillRect(8, y, 80, 3, 3)
	}
}

// roomWindow は、霧で何も見えない夜の窓を描く。
func roomWindow(p painter) {
	p.FillRect(108, 14, 52, 80, 0)
	p.vertical(111, 17, 46, 74, 6.1, 7)
	p.FillRect(133, 17, 2, 74, 0)
	p.FillRect(111, 40, 46, 2, 0)
	p.FillRect(111, 66, 46, 2, 0)
	p.polygon(2, point{102, 10}, point{124, 10}, point{112, 60}, point{116, 98}, point{102, 98})
	p.polygon(2, point{166, 10}, point{144, 10}, point{156, 60}, point{152, 98}, point{166, 98})
	p.FillRect(98, 9, 72, 3, 4)
}

func candleTable(p painter) {
	p.ellipse(188, 112, 46, 8, 3)
	p.ellipse(188, 110, 46, 7, 4)
	p.FillRect(184, 118, 8, 32, 2)
	p.ellipse(188, 150, 18, 4, 2)
	p.polygon(2, point{150, 109}, point{168, 106}, point{172, 111}, point{154, 114})
	p.polygon(5, point{151, 107}, point{168, 104}, point{171, 108}, point{154, 111})
}

func candle(p painter, x, y int) {
	p.ellipse(x, y+34, 10, 3, 2)
	p.FillRect(x-3, y+10, 7, 23, 5)
	p.FillRect(x+2, y+12, 2, 21, 4)
	p.ellipse(x, y+3, 3, 6, 4)
	p.ellipse(x, y+4, 1, 4, 5)
}

func mansionStairs() picture {
	return picture{
		colors: [8]rgb{{1, 1, 3}, {3, 4, 7}, {6, 7, 10}, {9, 11, 14}, {13, 15, 17}, {18, 20, 20}, {20, 11, 4}, {28, 21, 9}},
		paint: func(p painter) {
			stoneWall(p)
			p.ellipse(120, 62, 58, 50, 4)
			p.FillRect(62, 62, 117, 98, 4)
			p.ellipse(120, 62, 52, 45, 0)
			p.FillRect(68, 62, 105, 98, 0)
			for i := 0; i < 8; i++ {
				half := 52 - i*4
				y := 146 - i*11
				p.vertical(120-half, y, half*2+1, 11, max(0.4, 3.4-float64(i)*0.4), max(0, 1.6-float64(i)*0.2))
				p.FillRect(120-half, y, half*2+1, 2, uint8(max(1, 5-i/2)))
			}
			p.vertical(108, 32, 25, 38, 2.6, 3.4)
			p.ellipse(120, 32, 12, 12, 3)
			p.ring(120, 32, 13, 2, 2)
			p.FillRect(119, 24, 2, 46, 1)
			torch(p, 34)
			torch(p, 206)
			p.glow(34, 60, 56, 66, 1.8, 5)
			p.glow(206, 60, 56, 66, 1.8, 5)
		},
	}
}

func stoneWall(p painter) {
	p.Clear(0)
	for row := 0; row < 12; row++ {
		for col := -1; col < 9; col++ {
			x := col*30 + row%2*15
			level := 1.2 + float64((row*7+col*13+26)%5)*0.22
			p.vertical(x+1, row*14+1, 28, 12, level+0.5, level-0.2)
		}
	}
}

func torch(p painter, x int) {
	p.polygon(6, point{x - 5, 72}, point{x + 6, 72}, point{x + 2, 96}, point{x - 1, 96})
	p.ellipse(x, 60, 6, 12, 6)
	p.ellipse(x, 64, 3, 8, 7)
}

func mansionClockwork() picture {
	return picture{
		colors: [8]rgb{{2, 1, 2}, {6, 3, 4}, {11, 6, 5}, {16, 10, 7}, {22, 15, 9}, {27, 21, 14}, {9, 7, 12}, {15, 12, 17}},
		paint: func(p painter) {
			p.vertical(0, 0, width, height, 0.8, 1.6)
			for x := 0; x < width; x += 24 {
				p.FillRect(x, 0, 1, height, 0)
			}
			towerDial(p, 120, 76, 66)
			p.gear(42, 122, 36, 14, 0.1, 2, 3)
			p.gear(204, 116, 40, 16, 0.3, 2, 3)
			p.gear(202, 40, 20, 10, 0, 1, 2)
			p.gear(34, 48, 24, 11, 0.2, 1, 2)
			p.gear(94, 150, 22, 10, 0.4, 3, 4)
			p.gear(152, 152, 18, 9, 0, 3, 4)
			p.FillRect(0, 154, width, 6, 0)
			p.FillRect(0, 153, width, 1, 3)
		},
	}
}

// towerDial は、朝の光が裏から差す時計塔の文字盤を描く。
func towerDial(p painter, cx, cy, radius int) {
	p.ellipse(cx, cy, radius+5, radius+5, 0)
	p.ring(cx, cy, radius+4, 3, 3)
	p.ball(cx, cy, radius, radius, func(d float64, _, y int) float64 {
		return 4.9 - d*1.1 - float64(cy-y)/float64(radius)*0.5
	})
	p.ring(cx, cy, radius-14, 1, 2)
	for i := 0; i < 60; i++ {
		angle := float64(i) * math.Pi / 30
		inner := 3
		if i%5 == 0 {
			inner = 10
		}
		sin, cos := math.Sincos(angle)
		at := func(r int) (int, int) {
			return cx + int(math.Round(float64(r)*sin)), cy - int(math.Round(float64(r)*cos))
		}
		x0, y0 := at(radius - 2)
		x1, y1 := at(radius - 2 - inner)
		p.line(x0, y0, x1, y1, 1+inner/10*2, 1)
	}
	p.line(cx, cy+10, cx, cy-46, 3, 0)
	p.line(cx, cy+6, cx, cy-30, 5, 0)
	p.ellipse(cx, cy, 5, 5, 0)
}
