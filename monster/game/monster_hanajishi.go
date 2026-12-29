package game

func hanajishiDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'c': colorWall,
			'f': colorPetal,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'q': colorMoss,
			'Q': colorPine,
			'l': colorLilac,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			".............kkkk.....kkkk......................" +
			"............kffffk...kffffk....................." +
			"............kfffffk.kfffffk....................." +
			"...........kfffffkkkkkfffflk...................." +
			"...........kfffffkeeekfffllk...................." +
			".......kk..kkkkfkeeeefkfkkkk..kk................" +
			".....kkffkkeeeekkeeeefkkeeeekkffkk.............." +
			"....kfffffkeeeeekeeeefkeeeefkfffflk............." +
			"....kffffkeeeeeekeeeffkeeeeffkffflk............." +
			"....kfffffkeeeeekQkkkQeeeeefkfffllk............." +
			"....kffffkkeeekkkQQqQQkkkeffkkflllk............." +
			".....kkkkekeekqqqqQqQqqqqkkkkekkkk.....kkkkk...." +
			"......keeeekkqqqqqqqqqqqqqkeeeeek......kfffk...." +
			".....keeeeekqqqqqqqqqqqqqqQkeeeffk...kkkfffkkk.." +
			"...kkkeeeeekekkqqqqqqqekkqQkeeeffkkkkffkfffkffkk" +
			"..kfffkeeekqekkqqqqqqqekkqQQkfffkfffkfffkkkffffk" +
			"..kfffkkffkqkkkqqqqqqqkkkqQQkffkkfflkffkyyykfffk" +
			".kffffffkkkqkkkqqqqqqqkkkqQQkkkffffllkfkyyykfffk" +
			"..kfffkkeekqkkkqqqqqqqkkkQQQkeekkfllkkkkyyykkkk." +
			"..kfffkeeekqqqqqckkkcqqqqQQQkeeeklllkfffkkkfffk." +
			"...kkkeeeekffqcccckccccqQffQkeeffkkkkffffkffffk." +
			".....keeeeekqqcckckckccQQQQkeeeffk..kffffkffffk." +
			"......kefffkqqccckckcccQQQQkffffk....kffkkkffk.." +
			".....kkkkfkkkQcccccccccQQQkfkfkkkk....kkqqqkk..." +
			"....kffffkkeekcccccccccQQkeekkffflk....kqqqk...." +
			"....kfffffkeeekkkccccQkkkeefkfffflk....kqqqk...." +
			"....kffffkeeeeffkkkkkkkeeeeffkffllk....kqqqk...." +
			"....kfflllkeefffkeeeefkeeeffkfllllkk...kqqqk...." +
			".....kkllkkffffkkeeeffkkffffkkllkkqqk..kqqqk...." +
			".......kk..kkkkfkeeeffkfkkkkqqkkqqqqqkkkqqqk...." +
			"...........kfffffkfffkfffllkqqqqqqqqqQkqqqqk...." +
			"...........kfffflkkkkkfffllkqqqqqqqqqQkqqqk....." +
			"............kfflllkqkfffllkqqqqqqqqqQQQkkk......" +
			"............kllllkqqqkllllkqqqqqqqqqQQQk........" +
			".............kkkkkqqqqkkkkqqqqqqqqqQQQQk........" +
			"..................kqkqqqqqqqqqqqqkQQQQk........." +
			"..................kkqkkqqqqqqqqkkqkkQQk..ff....." +
			".................kqqqqQkqkkkkkkqqqqQkk...fl....." +
			".................kqqqqQkQkQQQkkqqqqQk..........." +
			"....ff...........kqqqqQkkQQQQQkqqqqQk..........." +
			"....fl...........kqqqqQkkQQQQQkqqqqQk..........." +
			".................kqqqQQkkQQQQQkqqqQQk.......ff.." +
			".................kqkQkQk.kQQQkkqkQkQk.......fl.." +
			"..................kkQkk..kkkkk.kkQkk............" +
			"....................k............k.............." +
			"................................................",
	}
}
