package game

func kirayadoriDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			"................................................................" +
			"................................................................" +
			"....................................uu.........................." +
			"...................................uxxu........................." +
			"...................................uxxwu........................" +
			"..................................uxxxwwu......................." +
			".................................uxxxxwwwu......................" +
			".................................uxxxxwwwwu.......uu............" +
			"................................uxxxxxxwwwwu.....uxu............" +
			"...............................uxxxxxxxwwwwwu...uxxwu..........." +
			"...............................uxxxxxxxwwwwwu..uxxxwu..........." +
			"...............................uyyxxxxxwwwwwu.uxxxxwwu.........." +
			"........................PPP....uyyxxxxxxwwwwwuxxxxxwwwu........." +
			".......................PRQQP...uyyyxxxxxwwwwwxxxxxxwwwu........." +
			".......................PRRQQPP.uyyyxxxxxwwwwwyyxxxxwwwu........." +
			".......................PRRRQQQPxyyyxxxxxwwwwxyyxxxxwwwu........." +
			".......................PRRRQQQQxyyyxxxxxwwwwxyyxxxxwwwu........." +
			"......................PRRRRRQQQxyyyxxxxxwwwwxyyxxxxwwwu..ppp...." +
			"......................PRRRRRRQQxyyyxxxxxwwwwxyyxxxxwwwwpprrqp..." +
			"......................PSSRRRRQQxyyyxxxxxwwwwyyyxxxxwwwwrrrrqp..." +
			".......................PSRRRRQQxyyyxxxxxwwwwyyyxxxxwwwwrrrrqp..." +
			".......................PSSRRRRQxyyyxxxxxwwwwyyyxxxxwwwwrrrrqqp.." +
			".......................PSkkRRRQxyyyxxxxxwwwwyyxxxxwwwwwrrrrqqp.." +
			".......................kknnkkRRQyyyxxxxxwwwxyyxxxxwwwwwrrrqqqp.." +
			"...........kkkkk......knnnnnnkRQyyyxxxxxwwwxyyxxxxwwwwrrrrqqqp.." +
			"..........koooook.....knnnnnnkrQyyyxxxxxwwwxyyxxxxwwwwrrrrqqqp.." +
			".........koooooook...knnFFFnnmkryyyxxxxxxwwxyyxxxxwwwwrrrqqqp..." +
			".........koFFFoook...knnFoFnmmkrryyyxxxxxwwyyyxxxxwwwwrrrqqqp..." +
			".........knFoFnnnk...knnFFFmmmkrryyyxxxxxwwyyyxxxxwwwwrrqqqp...." +
			".........knFFFnnnk....knFFFmmkrrryyyxxxxxwwyyyxxxxwwwwrrqqqp...." +
			"....aaa..knFFFnnnk....kmmmmmmkrrryyyxxxxxwwyyyxxxwwwwwrrqqqSP..." +
			"...aeeea..aannnnk......kkmmkkssrrryyxxxxxwwyyxxxxwwwwwrqqSSSP..." +
			"...aeeea..adcnkk.......ackktsssrrryVVVVVVVVVVVVVxwwwwrrSSSSSRP.." +
			"..aeeeea..adcada.......accctsssrVVVYYYYYYXXXXXXXVVVwwrqTTSSSRP.." +
			"..aeeeea.addcadca......accptssVVYYYYYYYYYYXXXXXXXXWVVrqTTSSRRP.." +
			"..aeeeea.addcadca.....adca.psYYYYYYYUYYYYXXXXXXXXXWWWVVTSSSRRP.." +
			".aeeeeddaddccacca.....adca.pYYYYYYYYUUYYYXXXXXXXXXWWWWWWSSSRRP.." +
			".aeedddddddccacca...aabdcbaYYYYYYYYYYUYYXXXXXXXXXXWWWWWWWSRRP..." +
			".addddddddcccaddcaaaeebccbdaaYYYYYYYYUUXXXXXXXXXXWWWWWWWWWRRP..." +
			".adddddddccccacccbeeeebcbbddcaaYYYYYYXUXXXXXXXXXWWWWWWWWWWVP...." +
			"..adddddcccccacccbeeeedbbddcccccYYXXXXUXXXXXXXXWWWWWWWWWWWVP...." +
			"..addddccccca.abbeeeeddddddcccccaXXXXXUUXXXXXXWWWWWWWUUUUWWU...." +
			"..addcccccccaaeeeeeeddddddccccccaXXXXXUUUUUXXWWWWWWUUUWWWWWU...." +
			"..acccccccba.adeeeddddddddccccccaaaXXXUXXXUUUUUWUUUUWWWWWWWU...." +
			"...acccccbba.adddddddddddcccccaaddaXXUUXXWWWWWWUUWWWWWWWWWWU...." +
			"...aaccbbba..addddddddddcccccceeddaXXUWWWWWWWWWWUWWWWWWWWWVVU..." +
			"....aaaaaa...addddddddcccNNNaeedddaXUWWWWWWWWWWWUWWWWWWWWVVVU..." +
			".....addccaaaaaaddadcccccaaaaeddddcaaaWWWWWWWWWWUWWWWWWWVVVVU..." +
			".....addcdddddcaccaaaaaccadaddddddccccaWWaaaaaaaaWWWWWWVVVVVU..." +
			".....acccccccccaccccaccccadadddddcccccaaaadddddccaaWWWVVVVVU...." +
			".....accccccbbaacccccccccadadddcccccccaccacccccccccaaVVVVVVU...." +
			"......aabbbaaaaaaaccccccccaaccccccccccaccaaccbbbccccaVVVVVVU...." +
			"........aaa...accaccccaaaabacccccccccabaaccaaaaaaccccaVVVVU....." +
			".............adccaccccaccabacccccccccaWWWccccaVVVccccaVVVU......" +
			".............adccaaabbadcabaacccccbbbWWWWWaccaVVVVccccaVU......." +
			".............adca...aaadcaa.aaccbbaacWWWVVaccaVVVVVaccaU........" +
			"............acbca.....adca....aaaabbcaVVVVVacaVVVVUacca........." +
			"...........acbca......adca........accaUUUUUacaVUUU..aca........." +
			".........aacdca.......acca........acca.....acca.....aca........." +
			".........accaa........acca........acca.....acca.....aca........." +
			".........aaa...........aa..........aa.......aa.......aa........." +
			"................................................................",
	}
}
