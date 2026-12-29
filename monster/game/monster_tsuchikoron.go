package game

func tsuchikoronDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'p': colorPath,
			'P': colorPebble,
			't': colorTrunk,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'o': colorOrange,
			'O': colorRust,
			'd': colorShell,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			".....................k.........................." +
			".....................kk...............kkk......." +
			"......................kk.............k..kkk....." +
			"......................kykk..........kk.........." +
			".......................kyyk........kk..........." +
			".......................kyyykkkkkkk.k............" +
			"........................kkkOOOOOOOkk............" +
			"........................kOOOOOOOOOOOk..........." +
			".......................kOOOOOOOOOOOOOk.........." +
			"......................kOOOOOOOOOOOOOOtk........." +
			"......................keekOOOOOeekOOOtk........." +
			".....................kOekkppppOekkOOOttk........" +
			".....................kOkkkpppppkkkOOOttk........" +
			".....................kOkkkpppppkkkOOtttk........" +
			".....................kpkkkpppppkkkOOtttk........" +
			"............kkkkkkk..kpppppppppppOOttttk........" +
			".........kkkdddddddkkkpppkpppkpppOttttk........." +
			".......kkdddddddddddddkpppkkkpppOtttttk........." +
			"......kddddddddddPPPdddppppppppptttttkkkk......." +
			".....kddddddddddPPPPPdddkpppppttttttkOOOOkk....." +
			"....kddddddddddddPPPdddddkktttttttkkkOOOOOOk...." +
			"...kddddPPPdddddddddddddddtkkkkkkkOOkOOOoOOtk..." +
			"...kdddPPPPPddddddddddddddtkkOOOOOOOkOOOOoOOk..." +
			"..kdddddPPPdddddddddddddkkdtkOOOOOOOkOOOOOoOtk.." +
			"..kddddddddddddddddddddkkkkkkOOOOOOOkOOOOOOOtk.." +
			"..kdddddddddddddddddddddkkkkkkOOOOOOkOOOOOOottk." +
			".kdddddddddddPPPddddddddddkkkkkOOOOOkOOOOOOOOtk." +
			".kddddddddddPPPPPddddddddddtkkOOOOOOkOOOOOOOttk." +
			".kdddddddddddPPPddddPPPddddttkOOOOOOkOOOOOOOttk." +
			".kdddddddddddddddddPPPPPdddttkOOOOOOkOOOOOOOtttk" +
			".kddddddddddddddddddPPPdddtttkOOOOOOkOOOOOOOttk." +
			".kdddddPPPddddddddddddddddtttkOOOOOOkOOOOOOtttk." +
			".kddddPPPPPdddddddddddddddtkkkkOOOOOkOOOOOOtttk." +
			"..kddddPPPdddddddddddddddtkkkkOOOOOOkOOOOOttttk." +
			"..kddddddddddddddddddddddkkkkOOOOOOOkOOOOOtttk.." +
			"..kdddddddddddddddddddddttktkOOOOOOOkOOOOttttk.." +
			"...kdddddddddddddddddddttttkkOOOOOOOkOOOttttk..." +
			"...kddddddddddPPPdddddtttttkkOOOOOOOkOttttttk..." +
			"....kddddddddPPPPPdddtttttk..ktttOttkttttttkk..." +
			".....kddddddddPPPddttttttk...kkkttttkttttkkkk..." +
			"......kttdddddddttttttttk...kkkkkkkkkkkkk..kkk.." +
			".......kktttttttttttttkk...kkkk.....kk.....kkk.." +
			".........kkktttttttkkk.....kkk......kk......kk.." +
			"............kkkkkkk.......kkk......kkk......kkk." +
			"...........................k.......kkk.......k.." +
			"....................................k...........",
	}
}
