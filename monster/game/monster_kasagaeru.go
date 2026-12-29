package game

func kasagaeruDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"...............................AAAAA............................" +
			"........................AAAAAAAEEDDDAAAAAAA....................." +
			"....................AAAAEEEEEEEEEBBBBBBDDDDAAA.................." +
			"..................AAEEEEEEEEEEBBBBBBDBBBDDDDDDAAA..............." +
			"................AAEEEEEEEEEEBBBBBBBDDDBBBDDDDDDDDAA............." +
			"...............AEEEEEEEEEBBBEEBBBBBDDDDBBBBDDDDDDDDAA..........." +
			".............AAEEEEEEEEEBBEEEBBDBBDDDDDBBDBBDDDDDDDDtp.........." +
			"............AEEEEEEEEEBBEEEEBBDDBDDDDDDDBDDBBDDDDDDtttpA........" +
			"...........AEEEEEEEEBBBEEEEBBDDDBDDDDDDDBDDDBBDDDDtttssp........" +
			"..........AEEEEEEEEBBEEEEBBBDDDBBDDDDDDDDBDDDDBDDDssssssA......." +
			".........AEEEEEEEBBEEEDDDBBDDDDBDDDDDDDDDBDDDDDBDCCssssCCA......" +
			"........AEEEEEEEBBBDDDDDBBDDDDDBDDDDDDDDDBDDDDDDBBCCrrCCCA......" +
			".......AEEEEEEEBBDDDDDDDBDDDDDDBDDDDDDDDDBDDDDDCCBBCCCCCCCA....." +
			"......ADDDDDDDBBDDDDDDDBBDDDDDDBDDDDDDDDDDBDDCCCCCBCCCCCCCCA...." +
			".....ADDDDDDDBDDDDDDDDDBDDDDDDDBDDDDDDDDDDBDCCCCCCCBCCCCCCCA...." +
			".....ADDDDAAAADDDDDDDDBDDDDDDAAAAADDDDDDDDBCCCCCCCAAAACCCCCA...." +
			"....ADDDAA....ADDDDDDBBDDDDAA.....AAADDDCCBCCCCCCA....AACCCCA..." +
			"....ADAA.uuuuuwDDDDDDBDDDAAxxuuuu....AACCCBCCCCAA.......AACCA..." +
			"...ADA..uxxxxxwwAADDDBAAAxxxxxxxxuu....AACCBCAA...........AAA..." +
			"...AA..uyyyyyxwwu.AAAA..uxxxxxxxxwwu.....AAAABA................." +
			"......uyyyyyyyywwu......uxxxxxxxxwwu.......ABBA................." +
			".....uyyyyyyyyyywwu....uxxxxxxxxxxwwu......ABBA................." +
			".....uxyyyuuuyyyywu....uxxxxuuuxxxxwu.......ACCA................" +
			".....uxyyuoouuyyyyu....uxxxuoouuxxxxu.......ACCA................" +
			".....uyyyuoouuyyyyyuuuuxxxxuoouuxxxxu.......ACCA................" +
			".....uxxxuuuuuxxxxyxxxxxxxxuuuuuxxxxu.......ACCA................" +
			".....uxxxuvvvuxxxyyxxxxxxxxuvvvuxxxxu.......ACCA................" +
			".....uwxxxuuuxxxxyxxxxxxxxxxuuuxxxxu........ACCA................" +
			"....uyyyxxxxxxxxxxxxxxxxxxxxxxxxxwwwu.......ACCA................" +
			"...uyyyyyxxxxxxxxxxxxxxxxxwxxxwwwwwwwu......ACCA................" +
			"...uyyyyyyyxxxxxxxxxxxxxxwwwwwwwwwwwwu......ACCA................" +
			"..uxxxxxxxxxxxxxxxxxxxxxwwwwwwwwwwwwwwu.....ACCA................" +
			"..uxxxxxxxxxxxuxxxuxxxwwwwwwwwwwNNNwwwu.....ACCA................" +
			"..uxxNNxxxxxxxxxxxxxwwwwwwwwwwwwMNMwwvu....ACCCA................" +
			"..uxxxxxxxxxxxxxxxwwwwwwwwwwwwwwwwwwvvu....ACCA................." +
			"..uxxxxxxxxxxxxwwwwwwwwwwwwwwwwwwuuuvvvu...ACCA................." +
			"..uwuuuxxwwwwwwwwwwwwwwwwwwwwwwwuummvvvvu..ACCA................." +
			"..uwnnuuuooooonnnnnnnwwwwwwwwwuuummmvvvvwu.ACCA................." +
			"..knnnoouuuuuuuuuuuuuuuuuuuuuuummmmmvvvvwwuCCCA................." +
			"..knnnnnnnnnnnnnnnnnnnnmmmmmmmmmmmmvvvvwwwwwCA.................." +
			"...knnnnnnnnnnnnnnnmmmmmmmmmmmmmmmvvvvvwwwwwwA.................." +
			"....kknnnnnnnmmmmmmmmmmmmmmmmmmmmvvvvvwwwwwwwvuuuuu............." +
			"......kkmmmmmmmmmmmmmmmmmmmmmmmvvvvvvwwwwwuuwvxxxwwuu..........." +
			"........ummmmmmmmmmmmmmmmmllvvvvvvvvwwwwwwxwwvvxxwwwwuu........." +
			"........kmnnvmmmmmllllllvvvvvvvvvvvwwwwwuyxwwuvvwwwwwwwu........" +
			"........knnnvvvvmmmmmmmmmmlllvvvxxuuwwwwuyxwwuvvwwwwwwwwu......." +
			"........kooovxvvmmmmmmmmmmllllvvxxxwwwwwxwwwuvvvwwwwwwwwu......." +
			"........koouxxwunnnnnnnnnmmmmlwwwxxwwuuxwwwwuvvvvwwwwwwwvu......" +
			"........unluxwwunnnnnnnnmmmmmlwwwwwwxxxxwwwvvvvvvwwwwwwwvu......" +
			".........kuxxwwunnnnnnnmmmuuuuwwwwwwwwwwwwvvvvvvvwwwwwwvvu......" +
			".........kuxwwunnnnnnnmmmmuxwuwwwuuwwwwvvvvvvvvvvwwwwwvvvu......" +
			".........uuxwwunnnnnnmmmmuyxwwwwwwwuuuwuuvvvvvvvvwwwwvvvvu......" +
			".........uxxwunnnnnnmmmmmuyxwuwwwwwvvvvvvvvvvvvvvwwwvvvvvu......" +
			".........uxwwunnnnmmmmmmmuxxwuwwwvvvvvvvvvvvvvvvvwwvvvvvu......." +
			"........uxxwunnmmmmmmmmmmuxwwuwvvvvvvvvvvvvvvvvvvvvvvvvvu......." +
			"........uxwwummmmmmmmmmmmuxwwuvvvvvvvvvvvvvvvvvvvvvvvvvu........" +
			".......uyxwukmmmmmmmmmmmmuxxwuvvvvvvvvvvvvvvvvvvvvvvvvu........." +
			"......uyyxwu.kmmmmmmmmmlluxxwuvvvvvvvvvvvvvvvvvvvvvvvvvuuu......" +
			".....uyywwwwuuummmmmuuuuuxxxwwuuvuuuuuwwwvvwwwwwwwwwwwwwwwu....." +
			"....uxxwwwwwwwwukkkuyyxxxxwwwwwwu.....uwwwwwwwwwwwwwwwwwvvu....." +
			"....uwwwwwwwwwwu...uwwwwwwwwwwwwu.....uuuuuuuuuuuuuuuuuuuu......" +
			".....uuuuuuuuuu.....uuuuuuuuuuuu................................" +
			"................................................................",
	}
}
