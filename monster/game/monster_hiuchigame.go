package game

func hiuchigameDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'P': colorPebble,
			'f': colorPetal,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'o': colorOrange,
			'O': colorRust,
			'v': colorFlame,
			'n': colorRock,
			'N': colorDeepRock,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			".............................kk................." +
			"............................kvvk..k...o........." +
			"............................kvvk.kvk............" +
			".........................k..kvvvkvvk............" +
			"....................y...kvkkvvvvvvvk............" +
			".........................kvvvvvvvvk............." +
			".........................kyyyyyyyyk......y......" +
			".........................kyyyyyyyyk.....yey....." +
			"..........................kyyyyyyyk......y......" +
			".......................kkkkkkkkkkk.............." +
			"......................kknnnnnnnknk.............." +
			".....................knknnnnnnnknnkk............" +
			"....................knnknnnnnnnknnNNk..........." +
			"...................knnkknnnnnnnknnnNNk.........." +
			"..................knnnknnnnnnnnknnnNNNk........." +
			".......kkkkk.....kPnnnknnnnnnnnknnnNNNNk........" +
			".....kkoooookk..kPnnnkknnnnnnnnknnnnNNNk........" +
			"....koooooooook.kPnnnknnnnnnnnnknnnnNNNNk......." +
			"...koooooooooookPnnnnknnnnkkkkkkkkknnNNNk......." +
			"..kooooooooooookPnnnnkkkkkknnnnnkvvkkNNNNk......" +
			"..kooooekoooookPnnnkkknnnnnnnnnnkvvnnkkkNk......" +
			"..kooookkoooookPnkknnkvvnnnnnnnnkkvvnnNkkkk....." +
			".koooookkooooknnkknnnnvvvnnnnnnnnkvvnnNNNNk....." +
			"..kooookkooookkknnnnnnkvvyynnnnnnknvvnnNNNk....." +
			"..koooooooooOknnnnnnnnnkvvynnnnnnknvvnnNNNk....." +
			"..kkkkoooooffknnnnnnnnnkkvvvnnnnnkknvvnNNNk....." +
			"...kooooooOffknnnnnnnnnnknvvnnnnnnknvvnnNNk....." +
			"....kooooOOOknnnnnnnnnnnnknnnnnnnnknnnnnNNNk...." +
			".....kkoOOOOkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkk...." +
			".......kkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkk...." +
			"........koooknnNNNNNnnnnnNNNNNnnnnnNNNNNnnnk...." +
			".........kooknnNNNNNnnnnnNNNNNnnnnnNNNNNnnnk...." +
			"..........kookkkkkkkkkkkkkkkkkkkkkkkkkkkkkk....." +
			"...........kooooookoooooooooooooooooooooookkk..." +
			"............kkkkkkoooooooooookkkkooooooookOOOk.." +
			"............koooOkOOOOOOOOOOkoooOkOOOOOOkOOkk..." +
			"...........kooooOOkOOOOOOOOkooooOOkOOOkkkkk....." +
			"..........koooooOOOkOOOOOOkoooooOOOkkkk........." +
			"..........koooooOOOkkkkkkkkoooooOOOkOOk........." +
			"..........koooooOOOkOk....koooooOOOkOOk........." +
			"..........koooooOOOkOk....koooooOOOkOOk........." +
			"...........keoeoOOkOk......keoeoOOkOOk.........." +
			"............koooOkkk........koooOkkkk..........." +
			".............kkkk............kkkk..............." +
			"................................................" +
			"................................................",
	}
}
