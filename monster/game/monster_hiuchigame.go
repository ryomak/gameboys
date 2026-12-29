package game

func hiuchigameDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"....................................aa.........................." +
			"....................................aa.........................." +
			"....................................aca........................." +
			"...................................accca........................" +
			"...................................accca........................" +
			"...................................acchca....aaa................" +
			".............................aa...acchhca...acca................" +
			".............................acaaaccchhhcaaaccca................" +
			".............................accccccchhhccccccca................" +
			".............................accchhcchhhhccchcca................" +
			".............................acchhhhhjjjjjcUUcca................" +
			".............................acchhhhjjjjjjUXUcca................" +
			"..............................achhhhjjjjjUXXUUa................." +
			"..............................aahhhhjjjjUYYYXUa................." +
			"...........................UUU..achhjjjUUYXXXU.................." +
			"...........................UYYUU.accccUYYXXXXU.................." +
			"..........................UYYYYYU.UacUYYYXXXXXU................." +
			"..........................UYYYYYYUU.UYYXXXXXXXU................." +
			"..........................UYYYYYYYYUUYXXXXXXXXU................." +
			"..........................UYYYYYYYYUXYXXXXXXXXXU....UUUUU......." +
			"..........................UYYYYYYYYUXXXXXXXXXXXUUUUUWWWWU......." +
			"..........................UYYYYYYYYUXXXXXXXXXXUUWWWWWWWWU......." +
			"............aa...........UYYYYYYYYYUXXXXXXXXXXUWWWWWWWWWU......." +
			".........aaaccaaaa.......UYYYYYYYYYUXXXXXXXXXXUWWWWWWWWWU......." +
			".......aaeedcccccbaaU....UYYYYYYYYUXXXXXXXXXXUWWWWWWWWWWU......." +
			"......aeeeeddccccbcccUUUUUYUYYYYYYUXXXXXXXXXUWWWWWWWWWWU........" +
			".....aeeeeedddddcbcccaXUXXYUUUYYYYUXXXXXXXXXUWWWWWWWWWWU........" +
			"....aeeeeeddddddcccccaUYYYXXXUUUYYUXXXXXXXXUUWWWWWWWWWWU........" +
			"...aeeeeddddddddccccccaYXXXXXXXUUUUXXXXXXXXUWWWWWWWWWWWU........" +
			"...aeaaaadddddaaaaccccaXXXXXXXXXXUUUUUUUUUUUUUUUUUUUUUUU........" +
			"..addaooadddddaooacccccaXXXXXXXXXUWWYYYYYYYUVVVVVVVVVVVU........" +
			".adddaooaddddcaooacccccaXXXXXXXXXUWWWWWWWWWWUVVVVVVVVVVVU......." +
			".adddaaaadddccaaaacccccaWXXXXXXXUWWWWWWWWWWWUVVVVVVVVVVVVU......" +
			".adddaaaadccccaaaaccccbaWXXXXXXXUWWWWWWWWWWWUVVVVVVVVVVVVU......" +
			".addddddcccccccccccccbbaWXXXXXXXUWWWWWWWWWWWWUVVVVVVVVVVVVU....." +
			".accccccccccccccccNNNbbaWXXXXXXUUWWWWWWWWWWWWUVVVVVVVVVVVVVU...." +
			".annnoocccccccccccMNMbbaWXXXXXXUWWWWWWWWWWWWWWUVVVVVVVVVVVVU...." +
			"..kaaaooooaaannmmccbbbabWXXXXXXUWWWWWWWWWWWWWWUVVVVVVVVVVVVVU..." +
			"..aooaaaaannnnnmmmbbbbabbXXXXXUWWWWWWWWWWWWWWWUVVVVVVVVVVVVVVU.." +
			"...annnnnnnnnmmmmmbbbbbbccXXXXUWWWWWWWWWWWWWWWWUVVVVVVVUUUUUUU.." +
			"....knnnnnnmmmmmmmbbbbbbccaXXXUWWWWWWWWWWWWWWWWUUUUUUUUUVVVVVU.." +
			".....knnmmmmmmmmmbbbbbbcccaUUUUUUUUUUUUUUUUUUUUUUVVVVVVVVVVVU..." +
			"......kkmmmmmmllaaabbbccccbaWWUVVVVVVVVVVVVVVVVUVVVVVVVVVVVVU..." +
			"........kkkkkkaabbbbbcccbbbaWWUVVVVVVVVVVVVVVVVUVVVVVVVVVVVVUa.." +
			"...............abbbbcccbbbaWWWWUVVVVVVVVVVVVVVVUVVVVVVVVVVVVUa.." +
			"................abbbccbbbbaWWWWUVVVVVVVVVVVVVVVUVVVVVVVVVVVVU..." +
			".................aabbbbbbaWWWWWWUVVVVVVVVVVVVVVUVVVVVVVVVggga..." +
			".................fgaabbaaaWWWWWWUVVVVVVVVVVVVVUVVVVVVgggghhga..." +
			"..................fjaaaddcaaggggggggggggVVVVVaaaagggghhhhhhf...." +
			"..................fjaeeddccaiiiiiiiiiiiigggaaeedcaahhhhhhhgUa..." +
			"...................aeeeddcccaiiiiiiiiiiiiigaeeddccahhhhhgggba..." +
			"...................addddccccaiiiihhhhhhhhhaeeeddcccafgggccbba..." +
			"...................addddcccbagggghhhhhhhhhadddddccca.accccbba..." +
			"...................adddccccbaccccggggfffffaddddcccba.accccbba..." +
			"...................adddcccba.accccbba.....addddcccba.accccbba..." +
			"...................adddcccba.accccbba.....adddccccba.accccbba..." +
			"..................adddccccba.accccbba.....acccccccba.accccbba..." +
			"..................addccccbba.accccbba.....accccccbba.acccbbba..." +
			"...................acccccba..acccbbba......acccccba..accbbbba..." +
			"...................anmccnma..abbbbbba......kmccnmba...abbbba...." +
			"....................aabbaa....abbbba........aabbaa.....abba....." +
			"......................aa.......aaaa...........aa........aa......" +
			"................................................................",
	}
}
