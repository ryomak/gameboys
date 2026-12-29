package game

func soramongaDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'P': colorPebble,
			't': colorTrunk,
			'c': colorWall,
			'f': colorPetal,
			'k': colorOutline,
			'e': colorEye,
			'd': colorShell,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			".........k................k....................." +
			".......kkdkk............kkdkk...........k......." +
			"......keedddk.....k....kdddddk.........ktk......" +
			"...eeeedffddkkkkkkdkkkkkddffdk........kddtk....." +
			"......kdffdkkdddddddddddkkffdk.......kdccdtk...." +
			"......kdddkddddddddddddddtkddk......kdccccdtk..." +
			"......kddkddddddddddddddddtkdk.....kdccccccdtk.." +
			".......kkddddddddddddddddddtk.......kdcccccctk.." +
			"........kddddddddddddddddddtk.......kdcccccctk.." +
			".......kdekkddddddddekkdddddtk......kdcccccctk.." +
			".......kdekkddddddddekkdddddtk......kddccccctk.." +
			".......kdkkkddddddddkkkdddddtk.......kdccccctk.." +
			"......kddkkkcccccccckkkdddddttk......kdccccctk.." +
			"..kkkk.kdkkkcccccccckkkdddddtk.......kdccccctk.." +
			"..kddk.kckkkcckkkccckkkcdddttk.......kdccccctk.." +
			".kddddkkccccccckccccccccdddttk.......kdccccdtk.." +
			"..kddkkffcccccccccccccccffttk.......kddccdddtk.." +
			"..kkkkPkccccckckckccccccdtttk.....kkddddddddtk.." +
			".....kPPcccccckckccccccctttk.....kddddddddddtk.." +
			".....kPPPcccccccccccccctttkkkk.kkddddddddddttk.." +
			".....kPPPPccccccccccctttkkdtkdkkddddddddddtttk.." +
			"......kPPPccckkkkktkkkkkddddtkPkkddddddddtttk..." +
			"......kPPPcccccckdkcccddddddtkPPdkddddddtttk...." +
			".......kPPPcccckdcccccccdddddtkPPdkddddtttk....." +
			".......kPPPcccckdccccccccddddtkPPPPkkdtttk......" +
			".......kPPPcccckccccccccccddddtkPPPPdkttk......." +
			"........kPPcccckcccccccccccdddtkcPPPPPkk........" +
			"........kPPPccckcccccccccccdddtkcccPPPPdk......." +
			"........kPPPcccccccccccccccddttkccccPPPPdk......" +
			"........kPPPcccccccccccccccddttkcccccPPddk......" +
			".........kPPcccccccccccccccdttkccccccPPddk......" +
			".........kPPPPPcccccccccccctttkcccccPPPdk......." +
			".........kPPPPPPPPcccccccctttkPPPcccPPddk....ee." +
			".........kkkdPPPPPPcccccccttkkkdPPPPPPdkkeeee..." +
			"............kkkdPPPPdccckkkk...kkkdPPkkdkk......" +
			"...............kkkkkkkkk..........kkkdddddk....." +
			".................kdddddk............kdddddk....." +
			".....ee..........kdddddk............kdddddk....." +
			".eeee............kdddddk.............kkdkk......" +
			"..................kkkkk................k........" +
			"................................................" +
			"................................................" +
			"................................................",
	}
}
