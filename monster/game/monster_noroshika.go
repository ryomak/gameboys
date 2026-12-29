package game

func noroshikaDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			"......111111....................111111.1111....................." +
			".....15555551..................1555555155541...................." +
			"....1555555441................155555555554441..................." +
			"...1555555444411............1155555555544444411................." +
			"..155555444444331..........155555555533444444431................" +
			"..144344443443331.........15555444444334444433331..............." +
			"..144334433333331.........14444334443344443333331..............." +
			"..144432223333221..........1444433333311111133221..............." +
			"...11111ll311111............11113ll311......1111................" +
			"........knk.....................knl1...kk......................." +
			"...kk...knk.....................knk...knk......................." +
			"..knnk..knk....................knnk...knk......................." +
			"..knnk..knk....................knk....knk......................." +
			"...knk..knnk..................knnk...kmnk......................." +
			"...knnkknnnk..................knnk.kkmnk........................" +
			"...kknnnnnnnk................knnnnknnnkk........................" +
			".....kkmmmmnnk..............knmmmmmmkk.........................." +
			".......kkkknnnk............knmnkkkkk............................" +
			"...........knnnkFFFFFF....knmnk....FFF.........................." +
			".FFF........kFFFJJIIIIFFFknmnk...FFIHHF........................." +
			".FIIFFF.....FJJJJJIIIIIIHFFnk..FFJJJHHF........................." +
			".FIIIIHF..FFJJJJJIIIIIIIHHHF..FJJJNNNHF........................." +
			".FHHNNHHFFFJJJJJJIIIIIIHHHHHFFJJJNNHGF.........................." +
			"..FHHHNNHFJJJJJJIIIIIIIHHHHHHFJJNNHHGF.........................." +
			"...FHHHHFJJJJJIIIIIIIIHHHHHHHHFHNHHGF..........................." +
			"....FHHHFJFFFIIIIIIIIHHFFFHHHHFHHGGGF..........................." +
			".....FFFIFooFFIIIIIIHHFooFFHHHFGGGFF............................" +
			".......FIFooFFIIIIIHHHFooFFHHHFFFF.............................." +
			".......FIFFFFFIIIHHHHHFFFFFHHGF................................." +
			".......FIFFFFFIHHHHHHHFFFFFHHGF................................." +
			".......FHHFFFHHHHHHHHHHFFFHHGF.................................." +
			".......FHHoooonnHHHHHHHHHHHGGF..........................kkkk...." +
			".......koooFFFFnnnnHHHHHNNNGF....FFFFFFFFFFFFFFFF.....kknnmk...." +
			".......kooooFFnnnnnmmHHHMNMGFFFFFJJJIIIIIIIIIIHHHFFF.koonnmk...." +
			".......knnnnnnnnnnnmmmHGGGGGIIJJJJJJIIIIIInnIIHHHHHHFHnnnmmk...." +
			".......knnnnnnnnnmmmmmGGGGGGGIJJJJJnnIIIIInnIHHHHHHHHHGGmmlk...." +
			"........knnkkkkkmmmmmmGGFFGGGJJJJIInnIIIIIIIIHHHHHHHHHHGmmlk...." +
			"........kknnmkmmmmmmmmFFllGGGJIIIIIIIIIIIIIHHHHHHnnHHHHHGllk...." +
			"..........kkmmmmmmmmFFmmllGHGIIIIIIIIIIIIIHHHGGHHnnHHHHHGlk....." +
			"............kkkkmmmmmmmlllHHHHInnIIIIIIHHHHGGGGGGHHHHHHHHF......" +
			"................FmmmmmmmmlHHGGInnIIIIHnnHHGJJnnHHGHHHHHHGF......" +
			".................knnnnmmlHHGGIIIIHHHHHnnHHGJJnnHHGHHHHHGGF......" +
			".................FnnmmmmlHHGGHHHHHHHHHHHHGIIIIIHHHGHHGGGGF......" +
			".................FHmmmmmlGGGGHHHHHHHHHHHHGGIIIHHHHGGGGGGGF......" +
			"..................FHmmmmGGGGHHHHHHHHHHHHHHGHHHHHHGGGGGGGF......." +
			"...................FGllGGGGHHHHHHHHHHHHHHHGHHHHHHGGGGGGGF......." +
			"....................FIGGGGHHooooooonnnnnmmmHHHHHHGGGGGGF........" +
			"....................FIHHGGnnnnnnnnnnnnmmmmmmHHHHHHGGGGGGF......." +
			"....................FIHHGFHmmmmmmmmmmmmmmmkkFFHHHHGGGGGGF......." +
			"....................FIHHF.FFmmmmkkkkkkkkkk....FHHHGFFGHGF......." +
			"....................FIHHF...FHGF..............FHHHF..FHGF......." +
			"....................FIHF....FHGF...............FHHF..FHGF......." +
			"....................FIHF....FHGF...............FIHF..FHGF......." +
			"....................FIHF....FHGF..............FIIHF..FHGF......." +
			"....................FIHF....FHGF..............FIHHF..FHGF......." +
			"....................FIHF....FHGF..............FIHF...FHGF......." +
			"....................FIHF...FHHGF..............FIHF..FHHGF......." +
			"....................FGGF...FGGF..............FGGGF..FGGF........" +
			"....................FGGF...FGGF..............FGGF...FGGF........" +
			"....................FGGF...FGGF..............FGGF...FGGF........" +
			".....................FF.....FF................FF.....FF........." +
			"................................................................",
	}
}
