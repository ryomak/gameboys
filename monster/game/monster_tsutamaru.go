package game

func tsutamaruDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			"...................................KKKKKK......................." +
			"..................................KNNNNNMK......................" +
			"..................................KNNNNMMK......................" +
			"...............................KKKLNNMMMMLKKK..................." +
			".............................KKNNNLLMMMMLLNNNKK................." +
			".............................KNNNNNMLMMLLLNNNMK................." +
			"............................KNNNNMMMggggLNNNMMMK................" +
			"............................KNNMMMMgiiihgNMMMMLK................" +
			"............................KMMMMMMgihhhgMMMMLLK................" +
			".............................KMMMMLghhhggMMMLLK................." +
			"..............................KLLLLghhgggLLLLK.................." +
			"...............................KLLNNggggNNLLK..................." +
			"..............................KNNNNMMMLNNMMMMK.................." +
			"..............................KNNMMMMLLNMMMMLK.................." +
			"...............................KMMMMLLLMMMMLLK.................." +
			"...............................KMMLLLLLMMLLLK..................." +
			"..............................FJLLLLLDLLLLLLHFF................." +
			"............................FFJJJJJBDBBFIIIIHHHFF..............." +
			"...........................FJJJJJJBDDBFFIIIIIHHHHF.............." +
			"..........................FGGJJJJBDDBBFIIIIIIHHHGHF............." +
			"..........................FJGJJJBDDBBFFIIIIIIHHAAAAF............" +
			".........................FJJGJJBDDBBFFIIIIIIHAAEBDAFF..........." +
			"........................FJJJGGBDDBBFFIIIIIIIAEDDBCAFHF.........." +
			".....................A.FJJJJJBDDBBFFIIIIIIIHADDBCAFFHF.........." +
			".....................AAAJJJJBDDBBFFGGGGGGGGADDBCBAFHHHF........." +
			".....................ABDAAJBDDBBFFGGGGGGGGGADBCCBAFHHHHF........" +
			".........AAAAAAAA....ADBDDABDBBFFJJJJJJJJIIACCBBAFFHHHGF........" +
			".......AAEDDDDDDCAA..ADBDCAFDBFFIIIIIIIIHHHAAAAAFFHHHHGGF......." +
			".....AAEEEDDDDDDCCCAAADDBCCABBFIIIIIIIIHHHHHFFFFFHHHHHGGF......." +
			"....AEEEDDDDDDDDCCCCAACCBCCAFFFIIIIIIIHHHBBBBDDBBBHHHHHGGF......" +
			"....AEEDDDDDDDDCCCCCCAACCBBAFFIIIIIIIHHHBDDDDDDDDDBHAAHGGF......" +
			"...ADDDDDDDDDDCCCCCCCCAAABAFFFIIIIIHHHHBDDDBBBBBDAAADDAAGF......" +
			"...AAADDDDDDDAAACCCCCCAIFAAFFIIIIIHHHHBDDBBFFFFFBADBDDDDAGF....." +
			"..AAAADDDDDDAAAAACCCCCBABDFFFIIIIHHHHBDDBBFFHHHHFBADBBDCAFF....." +
			"..AoAADDDDCCAooAACCCCCBABDDBFIIHHHHHBDAABFFHHHHHHBACDCBBCAF....." +
			"..AoAADDDCCCAooAACCCCBBAGBDDBHHHHHHBDDADAAHHHHHHHFBACCCCBAFF...." +
			".ADAAADCCCCCAAAAACCCBBBAJBDDDBHHHBBDDADBDDAHHHHHHFBDAAAAAAAF...." +
			".ADACACCCCCCAACAACCCBBBAIIBDDDBBBDDDBADDBDCAHHHHFFIBDFFFFFFF...." +
			".ACCAACCCCCCCAAACCCBBBBAIHGBDDDDDDBBBADDBDCAFHHFFIIBDDBFGGGF...." +
			"..ACCCCCCCCCCCCCMMMBBBBAHHHGBBDDBBBFFFADDBCAFHFFIIHGBDDBGGGF...." +
			"..AnnCCCCCCCCCCMMMMMBBAHHHHGGAAAAFFFHHACCBCAFFFIIGGGBDDBFGGF...." +
			"..AnnAnCCACCCCCBMMMmBBAHHHHHAEDDDAHHHHHAACBAFFHHGGGGGBDBFGGGF..." +
			"...AnnAAAnnnmmmmmmmBBAHHHHHHADBBDDAHHHHHFAAAFGHGGGGGGBDDBGGGF..." +
			"....ABnnnnnmmmmmmmmBBAHHHHHHADDDBBBAFFFFFFFAFHGGGGGGGGBBBFGGF..." +
			".....ABmmmmmmmmmmmBAAHHHHHHHHACCCCBAFFFFFFFFFGGGGGGGGGGBFFGGF..." +
			"......AABmmmmmmmmAAHHHHHHHHHGFAAAAAFFHHHHHHFHGGGGGGGGGGGFkkkF..." +
			"........AAAAAAAAABFkkkAAGGGGGFHFFFFFGGGGGGGFHGGGGGGGAAkkknmk...." +
			"................ABBkAADDAAkkkFHGGGGGGGGGGGGFFGGkkkAADDAAnmlk...." +
			".................ABAEDDDCCAnnkkkkkkkkkkkkkkkkkknnAEDDDCCAllk...." +
			"..................AADDDCCCAmnnnnnnnnnnnnnnnnnnnnnADDDCCCAlkA...." +
			"..................ADDDDCCCBAmmmmmmmmnnmmmmmmmmmmADDDDCCCBACCAA.." +
			"..................ADDDCCCBBAmmmmmmmmmmmmmmmmmmmlADDDCCCBBABBBA.." +
			"..................ADDCCCCBBAllllllllmmllllllllllADDCCCCBBAAAAA.." +
			"..................ADCCCCBBAkkkkkkkkllllllkkkkkkkADCCCCBBA......." +
			".................ADDCCCCBBABBBBBA..kkkkkk.ABBBBADDCCCCBBA......." +
			".................ACCCCCBBBABBBBBA.........ABBBBACCCCCBBBA......." +
			".................ACCCCCBBBABBBBBA.........ABBBBACCCCCBBBA......." +
			"..................ACCBBBBABBBBBBA.........ABBBBBACCBBBBA........" +
			"..................AnBBnBBkABBBBA...........ABBBBAnBBnBBk........" +
			"...................AABBAA..AAAA.............AAAA.AABBAA........." +
			".....................AA............................AA..........." +
			"................................................................",
	}
}
