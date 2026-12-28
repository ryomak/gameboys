package main

import "math"

// 魔法の王国は、灰に近いくすんだ色に、消え残った魔法の色を少しだけ合わせる。

func kingdomMeadow() picture {
	return picture{
		colors: [8]rgb{{5, 5, 8}, {8, 8, 12}, {12, 12, 16}, {16, 16, 19}, {20, 20, 22}, {26, 26, 25}, {10, 12, 10}, {28, 20, 9}},
		paint: func(p painter) {
			p.vertical(0, 0, width, 100, 0.4, 3.4)
			moon(p, 58, 48, 19)
			moon(p, 176, 36, 11)
			hill(p, 92, 9, 34, 0.4, 2)
			hill(p, 106, 7, 23, 2, 1)
			p.shade(0, 116, width, 44, func(_, y int) float64 { return 1.4 - float64(y-116)/40 })
			scatter(41, 260, 0, 112, width, 48, func(x, y, roll int) {
				p.line(x, y, x+roll%5-2, y-3-(y-108)/9, 1, 6)
			})
			scatter(12, 80, 0, 116, width, 44, func(x, y, roll int) { flower(p, x, y, (y-104)/14, uint8(3+roll%3)) })
			flower(p, 206, 138, 3, 7)
		},
	}
}

func moon(p painter, cx, cy, radius int) {
	p.glow(cx, cy, radius*2, radius*2, 1.6, 4)
	p.ellipse(cx, cy, radius, radius, 5)
	p.ellipse(cx-radius/3, cy-radius/4, radius/4, radius/4, 4)
	p.ellipse(cx+radius/3, cy+radius/3, radius/5, radius/5, 4)
	p.ellipse(cx+radius/4, cy-radius/2, radius/7, radius/7, 4)
}

// hill は、波の形をした稜線から下を塗る。
func hill(p painter, y, wave int, length, phase float64, color uint8) {
	for x := 0; x < width; x++ {
		top := y + int(float64(wave)*math.Sin(float64(x)/length+phase))
		p.FillRect(x, top, 1, height-top, color)
	}
}

func flower(p painter, x, y, size int, color uint8) {
	p.FillRect(x, y, 1, size+4, 6)
	p.FillRect(x-size, y, size*2+1, 1, color)
	p.FillRect(x, y-size, 1, size*2+1, color)
	if size > 1 {
		p.FillRect(x-size+1, y-size+1, size*2-1, size*2-1, color)
		p.SetPixel(x, y, 1)
	}
}

func kingdomCastle() picture {
	return picture{
		colors: [8]rgb{{3, 3, 7}, {6, 6, 11}, {10, 9, 15}, {15, 13, 18}, {20, 17, 20}, {25, 22, 22}, {9, 11, 10}, {28, 21, 10}},
		paint: func(p painter) {
			p.vertical(0, 0, width, 120, 2.2, 5)
			scatter(5, 34, 0, 16, width, 70, func(x, y, roll int) { p.FillRect(x, y, 6+roll/8, 1, 4) })
			hill(p, 96, 10, 27, 1, 3)
			castle(p)
			p.vertical(0, 122, width, 38, 2.4, 0.2)
			cliff(p, 0, 74, 1)
			cliff(p, width, 166, -1)
			stoneBridge(p)
		},
	}
}

func castle(p painter) {
	p.polygon(2, point{62, 126}, point{92, 88}, point{152, 88}, point{184, 126})
	for _, tower := range []struct{ x, top, w int }{{84, 62, 14}, {148, 58, 14}, {100, 46, 12}, {134, 50, 11}, {115, 28, 16}} {
		p.FillRect(tower.x, tower.top, tower.w, 104-tower.top, 1)
		p.FillRect(tower.x, tower.top, 2, 104-tower.top, 2)
		p.polygon(0, point{tower.x - 3, tower.top}, point{tower.x + tower.w/2, tower.top - 18}, point{tower.x + tower.w + 3, tower.top})
		p.FillRect(tower.x+tower.w/2-1, tower.top+8, 3, 5, 7)
	}
	p.FillRect(84, 80, 78, 26, 1)
	for x := 84; x < 162; x += 8 {
		p.FillRect(x, 76, 5, 4, 1)
	}
	p.ellipse(123, 94, 7, 7, 0)
	p.FillRect(116, 94, 15, 12, 0)
}

