package game

func kasagaeruDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
			'w': colorWater,
			'W': colorWave,
			'c': colorWall,
			'f': colorPetal,
			'k': colorOutline,
			'e': colorEye,
			'm': colorMint,
			'M': colorTeal,
			'Q': colorPine,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			".......................kkkkkkkkkkk.............." +
			"...................kkkkMMMMmmmMMMMkkkk.........." +
			".................kkMMMMMMmmmmmmmMMMMMMkk........" +
			"...............kkMMMMMMmmmmMmMmmmmMMMMMMkk......" +
			"..............kMMMMMMmmMmmMMmMMmmMmmMMMMMQk....." +
			".............kMMMMMmmMMmmMMMmMMMmmMMmmMMMMQk...." +
			"............kMMMmmmMMMmmMMMMmMMMMmmMMMmmmMMQk..." +
			"...........kMMmmmMMMMmMMMMMMmMMMMMMmMMMMmmmMQk.." +
			"..........kkkmmQkkkQmQkkkQQQkkkQQQkkkQQQkkkmQkk." +
			"........kkMMMkkkMMMkkkMMMkkkMMMkkkMMMkkkMMMkkkk." +
			"........kkMMMkkkMMMkkkMMMkkkMMMkkkMMMkkkMMMkkkk." +
			"..........kkk...kkk...kkk...kkkk..kkk...kkk...k." +
			".....w.......................kggk..............." +
			"....wWw...kkkkk........kkkkk.kggk..............." +
			"....www..kggggGk......kggggGkkggk..............." +
			"........kggggggGk....kggggggGkkgk..............." +
			"........kgekkggkkkkkkkkekkggGkkgk..............." +
			"........kgekkggggggggggekkgggkkgk..............." +
			"........kgkkkggggggggggkkkgggkkgk..........w...." +
			"........kgkkkggggggggggkkkgggkkgk.........wWw..." +
			"........kgkkkggggggggggkkkgggGkgk.........www..." +
			".......kggggggggggggggggggggggGkk..............." +
			".......kggggggggggggggggggggggGkk..............." +
			".......ffgggggggggggggggggggffGkk..............." +
			"......kgggggggggggggggggggggggGGkkk............." +
			".......kkgggggggggggggggggggkgkkggGk............" +
			".......kgkkkkgggggggggggkkkkkkgkkggkkkkk........" +
			".......kgggggkkkkkkkkkkkgggkgggggkkggggGk......." +
			"........kggggggggggggggggggkgggggkkgggggGk......" +
			".........kgggggggggggggggGGkgggggkkggggggGk....." +
			"..........kkGgggggggggGGGGGkkkgkkkgggggggGk....." +
			"....w.......kkkGGGGGGGGGkkkccgkggkgggggggGk....." +
			"...wWw.......kckkkkkkkkkcccccggggkggggggggGk...." +
			"...www.......kcccccccccccccccgggggkggggggGGk...." +
			".............cccccccccccccccccggggkggggggGGk...." +
			"..............cccccccccccccccgggggkggggggGk....." +
			"..............cccccccccccccccggggGGkggggGGk....." +
			".............kcccccccccccccccggGGGGkkGGGGGk....." +
			"............kggcccccccccccccgGGGGkkggkkkkkk....." +
			".............kGgcccccccccccGGGGkkgggggGGGk......" +
			"..............kkkGcccccccGkkkkkGGgGGGGGGkk......" +
			".................k.......k.....kkkkGkkkk........" +
			"...................................k............" +
			"................................................" +
			"................................................" +
			"................................................",
	}
}
