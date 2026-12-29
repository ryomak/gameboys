package game

func caveMouthDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'P': colorPebble,
			'k': colorOutline,
			'A': colorCaveShade,
			'N': colorDeepRock,
		},
		dots: "" +
			"NNNNNNNNNNNNNNNN" +
			"NNkkkkNNNkkkkkNN" +
			"kkkkkkkkkkkkkkkk" +
			"kkkkkkkkkkkkkkkk" +
			"kkkkkkkkkkkkkkkk" +
			"kkkkkkkkkkkkkkkk" +
			"kkkkkkkkkkkkkkkk" +
			"kkkkkkkkkkkkkkkk" +
			"kkkkkkkkkkkkkkkk" +
			"kkkkkkkkkkkkkkkk" +
			"kkkkkkkkkkkkkkkk" +
			"kNNkkkNNNNkkkNNk" +
			"NNNNNNNNNNNNNNNN" +
			"AANNNAAAANNNAAAN" +
			"AAAAAAAAAAAAAAAA" +
			"PPAAAPPPPAAAAPPP",
	}
}

func caveFloorDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'a': colorCaveFloor,
			'A': colorCaveShade,
		},
		dots: "" +
			"aaaaaaaaaaaaaaaa" +
			"aaaaaaaaaaaaaaaa" +
			"aaaAAaaaaaaaaaaa" +
			"aaaaaaaaaaaaaaaa" +
			"aaaaaaaaaaaAaaaa" +
			"aaaaaaaaaaAAaaaa" +
			"aaaaaaaaaaaaaaaa" +
			"aaaaaaaaaaaaaaaa" +
			"aaaaaaaaaaaaaaaa" +
			"aaAaaaaaaaaaaaaa" +
			"aaaAaaaaaaaaaaaa" +
			"aaaaaaaaaaaaAAaa" +
			"aaaaaaaaaaaaaaaa" +
			"aaaaaaAAaaaaaaaa" +
			"aaaaaaaaaaaaaaaa" +
			"aaaaaaaaaaaaaaaa",
	}
}

func glowMossDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'g': colorGrass,
			'y': colorHat,
			'q': colorMoss,
			'a': colorCaveFloor,
			'A': colorCaveShade,
		},
		dots: "" +
			"aaaaaaaaaaaaaaaa" +
			"aaaaaqqqaaaaaaaa" +
			"aaaqqgqqqaaaaaaa" +
			"aaqqgyqqgqaaaaaa" +
			"aaqgqqqqqqqaaaaa" +
			"aaaqqqgyqqqaaaaa" +
			"aaaaqqqgqqaaaaaa" +
			"aaaaaqqqaaaaaaaa" +
			"aaaaaaaaaaaqqaaa" +
			"aaaaaaaaaqqgqqaa" +
			"aaAaaaaaaqgyqqqa" +
			"aaaAaaaaaqqqgqqa" +
			"aaaaaaaaaaqqqqaa" +
			"aaaaqqaaaaaaaaaa" +
			"aaaqgqqaaaaaaaaa" +
			"aaaaqqaaaaaaaaaa",
	}
}

func caveWallDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'k': colorOutline,
			'n': colorRock,
			'N': colorDeepRock,
		},
		dots: "" +
			"nnnnnnnknnnnnnnn" +
			"nnnnnnNknnnnnnnn" +
			"nnnnnnNknnnnnnnN" +
			"nnnnnNNknnnnnnNN" +
			"NnnnNNkNknnnnNNk" +
			"kNNNNkNNNkkNNkkN" +
			"NkkkkNNNNNNkkNNN" +
			"nnnkNnnnnnnNkNnn" +
			"nnnNknnnnnnnNknn" +
			"nnnNknnnnnnnNknn" +
			"nnnNknnnnnnnNknn" +
			"nnNNknnnnnnNNknn" +
			"nNNkNknnnnNNkNkn" +
			"kkkNNNkkkkkkNNNk" +
			"NNNNNNNNNNNNNNNN" +
			"NNNNNNNNNNNNNNNN",
	}
}

func stalagmiteDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'k': colorOutline,
			'a': colorCaveFloor,
			'A': colorCaveShade,
			'n': colorRock,
			'N': colorDeepRock,
		},
		dots: "" +
			"aaaaaaaaaaaaaaaa" +
			"aaaaaaakkaaaaaaa" +
			"aaaaaakankaaaaaa" +
			"aaaaaakanNkaaaaa" +
			"aaaaaakanNkaaaaa" +
			"aaaaakannNkaaaaa" +
			"aaaaakannNkaaaaa" +
			"aaakakannNNkaaaa" +
			"aakakannnNNkaaaa" +
			"aakakannnNNkkaaa" +
			"akannkannNNkNkaa" +
			"akannkannNNNkNka" +
			"kannnkannnNNkNNk" +
			"kannNkannnNNkNNk" +
			"AkkkkkkkkkkkkkkA" +
			"AAAAAAAAAAAAAAAA",
	}
}

func crystalDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'w': colorWater,
			'k': colorOutline,
			'e': colorEye,
			'a': colorCaveFloor,
			'A': colorCaveShade,
			'x': colorCrystal,
		},
		dots: "" +
			"aaaaaaaaaaaaaaaa" +
			"aaaaaaakkaaaaaaa" +
			"aaaaaakexkaaaaaa" +
			"aaaaakexxwkaaaaa" +
			"aakaakexxwkaaaaa" +
			"akxkakexxwkakkaa" +
			"kexwkkexxwkkxwka" +
			"kexwkkexxwkexwka" +
			"kexwkkexxwkexwka" +
			"kexxwkexxwkexwka" +
			"akexwkexxwkexwka" +
			"akexwkexxwkxwkaa" +
			"aakexkexxwkxwkaa" +
			"aAkkxkexxwkwkAaa" +
			"AAAkkkkkkkkkkAAA" +
			"aAAAAAAAAAAAAAAa",
	}
}
