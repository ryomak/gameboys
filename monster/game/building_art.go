package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

const (
	houseCols    = 4
	houseRows    = 3
	houseSignCol = 2
	houseSignRow = 2
	houseWidth   = houseCols * canvas.TileSize
	houseHeight  = houseRows * canvas.TileSize
	housePixels  = houseWidth * houseHeight
)

type houseStyle struct {
	roof uint8
	mark string
}

func (m *mapTiles) placeHouse(x, y int, style houseStyle, pix []uint8) {
	style.draw(pix)
	left, top := x-houseSignCol, y-houseSignRow
	const size = canvas.TileSize
	var cell [size * size]uint8
	for row := 0; row < houseRows; row++ {
		for col := 0; col < houseCols; col++ {
			for i := 0; i < size; i++ {
				at := (row*size+i)*houseWidth + col*size
				copy(cell[i*size:], pix[at:at+size])
			}
			tile := canvas.NewTile(cell[:])
			m.tiles[(top+row)*m.width+left+col] = &tile
		}
	}
}

func houseStyleFor(sign field.Tile) (houseStyle, bool) {
	var roof uint8
	var mark string
	switch sign {
	case field.RestSign:
		roof = colorRedLine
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
		roof = colorYellowLine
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
		roof = colorBlueLine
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
		roof = colorVioletLine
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
	return houseStyle{roof: roof, mark: mark}, true
}

func (h houseStyle) draw(pix []uint8) {
	roofDark := h.roof + 1
	colors := &symbolColors{
		'g': colorMeadowMid, 'k': colorOutline, 'b': colorCreamLine, 't': colorBrownMid, 'T': colorBrownLight,
		'c': colorCreamDark, 'C': colorCreamMid, 'W': colorCreamLight, 'Y': colorYellowLight,
		'u': colorAquaDark, 'U': colorAquaMid, 'L': colorAquaShine,
		'd': roofDark, 'r': h.roof + 2, 'h': h.roof + 3, 's': h.roof + 4, 'm': roofDark,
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
	const markX = houseSignCol*canvas.TileSize + 3
	const markY = houseSignRow * canvas.TileSize
	for y := 0; y < 9; y++ {
		start := (markY+y)*houseWidth + markX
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

func towerFloorDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			's': colorCloudDark,
			'p': colorCloudMid,
			'h': colorCloudLight,
		},
		dots: "" +
			"shhhhhhhhhhhhhhs" +
			"shppppppppppppps" +
			"shppppppppppppps" +
			"shppppppppppppps" +
			"shppppphppppppps" +
			"shppppphppppppps" +
			"shpppphhhpppppps" +
			"shpphhhhhhhpppps" +
			"shpppphhhpppppps" +
			"shppppphppppppps" +
			"shppppphppppppps" +
			"shppppppppppppps" +
			"shppppppppppppps" +
			"shppppppppppppps" +
			"shppppppppppppps" +
			"ssssssssssssssss",
	}
}

func towerWallDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'k': colorStoneLine,
			'd': colorStoneDark,
			'm': colorStoneMid,
			'l': colorStoneLight,
			'y': colorYellowLight,
		},
		dots: "" +
			"lllllllllllllllk" +
			"mmmmmmmmmmmmmmmd" +
			"dddddddddddddddd" +
			"yyyyyyyyyyyyyyyy" +
			"kkkkkkkkkkkkkkkk" +
			"mmmmmmmkmmmmmmmk" +
			"dddddddkdddddddk" +
			"dddddddkdddddddk" +
			"kkkkkkkkkkkkkkkk" +
			"mmmkmmmmmmmkmmmm" +
			"dddkdddddddkdddd" +
			"dddkdddddddkdddd" +
			"kkkkkkkkkkkkkkkk" +
			"mmmmmmmkmmmmmmmk" +
			"dddddddkdddddddk" +
			"kkkkkkkkkkkkkkkk",
	}
}

func towerWindowDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'k': colorStoneLine,
			'l': colorStoneLight,
			'b': colorWindow,
			'v': colorVioletDark,
			'y': colorYellowLight,
			'h': colorCloudShine,
		},
		dots: "" +
			"................" +
			"......kkkk......" +
			"....kkllllkk...." +
			"...kllyyyyllk..." +
			"..klyybbbbyylk.." +
			"..klybbbhbbylk.." +
			"..klybbbhbbylk.." +
			"..klybhhyhhylk.." +
			"..klybbbhbbylk.." +
			"..klybbbhbbylk.." +
			"..klyvhbbbbylk.." +
			"..klyvvvbvvylk.." +
			"..klyvvvvvvylk.." +
			".kllllllllllllk." +
			".kkkkkkkkkkkkkk." +
			"................",
	}
}
