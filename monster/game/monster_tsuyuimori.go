package game

func tsuyuimoriDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'w': colorWater,
			'W': colorWave,
			'c': colorWall,
			'f': colorPetal,
			'k': colorOutline,
			'e': colorEye,
			'b': colorDeepWater,
			'x': colorCrystal,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"..................................kk............" +
			".................................kxxk..........." +
			".................................kxxk..........." +
			"................................kxxxWk.....x...." +
			"...............................kxxxxWWk........." +
			"..............................kxxxexWWWk........" +
			".........................kkk..kxxexxWWWk........" +
			"...........kkkkkkk......kfffk.kxxexxWWWk........" +
			"........kkkWWWWwwwkkk..kffffk.kxxxxxWWWk........" +
			".......kWWWWWWwwwwwwwkkfffffk.kxxxxxWWWk........" +
			"......kWWWWWwwxxwwwwwwkffffk..kxxxxxWWWk........" +
			".....kWWWWWwwwxxwwwwwwwkkkkkkk.kxxxxWWkkk......." +
			"....kWWWWWwwwwwwwwwwwwwwkfffffk.kkkkkkwwwkk....." +
			"...kWWWWWwwwwwwwwwwwwwwwwkffffk....kwwwwwwbk...." +
			"...kWWWwekwwwwwwwwekwwwwwkfffk......kwwwwwbk...." +
			"...kWWwwkkwwwwwwwwkkwwwwwkkkk........kwwwwbbk..." +
			"...kWwwwkkwwwwwwwwkkwwwbbkkk..........kwwwbbk..." +
			"...kwwwwkkwwwwwwwwkkwwbbbkffk.........kwwwbbk..." +
			"...kwwwwkkwwwwwwwwkkwbbbbkfffk........kwwwbbbk.." +
			"...kwwwwwwwwwwwwwwwbbbbbbkfffk.........kwwbbbk.." +
			"...kwffwwwwkwwwkwwbbbffbbkkkk..........kwwbbbbk." +
			"....kwwccccckkkccbbbbbbbkkkkkkk........kwwbbbbk." +
			".....ccccccccccccccbbbbkbbbbbbbkkk....kwwwbbbbk." +
			".....ccccccccccccccbbbkbbbbbbbbbbbk.kkwwwxxbbbk." +
			".......ccccccccccbbbbkwwwwwxxwwwwwwkkwwwwxxbbk.." +
			"........kkkbbbbbbbkkkwwwwwwxxwwxxwwwwkwwwwbbbk.." +
			"...........kkkkkkkwwwwwwwwwwwwwxxwwwwkwwwwbbbk.." +
			".............kwwwwwwwwwwwwwwwwwwwwwxxwkwwwbbk..." +
			".............kwwwwwwwwwwwwwwwwwwwwwxxwkwwwbbk..." +
			".............kwwwwwwwwkkkkwwwkkkkwwwwwkwwwbbk..." +
			"..............kwwwwwwkwwwwkwkwwwwkwwwkwwwwbk...." +
			"..............kwwwwwwkwwwwkwkwwwwkwwwkbbbbk....." +
			"...............kkffffkwwwwkfkwwwwkfkkbbbkk......" +
			"................kkffkwwwwwkfkwwwwkkbbkkk........" +
			".....x.........kbbkkkwwwwkffkwwwwkbbbbk........." +
			"....xex........kbbbbkwwwwkkkkwwwwkbbbbk........." +
			".....x........kbbbbkwwwwwk..kwwwwkkbbbbk........" +
			"..............kbbbbkwwwwk...kwwwwkkbbbbk........" +
			"...............kbbkkwwwwk...kwwwwk.kbbk........." +
			"................kk.kwwwwk...kwwwwk..kk.........." +
			"...................kkkkk....kkkkkk.............." +
			"................................................",
	}
}
