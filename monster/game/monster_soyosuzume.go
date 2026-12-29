package game

func soyosuzumeDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"..........................AAAA.................................." +
			"........................AACDDDAAA..............................." +
			".......................ACCCCCCCCCA.............................." +
			"......................ACCCAAAAACCCA..............uu............." +
			".....................ACCCA.....ACCA.............uxxu............" +
			".....................ACCA.......ACA...........uuxxxu............" +
			"....................ACCA.......ACCA..........uyyxwu............." +
			"....................ADCA...AAAACCCA.........uyyxxwu............." +
			"....................ADCA...ADDDCCA.........uyyxxvwu............." +
			"....................ADCA....AACCCA........uyyxxvvu.............." +
			"....................ADCA......AAA........uyyxxvvvu.............." +
			"....................ACCA................uyyxxxvvu......uuu......" +
			"....................ACCA...............uyyyxxvvvu....uuxwwu....." +
			"...................uyBCCAuuuu.........uyyyxxxvvu...uuyywwwu....." +
			"................uuuyyBCCBxxxxuu......uyyyxxxvvwu.uuyyxxwwu......" +
			"..............uuyyyyyBCCBxxxxxxuu....uyyxxxxvwwxuyyyxxwwwu......" +
			".............uyyyyyyyyBByxxxxxxxxuu.uyyxxxxvvxxxxxxxxwwvu......." +
			"...........uuyyyyyyyyyyyyxxxxxxxxxxuxxxxxxxvxxxxxxxwwvvu........" +
			"..........uyyyyyyyyyyyyyyxxxxxxxxxxxxxxxxxvvxxxxxxwwvvu........." +
			"..........uyyyyyyyyyyyyyyxxxxxxxxxxwwxxxxxvxxxxxwwvvvu.........." +
			".........uyyyyyyyyyyyyyyxxxxxxxxxxxwwvxxxvxxxxxwwvvvu..........." +
			".........uyyyyyyyyyyyyyyxxxxxxxxxxxwwvxxxvxxxwwwvvwu..uuuuuu...." +
			"........uyyyyyyyyyyyyyyxxxxxxxxxxxwwwwvxvxxxxwwvwwwwuuyyxxxwu..." +
			"........uyuuuyyyyyyyyyxxxxxxxxxxxxwwwwvvvxxxxwvvwxxxxxxxxxwwu..." +
			"........uuoouuyyyyyyyxxxxuuuxxxxxwwwwwwvxxxxxvxxxxxxxxxxwwwu...." +
			"........uuoouuyyooyyxxxxuoouuxxxxwwwwwwvxxxxvxxxxxxxxxwwvvu....." +
			".......uxuuuuuoooonnnnxxuoouuxxxwwwwwwwwvxxvvxxxwwwwwwvvvu......" +
			".......uxuvvvuoooonnnnnnuuuuuxxxwwwwwwwwvxvvvwwwwwwvvvvuu......." +
			".......uxouuuoooonnnnnnnuvvvuxxwwwwwwwwwwvvxwwwwwwvvwvu........." +
			".......uxooooooonnnnnnnnmuuuxxwwwwwwwwwwwwvxwwwwvvvwwu.........." +
			".......uooffffnnnnnnnnnnmmxxxwwwwwwwwwwwwwwvwwwvvwwwwwuuu......." +
			".......uffiiiiffnnnnnnnmmmxxwwwwwwwwwwwwwwwvwvvwwwwwxxxxxuuu...." +
			"......ffjjiiiiiihnnnnnmmmmxwwwwwwwwwwwwwwwwwvvwwwwwxxxxxxxxwu..." +
			"....ffjjiiiiiiihhffnnmmmmNNNNwwwwwwwwwwwwwwwwvwwwwwwwwwwwwwwu..." +
			"....ffffffffffffffffmmmmmMNNMwwwwwwwwwwwwwwwvvwwwwwwwwwwwvvu...." +
			"......fiiiiihhhhffmmmmmmmmmwwwwwwwwwwwwwwwwwvvvwwwwwwvvvuuu....." +
			".......ffhhhhhffmmmmmmmmmmmmmwwwwwwwwwwwwwwvvvvwwwwvvvuu........" +
			".......unffhhhmmmmmmmmnmmmmmmmwwwwwwwwwwwwwvvvvvwvvvuu.........." +
			".......unnnffnnnmmnnnnnnmmmmmmwwwwwwwwwwwwvvvvvvvvuu............" +
			".......knnnnnnnnnnnnnnnnnmmmmmmwwwwwwwwwwvvvvvvvuu.............." +
			".......knnnnnnnnnnnnnnnnnmmmmmmmwwwwwwwwwvvvvvvu................" +
			".......knnnnnnnnnnnnnnnnnmmmmmmmwwwwwwwwvvvvvvvvuuuuuuuu........" +
			".......knnnnnnnnnnnnnnnnnmmmmmmmwwwwwwwvvvvvvvvwwwwwwwwwuu......" +
			".......knnnnnnnnnnnnnnnnmmmmmmmmmwwwwwvvvvvvvvvwwwwwwwwwwwu....." +
			".......knnnnnnnnnnnnnnnmmmmmmmmmmwwwwvvvvvvvvvvvwwwwwwwwwwwu...." +
			"........kmnnnnnnnnnnnnmmmmmmmmmmmwwwvvvvvvvvvvvvwwwwwwvvvvuu...." +
			"........kmmmnnnnnnnnmmmmmmmmmmmmmwwvvvvvvvvvvvvvwwwwwvvvuu......" +
			".........kmmmmmmmmmmmmmmmmmmmmmmmwvvvvvvvvvvvvvvwwwwwvvu........" +
			"..........kmmmmmmmmmmmmmmmmmmmmmmvvvvvvvvvvvvvvwwwwwwvvu........" +
			"..........kmmmmmmmmmmmmmmmmmmmmlvvvvvvvvvvvvvvvvvvwwwwwwu......." +
			"...........kmmmmmmmmmmmmmmmmmlllvvvvvvvvvvvuuuuvvvvvvvwwwu......" +
			"............kkmmmmmmmmmmmmmlllllvvvvvvvvvuu....uuuvvvvvvvu......" +
			"..............kmmmmmmmmmmllllllvvvvvvvvvu.........uuuuuuuu......" +
			"...............kkmmmmfflllllllvvvvvvvvuu........................" +
			".................kkmfihfllllllvvvvvuuu.........................." +
			"...................kfihflllllvuuvvu............................." +
			"....................fihfkkkuuu..fgf............................." +
			"...................fiif.........fggf............................" +
			"..............fffffihhhff.......fhhf............................" +
			".............fhiiiiihhhhhfffffffhhggfff........................." +
			".............fhhhhhhhhhhhffffffffffffff........................." +
			"..............fffffffffff......................................." +
			"................................................................",
	}
}
