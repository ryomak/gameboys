package game

func groundDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
		},
		dots: "" +
			"gggggggggggggggg" +
			"gggggggggggggggg" +
			"gggGgggggggggggg" +
			"ggggGgGggggggggg" +
			"gggggGgggggggggg" +
			"gggggggggggggggg" +
			"gggggggggggggggg" +
			"gggggggggggggggg" +
			"gggggggggggggggg" +
			"ggggggggggGggggg" +
			"gggggggggggGgGgg" +
			"ggggggggggggGggg" +
			"gggggggggggggggg" +
			"gggggggggggggggg" +
			"gggggggggggggggg" +
			"gggggggggggggggg",
	}
}

func pathDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'p': colorPath,
			'P': colorPebble,
		},
		dots: "" +
			"pppppppppppppppp" +
			"pppppppppppppppp" +
			"ppPPpppppppppppp" +
			"pppppppppppppppp" +
			"pppppppppppPpppp" +
			"pppppppppppppppp" +
			"pppppppppppppppp" +
			"pppppPpppppppppp" +
			"pppppppppppppppp" +
			"pppppppppppppPPp" +
			"pppppppppppppppp" +
			"pppppppppppppppp" +
			"pppPpppppppppppp" +
			"ppppppppPPpppppp" +
			"pppppppppppppppp" +
			"pppppppppppppppp",
	}
}

func flowerDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
			'f': colorPetal,
			'y': colorHat,
		},
		dots: "" +
			"gggggggggggggggg" +
			"gggffggggggggggg" +
			"ggfyyfgggggggggg" +
			"ggfyyfgggggggggg" +
			"gggffggggggggggg" +
			"gggGgggggggffggg" +
			"gggGGgggggfyyfgg" +
			"gggGggggggfyyfgg" +
			"gggggggggggffggg" +
			"ggggggggggggGggg" +
			"gggggffggggGGggg" +
			"ggggfyyfggggGggg" +
			"ggggfyyfgggggggg" +
			"gggggffggggggggg" +
			"gggggGgggggggggg" +
			"gggggGGggggggggg",
	}
}

func tallGrassDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
		},
		dots: "" +
			"gggGggggggggGggg" +
			"gGgGgGgggGggGggG" +
			"gGGGgGgggGGgGgGG" +
			"ggGGGGggggGGGGGg" +
			"GgGGGgGgGgGGGGgg" +
			"GGgGGGGgGGgGGgGG" +
			"gGGGGGgggGGGGGGg" +
			"ggGGGggggggGGGgg" +
			"ggggGgggggggGggg" +
			"gGggGgGgggGgGgGg" +
			"gGGgGGGgggGGGgGg" +
			"ggGGGGggGgGGGGgg" +
			"GgGGGGgGGGgGGGgG" +
			"GGgGGgGGgGGGGgGG" +
			"gGGGGGGgggGGGGGg" +
			"ggGGGGggggggGGgg",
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
		},
		dots: "" +
			"gggggkkkkkkggggg" +
			"gggkkGGGGGGkkggg" +
			"ggkGGGgGGGGGGkgg" +
			"gkGGgggGGGGGGGkg" +
			"gkGGGgGGGGgGGGkg" +
			"kGGGGGGGGgggGGGk" +
			"kGGgGGGGGGgGGGGk" +
			"kGgggGGGGGGGGGGk" +
			"kGGgGGGGGGGGgGGk" +
			"gkGGGGGgGGGgggkg" +
			"gkkGGGgggGGGgkkg" +
			"ggkkkGGgGGGkkkgg" +
			"ggGGkkkttkkkGGgg" +
			"ggGGGGkttkGGGGgg" +
			"gggGGkttttkGGggg" +
			"gggggkkkkkkggggg",
	}
}

func waterDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'w': colorWater,
			'W': colorWave,
		},
		dots: "" +
			"wwwwwwwwwwwwwwww" +
			"wwwwwwwwwwwwwwww" +
			"wwwWWWwwwwwwwwww" +
			"wwWwwwWwwwwwwwww" +
			"wwwwwwwwwwwwwwww" +
			"wwwwwwwwwwwwwwww" +
			"wwwwwwwwwwWWWwww" +
			"wwwwwwwwwWwwwWww" +
			"wwwwwwwwwwwwwwww" +
			"wwwwwwwwwwwwwwww" +
			"wwwwWWWwwwwwwwww" +
			"wwwWwwwWwwwwwwww" +
			"wwwwwwwwwwwwwwww" +
			"wwwwwwwwwwwwwwww" +
			"wwwwwwwwwwwwWWww" +
			"wwwwwwwwwwwWwwWw",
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
