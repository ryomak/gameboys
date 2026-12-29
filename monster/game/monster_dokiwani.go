package game

func dokiwaniDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"...........................aaaaaaaa............................." +
			".........................aaeeeeeeeeaaa.........................." +
			"........................aeeeeeeeeeeeadaa........................" +
			".......................aeeeeeeeeeeeaadddaa......................" +
			"......................aeeebbbbbbbbddaddddda....................." +
			".....................aeeeebbbbbbbbbbbaadddda...................." +
			".....................aBBBBeeeeeeddddbbbadddca..................." +
			"....................AEEDDDBBeeeddddddbbdddccca.................." +
			"...................AEEEDDDCCBaaaddddddbdddccca.................." +
			"..................ABEEAAACCCBCCCaaaddddbdccccca................." +
			".................ADBDAooAACCBCCCCCCddddbbccccca................." +
			"................ADDBDAooAACCBCCCCCCCaadcbbcccca................." +
			"...............ADDDBCAAAAACBBCCCCCCCCCcccbcccca................." +
			"..............ADDDDBCAhhhABBBCCCCCCCCCCacbbccca................." +
			"...AAAAAAAAAAADDDDDDBBAAABBBCCCCCCCCCCCaccbcccba................" +
			"..ADDDDDDDDDDDDDDDDDDDBBBBCCCCCCCCCCCCCCaccccbba................" +
			"..AAADDDDDDDDDDDDDDDDCCCCCCCCCCCCCCCCCCCacccbba................." +
			"..ADDDDDDDDDDDDDDDDCCCCCCCCCCCCCCCCCCCCCaccbbba................." +
			".ADDDDDDDDDDDDDDCCCCCCCCCCCCCCCCCCCCCCCBabbbbba................." +
			".ACDDDDDDDDDCCCCCCCCCCCCCCCCCCCCCCCCCCBBBabbbba................." +
			".ACCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCBBBBabbba.................." +
			".ACCCCCCCCCCCCCCCCCCCCCCCCCCCNNNCCCBBBBBBabbba.................." +
			".ACCCCCCCCCCCCCCCCCCCCCCCCCCCMNMCBBBBBBBBabba..................." +
			"..ACCCCCCCCCCCCAAAAAAAAACCCCCCCBBBBBBBBBBBaa...................." +
			"..AAACAAAAAAAAAMMMMMMMMMAACCCBBBBBBBBBBBBA....aaaa.............." +
			"....kooMoooMoooMoooMoooMMMBBBBBBBBBBBBBBA..aaadcda.............." +
			"....KoMMMoMMMoMMMoMMMoMMMMMBBBBBBBBBBBBBca.adddda..............." +
			"....KMMMMMMMMMMMMMMMMMMMKKCCAABBBBBBBBBcca..adcca..............." +
			"....AKKKoMMMoMMMoMMMMKKKCCCCCCBBBBBAAAaacca.acca................" +
			"....ACCCKKKKKKKKKKKKKCCCCCCCCBBAAAAdccaaaccaaca................." +
			"....ACCCCCCCCCCCCCCCCCCCCCBBBBBBBAddcccacaccaaa................." +
			"....ACCCCCCCCCCCCCCCCCBBBBBBBBBBBddccccaccca...................." +
			".....AACCCCCCCBBBBBBBBBBBBBBAAAAddcccccacbbba..................." +
			".......AAAAAAAAAAAAAAAAAAAAAadddcccccccabbbca..................." +
			"................kAAAAnnkkdddacccccccccbaccccca.aaaa............." +
			"...............AADDDCAnnnnddaccccccccbbaccccaaadcda......AA....." +
			"..............ADDDDCCAnnnnkddccccccbbbbcccccadddda.......ACAa..." +
			"............AADDDCCCBAnnnnkdADaaaaaaaaeeecceeadcca.......ACcca.." +
			"...........ADDDDCCBBBAnnnnmkADDDCCCBeecceeeebacca........Abcca.." +
			"..........ADDDCCCBBAAnnnnmmkADDCCBAeeebbbeebbaca.........Abcca.." +
			".........ADDDCCBBAAllllllllAEDDCCBAeebccbbbbbaca.........acccca." +
			"........ADDCCCBBBnnnnnlnnmmAEDCCBAbbbbcccbbbbba.........abbbaaa." +
			".......ADDCCBBAAnnnnnnnnmmEEDDCCBAccbcccccbbbba.........AbCA...." +
			"......ADDCCCAA.knnnnAAAAAAEEDCCBAccccccccbbbbba.........acbA...." +
			"......ADCCCA...knnnEEEEDDDDDCCBBAcccccccbbbbbba........accbA...." +
			"......ACCBA....kllnoDDDDDDCCCBBBbbbbbbbbbbbbba........AcccbA...." +
			"......kCBBA.....knCCCCCCCCCCBBBcccbbbbbbbbbbbbA....aaAbcccca...." +
			"......ABBA......knnCCCBBBBBBAAcccccccbaabbbbbbCAAAacbbbbbbba...." +
			".......kk.......knnoAAAAAAAAbbcccccccaabbbbbbbCDDcccbDDCCBBA...." +
			".................kmmllllllllcccccccbaabbbbbbbbbDbcccbDCCCBA....." +
			"................klllllllllllcccccbbbbaabbbbbbbbDbccccbCCBBA....." +
			"................ADlmmmllllkcccccbbbbbbaabbbbCCCDbbbbbbCCBBA....." +
			"................ADDmmmmlllkccbbbbbbbbbbaabbCCCCCCCCCCCCBBA......" +
			"................ADDCmmllkkbbbbbbbbbbbbaabbBCCCCCCCCCCCBBBA......" +
			"...............ADDDCCkkkbbbbbbbbbbbbbbabCBBCCCCCCCCCBBBBA......." +
			"...............ADDCCCBbbabbbbbbbbbbbbbaCCCBBCCCCCCCBBBBA........" +
			".............AABBBBBCBBA.aaaaabbbBBBBBBBCBBBBBBBBBBBBBA........." +
			"..........AAAEEEEEEEBBA.......ACCCCCCCCCBBBBBBBBBBBBAA.........." +
			".........ADDDDDDDDDDDDDA.....ACCCCCCCCCCCCCBAAAAAAAA............" +
			".........ADDDDDDDDCCCCCA.....ACCCCCCCCCCBBBA...................." +
			"..........AAACCCCCCCAAA.......AAACBBBBBBAAA....................." +
			".............AAAAAAA.............AAAAAAA........................" +
			"................................................................",
	}
}
