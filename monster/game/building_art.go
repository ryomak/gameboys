package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

const (
	houseCols   = 4
	houseRows   = 3
	houseWidth  = houseCols * canvas.TileSize
	houseHeight = houseRows * canvas.TileSize
	housePixels = houseWidth * houseHeight
)

type houseStyle struct {
	roof, ink uint8
	mark      string
}

func (m *mapTiles) placeHouse(x, y int, style houseStyle, pix []uint8) {
	style.draw(pix)
	const size = canvas.TileSize
	var cell [size * size]uint8
	for row := 0; row < houseRows; row++ {
		for col := 0; col < houseCols; col++ {
			for i := 0; i < size; i++ {
				at := (row*size+i)*houseWidth + col*size
				copy(cell[i*size:], pix[at:at+size])
			}
			tile := canvas.NewTile(cell[:])
			m.tiles[(y-2+row)*m.width+x-2+col] = &tile
		}
	}
}

func houseStyleFor(sign field.Tile) (houseStyle, bool) {
	var roof, ink uint8
	var mark string
	switch sign {
	case field.RestSign:
		roof, ink = colorRedLine, colorRedDark
		mark = "WmmmWWWmmmW" +
			"mmmmmmmmmmm" +
			"mmmmmmmmmmm" +
			"mmmmmmmmmmm" +
			"WmmmmmmmmmW" +
			"WWmmmmmmmWW" +
			"WWWmmmmmWWW" +
			"WWWWmmmWWWW" +
			"WWWWWmWWWWW"
	case field.ShopSign:
		roof, ink = colorYellowLine, colorYellowDark
		mark = "WWWmmmmmWWW" +
			"WWmmmmmmmWW" +
			"WmmmWWWmmmW" +
			"WmmmWmWmmmW" +
			"WmmmWmWmmmW" +
			"WmmmWmWmmmW" +
			"WmmmWWWmmmW" +
			"WWmmmmmmmWW" +
			"WWWmmmmmWWW"
	case field.StorageSign:
		roof, ink = colorBlueLine, colorBlueDark
		mark = "WWmmWWWmmWW" +
			"WWmmWWWmmWW" +
			"mmWWWWWWWmm" +
			"mmWWmmmWWmm" +
			"WWWmmmmmWWW" +
			"WWmmmmmmmWW" +
			"WmmmmmmmmmW" +
			"WmmmmWmmmmW" +
			"WWmmWWWmmWW"
	case field.FusionSign:
		roof, ink = colorVioletLine, colorVioletDark
		mark = "WWWWWmWWWWW" +
			"WWWWmmmWWWW" +
			"WWWWmmmWWWW" +
			"mmmmmmmmmmm" +
			"WmmmmmmmmmW" +
			"WWWmmmmmWWW" +
			"WWmmmmmmmWW" +
			"WWmmmWmmmWW" +
			"WmmWWWWWmmW"
	default:
		return houseStyle{}, false
	}
	return houseStyle{roof: roof, ink: ink, mark: mark}, true
}

