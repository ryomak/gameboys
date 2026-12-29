package game

// treeColors は、木の絵の色。使い方は monster/docs/tree-art.md にある。
func treeColors() *symbolColors {
	return &symbolColors{
		'A': colorGreenLine,
		'B': colorGreenDark,
		'C': colorGreenMid,
		'E': colorGreenLight,
		'e': colorGreenShine,
		'F': colorBrownLine,
		'G': colorBrownDark,
		'H': colorBrownMid,
		'I': colorBrownLight,
		'D': colorMeadowDark,
	}
}

// tallTreeDrawing は、葉の盛り上がった木。
func tallTreeDrawing() drawing {
	return drawing{
		width: treeSize, height: treeSize,
		colors: treeColors(),
		dots: "" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"..............AAA..............." +
			"............AAeeEAAAA..........." +
			"..........AAEEEEEECCCA.........." +
			"..........AEeeEEECCCCA.........." +
			".......AAAEEEEEECCCCCCAAA......." +
			"......AeeEEEECCCCCCCCBACCA......" +
			"....AAeeeCCCCCCCCCCCBBACCCAA...." +
			"....AEEEEECCCCCCCCBBBBCCCCBA...." +
			"....AEEECCCCCCCCBBBBACCCCCCA...." +
			"....AECCCCCCBABAAAABCCCBBBBA...." +
			"...ACCCCCCCBBBBACCCCCCBBBBBBA..." +
			"..AEECCCCBBBBBBAEBCBBBBBBBAACAA." +
			".AEEEECBABBBBAAEEBBBBBBBAACCCBA." +
			".ACCECCCEAABEECCCCCCCAABCCCCBBA." +
			".ACCCCCCCCCCEECCCCCBCCBBBBBBBBA." +
			".ACCCCCCCCCCCCCCCCBBBBBBABBBBAA." +
			"..AAACCBCCCCCCCCBBBBBBBABBBBA..." +
			".....AABAAABBBBBBBBBBAAAAAAA...." +
			".......A...AABBAAAAAA..........." +
			".............AAGFFF............." +
			".............FIHGGF............." +
			".............FIHGGF............." +
			"...........DDFIHGGFDDDD........." +
			"..........DDFIHGGGGFDDDD........" +
			".........DDDFIHGGGGFDDDD........" +
			"...........FIFFFFFFGFDD........." +
			"..............DDDDDD............",
	}
}

// wideTreeDrawing は、こぶの分かれた木。
func wideTreeDrawing() drawing {
	return drawing{
		width: treeSize, height: treeSize,
		colors: treeColors(),
		dots: "" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"........AAA..A.....AAA.........." +
			".......AeeeAAEAA..AEEEAAAA......" +
			"......AeEEEEEEECAAeeEEECCCA....." +
			"....AAeeeeeEEECCCeEECCECCCA....." +
			"....AeEEEEEEEECCCBECEECCCCA....." +
			"....AEEEEEECCCCCCBEEECCCCCBA...." +
			".....AEEEECCCCCBBACCCCCCCCBA...." +
			"....AEEECCCEEEEECCCCCCBBBBAA...." +
			"...ACCCCCCCEeeECCCBBCBBBBABA...." +
			"..AEeCCCCCEEEEEECCBBBBBBBACCA..." +
			".AEEEEEBBCCCECCCCBBBAABBACCCCA.." +
			"..AEECEECACCCCCCBBBCCCCCCCCCCBA." +
			".ACCEECCCCCCBBBBBBBCCCCBCCCBBBA." +
			".ACCECCCCCCBBABBACCCCCBBCCBBBBA." +
			".ACCCCCCCCCCCCCCCCCCCBBABBBBBA.." +
			"..AACCCCBBCCCCCCCBCBBBBBBBBBBA.." +
			"....ABBBBBBCCCBBBBBBBBBABBAAAA.." +
			".....AAAAAAABBBBBBBBAAAAAA......" +
			"............AAAAABBAA..........." +
			".............FGGFAA............." +
			".............FIHGGF............." +
			".............FIHGGF............." +
			"...........DDFIHGGFDDDD........." +
			"..........DDFIHGGGGFDDDD........" +
			".........DDDFIHGGGGFDDDD........" +
			"...........FIFFFFFFGFDD........." +
			"..............DDDDDD............",
	}
}

// lowTreeDrawing は、葉が低い木。1つ北のマスを隠さない所に使う。
func lowTreeDrawing() drawing {
	return drawing{
		width: treeSize, height: treeSize,
		colors: treeColors(),
		dots: "" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"................................" +
			"..............AAA..............." +
			"........AA.AAAEEEAAAAA.........." +
			".......AeeAEEEECECCCCCAAA......." +
			"......AEEEEEEECCCCCCBBCCCAA....." +
			"....AAEEEECCCCCCCCBBBBCCCCA....." +
			"....AECCEEBCCCCCBBBBACCCBBA....." +
			"...AECCCCCCCBBBBBBBACCCBBBBAAA.." +
			"..AeECCCCCCCCCAACCCCBBBBBBACCBA." +
			".AEEEEBBCCBBBBAABBBBBBBBACCBBBA." +
			".ACCCCCCCABBBAEECBBAABAACCCBBBA." +
			"..ACCCCCCCECCCCCCCBBBBBBACBBBBA." +
			"..ACCCCBCCCCCCCCBBBBBBBABBBBAA.." +
			"..AAAABBBBACBBCCBBBBBAABBBBBA..." +
			"......AAAA.AABBBBAAAAAAAAAAA...." +
			".............AAAAFF............." +
			".............FIHGGF............." +
			".............FIHGGF............." +
			"...........DDFIHGGFDDDD........." +
			"..........DDFIHGGGGFDDDD........" +
			".........DDDFIHGGGGFDDDD........" +
			"...........FIFFFFFFGFDD........." +
			"..............DDDDDD............",
	}
}
