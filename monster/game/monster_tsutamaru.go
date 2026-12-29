package game

func tsutamaruDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
			'p': colorPath,
			't': colorTrunk,
			'f': colorPetal,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'd': colorShell,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"......................kkk......................." +
			".....................kfffk......................" +
			"....................kfffffkkkk.................." +
			".................kkkkfffffkfffk................." +
			"................kfffkffffkfffffk................" +
			"...............kfffffkkkkkfffffk................" +
			"...............kfffffkyyykfffffk................" +
			"...............kfffffkyyykkkkfk................." +
			"................kfffkkyyykfffk.................." +
			".................kkkffkkkfffffk................." +
			".................kfffffkkfffffk................." +
			".................kfffffkkfffffkk................" +
			"..................kfffkGdkfffkddkk.............." +
			"...................kkkGGddkkkdddddkk............" +
			"..................kddGGdddddddddddGdk..........." +
			".................kdddGGdddddddddGGgGGk.........." +
			"................kdddGGGdddddddddGgggGdk........." +
			"................kdddGGGdddddddddGGgGGdk........." +
			".......kkkkk...kddGddGGdddddddddGGGddddk........" +
			".....kkgggggkkkdGGgGGGGddddddddGGGdddddtk......." +
			"...kkgggggggggkdGgggGGGGdddddddGGGdddddtk......." +
			"...kgggggggggkddGGgGGdGGdddddddGGdddddddtk......" +
			"..kggggggggggkdddGGGGGGGdddddGGGGGddddddtk......" +
			"..kggeekgggggkddGGGGGGGGGddGGGGGGGGdddddtk......" +
			".kgggekkggggkdGGGGGdGGGGGGGGGGGdGGGGddddGGk....." +
			".kgggkkkggggkGGGGddddGGGGGGGGddddGGGGGGGGGG....." +
			".kgggkkkggggGGGGddddddGGGGGGgGGdddGGGGGGGGk....." +
			".kgggkkkggggkGddddddGdddGdGgggGddddGGgGGdtk....." +
			".kgggggggggkddddddGGgGGdddGGgGGddddGgggGdttk...." +
			"..kggggggfffddddddGgggGdddddGddddddGGgGGdttk...." +
			"..kgggkggggkddddddGGgGGddddddddddddddGdddttk...." +
			"...kkkgggGGkddddddddGddddddddddddddddddddttk...." +
			"...kkGGGGGGkdddddddddddddddddddddddddddddttk...." +
			".....kkGGGkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkk..." +
			".......kkkkpppppppppppppppppppppppppppppppppkkk." +
			"..........kpppppppppppppppppppppppppppppppppkk.." +
			"..........kpppppppppppppppppppppppppppppppppk..." +
			"..........kkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkk..." +
			".............kgggggGGk........kgggggGGk........." +
			"............kgggggGGGGk......kgggggGGGGk........" +
			".............kgggGGGGk........kgggGGGGk........." +
			".............kGGGGGGGk........kGGGGGGGk........." +
			"..............kGGGGGk..........kGGGGGk.........." +
			"...............kkkkk............kkkkk..........." +
			"................................................" +
			"................................................",
	}
}