func cliff(p painter, edge, lip, side int) {
	p.polygon(1, point{edge, 112}, point{lip - side*14, 114}, point{lip, 120}, point{lip - side*10, 138}, point{lip - side*22, 160}, point{edge, 160})
	p.line(edge, 112, lip-side*14, 114, 3, 6)
	p.line(lip-side*14, 114, lip, 120, 3, 6)
	for i := 1; i < 5; i++ {
		x := lip - side*i*15
		p.line(x, 122, x-side*6, 158, 1, 0)
	}
}

func stoneBridge(p painter) {
	p.FillRect(66, 118, 108, 10, 3)
	p.FillRect(66, 116, 108, 3, 4)
	for x := 66; x < 174; x += 9 {
		p.FillRect(x, 120, 1, 7, 2)
	}
	for _, x := range []int{70, 104, 138} {
		p.ring(x+17, 142, 16, 4, 3)
	}
	p.FillRect(66, 143, 108, 17, 0)
	for _, x := range []int{102, 136} {
		p.FillRect(x, 126, 5, 34, 2)
	}
}

func kingdomForest() picture {
	return picture{
		colors: [8]rgb{{1, 3, 4}, {3, 6, 6}, {6, 10, 9}, {10, 15, 12}, {15, 20, 15}, {21, 25, 18}, {6, 4, 5}, {11, 8, 7}},
		paint: func(p painter) {
			p.shade(0, 0, width, height, func(x, y int) float64 {
				return 4.6 - math.Hypot(float64(x-128)/38, float64(y-70)/34)
			})
			p.polygonShade(func(_, y int) float64 { return 4.8 - float64(y)/60 },
				point{128, 0}, point{146, 0}, point{112, 122}, point{72, 122})
			for _, x := range []int{70, 92, 112, 146, 164, 184} {
				p.FillRect(x, 0, 5, 118, 2)
			}
			p.vertical(0, 116, width, 44, 2.2, 0.2)
			p.polygonShade(func(_, y int) float64 { return 3.6 - float64(y-114)/30 },
				point{122, 114}, point{134, 114}, point{172, 160}, point{70, 160})
			trunk(p, 26, 20)
			trunk(p, 208, 24)
			trunk(p, 56, 9)
			trunk(p, 178, 10)
			scatter(71, 420, 0, 0, width, 34, func(x, y, roll int) {
				if y < 20+roll%15 {
					p.ellipse(x, y, 4, 2, uint8(roll%3))
				}
			})
			scatter(19, 46, 0, 122, width, 38, func(x, y, roll int) { p.FillRect(x, y, 3, 1, uint8(2+roll%3)) })
		},
	}
}

func trunk(p painter, x, half int) {
	for y := 0; y < 146; y++ {
		spread := half
		if y > 118 {
			spread += (y - 118) * (y - 118) / 60
		}
		bend := int(3 * math.Sin(float64(y+x)/24))
		p.shade(x-spread+bend, y, spread*2, 1, func(px, _ int) float64 {
			return max(6, 7-math.Abs(float64(px-x-bend)/float64(spread)+0.3))
		})
	}
	scatter(uint32(x), half*3, x-half+2, 20, half*2-4, 110, func(px, py, roll int) { p.FillRect(px, py, 1, 4+roll/24, 0) })
	if half > 15 {
		p.ellipse(x, 74, 5, 8, 0)
	}
}

func kingdomCave() picture {
	return picture{
		colors: [8]rgb{{1, 2, 7}, {2, 5, 12}, {4, 9, 17}, {7, 14, 22}, {12, 20, 26}, {20, 26, 28}, {3, 6, 9}, {6, 10, 13}},
		paint: func(p painter) {
			p.shade(0, 0, width, height, func(x, y int) float64 {
				return max(0.2, 4.2-math.Hypot(float64(x-120)/36, float64(y-86)/26))
			})
			iceWall(p)
			sleepingDragon(p)
			for i, x := range []int{6, 24, 40, 58, 78, 98, 124, 148, 168, 190, 206, 228} {
				icicle(p, x, 0, 34+(i*37)%46-abs(x-120)/9, 1)
			}
			p.vertical(0, 134, width, 26, 3.4, 1.2)
			for _, x := range []int{14, 36, 200, 226} {
				icicle(p, x, 150, 30+x%17, -1)
			}
			scatter(3, 30, 0, 138, width, 20, func(x, y, roll int) { p.FillRect(x, y, 4+roll/20, 1, 4) })
		},
	}
}

