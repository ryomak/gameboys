package game

func hidanekoDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'c': colorWall,
			'f': colorPetal,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'o': colorOrange,
			'O': colorRust,
			'v': colorFlame,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"................................................" +
			"................................................" +
			"......kk........................k.....k........." +
			"......kok......................kk.....kk........" +
			"......kookk...................kOk....kvvk......." +
			"......kooook................kkOOk....kvvk......." +
			"......koooook..............kooOOk....kvvvk......" +
			"......koffoookkkkkOOkkOkkkkooofOk...kvvvvvk....." +
			"......kofffkkkOOooOOooOOookkkffOk...kvvvvvk....." +
			"......koffkoooOOooOOooOooooookfOk..kvvvvvvvk...." +
			"......kokkooooooooOoooooooooookkk..kvvyvvvvk...." +
			"......kkooooooooooooooooooooooook.kvvvyyvvvk...." +
			"......kkooooooooooooooooooooooookkvvvyyyvvvvk..." +
			"......koooooooooooooooooooooooooOkvvvyyyyvvvk..." +
			".....kooooooooooooooooooooooooooOOkvyyyyyvvvk..." +
			".....koooooooooooooooooooooooooooOkvyyyyyvvvk..." +
			".....koooeekoooooooooooeekooooooOOkyyyyyyvvvk..." +
			".....koooekkoooooooooooekkooooooOOkvyyyyyvvk...." +
			"....kooookkkoooooooooookkkooooooOOOkvyyyvvvk...." +
			".....koookkkoooocooooookkkooooooOOkkkvvvvkk....." +
			".....koookkkcccccccccookkkoooooOOOk..kkkkOk....." +
			".....kooooocccckkkccccooooooooOOOOk..kooook....." +
			".....koooocccccckccccccoooooooOOOOk...koooOk...." +
			"......kffocccccccccccccooooffOOOOk....koooOk...." +
			".......kooccckcckcckcccooooOOOOOk......kooOOk..." +
			".......koocccckkckkccccoooOOOOOOk.......koOOk..." +
			"........kkOcccccccccccoOOOOOOOkk........koOOk..." +
			"..........kOcccccccccOOOOOOOOkookk......koOOk..." +
			"...........kkkOOcOOOOOOOOOkkkoooook.....kOOOk..." +
			"..............kkkkkkkkkkkkooooooooOk...koOOOk..." +
			".................koocccccccoooooooOk...koOOOk..." +
			"................koocccccccccoooooooOk..koOOk...." +
			"................koocccccccccooooooOOk..koOOk...." +
			"................kocccccccccccoooooOOk.koOOOk...." +
			"...............koocccccccccccoooooOOOkOOOOOk...." +
			"................kocccccccccccooooOOOkOOOOOOk...." +
			"................kocccccccccccooooOOOkOOOOkk....." +
			"................kocccccccccccoooOOOOkOOkk......." +
			".................kocccccccccoooOOOOkOkk........." +
			"...............kkkkkcccccckkkkkOOOOkk..........." +
			"..............kccccckcccckccccckOOk............." +
			".............kccccccckcckccccccckk.............." +
			".............kccccccckkOkccccccck..............." +
			"..............kccccck..kkkccccck................" +
			"...............kkkkk......kkkkk................." +
			"................................................",
	}
}
