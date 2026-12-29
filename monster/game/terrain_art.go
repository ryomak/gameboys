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
