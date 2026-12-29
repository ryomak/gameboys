package game

func nemuridakeDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'p': colorPath,
			'P': colorPebble,
			'R': colorRoofLine,
			'c': colorWall,
			'f': colorPetal,
			'k': colorOutline,
			'e': colorEye,
			'b': colorDeepWater,
			'l': colorLilac,
			'L': colorViolet,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			".......................................eeee....." +
			".........................................e......" +
			"........................................e......." +
			"........................k..............eeee....." +
			".................kkkkkkkLkkkkkkk................" +
			"...............kkLLLLLLLLlllllLLkk.............." +
			".............kkLLLLLLLLLellllllLLLkk........eee." +
			"...........kkLLLLLLLLLLlllllllllLLLLkk.......e.." +
			"..........kLLLLLLLLLLLLlllllllllLLLLLbk.....eee." +
			"........kkLLLlllLLLLLLLLlllllllLLLLLLLLkk......." +
			"........kLLlelllllLLLLLLLlllllLLLLLLLLLbk......." +
			".......kLLLlllllllLLLLLLLLLLLLLLLLLLLLLLbk......" +
			"......kLLLlllllllllLLLLLLLLLLLLLLLLLLLLLLbk....." +
			".....kLLLLLlllllllLLLLLLLLLLLLLLLLLLLlllLLbk...." +
			".....kLLLLLlllllllLLLLLLLLLLLLLLLLLLellllLbk...." +
			"....kLLLLLLLLlllLLLLLLLelllLLLLLLLLlllllllLbk..." +
			"....kLLLLLLLLLLLLLLLLLLlllllLLLLLLLlllllllLbk..." +
			"....kLLLlLLLLLLLLLLLLLlllllllLLLLLLlllllllLbk..." +
			"....kLelllLLLLLLLLLLLLLlllllLLLLLLLLlllllLLbk..." +
			"....kLlllllLLLLLLLLLLLLLlllLLLLLLLLLLlllLLLbk..." +
			"...kLLLlllLLLLLLLLLLLLLLLLLLLLLLLLLLLLLLLLLbbk.." +
			"....kbbblbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbk..." +
			"....kbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbk..." +
			"....kkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkk..." +
			"......kkPPpppppppppppppppppppppppppPPPPPPkk....." +
			"........kkkkPPPPPPPPPPpPPPPPPPPPPPPPPkkkk......." +
			"............kkkkkkkkkkkkPkkkkkkkkkkkk..........." +
			"..............kccccccccckcccccccppk............." +
			"..............kcccccccccccccccccppk............." +
			".............kcccccccccccccccccccppk............" +
			"...........kkkkccccccccccccccccccpkkkk.........." +
			"..........kccckkccckccccccckccckcpkccck........." +
			"..........kccckckkkccccccccckkkccpkccck........." +
			".........kcccckccccccccccccccccccpkcccck........" +
			".........kccckfcccccccccccccccccffpkccck........" +
			".........kccckccccccccckkcccccccpppkccck........" +
			".........kkkk.kccccccckRRkcccccpppk.kkkk........" +
			"..............kcccccccckkcccccppppk............." +
			"...............kcccccccccccccppppk.............." +
			".............kkkkccccccccccpppppkkk............." +
			"............kcccckkppcppppppppkkccpk............" +
			"............kcccccpkkkkkpkkkkkcccppk............" +
			"............kpppppppk...k..kpppppppk............" +
			".............kkkkkkk........kkkkkkk............." +
			"................................................" +
			"................................................",
	}
}
