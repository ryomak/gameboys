package game

func noroshikaDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'W': colorWave,
			't': colorTrunk,
			'c': colorWall,
			'f': colorPetal,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'O': colorRust,
			'v': colorFlame,
			'd': colorShell,
		},
		dots: "" +
			"................................................" +
			".......................kkk..........k..........." +
			"....kkk...kkk.........keeek.......kkekk........." +
			"...keeek.keeWk........keeek.kkkkk.keeWk........." +
			"..keeeeWkeeWWk........keWeekeeeeWkeeWWk........." +
			"..keeeeeWkWWWk........keeekeeeeeWWkWWWk........." +
			"..keeeeek.kkk..........kek.keeeeWk.kkk.........." +
			"...keeeeek..............kekeeeeWWk.............." +
			"....kkeeeWk............keeWWWWWWWk.............." +
			"......keeek............keWWWkkkkk..............." +
			"......kWekkkk.......kkkkWWWk...................." +
			".......kkkOyk.......kOykkkk....................." +
			".........kvvk.......kvvk........................" +
			".........kOOkkkkkkkkkOOk....................e..." +
			".........kkkkdddddddkkkk.....kk...........ee.ee." +
			"..kkkk....kdddddddddddk...kkkddkk..............." +
			".kddddkk.kddddddddddddtk.kddffdtk..............." +
			".kddffddkdekkddddddekkttkdddddtk................" +
			"..kkdddtkdekkddddddekkttkkdtkkk................." +
			"....kkkkkdkkkddddddkkkttk.kk...................." +
			"........kdkkkddddddkkkttk......................." +
			"........kdkkkccccddkkkttk......................." +
			"........kdccckkkccctttttkk..kkkkk.......kkkk...." +
			".........ffccckccccttffkddkkdddddkkkk..keeeek..." +
			"..........kckcckccctttkddddddddddccddkkkeeeek..." +
			"...........kckkccccttkkdddddccdddccddddkeeeWk..." +
			"............kkkkkkkkkWkdddddccdddddddddtkeek...." +
			"..............keeeeeeWkddddddddddddddcctkeWk...." +
			".............keeeeeeWWkddddddddccddddccttkk....." +
			".............keeeeeeWWkdddccdddccdddddtttk......" +
			".............keeeeeeekddddccdddddddccttttk......" +
			"..............keeeeeWkdddddddddddddcctttk......." +
			"...............kkeeeWWkkdddddddkkkkkttttk......." +
			".................kWWWkdktdddddtkdddktttk........" +
			"...eee.ee........kkWkkdktttttttkdddktkkk........" +
			"..e...e............kdddkkkkktttkdddkkttk........" +
			"...................kdddkkttkkkkkdddkkttk........" +
			"...................kdddkkttk...kdddkkttk....e..." +
			"...................kdddkkttk...kdddkkttk..ee.ee." +
			"...................kdddkkttk...kdddkkttk........" +
			"...................kdddkkttk...kdddkkttk........" +
			"...................kdddkkttk...kdddkkttk........" +
			"...................kdddkkttk...kdddkkttk........" +
			"...................kdddkkttk...kdddkkttk........" +
			"...................kdddkkttk...kdddkkttk........" +
			"...................kkkkkkkkk...kkkkkkkkk........" +
			"...................kkkkk.......kkkkk............" +
			"................................................",
	}
}
