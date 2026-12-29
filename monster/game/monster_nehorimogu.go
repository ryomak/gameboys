package game

func nehorimoguDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			".................AAAA...............AAAAA......................." +
			"................AEEDDAA..........AAADDDCCA......................" +
			"................ADDDDDDAA.......ADDDDDCCCA......................" +
			"................ACCCDDDCCA.....ADDDDDCCBBA......................" +
			".................ACCCCDCCCA...ADDDDCCCBBA......................." +
			"..................ACCCCCCCCA.ADDDCCCCBBA........................" +
			"...................ACCCCCCCA.ADDCCCBBBA........................." +
			"....................AACCCCCCABCCCCBBBA.........................." +
			"......................ACCCBBBBCCBBBAA..........................." +
			".....................UYYBBBBXBCBBBA............................." +
			"...................UUYYYYYXXXXCXXXXU............................" +
			".................UUYYYYYYYYXXXXXXXXXUU.........................." +
			"................UYYYYYYYYYYXXXXXXXXXXWU........................." +
			"...............UYYYYYYYYYYYXXXXXXXXXXWWU........................" +
			"..............UYYYYYYYYYYYXXXXXXXXXXXWWWU......................." +
			".............UYYYYYYYYYYYYXXXXXXXXXXXWWWWU......................" +
			".............UYYYYYYYYYYYYXXXXXXXXXXXWWWWWU....................." +
			"............UYYYYYYYYYYYYXXXXXXXXXXXXWWWWWWU...................." +
			"............UYUUUUYYYYYYYXXXUUUUXXXXWWWWWWWU...................." +
			"...........UYYUooUYYYYYYXXXXUooUXXXXWWWWWWWWU..................." +
			"...........UYYUooUYYYYYXXXXXUooUXXXXWWWWWWWWU..................." +
			"..........UYYYUUUUYYYYXXXXXXUUUUXXXWWWWWWWWWWU.................." +
			"..........UYYYUUUUYYYXXXXXXXUUUUXXXWWWWWWWWWWU.................." +
			"....KKKKKKKYllllllYYXXXXXXXXXXXXXXWWWWWWWWWWWWU................." +
			"...KOOOOONNKoooonnlllXXXXXXXXXXXXWWWWWWWWWWWWWU................." +
			"..KKOOOONNNKooonnnnnnllXXXXXXXXXXWWWWWWWWWWWWWU................." +
			"..KOOOONNNMMKonnnnnnnnmllXXXXXNNNWWWWWWWWWWWWWWU................" +
			".KKONNNNNMMMKnnnnnnnnnmmlXXXXXMNMWWWWWWWWWWWWWWU................" +
			".KKNNNNNMMMMKnnnnnnnnmmmmmXXXXWWWWWWWWWWWWWWWWWU................" +
			"..KKNMMMMMMKnnnnnnnnmmmmmUUUUUUUUUWWWWWWWWWWWWWU................" +
			"..KKMMMMMLLKnnnnnnmmmmmmmUXXWWWWWWWWWWWWWWWWWWWWU..............." +
			"...KKKKKKKKnnnnnmmmmmmmmmmmWWWWWWWWWWWWWWWWWWWWWU..............." +
			".......knnnnmmmmmmmmmmmmllWWWWWWWWWWWWWWWUUUUWWWU..............." +
			".......kmmkkkmmmmkkkkmmllUUUUUUUUWWWWWUUUYXXXUUUU..............." +
			".......UmmmmkkkkkkmmmlllWWWWWWWWWUWWWWYYYYXXXXWWU..............." +
			".......UXllmmmmmmmmlllWWWWWWWWWWWWWWUYYYYXXXXXWWWU.............." +
			".......UXXUUUUllllllWllllllllllWWWWWUYYXXXXXXWWWWU.............." +
			".......UUUYXXXUUUlllloonnnnnnnnlllWWUXXXXXXXWWWWWU.............." +
			"......UYYYYXXXXWWWoooonnnnnnnnnnnnmUXXXXXXXWWWWWWWU............." +
			".....UYYYYXXXXXWWWUooonnnnnnnnnnnnmUXXXXXWWWWWWWWWU............." +
			".....UYYXXXXXXWWWWUonnnnnnnnnnnnnnmkkkkkkkkkkkkkkkkk....FF......" +
			".....UXXXXXXXWWWWWUnnnnnnnnnnnnnnmmkooonkooonkkoonnk..FFJIFF...." +
			"....UXXXXXXXWWWWWWWUnnnnnnnnnnnnmmmkooonkooonkkoonnk.FJJJIIHF..." +
			"....UXXXXXWWWWWWWWWUnnnnnnnnnnnmmmmkoonnkkonnkkoonnk.FJJIIIHF..." +
			"...kkkkkkkkkkkkkkkkknnnnnnnnnnmmmmmkoonnkkonnkkonnnk.FJIIIIHF..." +
			"...kooonkkooonkooonknnnnnnnnnmmmmmmmknnnkknnnkknnnnk.FIIIIHHF..." +
			"...kooonkkooonkooonknnnnnnnmmmmmmmmmknnnkknnnkVknnnk..FFIIFF...." +
			"...kooonkkoonkkoonnknnnnnmmmmmmmmmmmknnnkknnnkIknnnk....FF......" +
			"...koonnkkoonkkoonnknnmmmmmmmmmmmmmmmknklVnnnkIknmkHF..........." +
			"...konnnkkonnkkonnkmmmmmmmmFFFFmmmmmmknklVIkkIIImmkHHFF........." +
			"...knnnkJknnnkknnnkmmmmmFFFJJIIFFmmmllkklIIkkIIIImHHHHHFF...FF.." +
			"...knnnkJknnnkknnnkmmmGHHIIIIIIIIFFllllFFIIIkIIIIHHHHHHHHF..FF.." +
			"....knnkJknnnJJknkFFFFHHHHIIIIIIIIIFFFFIIIIIIIHHHGGHHHHHHHF.FF.." +
			"...FknnIIIkkHHHknkIIIIHHHHIIIIIIIIIIIIIIIIIHHHHHGGGGHHHHHHHFFF.." +
			"...FInIIIIkkHHHkkIIIIIIHHIIIIIIIHHIIIIIHHHHHHHHHGGGGHVVVVHHGF..." +
			"..FIIIVVVVkIHHHHIIIIIIIIIIIIIIIHHGGHHHHHHHHHHHHHHGGHVWWWWVGGF..." +
			"..FIIIVXXVIIIHHIIIIIIIIIIHHHHHHGGGGHHHHHHHHHHHHHHHHHVWVVVVGGGF.." +
			"..FHHHVWWVHHHHHHHHHHHHHHHHHHHHHHGGHHHHHHHHHHHHHHHGGGGVVVVGGGGF.." +
			"..FFFHVVVVHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHGGGGGGGGGGGGGGGGGFF.." +
			".....FFFFFFHHHHHHHHHHHHHHHHHHHHHHHHHGGGGGGGGGGGGGGGGGFFFFFFF...." +
			"...........FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF..........." +
			"................................................................",
	}
}
