package game

func sunafukuroDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			"................................................................" +
			"................................................................" +
			"......FFF.................................FFF..................." +
			"......FIIF.............FFFF..............FIIF..................." +
			".......FIIFF......FFFFFHHHHFFFFF.......FFIIF...................." +
			".......FIIIIFF.FFFJJJIIHHHHHHIIIFFF..FFJJIHF...................." +
			".......FIIIIIIFJJJJJIIIHHHHHHHIIIHHFFJJIIIHF...................." +
			".......FIIIIIJJJJJJJIIIHHHHHHHIIIHHHHHIIIHHF...................." +
			".......FIIIIJJJJJJJJJIHHHHHHHIIIHHHHHHHIHHHF...................." +
			".......FIIIJJJllllllJIHHHHHHIIllllllHHHHHHHF...................." +
			"........FJJJlloooooollIIIIIIllnnnnnlllHHHHF............FFFFFF..." +
			"........FJJooooooooooooIIIInnnnnnnnnmmmHHHF..........FFJIIIIHF.." +
			".......FJJooooooooooooonIInnnnnnnnnnmmmmHHF.........FJJJIIIIHF.." +
			".......FJooooooooooooonnllnnnnnnnnnnmmmmmHF........FJJJIIIIHHF.." +
			".......FloooooffffffonnnnnnnnnffffffmmmmmlF.......FJJJIIIIHHGF.." +
			"......FIloooofjjjjiifnnnnnnnnfjjjjiifmmmmlGF.....FJJJIIIggHHGF.." +
			"......FIlnooofjjFFiifnnnnnnnnfjjFFiifmmmmlHF....FJJJIIgghgHHGF.." +
			"......FlnnnnfjjFooFiifnnnnnnfjjFooFiifmmmmlF...FJJJIIiihhgHGF..." +
			"......FlnnnnfjiFooFihfnnnnnnfjiFooFihfmmmmlF.FFJJJIIiiiihgHGF..." +
			"......FlnnnnfiiFFFFihfnnnnnnfiiFFFFihfmmmmlGFJJJIIggiiihhgHGF..." +
			"......FlnnnnfiiFFFFhhfnnnnnnfiiFFFFhhfmmmmlGIJJIIjjiiijhhgHGF..." +
			".......FlnnnnfiiFFhhfnnnnnnmmfiiFFhhfmmmmlGIIJIIjjjiiiihhgHHF..." +
			".......FlnnnnfhhhhhhffffffffmfhhhhhhfmmmmlGIIHggjjiiiggghgHHF..." +
			".......FlnnnnnffffffnnfjjifmmmffffffmmmmmlGHIgjjjiiiggghgHHHHF.." +
			"........FnnnnnnnnnnmmmfjiifmmmmmmmmmmmmmmHHHIgjjiijggihhgHHHHF.." +
			".........FmmmmmmmmmmmmmfifmmmmmmmmmmmmmmHHHHgiiiiggiiihhgHHHGF.." +
			"..........FmmmmmmmmmmmmfifmmmmmmmmmmmmmGHHHIgiiggiiijhhhgHHHGF.." +
			"...........FllmmmmmmmmmmfmmmmmmmmmmmllGGHHIIgiggiiiihhhgHHHGF..." +
			"..........FGHGllllllHmmmfmmmmGllllllGGGGGIIIgggiiiiiggggHHGGF..." +
			"........FFGJGGGHHHHHHHmmmmmmGGGGGGGGGGGGHHIIggiiiiggghhgHHGF...." +
			".......FJJGJJIIGGGHHGGGmmmmGGGGGGGGGGGGHHHGIgiiiigghhhgHHGF....." +
			"......FJJJGJJJIIIIGGGGGGllGGGGGGGGGGGGHHHHGIgiiggjhhhhgHHGF....." +
			"......FJJJGJJJJJIlllnnnGGGGmmmlllGGGHHHHHHHGghgghhhhhhHHHGF....." +
			".....FJJJGGJJJJlloonnnnnmmmmmmmmmmHHHHHHHHHGghghhhhhgHHHHGF....." +
			"....FJJJJGIIJJoooooooooommmmnnnnnmllHHHHHHHGghhhhhhhgHHHHGF....." +
			"....FJJJJGIIInooooooooonnnnnnnnnnmmlHHHHHHHGGghhhhggHHHHHGF....." +
			"...FJJJJIGIIlloooooooonnnnnnnnnnnmmmlHHHHHHHGghhhhHHHHHHGGF....." +
			"...FJJJIIGIIloooooooonnnnnnnnnnnnmmmlHHHHHHHGHgggHHHHHGGGFF....." +
			"...FJJIIIGIIlooooooonnnnnnnnnnnnnmmmlHHHHHHGGHHHHHHHHGGFF......." +
			"..FJJIIIIGIIlnoooonnnnnnnnnnnnnnmmmmlHHHHHHGGHHHHHHHGGF........." +
			"..FIJIIIIGIIlnnnHoHnnnnHnHnnnnHnHmmmmlHHHHGGGHHHHHHHGF.........." +
			"..FIIIIIIGIIlnnnnHnnnnnnHnnnnnnHmmmmmlHHHHGGGHHHHHHGF..........." +
			"..FIIIIIIGIIlnnnnnnnnnnnnnnnnnmmmmmmmlHHHGGGGHHHHHHGF..........." +
			"..FIIIIIHGHIlnnnnnnnnnnnnnnnnmmmmmmmlHHHGGGGGHHHHHHGF..ffff....." +
			"..FIIIIIHGHHlnnnnnnHnHnnnnHnHmmmmHmHlHHHGGGGGHHHHHGGF..fijf....." +
			"..FIIIIHHGHHlnnnnnnnHnnnnnnHmmmmmmHmlHHGGGGGGFGGGGGFF..ffff....." +
			"..FIIIIHHGGHlnnnnnnnnnnnnmmmmmmmmmmmlHGGGGGGF.FFFFF............." +
			"..FIIHHHHHGHHlnnnnnnnnnmmmmmmmmmmmmmlGGGGGGF...................." +
			"..FHHHHHHHGHHlnnHnHnnmmHmHmmmmHmHmmlGGGGGGGGF..................." +
			"...FHHHHHGGGHlmmmHmmmmmmHmmmmmmHmmmlGGGGGGGGHF......fff........." +
			"...FHHGGGGFFHHmmmmmmmmmmmmmmmmmmmmmGGGGGGGGGHHF.....fif..ffff..." +
			"....FFFFFF..FHHmmmmmmmmmmmmmmmmmllGGGGGGGGGHHHHF....fjf..fiif..." +
			".............FHHmmmmHmHmmmmHmHmlllHGHGGGGGGHHHHGF...fff..fiif..." +
			".............FHHHllmmHmmmmmmHllllGGHGGGGGGHHHHHGF........ffff..." +
			"..............FFHHHllmmmmmmllllGGGGGGGGGGHHHHHHGF..............." +
			"................FGGGGllllllllGGGGGGGGGGGHHHHHHHGGF.............." +
			".................fGGGGGGGGGGGGGGGGGGgggGGGGGGHHHGF.....ff......." +
			"...............ffhhhhGGGGGGFFGGGGhhhiiiggGGGGGGGGF....fjjf......" +
			"...............fiihhhhhgggf..fhhhhhhhhhhgFFFGGGGGF....fjif......" +
			"...............ffhhhffhhgff..ffhhhffhhhff...FFFFFF....fiif......" +
			".................fff..fff......fff..fff................ff......." +
			"................................................................",
	}
}