func iceWall(p painter) {
	p.polygonShade(func(x, _ int) float64 { return 1.8 - float64(x)/60 },
		point{0, 0}, point{52, 0}, point{36, 50}, point{48, 96}, point{22, 160}, point{0, 160})
	p.polygonShade(func(x, _ int) float64 { return 1.8 - float64(width-x)/60 },
		point{240, 0}, point{190, 0}, point{206, 44}, point{194, 100}, point{220, 160}, point{240, 160})
	for _, l := range [][4]int{{36, 50, 8, 74}, {48, 96, 10, 110}, {206, 44, 232, 70}, {194, 100, 230, 116}} {
		p.line(l[0], l[1], l[2], l[3], 1, 3)
	}
}

// sleepingDragon は、氷の中で丸くなって眠る竜の影を描く。
func sleepingDragon(p painter) {
	p.ellipse(124, 114, 44, 22, 7)
	p.ellipse(130, 118, 28, 14, 6)
	p.polygon(6, point{112, 100}, point{128, 58}, point{148, 74}, point{166, 72}, point{160, 108})
	p.line(112, 100, 128, 58, 2, 7)
	p.line(128, 58, 144, 104, 1, 7)
	p.line(148, 74, 152, 104, 1, 7)
	p.ellipse(84, 122, 15, 8, 7)
	p.ellipse(72, 125, 9, 5, 7)
	p.polygon(7, point{90, 116}, point{106, 104}, point{96, 120})
	p.polygon(7, point{84, 116}, point{98, 100}, point{90, 118})
	p.line(78, 121, 84, 122, 1, 0)
	p.line(160, 126, 178, 132, 5, 7)
	p.line(178, 132, 100, 135, 4, 7)
}

// icicle は、つらら（grow が 1）か、地面からのびる氷（-1）を描く。
func icicle(p painter, x, y, length, grow int) {
	half := 4 + length/9
	tip := point{x, y + grow*length}
	p.polygon(2, point{x - half, y}, point{x + half, y}, tip)
	p.polygon(4, point{x - half, y}, point{x - half/3, y}, tip)
	p.line(x-half/2, y, x, y+grow*(length-4), 1, 5)
}

func kingdomSpring() picture {
	return picture{
		colors: [8]rgb{{3, 2, 7}, {6, 5, 12}, {10, 9, 17}, {15, 14, 21}, {4, 13, 20}, {8, 20, 25}, {17, 27, 28}, {27, 22, 12}},
		paint: func(p painter) {
			p.vertical(0, 0, width, 124, 0.5, 1.6)
			for _, x := range []int{66, 144} {
				p.ellipse(x+15, 44, 15, 20, 3)
				p.FillRect(x, 44, 31, 60, 3)
				p.vertical(x+3, 40, 25, 62, 2.2, 3)
				p.FillRect(x+14, 26, 2, 78, 1)
			}
			p.shade(0, 124, width, 36, func(x, y int) float64 {
				ripple := math.Sin(math.Hypot(float64(x-120)/2.6, float64(y-138)) / 2.4)
				return 1.6 + ripple*0.7
			})
			p.glow(120, 80, 104, 84, 1.3, 3)
			column(p, 14)
			column(p, 200)
			p.ellipse(120, 140, 50, 9, 2)
			p.ellipse(120, 138, 50, 9, 3)
			p.ellipse(120, 138, 43, 6, 4)
			waterOrb(p, 120, 78, 37)
		},
	}
}

func column(p painter, x int) {
	p.shade(x, 0, 26, 132, func(px, _ int) float64 {
		groove := 0.0
		if (px-x)%6 == 5 {
			groove = 1
		}
		return 3 - math.Abs(float64(px-x-9))/9 - groove
	})
	for _, y := range []int{18, 128} {
		p.FillRect(x-4, y, 34, 8, 2)
		p.FillRect(x-4, y, 34, 2, 3)
	}
	for y := 34; y < 122; y += 22 {
		flower(p, x+13+(y/22%2)*6-3, y, 2, 7)
	}
}

func waterOrb(p painter, cx, cy, radius int) {
	p.ball(cx, cy, radius, radius, func(d float64, x, y int) float64 {
		wave := math.Sin(float64(x)/7+math.Sin(float64(y)/6)*1.5) * 0.35
		return max(4, 4.3+d*d*1.1+wave)
	})
	p.ring(cx, cy, radius, 2, 6)
	p.ellipse(cx-14, cy-16, 8, 5, 6)
	p.ellipse(cx-22, cy-5, 2, 3, 6)
	for _, drop := range []point{{76, 58}, {168, 66}, {160, 104}, {82, 106}, {120, 124}, {112, 30}} {
		p.ellipse(drop.x, drop.y, 2, 3, 5)
		p.SetPixel(drop.x-1, drop.y-1, 6)
	}
}