func (h houseStyle) draw(pix []uint8) {
	colors := &symbolColors{
		'g': colorMeadowMid, 'k': colorOutline, 'b': colorCreamLine, 't': colorBrownMid, 'T': colorBrownLight,
		'c': colorCreamDark, 'C': colorCreamMid, 'W': colorCreamLight, 'Y': colorYellowLight,
		'u': colorAquaDark, 'U': colorAquaMid, 'L': colorAquaShine,
		'd': h.roof + 1, 'r': h.roof + 2, 'h': h.roof + 3, 's': h.roof + 4, 'm': h.ink,
	}
	const dots = "ggggggkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkgggggg" +
		"ggggggkYYksssssssssssssssssssssssssssssssssssssssssssskYYkgggggg" +
		"ggggggkTTkhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhkTTkgggggg" +
		"ggggggkTTkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkTTkgggggg" +
		"ggggggkkkkrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrkkkkgggggg" +
		"ggggggkhrddddddddddddddddddddddddddddddddddddddddddddddrdkgggggg" +
		"ggggggkhrhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhrdkgggggg" +
		"ggggggkhrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrdkgggggg" +
		"gggggkhrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrdkggggg" +
		"gggggkhrrrrrdhrrrrrrdhrrrrrrdhrkkrrrdhrrrrrrdhrrrrrrdhrrrdkggggg" +
		"gggggkhrddddddddddddddddddddddkYYkddddddddddddddddddddddrdkggggg" +
		"gggggkhrdhhhhhhhdhhhhhhhdhhhhkYWWYkhhhhhdhhhhhhhdhhhhhhhrdkggggg" +
		"ggggkhrrdhrrrrrrdhrrrrrrdhrrkYYkkYYkrrrrdhrrrrrrdhrrrrrrdrdkgggg" +
		"ggggkhrrdhrrrrrrdhrrrrrrdhrkYYkrrkYYkrrrdhrrrrrrdhrrrrrrdrdkgggg" +
		"ggggkhrrdhrrrrrrdhrrrrrrdhkYYkrrrrkYYkrrdhrrrrrrdhrrrrrrdrdkgggg" +
		"ggggkhrdddddddddddddddddddkkkrrrrrrkkkdddddddddddddddddddrdkgggg" +
		"gggkhrhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhrdkggg" +
		"gggkhrrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrdkggg" +
		"gggkhrrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrdkggg" +
		"gggkhrrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrdkggg" +
		"ggkhrddddddddddddddddddddddddddddddddddddddddddddddddddddddrdkgg" +
		"ggkhrhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhrdkgg" +
		"ggkhrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrdkgg" +
		"ggkhrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrdkgg" +
		"gkhrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrrrrdhrrrdkg" +
		"gkhrddddddddddddddddddddddddddddddddddddddddddddddddddddddddrdkg" +
		"gkhrdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhdhhhhhhhrdkg" +
		"kTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTTk" +
		"kkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkk" +
		"gggkbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbkggg" +
		"gggkbbbccccccccbbkkkkkkkkkkkkkkbbkTTTTTTTTTTTTTkbbbccccccbbbkggg" +
		"gggkbbbccccccccbbkTTTTTTTTTTTTkbbkTWWWWWWWWWWWTkbbbccccccbbbkggg" +
		"gggkTbbCCCCCCCCTbkTbbbbbbbbbbTkTbkTWWWWWWWWWWWTkTbbCCCCCCTbbkggg" +
		"gggkTtbkkkkkkkkTtkTbuuubbuuubTkTtkTWWWWWWWWWWWTkTkkkkkkkkTtbkggg" +
		"gggkTtbkuubuuukTtkTbLLLbbLLLbTkTtkTWWWWWWWWWWWTkTkuubuuukTtbkggg" +
		"gggkTtbkUUbUUUkTtkTbLLLbbLLLbTkTtkTWWWWWWWWWWWTkTkUUbUUUkTtbkggg" +
		"gggkTtbkUUbUUUkTtkTbuuubbuuubTkTtkTWWWWWWWWWWWTkTkUUbUUUkTtbkggg" +
		"gggkTtbkUUbUUUkTtkTbbbbbbbbbbTkTtkTWWWWWWWWWWWTkTkUUbUUUkTtbkggg" +
		"gggkTtbkbbbbbbkTtkTbttbttbttbTkTtkTWWWWWWWWWWWTkTkbbbbbbkTtbkggg" +
		"gggkTtbkLLbLLLkTtkTbttbttbttbTkTtkTWWWWWWWWWWWTkTkLLbLLLkTtbkggg" +
		"gggkTtbkLLbLLLkTtkTbttbttbYYbTkTtkTWWWWWWWWWWWTkTkLLbLLLkTtbkggg" +
		"gggkTtbkLLbLLLkTtkTbttbttbYYbTkTtkTWWWWWWWWWWWTkTkLLbLLLkTtbkggg" +
		"gggkTtbkkkkkkkkTtkTbttbttbttbTkTtkTTTTTTTTTTTTTkTkkkkkkkkTtbkggg" +
		"gggkTtTTTTTTTTTTtkTbttbttbttbTkTtkbbbbbbbbbbbbbkTTTTTTTTTTtbkggg" +
		"gggkbbbbbbbbbbbbbkTbttbttbttbTkbbbccccccccccccccbbbbbbbbbbbbkggg" +
		"gggkbbbccccccccbbkTbttbttbttbTkbbbccccccccccccccbbbccccccbbbkggg" +
		"gggkkkkkkkkkkkkkCCCCCCCCCCCCCCCCkkkkkkkkkkkkkkkkkkkkkkkkkkkkkggg" +
		"gggkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkggg"
	drawing{width: houseWidth, height: houseHeight, colors: colors, dots: dots}.decode(pix)
	for y := 0; y < 9; y++ {
		start := (32+y)*houseWidth + 35
		drawing{width: 11, height: 1, colors: colors, dots: h.mark[y*11 : y*11+11]}.decode(pix[start : start+11])
	}
}

func hallFloorDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'P': colorPebble,
			'c': colorWall,
		},
		dots: "" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"PPPPPPPPPPPPPPPP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"cccccccPcccccccP" +
			"PPPPPPPPPPPPPPPP",
	}
}

func carpetDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'r': colorRoof,
			'R': colorRoofLine,
			'y': colorHat,
		},
		dots: "" +
			"rrrrrrrrrrrrrrrr" +
			"rrrrrrrrrrrrrrrr" +
			"rrrRrrrrrrrrrrrr" +
			"rrRyRrrrrrrrrrrr" +
			"rrrRrrrrrrrrrrrr" +
			"rrrrrrrrrrrrrrrr" +
			"rrrrrrrrrrrrrrrr" +
			"rrrrrrrrrrrrrrrr" +
			"rrrrrrrrrrrrrrrr" +
			"rrrrrrrrrrrrrrrr" +
			"rrrrrrrrrrrRrrrr" +
			"rrrrrrrrrrRyRrrr" +
			"rrrrrrrrrrrRrrrr" +
			"rrrrrrrrrrrrrrrr" +
			"rrrrrrrrrrrrrrrr" +
			"rrrrrrrrrrrrrrrr",
	}
}

func hallWallDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'l': colorLilac,
			'L': colorViolet,
			'n': colorRock,
			'N': colorDeepRock,
		},
		dots: "" +
			"NNNNNNNNNNNNNNNN" +
			"llllllllllllllll" +
			"LLLLLLLLLLLLLLLL" +
			"NNNNNNNNNNNNNNNN" +
			"nnnnnnnNnnnnnnnn" +
			"nnnnnnnNnnnnnnnn" +
			"nnnnnnnNnnnnnnnn" +
			"NNNNNNNNNNNNNNNN" +
			"nnnNnnnnnnnnNnnn" +
			"nnnNnnnnnnnnNnnn" +
			"nnnNnnnnnnnnNnnn" +
			"NNNNNNNNNNNNNNNN" +
			"nnnnnnnNnnnnnnnn" +
			"nnnnnnnNnnnnnnnn" +
			"nnnnnnnNnnnnnnnn" +
			"NNNNNNNNNNNNNNNN",
	}
}

func pillarDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'P': colorPebble,
			'c': colorWall,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
		},
		dots: "" +
			"ccckkkkkkkkkkccP" +
			"cckyyyyyyyyyykcP" +
			"cckkkkkkkkkkkkcP" +
			"cccckeecccPkcccP" +
			"cccckeecccPkcccP" +
			"cccckeecccPkcccP" +
			"cccckeecccPkcccP" +
			"PPPPkeecccPkPPPP" +
			"cccckeecccPkcccP" +
			"cccckeecccPkcccP" +
			"cccckeecccPkcccP" +
			"cccckeecccPkcccP" +
			"cckkkkkkkkkkkkcP" +
			"cckyyyyyyyyyykcP" +
			"ckyyyyyyyyyyyykP" +
			"PkkkkkkkkkkkkkkP",
	}
}
