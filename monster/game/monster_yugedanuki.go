package game

func yugedanukiDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			't': colorTrunk,
			'c': colorWall,
			'f': colorPetal,
			'h': colorHair,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'd': colorShell,
			'n': colorRock,
			'N': colorDeepRock,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			".......e.................................e......" +
			"........e..............kkk..............e......." +
			"........e..............kyk..............e......." +
			"........e..............kyk..............e......." +
			"....ee.e...kkkk.....kkkkkkkkk.....kkkk...e.ee..." +
			"....e...e.khhhhk..kknnnnnnnnnkk..khhhhk.e...e..." +
			"...ee...ekhhhhhhk.knnnnnnnnnnnk.khhhhhhke...ee.." +
			"....e....khhfffhkkkknnnnnnnnNkkkkhfffhhk....e..." +
			"....ee...khhfffkkdddkkkkkkkkkdddkkfffhhk...ee..." +
			"....e....khhffkdddddddddddddddddddkffhhk....e..." +
			"...ee.....khhkdddddddddddddddddddddkhhk.....ee.." +
			"....e......kkddddddddddddddddddddddtkk......e..." +
			"....ee......kddhhhhdddddddddddhhhhdtk......ee..." +
			"...........kddhhekkhhdddddddhhekkhhttk.........." +
			"...........kdhhhekkhhdddddddhhekkhhhtk.........." +
			"...........khhhhkkkhhhdddddhhhkkkhhhhk.........." +
			"...........khhhhkkkhhhdcccdhhhkkkhhhhk.........." +
			"...........khhhhkkkhccccccccchkkkhhhhk.........." +
			"...........kdhhhhhhcccckkkcccchhhhhhtk.........." +
			"...........kdhhhhhcccccckcccccchhhhhtk.........." +
			"............kffhhhcccccckcccccchhhffk..........." +
			"............kdddddcccckckckcccctttttk..........." +
			".............kddddccccckckcccccttttk............" +
			"..............kttddcccccccccccttttkk............" +
			"...............kktttccccccccctttkkddkkkkkk......" +
			"...............kdkkktttccctttkkkddddtkddddk....." +
			"..............kkkdddkkkkkkkkkkdddddkkkdddddk...." +
			"............kkhhkdddknnnnnnnnnkdddkhhhkhhhhhk..." +
			"............khhhhkdknnnnnnnnnnnkddkhhhhkhhhhhk.." +
			"...........khhhhhkkennnnnnnnnnnNkdkhhhhkhhddtk.." +
			"...........khhhhkkeennnnnnnnnnnNNkkhhhhhkdddtk.." +
			"..........khhhhhkkennnnnnnnnnnnNNkdkhhhhkdddttk." +
			"..........khhhhkdkennnnnnnnnnnnNNkdkhhhhkddtttk." +
			"...........khhkkdknnnnnnnnnnnnnNNkdtkhhhkddhhhk." +
			"...........kkkkddknnnnnnnnnnnnNNNkdttkkkhhhhhhk." +
			"..............kddknnnnnnnnnnnNNNNkttttkhhhhhhk.." +
			"...............kdkyyyyyyyyyyyyyyyktttktttttttk.." +
			"...............kddknnnnnnnnNNNNNkttttkktttttk..." +
			"................kkkkNNNNNNNNNNNktkkkk..kkkkk...." +
			"..............kkhhhkkNNNNNNNNNkkkhhhkk.........." +
			".............khhhhhhhkkkkkkkkkkhhhhhhhk........." +
			".............khhhhhhhkktttttttkhhhhhhhk........." +
			".............khhhhhhhk.kkkkkkkkhhhhhhhk........." +
			"..............kkhhhkk..........kkhhhkk.........." +
			"................kkk..............kkk............" +
			"................................................",
	}
}
