package game

func yugedanukiDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			".....111111..........AAAA...............111111.................." +
			".....1555551........AEEDDAA............15555551111.............." +
			"...11555554411.....AEEEDDDCAA........11555555555541............." +
			"..1555555444441....AEEDBBDCCA.......155555555555444111.........." +
			"..1555444444331...ADDDDBBCCCA.......1555555554444444431........." +
			"..1444444443331...ADDDDBCCCBA.......14444444444444433331........" +
			"..14441433FF331...ACCCCBCCCBA.......1FF44444414443333331........" +
			"...111.1FFJIFF....ACCCCBCCBBA......FFJIFF4111.111111221........." +
			".......FJJJIIHF....ACCCBCBBA......FJJJIIHF..........11.........." +
			"......FJJJIIIHHF....ACBBBBBF.....FJJJIIIHHF....................." +
			"......FIIllllHHHFFFFJAABAAIIFFF..FIIllllHHF....................." +
			"......FIIlnllHFFJJJJJJJIIIIIIIIFFFIIlmmlHGF....................." +
			"......FIIlnnFFJJJJJJJJJIIIIIIIIIIHFFlmllHGF....................." +
			"......FHHlFFJJJJJJJJJJJIIIIIIIIIIHHHFFllHGF....................." +
			"......FHHJJJJJJJJJJJJJIIIIIIIIIIIHHHHHHlGGF....................." +
			".......FFJJnnnnnnJJJJIIIIIIIIInnnnnnHHHFFF......................" +
			".......FJJnnnnnnnnJIIIIIIIIIInnnnnnnnHHHHF......................" +
			"......FJJJJnnnnnnIIIIIIIIIIIIInnnnnnHHHHHHF....................." +
			".....FIJJJJJJJJIIIIIIIIIIIIIIIHHHHHHHHHHHHF....................." +
			".....FIIIIIIGGGGIIIIIIIIIIIIIGGGGGHHHHHHHHHF...................." +
			".....FIIIIGGGGGGGGIIIIIIIIIGGGGGGGGGHHHHHHHHF..................." +
			"....FIIIIGGFFFGGGGIIIIIIIIHGGGGFFFGGGHHHHHHHF..................." +
			"....FIIIGGFooFFGGGGIIIIIHHHGGGFooFFGGGHHHHHHF..................." +
			"....FIIIGGFooFFGGGGIIIHHHHHGGGFooFFGGGGmmHHGGF.................." +
			"....FInGGGFFFFFGGGIIHHHHHHHGGGFFFFFGGGGmmmmGGF.................." +
			"....FnnGGGFFFFFGGGHHHHHHHHHHGGFFFFFGGGGmmmmmGF.................." +
			"....knooGGGFFFGGGHHHHHHHHHHHnGGFFFGGGGGmmmmmmF.........FFF......" +
			"....knooGGGGGGGGnnnFFFFHHnnnnnGGGGGGGGmmmmmmmF........FGGGF....." +
			"....knnnnnGGGGnnnnnnFFnnnnnnnnnnGGGGGmmmmmmmk........FGGGGGF...." +
			"....knnnnnnnnnnnnnnnnnnnnnnnnnnnmmmNNNmmmmmmF.......FGGGGGGGF..." +
			".....knnnNNnnnnnnnnnnnnnnnnnnmmmmmmMNMmmmmmk........FGGGGGHHF..." +
			"......knnnnnnnnnnknkkkknkkmmmmmmmmmmmmmmmmk........FGGGIIHHHHF.." +
			"......FnnnnnnnnnnnkkmmkkmmmmmmmmmmmmmmmmmF.........FIIIIIHHHHF.." +
			".......FnnnnnmmmmmmmmmmmmmmmmmmmmmmmmmmmGGF........FIIIIIHHHHF.." +
			"...UU...FmmmmmmmmmmmmmmmmmmmmmmmmmmmmmGHHGGF.......FIIIIIHHHHHF." +
			"..UXWU..FFFmmmmmmmmmmmmmmmmmmmmmmmllGFFHHGHHF......FIIIIIHHHHGF." +
			"..UWWU..FIGFFFmmmmmmmmmmmmmmmmllGGFFFGGGGHHHF......FIIIIIGGGGGF." +
			"..UWWWU.FIGGGGFFFFFmmmmlllFFFFFFFFVVGGGGHHHHHF.....FIIGGGGGGGGF." +
			"...UXWWFIIHGGXXXXXXXXXWWWWWWWWVVVVVVVGHHHHHHHHF....FGGGGGGGGGGF." +
			"...UXWWFIIHGGYYXXXXXWWWWWWWWWWVVVVVWWUHHHHHHHHHF...FGGGGGGGGGGF." +
			"...UXWWFIHHFUYYYYYYXXXXXXXXXXWWWWWWWWUHHHFHHHHGF...FGGGGGGGGGGF." +
			"....UWFIIHHFUYYXXXXXXXXXXXXXWWWWWWWWWWUHHFHHHHGF..FGGGGGGGHHHGF." +
			"....UWFIIHHFWWXXXXXXXXXXXXXWWWWWWWWWWWUFFIIHHGGF..FGGGGIHHHHGGF." +
			".....UFIIHHFWWUXXXXXXXXXXWWWWWWWWWWWUFFIIIHHGGGF..FGIIIIHHHHGF.." +
			"......FHHHHHHWUXXXXXXXXXWWWWWWWWWUUUIIIIHHHGGGF..FJJIIIHHHHHGF.." +
			".......FHHHHHHUUUUXXXXWWWWWWWWUUUUWFIIHHHGGGFF.FFJJJIIIHHHHGGF.." +
			".......FHHHHHHHXXXUUUUUUUUUUUUWWWWWFHHHGGGFFF.FJJJJJIIHHHHHGF..." +
			"........FHHHHHHHWWWWWWWWWWWWWWWWWWWWGGGFFFGGGFJJJJJIIIHHHHGGF..." +
			".........FHHHHHHFWWWWWWWWWWWWWWWWWWVVFFGGGGGJJJJJIIIIHHHHGGF...." +
			"..........FFHHHHFWWYWWWWYWWWWYWWWVYVVUGGGGGGJJJJIIIIHHHHHGGF...." +
			"...........FFHHGWWWWWWWWWWWWWWWWVVWVVUGGGGGIIIIIIIHHHHHHGGF....." +
			"...........FGFFWWWWWWWWWWWWWWWVVVVVVVGGGGGGIIIIIIHHHHHHGGF......" +
			"............FGWWWWWWWWWWWWWWWVVVVVVVGGGGGFHHIIIHHHHHHHGGGF......" +
			".............FGWWWWWWWWWWWVVVVVVVVVGGGGGF.FHHHHHHHHHGGGGF......." +
			"...........FFHGGUUWWWWWVVVVVVVVVUUGGGGGGGFGGHHHHHHHGGGFF........" +
			"..........FHHHHGGGUUUVVVVVVVVUUUGGGGGGGGGGGGGHHHHGGGGF.........." +
			".........FHHHHHHHGGGGUUUUUUUUGGGGGGGGGGGGGGGGGGGGGGFF..........." +
			".........FHHHHHHHHHGGGGGGGGGGGGGGGGGGGGGGGGGGFFFFFF............." +
			"..........FHHHHHHHHHHHGFFFFFFFFFGGGGGGGGGGGGF..................." +
			"...........FFFGGGGGGFFF.........FFFGGGGGGFFF...................." +
			"..............FFFFFF...............FFFFFF......................." +
			"................................................................",
	}
}
