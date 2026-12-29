package game

func shizukurageDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'w': colorWater,
			'W': colorWave,
			'f': colorPetal,
			'k': colorOutline,
			'e': colorEye,
			'b': colorDeepWater,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"................................................" +
			".......................kk......................." +
			"......................kwwk......................" +
			".....................kwwwwk....................." +
			"....................kwwwwwwk...................." +
			"..................kkwwwwwwwwkk.................." +
			".................kwwWwwwwwwwwwk................." +
			"...............kkwwWwwwwwwwwwwwkk..............." +
			"..............kwwwwWwwwwwwwwwwwwwk.............." +
			"............kkwwwwWwwwwwwwwwwwwwwwkk............" +
			"...........kwwwwwwWwwwwwwwwwwwwwwwwwk..........." +
			"..........kwwwwwwWwwwwwwwwwwwwwwwwwwwk.........." +
			".........kwwwwwwWwwwwwwwwwwwwwwwwwwwwwk........." +
			"........kwwwwwwwwwwwwwwwwwwwwwwwwwwwwwbk........" +
			".......kwwwwewwwwwwwwwwwwwwwwwwwwwwwwwbbk......." +
			".......kwwweewwwwwwwwwwwwwwwwwwwwwwwwwbbk......." +
			".......kwwweewweekwwwwwwwwweekwwwwwwwwbbk......." +
			".......kwwwewwwekkwwwwwwwwwekkwwwwwwwbbbk......." +
			".......kwwwwwwwkkkwwwwwwwwwkkkwwwwwwwbbbk......." +
			".......kwwwwwwwkkkwwwwwwwwwkkkwwwwwwbbbbk......." +
			"........kwwwwwwkkkwwwwwwwwwkkkwwwwwbbbbk........" +
			"........kwwwfffwwwwwkwwwkwwwwwfffwbbbbbk........" +
			".........kwwwwwwwwwwwkkkwwwwwwwwwbbbbbk........." +
			"..........kwwwwwwwwwwwwwwwwwwwwwbbbbbk.........." +
			"...........kwwwwkkkkkkkkkkkkkkkkbbbbk..........." +
			"...........kkkkkWWWWWWWWWWWWWWWWkkkkk..........." +
			"..........kkWWWWWWWWWWWWWWWWWWWWWWWWkk.........." +
			".........kWWWWWWWWWWWWWWWWWWWWWWWWWWWWk........." +
			"..........kkWWWWWWWWWWWWWWWWWWWWWWWWkk.........." +
			".........kWWkkkkWWWWWWWWWWWWWWWWkkkkWWk........." +
			".........kWWk...kkkkkkkkkkkkkkkk...kWWk........." +
			".........kWWk....kWWk......kWWk....kWWk........." +
			"........kWWWk....kWWk......kWWk....kWWWk........" +
			".........kWWWk..kWWWk......kWWWk..kWWWk........." +
			".........kWWWk..kWWWk......kWWWk..kWWWk........." +
			"..........kWWWk..kWWWk....kWWWk..kWWWk.........." +
			"..........kWWWk..kWWWk....kWWWk..kWWWk.........." +
			"...........kWWWk..kWWWk..kWWWk..kWWWk..........." +
			"..........kWWWk...kWWWk..kWWWk...kWWWk.........." +
			"..........kWWWk....kWWWkkWWWk....kWWWWk........." +
			".........kWWWk....kWWWk..kWWWk....kWWWWk........" +
			".........kWWWk....kWWWk..kWWWk.....kWWWk........" +
			"........kWWWk....kWWWk....kWWWk.....kWWWk......." +
			".........kWk.....kWWWk....kWWWk.....kkWk........" +
			"..........k.....kWWWk......kWWWk......k........." +
			".................kkk........kkk.................",
	}
}
