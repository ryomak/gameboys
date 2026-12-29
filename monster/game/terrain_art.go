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
