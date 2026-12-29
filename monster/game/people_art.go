package game

// heroColors は、主人公の色。どの向きでも同じ色になるよう、3つの絵で共有する。
func heroColors() *symbolColors {
	return &symbolColors{
		't': colorTrunk,
		's': colorSkin,
		'h': colorHair,
		'u': colorShirt,
		'y': colorHat,
		'k': colorOutline,
	}
}

func heroDownDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: heroColors(),
		dots: "" +
			"................" +
			".....kkkkkk....." +
			"....kyyyyyyk...." +
			"...kyyyyyyyyk..." +
			"...kyyyyyyyyk..." +
			".kkkkkkkkkkkkkk." +
			"...khsssssshk..." +
			"...kskssssksk..." +
			"...kskssssksk..." +
			"....kssssssk...." +
			"...kuuuuuuuuk..." +
			"..kskuuuuuuksk.." +
			"..kkkuuuuuukkk.." +
			"....kuukkuuk...." +
			"....kttkkttk...." +
			".....kk..kk.....",
	}
}

func heroUpDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: heroColors(),
		dots: "" +
			"................" +
			".....kkkkkk....." +
			"....kyyyyyyk...." +
			"...kyyyyyyyyk..." +
			"...kyyyyyyyyk..." +
			".kkkkkkkkkkkkkk." +
			"...khhhhhhhhk..." +
			"...khhhhhhhhk..." +
			"...khhhhhhhhk..." +
			"....khhhhhhk...." +
			"...kuuuuuuuuk..." +
			"..kskuuuuuuksk.." +
			"..kkkuuuuuukkk.." +
			"....kuukkuuk...." +
			"....kttkkttk...." +
			".....kk..kk.....",
	}
}

func heroRightDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: heroColors(),
		dots: "" +
			"................" +
			".....kkkkkk....." +
			"....kyyyyyyk...." +
			"...kyyyyyyyyk..." +
			"...kyyyyyyyyk..." +
			"..kkkkkkkkkkkkk." +
			"....khhhsssk...." +
			"....khhhsksk...." +
			"....khhsskskk..." +
			".....ksssssk...." +
			"....kuuuuuuk...." +
			"....kuuksuuk...." +
			"....kuuksuuk...." +
			"....kuukkuuk...." +
			"....kttkktttk..." +
			".....kk..kkk....",
	}
}

func villagerDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'g': colorGrass,
			't': colorTrunk,
			'f': colorPetal,
			's': colorSkin,
			'h': colorHair,
			'k': colorOutline,
			'o': colorOrange,
		},
		dots: "" +
			"ggggkkkkkkkkgggg" +
			"gggkhhhhhhhhkggg" +
			"ggkhhhhhhhhhhkgg" +
			"ggkhhsssssshhkgg" +
			"ggkhsssssssshkgg" +
			"ggkhsksssskshkgg" +
			"ggkhsksssskshkgg" +
			"ggkhsssssssshkgg" +
			"gggkkssffsskkggg" +
			"ggggkkkkkkkkgggg" +
			"gggkooooooookggg" +
			"ggksooooooooskgg" +
			"ggkkooooooookkgg" +
			"gggkooooooookggg" +
			"gggkkttkkttkkggg" +
			"ggggkkkggkkkgggg",
	}
}

func grasslandRivalFigureDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'g': colorGrass,
			'w': colorWater,
			'W': colorWave,
			'c': colorWall,
			's': colorSkin,
			'y': colorHat,
			'k': colorOutline,
			'b': colorDeepWater,
		},
		dots: "" +
			"ggggggkkkkkggggg" +
			"ggggkkyyyyykkggg" +
			"gggkyyyyyyyyykgg" +
			"gggkyyyyyyyyyykg" +
			"ggkyyysyysyyykgg" +
			"ggkyyssssssyykgg" +
			"ggkysskssksssykg" +
			"gggksskssksskkgg" +
			"gggkssssssssgkgg" +
			"ggggkWWWWWWkgggg" +
			"gggkWwWWWWwWkkkg" +
			"ggkskcccccckWWWk" +
			"ggkkkcccccckkWWk" +
			"ggggkcccccckgkkg" +
			"ggggkbbkkbbkgggg" +
			"ggggkkkggkkkgggg",
	}
}

func forestRivalFigureDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
			't': colorTrunk,
			's': colorSkin,
			'h': colorHair,
			'y': colorHat,
			'k': colorOutline,
			'q': colorMoss,
		},
		dots: "" +
			"qqqqqqqkkqqqqqqq" +
			"qqqqqkkgGkkqqqqq" +
			"qqqqkGgGGGgkqqqq" +
			"qqqkGGgGGGGGkqqq" +
			"qqqkGkkkkkkGkqqq" +
			"qqkGkhsssshkGkqq" +
			"qqkGksssssskGkqq" +
			"qqkGkskssksskGkq" +
			"qqqkkskssksskkqq" +
			"qqqqkssssssskqqq" +
			"qqqkGkkkkkkGkqqq" +
			"qqkGGGgyygGGGkqq" +
			"qqkskGGggGGkskqq" +
			"qqqkkGGGGGGkkqqq" +
			"qqqqkttkkttkqqqq" +
			"qqqqkkkqqkkkqqqq",
	}
}

func caveRivalFigureDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			't': colorTrunk,
			's': colorSkin,
			'k': colorOutline,
			'e': colorEye,
			'l': colorLilac,
			'L': colorViolet,
			'a': colorCaveFloor,
			'N': colorDeepRock,
			'x': colorCrystal,
		},
		dots: "" +
			"aaaaakkkkkkaaaaa" +
			"aaakkLLLLLLkkaaa" +
			"aakLLLlLLLLLLkaa" +
			"aakLkkkkkkkkLkaa" +
			"aakLkxekkxekLkaa" +
			"aakLkxxkkxxkLkaa" +
			"aakLLkkkkkkLLkaa" +
			"aakLssksskssLkaa" +
			"aakLssssssssLkaa" +
			"aaakLssssssLkaaa" +
			"aaakNkkkkkkNkaaa" +
			"aakNNNNxxNNNNkaa" +
			"aakskNNxxNNkskaa" +
			"aaakkNNNNNNkkaaa" +
			"aaaakttkkttkaaaa" +
			"aaaakkkaakkkaaaa",
	}
}

func championFigureDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			't': colorTrunk,
			'r': colorRoof,
			'R': colorRoofLine,
			's': colorSkin,
			'h': colorHair,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'L': colorViolet,
			'x': colorCrystal,
		},
		dots: "" +
			"rrrrkrrkkrrkrrrr" +
			"rrrkykkyykkykrrr" +
			"rrrkyyyxxyyykrrr" +
			"rrRkkkkkkkkkkrrr" +
			"rrkhhhhhhhhhhkrr" +
			"rrkhhsssssshhkrr" +
			"rrkhsskssksshkrr" +
			"rrkhsskssksshkrr" +
			"rrkhsssssssshkrr" +
			"rrrkhsssssshkrrr" +
			"rrkLkkkkkkkkLkrr" +
			"rkLLeeeyyeeeLLkr" +
			"rkLskeeeeeeksLkr" +
			"rkLLkeeeeeekLLkr" +
			"rkLLkttkkttkLLkr" +
			"rkkkkkkkkkkkkkkr",
	}
}
