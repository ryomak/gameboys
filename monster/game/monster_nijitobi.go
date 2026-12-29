package game

func nijitobiDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
			'w': colorWater,
			'W': colorWave,
			'f': colorPetal,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'o': colorOrange,
			'v': colorFlame,
			'b': colorDeepWater,
			'l': colorLilac,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			".............kkkkk..........kkkkkk.............." +
			"..........kkklllklkk....kkkkvvvkvvk............." +
			"...........klllllkllkk..kvvvvvvkvvvkk..........." +
			"............kllllkllllk.kvvvvvvkvvvvvk.........." +
			"............kllllklllllkkooooookvvvvvkk........." +
			".............klllklllllkkoooookoooovvkk........." +
			".............kklllklllkkkkooookoooookvvk........" +
			"..............klllklllkkkkyyyykooookoovk........" +
			"..............kklWkWWWkkkkyyyykyyyokooovk....kk." +
			"...............kWWkWWWkWkkyyykyyyykoooook...kbk." +
			"...W...........kkWkkWkkWkkyyykyyykkyyoook..kbbk." +
			"..WWw...........kkWkWkWkykyyykyyykyyyyook.kbbbk." +
			"...w............kkkkWkWkykyykkyykkyyyykk.kwbWbk." +
			"..............WW.kkkkkkkgkggkyyykyyyykk.kwbWbbk." +
			"............WW.kkkkkwwwkgkggkggkyyyykk.kwwWWbk.." +
			"............kkkwwwwwwwwkgkggkgkggykkykkwwWbbbk.." +
			"..........kkwwwwwwbwwwwkgkWkkkkggkkykkwwWWbbk..." +
			".........kekkwwwwwbwwwwkWWkkWkggkgykbkwwWbbbk..." +
			"........kwekkwwwwwbbwwwkWWkkkkkkkgkwbbkWwbbk...." +
			".......kwwkkkwwwwwwbwwwkWWkkkWkWggkwbbkwwwk....." +
			"......kwwwkkkwwwwwwbwwkkkkkkkkWWgkwbbbkwwwbk...." +
			"......kwwwkkkwwwwwbwwwwwwwwkkkkkkwbbbbkwwwwk...." +
			"......kwwwwweeeeeebeeeewwwwwwwwwwbbbbbkWWwwbk..." +
			".....kkwkeeefffeeebeeeeeeeewwwwwbbbbbkwwWwwwk..." +
			"......kkeeeeeeeeeeeeeeeeeeeeewbbbbbbkkwwwWWwbk.." +
			".......keeeeeeeeeeeeeeeeeeeeeebbbbbk..kkwwWWbk.." +
			"........kkeeeeeeeeeWWWWWWWWWWWbbbkkvvvvvkwwbWbk." +
			"..........kkeeeeWWWWWWkkkWWWWWkkkvvvvvvvvkkbbbk." +
			"............kkkkkWWWWkWWWkkkkkvooooooooooovkbbk." +
			".................kkkkkWWWWkvvooooyyyyyyyooookk.." +
			".....................kWWWWWkooyyyyyyyyyyyyyoo..." +
			"......................kWWWWkyyyGGGGGGGGGGGyy...." +
			"......................kkWWwkyGGGGWWWWWWWGGGy...." +
			"......................vvkkkyGGGWWWWWWWWWWWG....." +
			"......................vooyyGGWWWlllllllllWW....." +
			"....W................vvoyyGGWWlllll...llll......" +
			"...WWw...............vooyGGWWlll................" +
			"....w...............vvoyyGWWlll................." +
			"....................vooyGGWWll.................." +
			"....................voyyGGWll..................." +
			".........W.........vvoyyGWWll..................." +
			"........WWw........vvoyGGWll...................." +
			".........w.........vooyGGWll...................." +
			"...................vooyGGWll...................." +
			"...................vooyGGWll...................." +
			"................................................",
	}
}
