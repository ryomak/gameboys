package game

func roofDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'r': colorRoof,
			'R': colorRoofLine,
		},
		dots: "" +
			"rrrrrrrRrrrrrrrR" +
			"rrrrrrrRrrrrrrrR" +
			"rrrrrrrRrrrrrrrR" +
			"RRRRRRRRRRRRRRRR" +
			"rrrRrrrrrrrRrrrr" +
			"rrrRrrrrrrrRrrrr" +
			"rrrRrrrrrrrRrrrr" +
			"RRRRRRRRRRRRRRRR" +
			"rrrrrrrRrrrrrrrR" +
			"rrrrrrrRrrrrrrrR" +
			"rrrrrrrRrrrrrrrR" +
			"RRRRRRRRRRRRRRRR" +
			"rrrRrrrrrrrRrrrr" +
			"rrrRrrrrrrrRrrrr" +
			"rrrRrrrrrrrRrrrr" +
			"RRRRRRRRRRRRRRRR",
	}
}

func wallDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'P': colorPebble,
			'W': colorWave,
			't': colorTrunk,
			'c': colorWall,
			'k': colorOutline,
		},
		dots: "" +
			"kkkkkkkkkkkkkkkk" +
			"cccccccccccccccc" +
			"cccccccccccccccc" +
			"ccccttttttttcccc" +
			"cccctWWttWWtcccc" +
			"cccctWWttWWtcccc" +
			"ccccttttttttcccc" +
			"cccctWWttWWtcccc" +
			"cccctWWttWWtcccc" +
			"ccccttttttttcccc" +
			"cccccccccccccccc" +
			"cccccccccccccccc" +
			"cccccccccccccccc" +
			"PPPPPPPPPPPPPPPP" +
			"PPPPPPPPPPPPPPPP" +
			"kkkkkkkkkkkkkkkk",
	}
}

func doorDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'P': colorPebble,
			't': colorTrunk,
			'c': colorWall,
			'y': colorHat,
			'k': colorOutline,
		},
		dots: "" +
			"kkkkkkkkkkkkkkkk" +
			"cccccccccccccccc" +
			"ccckkkkkkkkkkkcc" +
			"cccktttttttttkcc" +
			"cccktttttttttkcc" +
			"cccktttttttttkcc" +
			"cccktttttttttkcc" +
			"cccktttttttttkcc" +
			"cccktttttttytkcc" +
			"cccktttttttytkcc" +
			"cccktttttttttkcc" +
			"cccktttttttttkcc" +
			"cccktttttttttkcc" +
			"PPPktttttttttkPP" +
			"PPPktttttttttkPP" +
			"kkkkkkkkkkkkkkkk",
	}
}

func restSignDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'P': colorPebble,
			'c': colorWall,
			'k': colorOutline,
			'e': colorEye,
			'v': colorFlame,
		},
		dots: "" +
			"kkkkkkkkkkkkkkkk" +
			"cccccccccccccccc" +
			"cckkkkkkkkkkkkcc" +
			"cckeeeeeeeeeekcc" +
			"cckevveeeevvekcc" +
			"cckvvvveevvvvkcc" +
			"cckvvvvvvvvvvkcc" +
			"cckevvvvvvvvekcc" +
			"cckeevvvvvveekcc" +
			"cckeeevvvveeekcc" +
			"cckeeeevveeeekcc" +
			"cckeeeeeeeeeekcc" +
			"cckkkkkkkkkkkkcc" +
			"PPPPPPPPPPPPPPPP" +
			"PPPPPPPPPPPPPPPP" +
			"kkkkkkkkkkkkkkkk",
	}
}

func shopSignDrawing() drawing {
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
			"kkkkkkkkkkkkkkkk" +
			"cccccccccccccccc" +
			"cckkkkkkkkkkkkcc" +
			"cckeeeeeeeeeekcc" +
			"cckeeekkkkeeekcc" +
			"cckeekyyyykeekcc" +
			"cckekyykkyykekcc" +
			"cckekyykyyykekcc" +
			"cckekyykkyykekcc" +
			"cckeekyyyykeekcc" +
			"cckeeekkkkeeekcc" +
			"cckeeeeeeeeeekcc" +
			"cckkkkkkkkkkkkcc" +
			"PPPPPPPPPPPPPPPP" +
			"PPPPPPPPPPPPPPPP" +
			"kkkkkkkkkkkkkkkk",
	}
}

func storageSignDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'P': colorPebble,
			'c': colorWall,
			'k': colorOutline,
			'e': colorEye,
			'b': colorDeepWater,
		},
		dots: "" +
			"kkkkkkkkkkkkkkkk" +
			"cccccccccccccccc" +
			"cckkkkkkkkkkkkcc" +
			"cckeeeeeeeeeekcc" +
			"cckeebbeebbeekcc" +
			"cckbebbeebbebkcc" +
			"cckbbeeeeeebbkcc" +
			"cckbbebbbbebbkcc" +
			"cckeebbbbbbeekcc" +
			"cckebbbbbbbbekcc" +
			"cckeebbbbbbeekcc" +
			"cckeeeeeeeeeekcc" +
			"cckkkkkkkkkkkkcc" +
			"PPPPPPPPPPPPPPPP" +
			"PPPPPPPPPPPPPPPP" +
			"kkkkkkkkkkkkkkkk",
	}
}

func fusionSignDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'P': colorPebble,
			'c': colorWall,
			'y': colorHat,
			'k': colorOutline,
			'b': colorDeepWater,
		},
		dots: "" +
			"kkkkkkkkkkkkkkkk" +
			"cccccccccccccccc" +
			"cckkkkkkkkkkkkcc" +
			"cckbbbbyybbbbkcc" +
			"cckbbbbyybbbbkcc" +
			"cckbbbyyyybbbkcc" +
			"cckyyyyyyyyyykcc" +
			"cckbyyyyyyyybkcc" +
			"cckbbyyyyyybbkcc" +
			"cckbbyyyyyybbkcc" +
			"cckbyyybbyyybkcc" +
			"cckbyybbbbyybkcc" +
			"cckkkkkkkkkkkkcc" +
			"PPPPPPPPPPPPPPPP" +
			"PPPPPPPPPPPPPPPP" +
			"kkkkkkkkkkkkkkkk",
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
