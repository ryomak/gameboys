package game

func tsuchikoronDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			"...ff.....................ffff.................................." +
			"..fjjf...................fhhhhf................................." +
			".fiiiif.................ahhhhhf................................." +
			".fiiiiia..............aacdfggf.................................." +
			"..fhhfccaa............acaa.ff..................................." +
			"...ff.aaca...........aca........................................" +
			"........aca..........aca........................................" +
			"........aca..........aca..............AAA......................." +
			".........aca........ada.............AABBA......................." +
			".........aca........ada............AEEBBA......................." +
			".........accaaaaaaaabda...........AEEBBCA......................." +
			".........abbeeedddddbba..........AEEDBCCA......................." +
			".......aaeeeeeedddddddcaa.......AEEDDBCBA...AAAAA..............." +
			"......aeeeeeeeedddddddccca......ADDDBCBBA.AADDDDCAA............." +
			".....aeeeeeeeedddddddccccca.....ADDBCCBA.ADDDDCCCCA............." +
			"....aeeeeeeeeddddddddcccccca...ADDDBCBBBADDDCCCCBA.............." +
			"....aeeeeeeeddddddddccccccca...ADDBBBBBBDDCCCCBBBA.............." +
			"...aeeeeeeddddllllldcccccccca..ACCBBBBBBCCCBBBBBA..............." +
			"...addedddllllonnnnlllcccccca..ACCBBBJBBBBBBBBBIF..............." +
			"..adddddFFFoooonnnnFFFllccccca.FBBBBJJJIIIIIIIIIIFF............." +
			"..adddoFooFFoonnnnFooFFmmccccbFJJJJJJJJIIIIIIIIIIHHFF..........." +
			"..addloFooFFonnnnnFooFFmmmccbbIJJJJJJJJIIIIIIIIIIHHHHF.........." +
			"..addloFFFFFnnnnnnFFFFFmmmlcbbIJJJJJJJJIIIIIIIVVIHHHHHF........." +
			"..adlnnFFFFFnnnnnnFFFFFmmmlbbbIJJJJJJJJIIIIIVVXXVVHHHHHF........" +
			"..adlnnnFFFnnnnnnnnFFFmmmmlbbbIJJJIIIIIIIIIIVXXWWVHHHHHHF......." +
			"...aclnnnnnnnnnnnnmmmmmmmlbbbIIJJIIIIIHIIIIIVWWWWVHHHHHHHF......" +
			"...aclNNnnnnnnnnmmmmmmNNNlbbbIIJJJJJJHHHIIIIVVWWVVHHHHHHHHF....." +
			"....alnnnnnnnammammmmmmmlbbbIIJJJJJJIIHHIIIIIIVVHHHHHHHHHHF....." +
			"....aclnnnmmmmaammmmmmmmlbbbIIJJJJJIIIHIIIIIIIIIHHHHHHHHHHHF...." +
			".....almmmmmmmmmmmmmmmmmbbbIIJJJJJIIIIIIIIIIIIIHHHHHHHHHHHHF...." +
			"......allmmmmmmmmmmmmllbbbbIIJJJIIIIIIIIIIIIIIHHHHHHHHHHHHHHF..." +
			"......abbllmmmmmmmmllbbbbbbbJJIIIIIIIIIIIIIIIIHHHHHHHHHHHHHHF..." +
			"......abnbbllllllllbbbbbbbbbIIIIIIIIIIIIIIIIIHHHHHHGGHHHHHHHHF.." +
			".....aelnnnnbbbbbbbbbbbbbbccbaaIIIIIIIIIIIIIHHHHHGGGGGGHHHHHHF.." +
			".....aeloonnnmmmmmlllbbbccccbccaaIIIIIIIIIIHHHHHGGHHGGGGHHHHHF.." +
			".....aeloooonmmmmmlllcccccccbbbbcaIIIIIIIIHHHHHHHHHHHHGGHHHHGF.." +
			"....adlooooonnnnnnmmmlcccccccbaaaaIIIIVVVVHHHHHHHHHHHHHGHHHHGF.." +
			"....adloooonnnnnnnmmmlcccccccbIIIIIIIVXXWWVHHHHHHHHHHHHGHHHHGF.." +
			"....aaaooonnnnnnnlllllcccccccbHIIIIIIVWWWWVHHHHHHHHHHHHHHHHGGF.." +
			"....accallllnlllllmmmlcccccccbHIIIIIHHVVVVHHHHHHHHHHHHHHHHGGGF.." +
			"...adccannnnllnnmmmmmlccccccbbHIIIIHHHHHHHHHHHHHHHHHHHVVVVGGGF.." +
			"...acdannnnnnnnnmmmmmlccccccbbHIHHHHHHHHHHHHHHHHHHHHHHVVWVGGGF.." +
			"..adccannnnnnnnmmmmmmlaacccbbbGHHHHHHHHHHHHHHHHHHHHHHHVWWVGGGF.." +
			"..adcclnnnnnnnmmmllllacdaacbbbGaaHHHHHHHHHHHHHHHHHHHHHVVVVGGGF.." +
			".adcacllllllnlllllmmmadddccbbbdccaHHHHHHHHHHHHHHHHHHHHHGGGGGF..." +
			".adcaclnnnnnllmmmmmmmmcccccaaacccaHHHHHHHGGGGHHHHHHHHHGGGGGGF..." +
			".accaclnnnmmmmmmmmmmlccaaccddcccbHHHHHHHGGGGGGHHHHHHHGGGGGGGF..." +
			"..acaclmmmmmmmmmmmmmlccbbaacccaaHHHHHHHHHHHHGGGHHHHHGGGGGGGF...." +
			"..acaalmmmmmmmmmmlllllcbbbbaaaGGHHHHHHHHHHHHHGGHHHHGGHHGGGGF...." +
			"...aa.klllllmlllllllccbbbbbbGGHHHHHHHHHHHHHHHGHHHHGGGHHGGGF....." +
			"......almmmmllmmmmllcbbbbbbbGGHHHHHHHHHHHHHHHHHHGGGGGGGGGF......" +
			".......ammmmmmmmmllbbbbbbbbGGHHHHHHHHHHHHHHHHHHGGGGGGGGGGF......" +
			"........ammmmmmlllbbbbbbbaGGGHHHHHHHHHHHHHHHHGGGGGGGGGGGF......." +
			".........ammmmlllbbbbbbba.FGHHHHHHHHHHHHHHHGGGGGGGGGGGGF........" +
			".........abllllbbbbbbbba...FHHHHHHHHHHHHHGGGGGGGGGGGGGF........." +
			"........acbbaabbbbbbabbba...FFHHHHHHHHHGGGGGGGGGGGGGFF.........." +
			".......accba..aaaaaa.abba.....FFHHHGGGGGGGGGGGGGGGFF............" +
			"....aaaccca..........abbcaaaa...FFGGGGGGGGGGGGGGFF.............." +
			"...accccca............abccccca....FFFFGGGGGGFFFF................" +
			"...accaaa..............aaacbba........FFFFFF...................." +
			"....aa....................aaa..................................." +
			"................................................................",
	}
}
