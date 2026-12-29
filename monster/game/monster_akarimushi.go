package game

func akarimushiDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'w': colorWater,
			'W': colorWave,
			'R': colorRoofLine,
			'c': colorWall,
			'f': colorPetal,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'o': colorOrange,
			'O': colorRust,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			".........................kkk...................." +
			"................kkk.....kWWwk..................." +
			"......kkk......kyyyk....kWWwk..................." +
			".....kyyyk.....kyyyk...kWWWWwk......k..........." +
			".....kyyyk.....kyyyk..kWWWWWwk...kkkWkk........." +
			".....kyyyk......kkk...kWWWWWwk..kWWWWwk........." +
			"......kkk........k....kWWWWWwkkkWWWWWwwk........" +
			"........kk.......k...kWWWWWWwkWWWWWWWwk........." +
			".........k.......k...kWWWWWWwkWWWWWWWwk........." +
			".........k.......k...kWWWWWWwkWWWWWWwwk........." +
			"..........k......k...kWWWWWWwkWWWWWWwwk........." +
			"..........k......k...kWWWWWWwkWWWWWwwk.........." +
			"..........kk.....k...kWWWWWwwkWWWWwwwk.........." +
			"...........kkkkkkk...kWWWWWwwkWWWWwwk..........." +
			".........kkoooooookk.kWWWWWwkWWWWwwk............" +
			".......kkoooooooooookkWWWWwwkWWWwwwk............" +
			"......kooooooooooooooOkWWwwwkWWwwwk............." +
			"......kooooooooooooooOkWWwwkWwwwwk.............." +
			".....kooooooooooooooooOkwwkWwwwkk..............." +
			".....koekkooooooekkoooOkkwkwwwk..y..y..........." +
			"....kooekkooooooekkooooOkkkkkk.................." +
			"....kookkkooooookkkooooOkOOORk..kkkk............" +
			"....kookkkooooookkkooooOkOOOORkkoookkk....y....." +
			"....kookkkooooookkkoooOOkOOOOORkooooookk....y..." +
			"....kooooooocoooooooooOOkOOOOOORkooooooOk......." +
			".....ffocccccccccooffOOkOOOOOOORkoooooooOk...y.." +
			".....kocckckccccccoooOOkOOOOOOORkyyyyyooOk......" +
			"......kccckcccccccooOOkOOOOOOOORkyyyyyyooOk...y." +
			"......kcccccccccccOOOOkOOOOOOOORkyyyeyyyook....." +
			".......kcccccccccOOOkkOOOOOOOORRkyeeeeeyook....." +
			".........kkOcOOOOOkkOOOOOOOOOORRkyeeeeeyyok...y." +
			"...........kkkkkkkOOOOOOOOOOORRkyeeeeeeeyok....." +
			"..................kOOOOOOOORRRRkyyeeeeeyook....." +
			"...................kRROORRRRRkkkyyeeeeeyokk...y." +
			"...................kkkkkRRkkkkkyyyyyeyoook...y.." +
			"...................kk...kk...kkoooyyoookko......" +
			"...................kk...kk...kkkkkoookkk........" +
			"..................kkk...kk.y.kk..kkkko.........." +
			"..................kk....kk..kkk................." +
			"..................kk...kk...kk.................." +
			".......................kk...kky........y........" +
			".......................kk.......y..y..y........." +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................",
	}
}
