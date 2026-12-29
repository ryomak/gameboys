package game

func nemuridakeDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			"..........................PPPPPPPPPPPPP........................." +
			"......................PPPPTTTTTTSSSSSSSPPPP....................." +
			"...................PPPTTTTTTTTTTTSSSSSSSSSSPPP.................." +
			".................PPTTTTTTTTTTTTTSSSSSSSSSSSSSSPP................" +
			"...............PPTTTTTTTTTTTTTTTSSSSuuuuuuSSSSSSPP.............." +
			"..............PTTTTTTTTTTTTTTTTTSSuuyyyyyyuuSSSSRRP............." +
			"............PPTTTTTTTTTTTTTTTTTSSuyyyyyyyxxxuSSSRRRP............" +
			"...........PTTTTTTuuTTTTTTTTTTTSSuyyyyyyxxxxuSSSRRRRP..........." +
			"..........PTTTTuuuyyuuuTTTTTTTSSSuyyyyxxxxxxuSSSRRRRRP.........." +
			".........PTTTTuyyyyyyyxuTTTTTSSSSuxxxxxxxxxxuSSRRRRRRRP........." +
			"........PTTTTTuyyyyyyxxuTTTTSSSSSSuuxxxxxxuuSSSRRRRRRRRP........" +
			".......PTTTTTuyyyyyyxxxxuTTSSSSSSSSSuuuuuuSSSSRRRRRRRRRRP......." +
			".......PTTTTTuyyyyxxxxxxuSSSSSSSSSSSSSSSSSSSSSRRRRRRRRRRRP......" +
			"......PTTTTTTTuxxxxxxxxuSSSSSSSSSSSSSSSSSSSSSRRRRRRRRRRRRP......" +
			".....PTTTTTTTTuxxxxxxxxuSSSSSSSSSSSSSSSSSSSSRRRRRRRRRRRRRRP....." +
			".....PTTTTTTTTTuuuxxuuuSSSSSSSSSSSSSSSSSSSSRRRRRRuuRRRRRRRP....." +
			"....PTTTTTTTTTTTTSuuSSSSSSSSSSSSSSSSSSSSSSRRRRRuuyyuuRRRRRRP...." +
			"....PSTTTTTTTSSSSSSSSSSSSSSSSuuuuSSSSSSSSRRRRRuyyyyyxuRRRRRP...." +
			"...PSSSSSSSSSSSSSSSSSSSSSSSuuyyyyuuSSSSSRRRRRRuyyyyyxuRRRRRRP..." +
			"...PSSSSSSSSSSSSSSSSSSSSSSuyyyyyyxxuSSSRRRRRRuyyyyyxxxuRRRRRP..." +
			"...PSSSuuuuSSSSSSSSSSSSSSSuyyyyyxxxuSSRRRRRRRuyyyxxxxxuRRRRQP..." +
			"..PSSSuyyyxuSSSSSSSSSSSSSSuyyyxxxxxuRRRRRRRRRRuxxxxxxuRRRRQQQP.." +
			"..PSSSuyyyxuSSSSSSSSSSSSSSuxxxxxxxxuRRRRRRRRRRuxxxxxxuRRRRQQQP.." +
			"..PSSSuyxxxuSSSSSSSSSSSSSSSuuxxxxuuRRRRRRRRRRRRuuxxuuRRRRQQQQP.." +
			"..PSSSuxxxxuSSSSSSSSSSSSSSSSSuuuuRRRRRRRRRRRRRRRRuuRRRRRQQQQQP.." +
			"..PSSSSuuuuSSSSSSSSSSSSSSSSSSRRRRRRRRRRRRRRRRRRRRRRRRRRQQQQQQP.." +
			"..PSSSSSSSSSSSSSSPPPPPPSSSRRRRRRRRRRRRRPPPPPPPRRRRRRRRQQQQQQQP.." +
			"..PSSSSSSSSSSSSPPLLLLLLPPPPRRRRRRRRPPPPLLLLLLLPPRRRRRQQQQQQQP..." +
			"...PSSSSSSSSSPPLLMMMMMMLLLLPPPPPPPPLLLLMMMMMMLLLPPPRQQQQQPPP...." +
			"....PPSSSSSPPLLMKMMMMMKMMMMMKLLLLKKMMMMKKMLLLKKLLLKPPPPPPK......" +
			".....KPPPPPKKMMMKKMMMMKKMMMMKMMMMKMMMMKKLLLLKKLLLKKLLLLLLK......" +
			"......KKKLLLKKMMMMKMMMMKMMMMKMMMLKLLLLKLLLLKLLLLKKLLLLKKK......." +
			".........KKKMKKKMMKKMMMKKLLLKLLLLKLLLKKLLLKKLLKKKLLKKK.........." +
			"............KKKKKLLKKLLLKLLLKLLLLKLLLKLLLKKLLKKKKKK............." +
			"................KLLLKLLLKLLLKLLLLKLLLKLLLKLLLK.................." +
			"................knnnnnnnnnmLLLLLLLLLlllllllllk.................." +
			"................knnnnnnnnmmmmmmmmmmllllllllllk.................." +
			"...............knnnnnnmmmmmmmmmmmmllllllllllllk................." +
			"...............knnnnnnnnnnnnnmmmmmllllmmmmmmmmk................." +
			"...............knnnnnnnnnnnnnnnnnmmmmmmmmmmmmmk................." +
			".............kkkknnnknnnnnkknnnmmmkmmmmmkkmmkkkk................" +
			"............knmmknnnkknnnkknnnmmmmkkmmmkkmmmknnmk..............." +
			"...........knmmmknnnnnkkkknnnmmmmmmmkkkkmmmmknnmmk.............." +
			"..........knmmmmknnnnnnnnnnmmmmmmmmmmmmmmmmmkmmmmmk............." +
			".........knmmmmlnnnnnnnnnmmmmmmmmmmmmmmmmmmlllmmmmmk............" +
			"........knnmmmkmmmNNNmmmmmmmmkkmmmmmmmmmNNNllllmmmmmk..........." +
			"........knnmmk.kmmMNMmmmmmmmkLLkmmmmmmmmMNMllllkmmmmk..........." +
			".......knnmmk..kmmmmmmmmmmmmmkkmmmmmmmmmmlllllk.kmmmmk.........." +
			".......knmmk...kmmmmmmmmmmmmmmmmmmmmmmmmllllllk..kmmmk.........." +
			"........kmmmk..kmmmmmmmmmmmmmmmmmmmmmmmlllllllk.knmmk..........." +
			"........kmmmk...kmmmmmmmmmmmmmmmmmmmmllllllllk..knmmk..........." +
			".........kmmk...kmmmmmmmmmmmmmmmmmmmlllllllllk..kmmk............" +
			".........kkkk...kmmmmmmmmmmmmmmmmmlllllllllllk..kkkk............" +
			".................kmmmmmmmmmmmmmmllllllllllllk..................." +
			".................kmmmmmmmmmmmmllllllllllllllk..................." +
			"................knllllmmmmllllllllllllllllllmk.................." +
			"...............knnnnllllllllllllllllllllllmmmmk................." +
			"...............knnnnnnnllllllkkkkllllllmmmmmllk................." +
			"...............kmmmmmmmmmmmmk....kmmmmmmllllllk................." +
			"................kkmmmmmmmmkk......kkllllllllkk.................." +
			"..................kkkkkkkk..........kkkkkkkk...................." +
			"................................................................",
	}
}
