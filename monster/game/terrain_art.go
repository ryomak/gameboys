package game

// terrainColors は、草、道、水、草むら、花の絵の色。使い方は monster/docs/terrain-art.md にある。
func terrainColors() *symbolColors {
	return &symbolColors{
		'K': colorMeadowLine,
		'D': colorMeadowDark,
		'g': colorMeadowMid,
		'h': colorMeadowLight,
		'i': colorMeadowShine,
		'P': colorSandLine,
		'Q': colorSandDark,
		'p': colorSandMid,
		'q': colorSandLight,
		'r': colorSandShine,
		'W': colorBlueDark,
		'w': colorBlueMid,
		'v': colorBlueLight,
		'u': colorBlueShine,
		'b': colorPinkMid,
		'c': colorPinkLight,
		'y': colorYellowLight,
		'Z': colorCreamDark,
		'Y': colorCreamShine,
	}
}

func grassPatterns() []drawing {
	return []drawing{
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"ggggggggggggghgg" +
				"ggghggghgggghggg" +
				"ggggDgDggggggggg" +
				"gggggDgggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"ggggggggggghgggg" +
				"gggggggggggDgggg" +
				"gggggggggggggggg" +
				"gggggggghhgggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg",
		},
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggghhgg" +
				"gggghggggggggggg" +
				"ggggDggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggDgghggg" +
				"ggggggggggDgDggg" +
				"ggggggggggDDgggg" +
				"ggghgggggggggggg" +
				"gghggggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg",
		},
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"ggggggggghggghgg" +
				"ggggggggggDgDggg" +
				"gggggggggggDgggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"ggDgghgggggggggg" +
				"gggDgDgggggggggg" +
				"gggDDggggggggggg" +
				"gggggggggghhgggg" +
				"gggggggggggggggg" +
				"gggggghgggggghgg" +
				"ggggghgggggggDgg" +
				"gggggggggggggggg",
		},
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"gggggghggggggggg" +
				"ggggghgggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"gggggghhgggggggg" +
				"gggggggggggggggg" +
				"ggggggggggggghgg" +
				"gggggggggggghggg" +
				"gggggggggggggggg" +
				"ggghgggggggggggg" +
				"gggDgggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg" +
				"gggggggggggggggg",
		},
	}
}

func pathPatterns() []drawing {
	return []drawing{
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppqqqpppppppppp" +
				"pppppppppprQpppp" +
				"ppppppppppQQpppp" +
				"pppppppppppppppp" +
				"pppppppQpppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppQQppppqqppp" +
				"ppppppppppppqppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp",
		},
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppqqppp" +
				"ppppQQpppppppppp" +
				"pppppppppppppppp" +
				"ppppppqppppppppp" +
				"pppppppppppppppp" +
				"pppppppppprqpppp" +
				"ppppppppprpQQppp" +
				"pppppqqqppQQpppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp",
		},
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"ppppppppppQppppp" +
				"pppppprqpppppppp" +
				"ppppprpQQpppqqpp" +
				"ppppppQQpppppppp" +
				"pppppppppppppppp" +
				"ppppppppppprQppp" +
				"pppppppppppQQppp" +
				"pppppqqppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp" +
				"pppppppppppppppp",
		},
	}
}

func waterPatterns() []drawing {
	return []drawing{
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwvvvwwwwwwwww" +
				"wwvvwuwvvwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwWWww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwvvvwww" +
				"wwwWWWwwwvwwwvww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww",
		},
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwWWwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwvuuvwwww" +
				"wwwwwwwvwwwwvwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwvvvwwwwwwwwww" +
				"wwvwwwvwwwWWWWww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww",
		},
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwWWWwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwvvuvvwwwwww" +
				"wwwwvwwwwwvwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww" +
				"wwwWWwwwwwwwvvww" +
				"wwwwwwwwwwwwwwww" +
				"wwwwwwwwwwwwwwww",
		},
	}
}

func tallGrassPatterns() []drawing {
	return []drawing{
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"hDKhKDhhhDKhKDhh" +
				"DKDhDKDhDKDhDKDh" +
				"KhDhDDKDKhDhDDKD" +
				"KhDhDhDKKhDhDhDK" +
				"KDhhhDKhKDhhhDKh" +
				"DKhhhKDhDKhhhKDh" +
				"DDhDDhDhDDhDDhDh" +
				"DhDKKhDhDhDKKhDh" +
				"hDKhKDhhhDKhKDhh" +
				"hKDhDKhhhKDhDKhh" +
				"DhDhDDhDDhDhDDhD" +
				"KhDhDhDKKhDhDhDK" +
				"KDhhhDKhKDhhhDKh" +
				"DKhhhKDhDKhhhKDh" +
				"DDhDDhDhDDhDDhDh" +
				"DhDKKhDhDhDKKhDh",
		},
		{
			width: 16, height: 16,
			colors: terrainColors(),
			dots: "" +
				"hDKhKDhhhDKhKDhh" +
				"DKDiDKDhDKDhDKDh" +
				"KhDiDDKDKKDKDDKD" +
				"KhDhDhDKKKKKDhDK" +
				"KDhhhDKhKDhhhDKh" +
				"DKhhhKDhDKhhhKDh" +
				"DDhDDhDhDDhDDhDh" +
				"DhDKKhDhDhDKKhDh" +
				"hDKhKDhhhDKhKDhh" +
				"hKDhDKhhhKDiDKhh" +
				"DhDhDDhDDhDiDDhD" +
				"KhDhDhDKKhDhDhDK" +
				"KDhhhDKhKDhhhDKh" +
				"DKhhhKDhDKhhhKDh" +
				"DDhDDhDhDDhDDhDh" +
				"DhDKKhDhDhDKKhDh",
		},
	}
}

func flowerDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: terrainColors(),
		dots: "" +
			"................" +
			"...cc..........." +
			"..cyyc.........." +
			"..cyyb.........." +
			"...bb......YY..." +
			"...DD.....YyyY.." +
			"..D.D.....YyyZ.." +
			"...........ZZ..." +
			"...........DD..." +
			"......cc..D.D..." +
			".....cyyc......." +
			".....cyyb......." +
			"......bb........" +
			"......DD........" +
			".....D.D........" +
			"................",
	}
}

func treeDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
			't': colorTrunk,
			'k': colorOutline,
			'D': colorMeadowDark,
		},
		dots: "" +
			".....kkkkkk....." +
			"...kkGGGGGGkk..." +
			"..kGGGgGGGGGGk.." +
			".kGGgggGGGGGGGk." +
			".kGGGgGGGGgGGGk." +
			"kGGGGGGGGgggGGGk" +
			"kGGgGGGGGGgGGGGk" +
			"kGgggGGGGGGGGGGk" +
			"kGGgGGGGGGGGgGGk" +
			".kGGGGGgGGGgggk." +
			".kkGGGgggGGGgkk." +
			"..kkkGGgGGGkkk.." +
			"..DDkkkttkkkDD.." +
			"..DDDDkttkDDDD.." +
			"...DDkttttkDD..." +
			".....kkkkkk.....",
	}
}

func forestFloorDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			't': colorTrunk,
			'q': colorMoss,
			'Q': colorPine,
		},
		dots: "" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqqQqqqqqqqqqqqq" +
			"qqqqQqQqqqqqqqqq" +
			"qqqqqQqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqqqqqqqqttqqq" +
			"qqqqqqqqqqqqtqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqQqQqqqqqqqqqqq" +
			"qqqQqqqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq",
	}
}

func fernDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'G': colorTuft,
			'q': colorMoss,
			'Q': colorPine,
		},
		dots: "" +
			"qqqQqqqqqqqQqqqq" +
			"qQqQqQqqqQqQqQqq" +
			"qGQQQGqqqGQQQGqq" +
			"QqGQGqQqQqGQGqQq" +
			"GQQQQQGqGQQQQQGq" +
			"qGGQGGqqqGGQGGqq" +
			"QqGQGqQqQqGQGqQq" +
			"GQQQQQGQGQQQQQGQ" +
			"qGGQGGqQqGGQGGqQ" +
			"qQqQqQqQqQqQqQqQ" +
			"QGqQQGQQQGqQQGQQ" +
			"qQGQQqGQGqQGQQGq" +
			"GQQQQQQQQQQQQQQQ" +
			"qGGQGGqQqGGQGGqQ" +
			"qqqQqqQQQqqQqqQQ" +
			"qqqqqqqQqqqqqqqQ",
	}
}

func mushroomDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'c': colorWall,
			'k': colorOutline,
			'q': colorMoss,
			'Q': colorPine,
			'l': colorLilac,
			'L': colorViolet,
		},
		dots: "" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqqkkkkqqqqqqqqq" +
			"qqkLlLLkqqqqQqqq" +
			"qkLLLLlLkqqqqQqq" +
			"qkkkkkkkkqqqqqqq" +
			"qqqkcckqqqqqqqqq" +
			"qqqkcckqqqqqqqqq" +
			"qqqqkkqqqqkkkqqq" +
			"qqqqqqqqqkLlLkqq" +
			"qqqqqqqqkLLLLLkq" +
			"qqqqqqqqkkkkkkkq" +
			"qqQqQqqqqqkckqqq" +
			"qqqQqqqqqqkkkqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq",
	}
}

func coniferDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'G': colorTuft,
			't': colorTrunk,
			'k': colorOutline,
			'q': colorMoss,
			'Q': colorPine,
		},
		dots: "" +
			"qqqqqqqkkqqqqqqq" +
			"qqqqqqkGQkqqqqqq" +
			"qqqqqkGGQQkqqqqq" +
			"qqqqkGGQQQQkqqqq" +
			"qqqkkGQQQQkkkqqq" +
			"qqqqkGGGQQQkqqqq" +
			"qqqkGGGQQQQQkqqq" +
			"qqkGGQGQQQQQQkqq" +
			"qqkkGGGQQQQkkkqq" +
			"qqqkGGQGQQQQkqqq" +
			"qqkGGGGQQQQQQkqq" +
			"qkGGQGGQGQQQQQkq" +
			"kGGGGGQGQQQQQQQk" +
			"kkkkkkkttkkkkkkk" +
			"qqQQqqkttkqqQQqq" +
			"qqqqqqkkkkqqqqqq",
	}
}

func stumpDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'p': colorPath,
			'P': colorPebble,
			't': colorTrunk,
			'k': colorOutline,
			'd': colorShell,
			'q': colorMoss,
			'Q': colorPine,
		},
		dots: "" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqqqqqqqqqqqqq" +
			"qqqqkkkkkkkkqqqq" +
			"qqqkppppppppkqqq" +
			"qqkppPPPPPPppkqq" +
			"qqkpPppppppPpkqq" +
			"qqkpPpPPPPpPpkqq" +
			"qqkppPPPPPPppkqq" +
			"qqktppppppppdkqq" +
			"qqkttddddddddkqq" +
			"qqkttdtddtdddkqq" +
			"qkttddtddtdddtkq" +
			"qkkkttkkkkttkkkq" +
			"qqqQkkqQqqkkQqqq" +
			"qqqqqqqqqqqqqqqq",
	}
}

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
