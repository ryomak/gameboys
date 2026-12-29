package game

func nehorimoguDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
			'p': colorPath,
			'P': colorPebble,
			't': colorTrunk,
			'r': colorRoof,
			'f': colorPetal,
			's': colorSkin,
			'h': colorHair,
			'k': colorOutline,
			'e': colorEye,
			'd': colorShell,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"..................................kkkk.........." +
			".....................kkkkk......kkggGGk........." +
			"....................kgggggkk...kgggGGGk........." +
			".....................kggggGk.GkggGGGGk.........." +
			".....................kkGGGGGkGkGGGGkk..........." +
			".......................kkkkk.G.kkkk............." +
			"............................G..................." +
			"............................G..................." +
			"...........................kG..................." +
			"......................kkkkkdkkkkk..............." +
			"....................kkddddddddddtkk............." +
			"...................kdddddddddddddttk............" +
			"..................kdddddddddddddddttk..........." +
			".................kekkdddddddekkddddttk.........." +
			"................kdekkdddddddekkdddddttk........." +
			"...............kddkkkdddddddkkkddddddttk........" +
			"...............kddkkkdddddddkkkddddddttk........" +
			".............kkdddddddddddddddddddddddttk......." +
			".....kkkkkkkkskkkkddddddddddddddddddddttk......." +
			"....kfffrksssssssskkdddddddddddddddddddttk......" +
			"....kfffrksssssssssfkddddddddddddddddddttk......" +
			"....kffrrksssssssssfkddddddddddddddddddttk......" +
			"....krrrrksssssssssffkpdddddddddddddkkkkkk......" +
			".....kkkksssssssssffkppppppddddddddkddddtk......" +
			"......ksssssssssffffkpppppppddddddkddddddtk....." +
			"......kkkffkffffffkkppppppppppddddkddddddtk....." +
			"....kkdddkkkkkkkkkppppppppppppddddkddddddtk....." +
			"....kddddddddktkpppppppppppppppdddkddkkkkkkkkkk." +
			"...kddddddddddtkpppppppppppppppdddkdddkekkekkek." +
			"...kdddddddddttkpppppppppppppppddddktttkkkkk.kk." +
			"...kdddddddddttkppppppppppppppppddddkkkkk.kk.kk." +
			"...kkkkkkkkkkkkppppppppppppppppdddddktttk..k..k." +
			"...keekkeekkeekppppppppppppppppddkkkdkkkk..k..k." +
			"...kektkektkekpppppppppppppppppkkdddddddkk......" +
			"...kekkkekkkek.pppppppppppppppdkddddddddtk......" +
			"...kk..kk..kkkkpppppppppppppppkdddddddddttk....." +
			"...kk..kk.kkkttttpppppppppppdddkddddddtttkkkkP.." +
			"...k...k.ktkttttttpppppppppdddtkktdtttttkkttPk.." +
			"...k...kkttkttttttttkkptdttttttttkkktkkktddPthk." +
			".......kttttttddttttttkkkkktkkkkktttktttttPPPhk." +
			"........kttttttdtttttttttttktttttttddtttttPhhPP." +
			".........khtttttttttttttddttttttttttdttthPhhhk.." +
			"..........kkkhtttttttttttdttttttttttthhhPhkkk..." +
			".............kkkhhhhhhhhhhhhhhhhhhhhhhhkkk......" +
			"................kkkkkkkkkkkkkkkkkkkkkkk........." +
			"................................................",
	}
}
