package game

func titleDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'k': colorOutline,
			'b': colorBody,
			'e': colorEye,
		},
		dots: "" +
			"..k..........k.." +
			".kbk........kbk." +
			".kbbk......kbbk." +
			".kbbbkkkkkkbbbk." +
			"..kbbbbbbbbbbk.." +
			".kbbbbbbbbbbbbk." +
			".kbbeebbbbeebbk." +
			"kbbbekbbbbkebbbk" +
			"kbbbekbbbbkebbbk" +
			"kbbbbbbbbbbbbbbk" +
			"kbbbbkbbbbkbbbbk" +
			".kbbbbkkkkbbbbk." +
			".kbbbbbbbbbbbbk." +
			"..kbbbbbbbbbbk.." +
			".kbbbkkkkkkbbbk." +
			".kkkk......kkkk.",
	}
}
