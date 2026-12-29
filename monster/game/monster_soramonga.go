package game

func soramongaDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"..........FF.....................FF............................." +
			"........FFJIFF.................FFJIFF..........................." +
			".......FJJJIIHF...............FJJJIIHF.........................." +
			"......FJJJIIIHHF.............FJJJIIIHHF........................." +
			"......FIJLLLLHHF.............FIJLLLLHHF........................." +
			"......FIILOOLHHF..FFFFFFFFF..FIILMMLHHF........................." +
			".....FIILNNNNNHHFFJIIHHHHIIFFHIMMMMMLHHF.............FFFF......." +
			".....FIILNNNGGGJJJJIIHHHHIIIIGGGGMMLLHHF............FJIIIFF....." +
			"......FILMMJJJJJJJJJIHHHIIIIIIHHHHLLLGF............FJJIIIHF....." +
			"......FHHMJJJJJJJJJJHHHHIIIIIHHHHHHLGGF...........FJJIIIIHHF...." +
			"......FHHJJJJJJJJJJJHHHHIIIIIHHHHHHGGGF..........FIJIIIIIHHF...." +
			".......FJJJJJJJJJJJIHHHHIIIIIHHHHHHHGF...........FIIIIIIHHHF...." +
			".......FJJJJJJJJJIIIHHHHIIIIHHHHHHHHHF...........FIIIIIIHHHHF..." +
			"......FJJJJJJJJJIIIIIHHIIIIHHHHHHHHHHHF.........FIIIIGIIHHHHF..." +
			"......FIJJJJJIIIIIIIIHHIIIHHHHHHHHHHHHF.........FIIIIGIIHHHHF..." +
			"......FIIIIIIIIIIIIIIIIIIHHHHHHHHHHHHHF.........FIIIIGIIHHHHF..." +
			".....FIIIIInnooIIIIIIIIIInnnnHHHHHHHHHHF........FIIIIGIHHHHHF..." +
			".....FIIInnoooooIIIIIIIInnnnnnmmHHHHHHGF.......FIIIIIGIHHHHHF..." +
			".....FIIonFFFooooIIIIHHnnnnnnFFFmHHHHHGF.......FIIIIIGIHHHHHF..." +
			".....FInoFooFFoooonHHnnnnnnnFooFFmmHHGGF.......FIIIIIIGHHHHHF..." +
			".....FnnoFooFFooonnnnnnnnnnnFooFFmmmGGGF.......FIIIIIIGHHHHHF..." +
			".....FnnoFFFFFnnnnnnnnnnnnnnFFFFFmmmGGGF.......FIIIIIIGHHHHHF..." +
			"......knnFFFFFnnnnnnnnnnnnnnFFFFFmmmGGF........FkkkkIIGHHHHHF..." +
			"......knnnFFFnnnnKKKKnnnnnnmmFFFmmmmGGF........knnnmkIGHHHHHF..." +
			"......knnnnnnnnnnnKKnnnnnnmmmmmmmmmmGGF........knmmmkIGHHHHHF..." +
			"..kkkk.KNNnnnnnnnFnnFnnnmmmmmmmmNNNmGF.......FFkmmmmkGGHHHHHF..." +
			".kooookKNMnnnnnnnnFFmmmmmmmmmmmmMNMGF......FFHHkmmmmkGHHHHHGF..." +
			".kooook.knnnnnnnnnmmmmmmmmmmmmmmmmGF.....FFHHHHHkkkkGGHHHHHGF..." +
			".kooookFJmmmmmmmmmmmmmmmmmmmmmmmllF....FFHHHHHlHHHGIGIHHHHHGF..." +
			".kooookJJmmmmmmmmmmmmmmmmmmmmmllGGHFFFFHHHHHllHHHHGIGIHHHHHF...." +
			"..kkkkIlJJJmmmmmmmmmmmmmmmmmlllGGHHHIIHHHlllmlHHHHGGIIHHHHGF...." +
			"...FIIIIlllIJmmmmmmmmmmmmlllGGmmmHHIIHHllmmmmlHHHGGGIHHHHHGF...." +
			"....FIIIlnnllHHHmmmmmllllGGnnmmmmllllllnmmmmlHHHHGGGIHHHHHGF...." +
			"....FIIIIlnoolllllllnnnnnnnnnmmnnnlnnnnnmmmmlHHHGGGIIHHHHGF....." +
			".....FIIIlnnoooonnlnnnnnnnnnnnnnnnnlnnnmmmmmlHHHGGGIHHHHHGF....." +
			".....FIIIlnnnnnnnnlooooooooonnnnnnnlnnmmllmlHHHGGGIIHHHHGF......" +
			"......FIIIlnnlnnnlooooooooonnnnnnnnnlnmllmmlHHHGGIIHHHHHGF......" +
			".......FIIlnnllnnloooooooonnnnnnnnnmllllmmmlHHHGGIHHHHHGF......." +
			".......FIIIlnnllnlooooooonnnnnnnnnnmlllmmmlHHHGIGHHHHHGGF......." +
			"........FIIlnnnlnloooooonnnnnnnnnnmmllmmmmlHHHGIHHHHHGGF........" +
			".........FIIlnnnlooooonnnnnnnnnnnnmmmlmmmmlHHHGHHHHHGGF........." +
			".........FIIlnnnlnnnnnnnnnnnnnnnnmmmmlmmmmlHHHGHHHHGGF.........." +
			".........FIIIlnnnlnnnnnnnnnnnnnnmmmmlmmmmlHHHGHHHHGGF..........." +
			"..........FIHlnnnlnnnnnnnnnnnnnmmmmmlmmmmlHGGGHHHGGFF..........." +
			"..........FHHlnnnlnnnnnnnnnnnnmmmmmmlmmmmlGGGGHHGGF............." +
			"..........FHHHlmmlnnnnnnnnnnnmmmmmmmlmmmmlGGGGHGGF.............." +
			"...........FHHlmmllnnnnnnnnnmmmmmmmllmmlllGGGGGGF..............." +
			"...........FHHHlmllnnnnnnnmmmmmmmmmllllllGGGGGFF................" +
			"...........FHHHlmlllnnnmmmmmmmmmmmlllllllGGGGF.................." +
			"...........FHHHlmllllmmmmmmmmmmmmmGGGGGGGGGGF..................." +
			"............FHHHmHHHHmmmmmmmmmmmmGGGGGGGGGGGF..................." +
			"............FHHHHHHHGGllmmmmmmllGGGFGGGGGGGF...................." +
			"............FHHHHGGGGFFFklllllGGGFF.FHHGGGGF...................." +
			".............FGGGHHGF....FFFGGFFF...FHHHHHHF...................." +
			".............FIIHHGGF.......FF.......FHHHHHHF..................." +
			"............FIIHHGGF..................FHHHHHHF.................." +
			"...........FIIIHHGF...................FHHHHHHHF................." +
			".........kkkkkkHGF.....................FHHHHkkkkkk.............." +
			"........kmmmmmmkGF......................FFHkllllllk............." +
			"........kmmmmmmkF.........................Fkllllllk............." +
			"........kkmmmmkk...........................kkllllkk............." +
			"..........kkkk...............................kkkk..............." +
			"................................................................",
	}
}
