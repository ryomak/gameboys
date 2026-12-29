package game

func kokedarumaDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			".......................................ff......................." +
			".....................................ffjjff....................." +
			"....................................Ajjjjif....................." +
			"............ff....................AAgjjjjiif...................." +
			"..........ffjjff.................ACDgjjiiiif...................." +
			"..........fjjjiiAAA..............ADAAiiiiif....................." +
			".........fjjjjiiiCCAAA..........ADA..ffiiff....................." +
			".........fjjiiiifAADCCA.........ADA....ff......AAA.............." +
			"..........fiiiif...ACCA.........ACA..........AADDDAAff.........." +
			"..........ffiiff....ACCA........ACA.........ACDAADggjjff........" +
			"............ff.......ACA...AAAAABBBAA......ACDA..Agjjjif........" +
			".....................ACCAAAEEDDDDDDDDAAA..ACDA...fjjjjiif......." +
			".....................ABBEEEEEDDDDDDDDDDDAACBA....fjjiiiif......." +
			"....................AEEEEEEEEEDDDDDDDDDDDDDA......fiiiif........" +
			"..................AAEEEEEEEEEEDDDDDDDDDDDDDCAA....ffiiff........" +
			".................AEEEEEEEEEEEEDDDDDDDDDDDDDCCCA.....ff.........." +
			"...............AAEEEEEEEEEEEEDDDDDDDDDDDDDDCCCCAA..............." +
			"..............AEEEEEEEEEEEEEEDDDDDDDDDDDDDDCCCCCCA.............." +
			"..............AEEEEEEEEEEEEEDDDDDDDDDDDDDDDCCCCCCA.............." +
			".............AEEEEEEEEEEEEEEDCCCDDDDCDDDDDCCCCjjCCA............." +
			"............AEEEEEEEEEEEEEEEDDCCDDCCCCDDCCBCCjjjiCCA............" +
			"...........AEEEEEEEEEEEEEEEDDDDCCCCDDCCCCCBBBjjiiCCCA..........." +
			"...........AEEEEEEEEEEEEDDDDDDDDDDCCDDCDDCCBCCiiCCCCA..........." +
			"..........AEEEEEEEDDDDDDCCCCCDDDDDDDCCDDDCCCCCCCCCCCCA.........." +
			".........AEEEEEEDDCCDDCCCCCCCCDDDDDDDCCDCCCCCCCCCCCCCCA........." +
			".........AEEEEECCCCCCCCCBBBCCCCCCCCCDDDCCCCCCCCCCCCCCCA........." +
			"........AEEEEECCCBBCCCCBBBnCCCCCCCCCCDDDCCCCCCCCCCCCCCCA........" +
			"........AEEEEDCCBBoCCCCBBnnnCCCCCBBCCCDDCCCBCCCCBBCCCCCA........" +
			".......ADDEEEDCBBoooCCBBnnnnnCCCBBBnCCDDCCCBCCCCBjjCBBCCA......." +
			".......ADDEECCCBooHHHCBnnnnHHHHCBBnnmCCCCCCBBBBCjjjiBCCCA......." +
			".......ADEECCCBBHHHHHnnnnnnHHHHHHnnmmCCCCCCCBCCCjjiiCCCCA......." +
			"......ADDDDCCBBoHHHnnnnnnnnnnHHHHnnmmmCCCCCCCCCCCiiCCCCCCA......" +
			"......ADDCCCBBoonnnnnnnnnnnnnnnnnnmmmmmCCCCCCCCCCCCCCCCCCA......" +
			".....ADDDkCBBnnFFFnnnnnnnnnnnnFFFmmmmmmmCCCCCCCCCCCCCCCCCBA....." +
			".....ADDDknnnnFooFFnnnnnnnnnnFooFFmmmmmmmmkCCCCCCCCCCCCCCBA....." +
			".....ADDknnnnnFooFFnnnnnnnnnnFooFFmmmmmmmmkCCCCCCCCCCCCCBBA....." +
			".....ADDknnnnnFFFFFnnnnnnnnnnFFFFFmmmmmmmmkCBBCCCCBCCCCCBBA....." +
			"....ACCDknnnnnFGGGFnnnnnnnnnnFGGGFmmmmmmmmkCCBCCBBBBCCBBBBBA...." +
			"....ADCCknnnnnnFFFnnnnnnnnnmmmFFFmmmmmmmmmkCCBBBBCCBBBBBBBBA...." +
			"....ADDCknnnnnnnnnnnnnnnnmmmmmmmmmmmmmmmmmkCCCBCCCCCBBBBBBBA...." +
			"....ACCCknnnnnnnnnnnnnnmmmmmmmmmmmmmmmmmmmkCCCCCCCCCCBBBBBBA...." +
			"....ACCCknnnNNNnnnnnnmkmmkkmmmmmmmNNNmmmlkCCCCCCCCCjjBBBBBBA...." +
			"....ACCCkmmnMNMnmmmmmmkkkkmmmmmmmmMNMmmllkCCCCCCCCjjjiBBBBBA...." +
			"....ACCjjmmmmmmmmmmmmmmmkmmmmmmmmmmmmmlllCCCCCCCCCjjiiBBBBBA...." +
			"....ACjjjimmmmmmmmmmmmmmmmmmmmmmmmmmlllkCCCCCCCCCBBiiBBBBBBA...." +
			"....ACjjiimmmmmmmmmmmmmmmmmmmmmmmmmllllkBCCCCBBCBBBBBBBBBBBA...." +
			"....ACCiiBBkkmmmmmmmmmmmmmmmmmmmmllllkkBBCCCCCBBBBBBBBBBBBBA...." +
			"....ACCBBBBCCkkmmmmmmmmmmmmmmmmmlllllBBCBBBBCCBBBBBBBBBBBBBA...." +
			"....ACCCBCCCCCCkkmmmmmmmmmmmmlllllkkCCCCCBCCBBBBBBBBBBBBBBBA...." +
			".....ACCCCCCCCCCCkkkkmmmmmlllllkkkCCCCCCCCCBBBBBBBBBBBBBBBA....." +
			".....ACCCCCCCCCCCCCCCkkkkkkkkkkCCCCCCCCCCCBBBBBBBBBBBBBBBBA....." +
			".....ACCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCBBBBBBBBBBBBBBBBBBA....." +
			"......ACCCCCCjjCCCCCCCCCCCCCCCCCCCCCCCBBBBBBBjjBBBBBBBBBBA......" +
			"......ACCCBCjjjiBCCCCBBCCCCBCCCCCBCCBBBBBBBBjjjiBBBBBBBBBA......" +
			".......ACCBBjjiiBCCCCCBCCBBBjjCBBBBBBBBBBBBBjjiiBBBBBBBBA......." +
			"........ACCBBiiCBBBBCCBBBBCjjjiBBBBBBBBBBBBBBiiBBBBBBBBA........" +
			".........ACBBCCCCBCCCCCBCCCjjiiBBBBBBBBBBBBBBBBBBBBBBBA........." +
			"..........AABBCCCCCCCCCCCBBBiiBBBBBBBBBBBBBBBBBBBBBBAA.........." +
			"............AAABBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBAAA............" +
			"...............AAABBBBBBBBBBBBBBBBBBBBBBBBBBBBAAA..............." +
			"..................AAAAAABBBBBBBBBBBBBBBBAAAAAA.................." +
			"........................AAAAAAAAAAAAAAAA........................" +
			"................................................................",
	}
}
