package game

func kirayadoriDrawing() drawing {
	return drawing{
		width: 48, height: 48,
		colors: &symbolColors{
			'w': colorWater,
			'W': colorWave,
			'f': colorPetal,
			's': colorSkin,
			'k': colorOutline,
			'e': colorEye,
			'o': colorOrange,
			'O': colorRust,
			'a': colorCaveFloor,
			'n': colorRock,
			'N': colorDeepRock,
			'x': colorCrystal,
		},
		dots: "" +
			"................................................" +
			"................................................" +
			"..........................kk...................." +
			"....................x....kxxk..................." +
			"........................kxxxxk.................." +
			"........................kxxxxek........k........" +
			".......................kwxxxxek.......kxk......." +
			"......................kwwxxxxeek.....kxxxk......" +
			"..........e...........kwwxxxxeeWk...kwxxxk......" +
			".........eee.........kwwwxxxxeeWWk.kwwxxxk......" +
			"..........e....k.....kwwwxxxxeeWWkkwwxxxxek....." +
			"..............kxkk...kwwwxxxxxeWWkwwwxxxxek....." +
			"..............kxxek..kwwwxxxxxeWWkwwwxxxeWWk...." +
			"..............kxxxekkkwwwwxxxxeWWkwwwxxxeWWk...." +
			"..............kwxxeWWkwwwwxxxxeWWkwwxxxxeWWk...." +
			"..............kwxxxeWkwwwwxxxxeWWkwwxxxxeWk....." +
			"..............kwwxxeWkwwwwxxxxeWWkwwxxxeWWk..k.." +
			"..............kwwxxxekwwwwxxxxeWWkwwxxxeWWkkkxk." +
			"..........kkkkkwwwkkkkwwwwxxxxeWWkwwxxxeWWkwxxk." +
			".........keeeekkwkeeeekwwwxxxxeWWkwxxxxeWkwxxxk." +
			".........kkkeekkwkkkeekwwwxxxxeWWkwxxxxeWkxxxek." +
			"........kekkeeekkekkeeekwwxxxxeWWkwxxxeWWkxxxeWk" +
			".........kkkeek.kkkkeekwwwxxxxeWWkwxxxeWWkxxeWWk" +
			".........keeeek..keeeekwwwxxxxeWWkxxxxeWWkxxeWk." +
			"..........kkkk...kkkkkwwwwkkkkkkkkkkkkeWkxxeWk.." +
			"..........kook....kookwwkkaaaaaannnnnnkkkxeWWk.." +
			"....k...k..kookkkkkkookkaaaaaannnnnnkkxkkkekkkk." +
			"...kk...kk.kookssookookaaaaannknnnnkwxxxknkwwxxk" +
			"..kssk..kokkookooookookkaaannnknnnkwwxxeknnkxxxk" +
			".ksssk.koookookooookookoknnnnnnknnkwwxxWknnnkxek" +
			".kssookkoookkkooooookkoooknnnnnnkkwwxxeWknnnkeWk" +
			".ksoookkoookoooooooooooooknnnnnnkkwwxxeWknnnNkk." +
			".koooooooookoooooooooooooknnnnnnnkwxxxWknnNNNk.." +
			".kooooooooOkooooooooooooOknnnnnnkwwxxeWknNNNNk.." +
			".koooooooOOkooooooooffoOOknnnnnnkwwxxWkNNNNNNk.." +
			".kooooooOOOkkokookoooOOOOknnnnnnnkxxeWkNNNNNk..." +
			".koooooOOOOkOkokkoooOOOOOknkknnnnkkkeWkNNNNNk..." +
			"..koooOOOOkOOkoooookkOOOOkkooknnkookkkNNNNNk...." +
			"...kkOOOkkOOkoooookOOkOOkkoooknkoookNNNNNNk....." +
			".....kkkkkkkkkkkkkOOOOkkkooookkooookNNNNkk......" +
			"...........kooookOOOOOk.koookNkoookNNNkk........" +
			"..........kooooookOOOk.koookkkoookkkkk.........." +
			".........kooooooookOkk.koook.koook.............." +
			".........kooooooookkOk.kOOOk.kOOOk.............." +
			"..........kooooookOOOk.kOOOk.kOOOk.............." +
			"...........kooookkOOk..kOOk..kOOk..............." +
			"............kkkk..kk....kk....kk................" +
			"................................................",
	}
}
