package game

func sunafukuroDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'p': colorPath,
			'P': colorPebble,
			't': colorTrunk,
			'c': colorWall,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'd': colorShell,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"........k..........................k............" +
			"........kkk......................kkk............" +
			"........kddkk...kkkkkkkkkkkk...kkddk............" +
			"........kddddkkkdPddPPddPdddkkkddddk............" +
			".........kddddddddddPPddddddddddddk............." +
			".........kdddddkddddPPdddddkddddddk............." +
			".........kddkkkckkkdddddkkkckkkdddk............." +
			".........kdkccccccckdddkccccccckddk............." +
			".........kkccccccccckdkccccccccckdk............." +
			".........kkcykkkkycckdkcykkkkycckdk............." +
			".........kccykekkyccckccykekkyccckk............." +
			".........kccykkkkyccckccykkkkyccckk............." +
			".........kccykkkkyccckccykkkkyccckk............." +
			".........kccykkkkyccckccykkkkyccckk............." +
			".........kccccccccckkkkcccccccccckkk........py.." +
			".........kkcccccccckyykccccccccckdkk........PP.." +
			"..........kcccccccckyykccccccccckkddk..........." +
			"...........kccccccckkkdkccccccckkkdddk.........." +
			"...........kkkkckkkdddddkkkckkkkktkkkk.........." +
			"...........kdkdkdddddddddddkddktddddddk........." +
			"..........kdddkkddddddddddddkkddddddtdk....py..." +
			"..........kddkppkkkkkkkkkkkkdkddddtddddk...PP..." +
			"..........kddkpppppppppppppkdkddtddddddk........" +
			"..........kdkpppppppppppppppkktddddddtddk......." +
			"..........kdkpppppppppppppppkkdddddtddddk......." +
			"..........kkppPpppPpppPpppPppkdddtddddddtk...py." +
			"..........kkpppppppppppppppppkdtddddddtddk...PP." +
			"..........kkpppppppppppppppppkkdddddtddddk......" +
			"..........kkpppppppppppppppppkdkddtddddddk......" +
			"...........kPpppPpppPpppPpppPkddkddddddtdk......" +
			"...........kpppppppppppppppppkdddkyyyyyyyk......" +
			"..py.......kpppppppppppppppppkddddkyyyyyyk......" +
			"..PP........kpppppppppppppppkdddddkyyyyyykk....." +
			"............kpPpppPpppPpppPpkddddddkyyyyykdkk..." +
			".............kpppppppppppppkdddddddkkyyyyktddk.." +
			".............kpppppppppppppkddddddktdkkyykdtdk.." +
			"....py........kpppppppppppkddddddkddtddkkkddtk.." +
			"....PP.........kkpppPpppkkddddddkkdddtdddtdddk.." +
			"...............kkkkkkkkkkkkkkkkk..kkddtdddtddk.." +
			"...............kyyyykkkkkyyyyk......kddtdddtdk.." +
			"......py.......kykyyk...kykyyk.......kkkkkkkkk.." +
			"......PP........k.kk.....k.kk..................." +
			"................................................" +
			"................................................",
	}
}
