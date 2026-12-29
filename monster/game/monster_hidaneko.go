package game

func hidanekoDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			".......a...............................a........................" +
			".......aa.............................aa..............a........." +
			".......adaa..........................ada.............aa........." +
			".......addca.......................aadca.............aa........." +
			".......adddcaa....................aeddca.............ada........" +
			".......addLdccaa.................aeddLca............adda........" +
			".......addLLLccca...aaaaaa.....aaeddMLcba...........adda........" +
			".......accMMLLcaaaaaddbbddaaaaaaddLMMLcba.......a...addca......." +
			".......accMMMaaeebbdddbbddddbbdcaaMMMLcba......aa...fhdca......." +
			"........acMaaeeeebbdddbbdddbbdddccaaMLbba......ada.ahhdca......." +
			"........acaeeeeedbbdddbbdddbbdddccccaLbba......addadhhhdca......" +
			"........aaeeeeeddbbdddbbdddbbdddcccccaLba......adddhhhhdcca....." +
			"........aeeeeedddbbdddbddddbdddcccccccaba......adddhhhhdcca....." +
			".......aeeeedddddbbdddbddddbddcccccccccaa......adddhhhhddcca...." +
			".......adeddddddddddddbddddddccccccccccca.....adddhhiihhccca...." +
			"......adddddddddddddddbdddddcccccccccccca.....adddhhiihhccca...." +
			"......adddddddddddddddddddccccccccccccccba...adddhhiiihhhccca..." +
			".....addddddddddddddddddccccccccccccccccba..adddhhhiiiihhccca..." +
			".....adddaaadddddddddddccaaaccccccccccccbba.addhhhiijiihhhcca..." +
			".....addaaaaaddddddddcccaaaaacccccccccccbba.addhhhiijjihhhcca..." +
			"....adddaooaaddddddcccccaooaaccccccccccbbba.addhhhijjjihhhcca..." +
			"....adddaooaadddccccccccaooaaccccccccccbbba.addhhhijjjihhhcca..." +
			"....adddaaaaadccccccccccaaaaacccccccccbbbba.addhhhijjjihhhcca..." +
			"....adddaaagacccccccccccaaagaccccccccbbbbba..addhhijjiihhcca...." +
			"....adddagggacccccccccccagggacccccccbbbbbba..acchhhjjihhccca...." +
			"....accccaaacccccccccccccaaacccccccbbbbbbba...acchhiihhhcca....." +
			"....acccccconnnnnnnnnncccccccccccbbbbbbbba....aaccchhhcccaa....." +
			"....accccoonnnLLLnnnnnnnccccccccbbbbbbbbba......aacccccaa......." +
			".....accnnnnnnnLnnnnnnnnmmcccMMMMbbbbbbbba.......aaaaaa........." +
			".....acnnnnnnananannnmmmmmmbbbMMbbbbbbbba........adcca.........." +
			"......annnnnnnamammmmmmmmmlbbbbbbbbbbbba.........accca.........." +
			"......ammmmmmmmmmmmmmmmmmllbbbbbbbbbbbba.........acccca........." +
			".......aammmmmmmmmmmmmmmlllbbbbbbbbbbaa..........acccca........." +
			"........kammmmmmmmmmmmmlllbbbbbbbbbbaa............acccca........" +
			"..........aallllllllllllllbbbbbbbaaacca...........accccca......." +
			"............aaalllllllllbbbbbbaaadccccca...........accccca......" +
			"...............aaaaaaaaaaaaaaaddddcccccca..........accccca......" +
			"..................knnnnnnnmmmldddcccccccca..........accccba....." +
			"..................knnnnnnmmmmllddcccccccca...........acccba....." +
			".................knnnnnnnmmmmlldcccccccccba..........acccca....." +
			".................knnnnnnmmmmllldcccccccccba..........accccba...." +
			".................knnnnnmmmmmlllcccccccccccba.........accccba...." +
			".................kbbbbnmmmbbbblcccccccccccba..........acccba...." +
			".................aeddcbmmbeddcbcccccbbbbbbbba.........adccba...." +
			".................addccbmmbddccbccccbeedddcbba.........adcccba..." +
			"................addccbbmbddcccbbcbbeedddcccbba........adcccba..." +
			"................addccbbmmbdccbbccbeeddddccccba........adccbba..." +
			"................adcccbbmmbdccbbcbddddddcccccbba......addccbba..." +
			"................adccbbbmlbdccbbcbdddddccccccbba......addccba...." +
			"................adccbblllbdccbbcbddddccccccbbba.....addccbba...." +
			"................adccbblllbdccbbbdddccccccccbbba....aedcccbba...." +
			"................adccbblllbdccbbbccccccccccbbbbba..aeddccbba....." +
			"................adccbblllbdccbbcbccccccccbbbbbadaaeddccbbba....." +
			"...............addccbbccbddccbbcbcccccccbbbbbbaddddcccbbba......" +
			"...............adccbbbccbdccbbbbbccccccbbbbbbbaccccccbbba......." +
			"..............kkkkkbbccckkkkbbbbbkkkkkkbbbbbbbaccccbbbba........" +
			".............knnnmmkbckknnnmkkkkknnnnnmkkkbbbabbbbbbbba........." +
			"............knnmmmmlkknnnmmmmmknnnmmmmmmmkbbaabbbbbbaa.........." +
			"............kmmmmmllkkmmmmmlllkmmmmmmmlllkaa.aaaaaaa............" +
			".............klllllk.akkllllkkkkkllllllkkk......................" +
			"..............kkkkk.....kkkkaaa..kkkkkk........................." +
			"................................................................",
	}
}
