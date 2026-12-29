package game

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
