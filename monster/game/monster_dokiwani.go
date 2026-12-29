package game

func dokiwaniDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'p': colorPath,
			'P': colorPebble,
			't': colorTrunk,
			'f': colorPetal,
			'k': colorOutline,
			'e': colorEye,
			'o': colorOrange,
			'O': colorRust,
			'v': colorFlame,
			'd': colorShell,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"...............kkkkk..kkkkk....................." +
			"..............koooookkoooook...................." +
			"..............koooookkoooook...................." +
			"..............koooookkoooook...................." +
			"..............kekkookkekkoOk...................." +
			".............koekkkkooekkkkk...................." +
			".............kokkkooookkkoOk...................." +
			".............kokkkooookkkoOk..k.....k..........." +
			"........kkkkkookkkooookkkoOOkkvk...kvk.........." +
			".....kkkoooooooooooooooooOOOkkvk...kvk.........." +
			"...kkooooooooooooooooooooOOOkkkkk.kkkkk........." +
			"..kooooooooooooooooooooooOOOkkkkkkkkkkkk.kkkk..." +
			"..kooooooooooooooooooooffOOkddddddddddtk..kOk..." +
			"..kooooooooooooooooooooffOOktttttttttttk..kOk..." +
			"..kOOooooooooooooooooOOOOOOkkkkkkkkkkkkk..koOk.." +
			"...kkOOOOOOOOOOOOOOOOOOOOOkkkkkkkkkkkk....koOk.." +
			"....kkkkOOOOOOOOOOkkkOOOkkddddddddddddk....kOk.." +
			"...kkkkkkkkkkkkkkkkkkkkkdddddddddddddddk...kOOk." +
			"...kpeepkeekkeeppeePPkkddddddddddddkdddk...kOOk." +
			"...kpepppepppepppePPPkkpddppddppddkkddppk..kOOk." +
			"....kkPPpppppPPPPPPkkookppddppddppkdppdtpk.kOOk." +
			"......kkkkPPPPPkkkkooookdddddddddkkddddttk.kOOk." +
			"..........kkkkk..koooookddddddddddkkdddttkkOOOk." +
			"................kkkkkoookdddddddddddkddttkoOOOk." +
			"...............koooOkpppkdddddddddddkddttkoOOk.." +
			"...............kooOOkppppkdppddppddkpdtppkoOOk.." +
			"..............koooOOkppppkpddppddpkddppttkOOOk.." +
			"..............kooOOkpppppkddddddddkdtttttkOOOk.." +
			"..............kOOOOkppppppktdddddddtttttkOOOOk.." +
			"..............kkkkkpppppppkttttttttttttkkOOOk..." +
			".................kppppppppkkkkktttttttkkOOOk...." +
			"..................kpppppppppoookkkkkkkkkOOk....." +
			".................kkkkkkkppppoooOOOOOOkkOkk......" +
			"................koooooookpppOOOOOOOOkOOOk......." +
			"...............kooooooooOkpOOOOOOOkkOOOOk......." +
			"...............koooooooOOkkkkkkkkkOOOOOOk......." +
			"...............kooooooOOOk......kOOOOOOOk......." +
			"................eOOOOOOOk........ekeOOkk........" +
			".................kekekkk...........kkk.........." +
			"................................................" +
			"................................................",
	}
}
