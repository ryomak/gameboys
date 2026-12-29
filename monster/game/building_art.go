package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

func isHouseSign(t field.Tile) bool {
	return t == field.RestSign || t == field.ShopSign || t == field.StorageSign || t == field.FusionSign
}

func (m *mapTiles) placeHouse(x, y int, sign field.Tile, pix []uint8) {
	drawHouse(sign, pix)
	const size = canvas.TileSize
	var cell [size * size]uint8
	for row := 0; row < 3; row++ {
		for col := 0; col < 4; col++ {
			for i := 0; i < size; i++ {
				at := (row*size+i)*64 + col*size
				copy(cell[i*size:], pix[at:at+size])
			}
			tile := canvas.NewTile(cell[:])
			m.tiles[(y-2+row)*m.width+x-2+col] = &tile
		}
	}
}

func drawHouse(sign field.Tile, pix []uint8) {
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
	}
	colors := &symbolColors{
		'g': colorMeadowMid, 'k': colorOutline, 'b': colorCreamLine, 't': colorBrownMid, 'T': colorBrownLight,
		'c': colorCreamDark, 'C': colorCreamMid, 'W': colorCreamLight, 'Y': colorYellowLight,
		'u': colorAquaDark, 'U': colorAquaMid, 'L': colorAquaShine,
		'd': roof + 1, 'r': roof + 2, 'h': roof + 3, 's': roof + 4, 'm': ink,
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
	drawing{width: 64, height: 48, colors: colors, dots: dots}.decode(pix)
	for y := 0; y < 9; y++ {
		start := (32+y)*64 + 35
		drawing{width: 11, height: 1, colors: colors, dots: mark[y*11 : y*11+11]}.decode(pix[start : start+11])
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
