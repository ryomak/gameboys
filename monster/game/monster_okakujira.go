package game

func okakujiraDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
			'p': colorPath,
			'P': colorPebble,
			'W': colorWave,
			't': colorTrunk,
			'f': colorPetal,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'v': colorFlame,
			'd': colorShell,
			'q': colorMoss,
			'Q': colorPine,
		},
		dots: "" +
			"................................................" +
			".........................kkkkk.................." +
			".......................kkgggggkk................" +
			"......................kggggggggGk..............." +
			"....................kkgggggggggGGkk............." +
			"...................kqkggggggggGGGkqk............" +
			"..................kqqkggggvvgGGGGkqqk..........." +
			".................kqqqkgggggGGGGGGkqqQk.........." +
			".................kqqqvvGGGGGGGGGkqqQQk.........." +
			".................kqqqqqkkGGGGGkvvqQQQk.........." +
			"..................kqqqqQQkkkkkqqqQQQk..........." +
			"...................kQQQQQkttkkQQQQQk............" +
			"....................kkkkkkttk.kkkkk............." +
			".........................kttk..................." +
			".................kkkkkkkkkkkk..................." +
			"..............kkkqqqqqqqqqqqkkk................." +
			"............kkqqqfqqqqqqqqqqqqqkk..............." +
			"...........kqqqqfyfqqqqqqqqqqqqqqk.............." +
			".........kkqqqqqqfqqqqqeqqqqqqqqqqkkkkkk....kkk." +
			".........kkWqqqqqqqqqqeyeqqqqqqqqeqkddddk...ktk." +
			"........kyWWWqqqqqqqqqqeqqqqqqqqeyeQkddddk.kdtk." +
			".......kqqqWqqqqqqqqqqqqqqqqfqqqqeqQQkddddkdttk." +
			".......kqqqqqqqqqqqqqqqqqqqfyfqqqqqQQkdddddtttk." +
			"......kkkkkkkkqqqqqqqqqqqqqqfqqqqqqQQkkdddtttk.." +
			".....kdddQQQdQQQkQQQkQQQkQQQkQQQkQQQkk.kktttk..." +
			"....kdddddQdddQdddQdddQdddQdddQdddQddtkkdkkktk.." +
			"...kddddekkddddddddddddddddddddddddddttkdddttk.." +
			"...kddddekkddddddddddddddddddddddddddttkdddttk.." +
			"..kdddddkkkdddddddddddddddddddddddddtttkdddtk..." +
			"..kdddddkkkdddddddddddddddddddddddddttttkdttk..." +
			"..kdddddkkkdddddddddddddddddddddddddttttkdttk..." +
			"..kdddddddddfffddddddddddddddddddddtttttkdtk...." +
			"..kdddddddddppkkkppppppdddddddddddtttttkdttk...." +
			"...kkkkdpppkkkkppppppkkkkppddddddttttttktttk...." +
			"...kddkkkkkppppppppppkdddkpppdddtttttttkttk....." +
			"....kpppppPppppPppppkdddddkpppPtttttttktkk......" +
			".....kppppPppppPppppPkddddtkppPptttttkkk........" +
			"......kpppPppppPppppPkdddddkppPpptttk..........." +
			".......kkpPPpppPPpppPkddddtkppPPptkk............" +
			".........kkPppppPppppPkdddttkppPkk.............." +
			"...........kkkkkkppppPpktttkkkkkkk.............." +
			"...........kdddddkkkkkkkkkkkkdddddk............." +
			"..........kdddddddk........kdddddddk............" +
			"..........kddddddtk........kddddddtk............" +
			"...........kddddtk..........kddddtk............." +
			"............kkkkk............kkkkk.............." +
			"................................................" +
			"................................................",
	}
}
