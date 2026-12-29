package game

func soyosuzumeDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'f': colorPetal,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'O': colorRust,
			'm': colorMint,
			'M': colorTeal,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"............................kkkk................" +
			".........................kkkmmmmk..............." +
			".......................kkmmmmmmmk..............." +
			".......................kmmmkkkkmmk.............." +
			"......................kmmmk....kmmk............." +
			"......................kmmk....kmmmk............." +
			"....eee...............kmk...kkmmmkk............." +
			"...e...e...e.........kmmk...kmmkk..............." +
			"........eee..........kmkk...kkk................." +
			"..................kkkkkmkkkkk............eee...." +
			"................kkmmmmmmmmmmmkk.........e...e..." +
			"..............kkmmmmmmmmmmmmmmmkk............ee." +
			".............kmmmmmmmmmmmmmmmmmmmk.............." +
			"............kmmmmmmmmmmmmmmmmmmmmmk............." +
			"...........kmmmmmmmmmmmmmmmmmmmmmmmk............" +
			"..........kmmmmmmmmmmmmmmmmmmmmmmmmmk..........." +
			".........kmmmmmmmmmmmmmmmmmmmmmmmmmmMk.........." +
			".........kmmeekmmmmmmmmmmmmmmmmmmmmmMk.........." +
			"........kmmmekkmmmmmmmmmmmmmmmmmmmmmmMk........." +
			"........kmmmkkkmmmmmmmmmmmmmmmmmmmmkkkkk........" +
			"......kkkmmmkkkmmmmmmmmmmmmmmmmkkkkMMMMk........" +
			"....kkyykmmmkkkmmmmmmmmmmmmkkkkMMMMMMMMk.....kk." +
			"..kkyyyykmmmmmmeeeeeeemkkkkMMMMMMMMMMMMMk..kkMk." +
			"kkkyyyyykmmmmeeeeeeeeeeekMMMMMMMMMMMMMMMkkkMMk.." +
			"...kkkyykmmeeeeeeeeeeeeekMMMMMMMMMMMMMMMkMMMMk.." +
			"......kkkmeeeeefffeeeeeekMMMMMMMMMMMMMMMkMMMMk.." +
			".......kmmeeeeeefeeeeeeekMMMMMMMMMkMMMMMkMMMk..." +
			".......kmeeeeeeeeeeeeeeekMMMMMMMkkMMMMMkMMMMMk.." +
			"........keeeeeeeeeeeeeeekMMMMkkkMMMMMMMkMMMMMk.." +
			"........keeeeeeeeeeeeeeekMMMMMMMMMMkMMkMMMMMMMk." +
			"........eeeeeeeeeeeeeeeeekMMMMMMMkkMMMkMMMMMMkk." +
			".........eeeeeeeeeeeeeeeeekMMMMkkMMMMkMMMMMkk..." +
			".........eeeeeeeeeeeeeeeeeekMMMMMkkkkkMMMkk....." +
			".........eeeeeeeeeeeeeeeeeeekkkkkMMMkMMkk......." +
			"..........eeeeeeeeeeeeeeeeemmmMMMMMkkkk........." +
			"..........eeeeeeeeeeeeeeeeemMMMMMMk............." +
			"...........eeeeeeeeeeeeeeeMMMMMMMk.............." +
			".............eeeeeeeeeeeMMMMMMMkk..............." +
			"...............eeeeeeeMMMMMMMkk................." +
			"..................kkkkkMkkkkk..................." +
			"...................OOO.k..OOO..................." +
			"...................OOO....OOO..................." +
			"...................OOO....OOO..................." +
			"...................OOO....OOO..................." +
			".................OOOOOO.OOOOOO.................." +
			"................................................",
	}
}
