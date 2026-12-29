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
