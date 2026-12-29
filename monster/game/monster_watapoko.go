package game

func watapokoDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
			'P': colorPebble,
			'c': colorWall,
			'f': colorPetal,
			'k': colorOutline,
			'e': colorEye,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"...............kkkk.............kkkk............" +
			"...........kkkkggggk...........kggGGkkk........." +
			"............kgggggggk.........kggGGGGGk........." +
			".............kgggggggk...k...kggGGGGGk.........." +
			"..............kGGGGGGGk.kGk.kGGGGGGGk..........." +
			"...............kGGGGGGGkkGkkGGGGGGGk............" +
			"................kkkkkkkkkkkkkkkkkkk............." +
			"................kkeeekk.kkkeeekk................" +
			"...............keeeeeeekGkeeeeeek..............." +
			"..............keeeeeeeekGkeeeeeeek.............." +
			".............keeeeeeeeeekeeeeeeeeek............." +
			".........kkkkeeeeeeeeeeeePeeePeeeeekkkk........." +
			"........keeeeeeeeeeeeeeeeePPPeeeeeeeeeek........" +
			".......keeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeck......." +
			"......keeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeecck......" +
			"......keePeeePeeeeeeeeeeeeeeeeeeeeeeeeecck......" +
			"......keeePPPeeeeeeeeeeeeeeeeeeeeeeeeeeeck......" +
			"......keeeeeeeeeeekkkkkkkeeeeeeeeeeeeeeeek......" +
			"......keeeeeeeeekkgggggggkkeeeeeeePeeePeek......" +
			".....keeeeeeeekkgggggggggggkkeeeeeePPPeeeek....." +
			"....keeeeeeeekgggggggggggggggkeeeeeeeeeeeeck...." +
			"...keeeeeeeekggggggggggggggggGkeeeeeeeeeeecck..." +
			"...keeeeeeeekgeekggggggggeekgGkeeeeeeeeeeecck..." +
			"...keeeeeeekggekkggggggggekkgGGkeeeeeeeeeecck..." +
			"...keeeeeeekggkkkggggggggkkkgGGkeeeeeeeeeecck..." +
			"...keeeeeeekggkkkggggggggkkkGGGkeeeeeeeeeccck..." +
			"...keeeeeeekggkkkggggggggkkkGGGkeeeeeeeecccck..." +
			"...keeeeeeekgggggggggggggggGGGGkeeeeeeeccccck..." +
			"....keeeeeeeffgggggkggkgggGGffkeeeeeeeecccck...." +
			".....keeeeeekgggggggkkggGGGGGGkeeeeeeeeccck....." +
			"......keeeeeekGgggggggGGGGGGGkeeeePeeePcck......" +
			"......keeeeeeekkGGGGGGGGGGGkkeeeeeePPPecck......" +
			"......keeeeeeeeekkGGGGGGGkkeeeeeeeeeeeccck......" +
			"......keePeeePeeeekkkkkkkeeeeeeeeeeeecccck......" +
			"......keeePPPeeeeeeeeeeeeeeeeeeeeeeeccccck......" +
			".......kcceeeeeeeeeeeeeeeeeePeeePccccccck......." +
			"........kcceeeeeeeeeeeeeeeeeePPPccccccck........" +
			".........kkkkeeeeeeeeeeeeeeeeeccccckkkk........." +
			".............keeeeeecceeeeeeeccccck............." +
			".............kkeeecccccceeecccccckk............." +
			"............kggkccccccckkccccccckGGk............" +
			"............kggGkkccckk..kkccckkGGGk............" +
			"............kGGGGGkkk......kkkGGGGGk............" +
			".............kkGGGkk........kkGGGkk............." +
			"...............kkk............kkk..............." +
			"................................................",
	}
}
