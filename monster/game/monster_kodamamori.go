package game

func kodamamoriDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'P': colorPebble,
			'c': colorWall,
			'f': colorPetal,
			'k': colorOutline,
			'e': colorEye,
			'v': colorFlame,
			'l': colorLilac,
			'L': colorViolet,
			'n': colorRock,
			'N': colorDeepRock,
			'x': colorCrystal,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"..kk.............k...........k..............kk.." +
			".kcck..........kknk.........knkk...........kcck." +
			".kcck.........knnnk.........knnnk..........kcck." +
			".kcck........knnnnk.........knnnnk.........kcck." +
			"..kcck.......knnnnk.........knnnnk........kcck.." +
			"..kcckk......knnfnnk.......knnfnnk.......kkcck.." +
			"..kcckLk.....knnfnnk.......knnfnnk.....kkLkcck.." +
			"..kkkLLLkk...knnfnnk.......knnfnnk....kLLLLkkk.." +
			"..kLkkLLLLkk.knnffnk.......knffnnk..kkLLLLkkLk.." +
			"..kLkkLLLLLLknnnffnnk.....knnffnnk.kLLLLLLkkLk.." +
			"..kLkLkLLLLLknnfffnnk..k..knnfffnnkLLLLLLkLkLk.." +
			"..kLkLkLLLLLknnffnnkkkknkkkknnffnnkLLLLLLkLkLk.." +
			".kLLkLLkLLLLknnnnnknnnnnnnnnknnnnnkLLLLLkLLkLLk." +
			".kLLkllkllllknnnkknnnnnnnnnnnkknnnklllllkllkLLk." +
			".kLLLkllklllknnknnnnnnnnnnnnnnnknnkllllkllkLLLk." +
			".kLLLkllklllknknnnnnnnnnnnnnnnnnknkllllkllkLLLk." +
			".kLLLklllklllkknnnccccccccnnnnnnkkllllklllkLLLk." +
			".kLLLklllklllknnccccccccccccnnnnnkllllklllkLLLk." +
			".kLLLkllllkllknccccccccccccccnnnnklllkllllkLLLk." +
			".kLLLkllllklknncekcccccccekccnnnnnkllkllllkLLLk." +
			".kLLLklllllkkncckkccccccckkcccnnnnklklllllkLLLk." +
			".kLLLklllllkkncckkccccccckkcccnnnnklklllllkLLLk." +
			".kLLLlllllllkncckkccccccckkcccnnnNkklllllllLLLk." +
			".kLLLkllllllkncckkccfffcckkcccnnNNkklllllllLLLk." +
			".kLLk.klllllknffcccccfcccccffnnNNNkllllllkkLLLk." +
			".kLk..klllllknncccckkkkkcccccnNNNNkklllllk.kLLk." +
			"..k....klllkknnnccckevvkccccnNNNNNk.klllk...kLk." +
			".......kllk.knnnnncckvkcccnnNNNNNNk..kllk....k.." +
			"........kk..knnnnnnnnkcnnnnNNNNNNNk...kk........" +
			"...x.........knnnncccccccccNNNNNNk.............." +
			"..xx.........knnncccccccccccNNNNNk.............." +
			"..x..xx.......kncccccccccccccNNNk..............." +
			".xx..x..x.....kncccccccccccccNNNk..............." +
			".x..x..xx......kncccccccccccNNNk................" +
			".x..x..x........kkcccccccccNNkk................." +
			".x..x..x..........knnNcNNNNNk..................." +
			".x..x..x.........kPkkkkNkkkkPk.................." +
			".x..x..xx........kPPPk.k.kPPPk.................." +
			".xx..x..x........kPPk.....kPPk.................." +
			"..x..xx..........kPPk.....kPPk.................." +
			"..xx..............kk.......kk..................." +
			"...x............................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................",
	}
}
