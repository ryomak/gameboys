package game

func kokedarumaDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'g': colorGrass,
			'P': colorPebble,
			'c': colorWall,
			'f': colorPetal,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'q': colorMoss,
			'Q': colorPine,
		},
		dots: "" +
			"................................................" +
			".....................kk........................." +
			"....................kyyk........................" +
			"...................kyyyyk......kk..............." +
			"...................kyyyyk.....kyyk.............." +
			"....................kyyk.....kyyyyk............." +
			".....................kk......kyyyyk............." +
			"......................QQ......kyyk.............." +
			"........y..............Qk.....Qkk..............." +
			".......yey........kkkkkQgkkkkQQ................." +
			"........y......kkkgggkgQQkgggQQkk...........y..." +
			"..............kggkggkggggkggQQqqqk.........yey.." +
			"...........kkkggkgggkgggkgggkqqqqqkkk.......y..." +
			"..........kggkgggkgggkgggqggkqyyqkqqqk.........." +
			".....y...kgggkgggkggggggqqqqqqyykqqqqqk........." +
			"....yey.kkgggkggggggyygqqqqqqqqqkqqqkkqk........" +
			".....y.kgkggggggggggyyqqqqqqqqqqqqqkqqqqk......." +
			"......kgggkggyyggggggqqqqqyyqqqqqyykqqqqqk......" +
			"......kggggkgyygggggqqqqqqyyqqqqqyyqqqkkkk......" +
			".....kgkggggggggggkqqqqqqqqqqqqqqqqqqkqqqqk....." +
			"....kgggkgggggkkkkckkkkqqqqqqqqqqqqqqqqqqqqk..y." +
			"....kgggggggkkccccccccckkqqqqqqqqqqqqqqqkkkk.yey" +
			"....kgggggkQQQQQcccccQQQQkkqqqqqqqqqqqqkqqqk..y." +
			"...kgkgggkQQQQQQcccccQQQQQQkqqqqqqqqqqqqqqqqk..." +
			"...kggkkgkcQcccccccccccQQQQkqqqqqqqqqyyqqqqqk..." +
			"...kggggkccccccccccccccccccckqqqqqqqqyyqqqqqk..." +
			"...kgggkccccekccccccccekccccckqqqqqqqqqQQqqqk..." +
			"....kkkkcccckkcccccccckkccccckqqqqqqqqQQQkkk...." +
			".....kqkcccckkcccccccckkccccckqqqqqqqQQQQQk....." +
			".....kqkcccckkcccccccckkccccckqqqqqqQQyyQQk....." +
			".....kqkcccckkcccccccckkccccckqqqqqQQQyyQQk....." +
			".....kqkcffccccckcckcccccffcckqqqqQQQQQQQQk....." +
			".....kqqkffcccccckkccccccffckqqqqQQQQQQQQQk....." +
			".....kqqqPcccccccccccccccccPqqqQQQQyyQQQQQk....." +
			"......kqqPPcccccccccccccccPPqqQQQQQyyQQyyk......" +
			"......kqqqPPcccccccccccccPPqqQQQQQQQQQQyyk......" +
			".......kqqqPPPccccccccPPPPqqQQQQQQQQQQQQk......." +
			"........kqqqqPPPPPPPPPPqqqqQQQQQQQQQQQQk........" +
			"........kqqqqqqqqqkqqqqqqqQQQQQQQQQQQQQk........" +
			".........kqqqqqqqqqyyqqqyyQQQQQyyQQQQQk........." +
			"..........kqqqqqqqqyyqqQyyQQQQQyyQQQQk.........." +
			"...........kkqqqqqqyyqQQyyQQQQQQQQQkk..........." +
			".............kqqqqqyyQQQyyQQQQQQQQk............." +
			"..............kkqqqyyQQQyyQQQQQQkk.............." +
			"................kkkkQQQQQQQQkkkk................" +
			"..............kkkkkkkkkkkkkkkkkkkk.............." +
			"................................................" +
			"................................................",
	}
}
