package game

func mokuhitsujiDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'w': colorWater,
			'W': colorWave,
			't': colorTrunk,
			'c': colorWall,
			'f': colorPetal,
			'k': colorOutline,
			'e': colorEye,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"..........................k....................." +
			"......................kkkkekkkk................." +
			".....................keeeeeeeeek................" +
			"...................kkeeeeeeeeeeekk.............." +
			"...................keeeeeeeeeeeeek.k............" +
			"..................keeeeeeeeeeeeeeekekkk........." +
			"............kkkkkkeeeeeeeeWWWeeeeeeeeeekk......." +
			".......kkkkkeeeeeekeeeeeeWeeeWeeeeeeeeeeek......" +
			"......keeeeeeeeeeekeeeeeeWeWeWeeeeeeeeeeek......" +
			"......keeeeeeeeeeeekkeeeeeeWWeeeeeeeeeeeeek....." +
			".....keeeeeeeeeeeeeeekeeeeeeeeeeWWWeeeeeeek....." +
			"......keeeeeeeeeeeeeeekeeeeeeeeWeeeWeeeeeek....." +
			"......keeeeekkkkeeeeeekeeeeeeeeWeWeWeeeeeeek...." +
			".......kkkkkcccckeeeeekeeeeeeeeeeWWeeeeeeek....." +
			"......kcccccccccckeeekeeeeeeeeeeeeeeeeeeeeek...." +
			".....kcccccccccccckkkkkkkkkeeeeeeeeeeeeeeeeek..." +
			".....kcekkccccekkcckkcccccckeeeeeeeeeeeeeeeeek.." +
			".....kckkkcccckkkcckkcccccckeeeeeeeeeeeeeeeeek.." +
			".....kckkkcccckkkcckkcccccckeeeeeeeeeWWWeeeeeek." +
			"....kcckkkcccckkkccckkkkkkkeeeeeeeeeWeeeWeeeeek." +
			".....kccccccccccccckeeeeeeeeeeeeeeeeWeWeWeeeeek." +
			".....kcccckckckcccckeeeeeeeeWWWeeeeeeeWWeeeeWek." +
			".....ffcccckckcccffkeeeeeeeWeeeWeeeeeeeeeWeWeWk." +
			".....kccccccccccccckeeeeeeeWeWeWeeeeeeWeWeWeWk.." +
			"......kccccccccccckeeeeeeeeeeWWeeeeWeWeWeWeWek.." +
			".......kccccccccckeeeeeeeeeeeeeeWeWeWeWeWeWWk..." +
			"........kkccccckkeeeeeeeeeeeeWeWeWeWeWeWWWWk...." +
			"..........kkkkkeeeeeeeeeeeWeWeWeWeWeWWWWWWWWk..." +
			"..........keeeeeeeeeeeeWeWeWeWeWeWWWWWWWWWWk...." +
			"..........keeeeeeeeeWeWeWeWeWeWWWWWWWWWWWWWk...." +
			"...........kkeeeeWeWeWeWeWeWWWWWWWWWWWWWWWWk...." +
			".............kkkWkkeWeWeWWWWWWWWWWWWWWWWWWk....." +
			"..............kckckkeWWWWWWWWWWWWWWWWWWWkkw....." +
			"..............kccck.kkWWWWWWWWWkkkkkkkkk.wWw...." +
			"..............kccck.kckkkkWkkkkck.kccck..www...." +
			"..............ktttk.ktttk.k.ktttk.ktttk........." +
			"..............ktttk.ktttk...ktttk.ktttk........." +
			"..............ktttk.ktttk...ktttk.ktttk.....w..." +
			"..............kkkkk.kkkkk...kkkkk.kkkkk....wWw.." +
			"........................w..................www.." +
			".......................wWw......................" +
			".......................www......................",
	}
}
