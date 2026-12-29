package game

// 境目の絵は、模様の上に重ねる。透過色の画素には、下の模様が見える。
//
// Sides は、2x2 マスの広さを草が囲む絵。四隅が外へ出た角、その間が縁になる。
// Corner は、斜めのマスだけが草のときの、内へ入った角。4つの角を1枚にまとめてある。

func pathSides() drawing {
	return drawing{
		width: 32, height: 32,
		colors: terrainColors(),
		dots: "" +
			"gggggggggggggggggggggggggggggggg" +
			"gggggggggDDgggggggDDgggggDgggggg" +
			"gggggggDDPPDggDDDDPPDDgDDPPggggg" +
			"gggggDgPPQQPDDPPPPQQPPDPPQQDgggg" +
			"gggDPPPQQ..QPPQQQQ..QQPQQ.QPgggg" +
			"ggQ.Q.Q.....QQ........Q....QDggg" +
			"gDQ........................Qgggg" +
			"ggDQ........................QDgg" +
			"ggDQ........................QDgg" +
			"ggDQ.........................QDg" +
			"gggDQ........................QDg" +
			"ggDQ........................QDgg" +
			"ggDQ.......................QDggg" +
			"gDQ........................QDggg" +
			"gDQ.........................QDgg" +
			"gDQ.........................QDgg" +
			"gDQ.........................QDgg" +
			"ggDQ........................QDgg" +
			"ggDQ.........................QDg" +
			"gggDQ........................QDg" +
			"ggDQ........................QDgg" +
			"gDQ.........................QDgg" +
			"gDQ........................QDggg" +
			"ggDQ........................QDgg" +
			"ggDQ........................QDgg" +
			"ggDD.........................QDg" +
			"ggggD.......................QQDg" +
			"ggggQ.....Q........Q......hQDggg" +
			"gggghQ.QQQhQQ....QQhQ..QQhgggggg" +
			"gggggQQhhhghhQQQQhhghQQhhggggggg" +
			"ggggghhgggggghhhhgggghhggggggggg" +
			"gggggggggggggggggggggggggggggggg",
	}
}

func pathCorner() drawing {
	return drawing{
		width: 16, height: 16,
		colors: terrainColors(),
		dots: "" +
			"gDQ.........QDgg" +
			"ggPQ........QDgg" +
			"DDPQ.........QPD" +
			"PPQQQ........QPP" +
			"QQ..........QPQQ" +
			".............Q.." +
			"................" +
			"................" +
			"................" +
			"................" +
			"................" +
			"................" +
			".QQQ........Q..." +
			"QQQ........QQQQQ" +
			"hDQ.........QQhh" +
			"gDQ.........QDgg",
	}
}

func waterSides() drawing {
	return drawing{
		width: 32, height: 32,
		colors: terrainColors(),
		dots: "" +
			"gggggggggggggggggggggggggggggggg" +
			"ggggggKKggggKKKKKKgggKKKgggggggg" +
			"gggggKKPKKKKPPPPPPKKKPPPKggggggg" +
			"gggggPPQPPPPQQQQQQPPPQQQPKKggggg" +
			"ggggKQQWQQQQWWWWWWQQQWWWQPPKKggg" +
			"ggKQQW..WWWW......WWW...WWQQQKgg" +
			"gKKQv.....................WvvQKg" +
			"gKQv........................vQKg" +
			"ggKQv......................vQKgg" +
			"ggKQv......................vQKgg" +
			"ggKQv......................vQKgg" +
			"ggKQv......................vQKgg" +
			"gKQv........................vQKg" +
			"gKQv........................vQKg" +
			"gKQv........................vQKg" +
			"gKQv........................vQKg" +
			"gKQv........................vQKg" +
			"gKQv........................vQKg" +
			"ggKQv......................vQKgg" +
			"ggKQv......................vQKgg" +
			"ggKQv......................vQKgg" +
			"gKQv........................vQKg" +
			"gKQv........................vQKg" +
			"gKQv........................vQKg" +
			"ggKQv......................vQKgg" +
			"gggKQ.....................vQQKgg" +
			"gggKQv...................uuQKggg" +
			"ggggDuu.uuuu......uuu...uQQDKggg" +
			"ggggDQuuQQQQuuuuuuQQQuuuQQDDDggg" +
			"gggggDQQDDDDQQQQQQDDDQQQDDgggggg" +
			"ggggggDDggggDDDDDDgggDDDgggggggg" +
			"gggggggggggggggggggggggggggggggg",
	}
}

func waterCorner() drawing {
	return drawing{
		width: 16, height: 16,
		colors: terrainColors(),
		dots: "" +
			"gKQv........vQKg" +
			"KPQv........vQPK" +
			"PPPQv......vQPPP" +
			"QQPQ........WQQQ" +
			"WWQWW......W.WWW" +
			"................" +
			"................" +
			"................" +
			"................" +
			"................" +
			"................" +
			"..u............." +
			"uuu...........uu" +
			"QQQv.........uQQ" +
			"DQQv........vQQD" +
			"gKQv........vQKg",
	}
}

func tallGrassSides() drawing {
	return drawing{
		width: 32, height: 32,
		colors: terrainColors(),
		dots: "" +
			"gggggggggggggggggggggggggggggggg" +
			"gggggggggghggggggghggggggggggggg" +
			"ggggggggghDggghgggDgghgggghggggg" +
			"gggggggggD.hghDggh.hgDghghhggggg" +
			"ggggghghh..DhD.hhD.Dh.hDgDKggggg" +
			"ggDhh.D.D...D..DD...D.D.D..Dgggg" +
			"ggDDh.D....................Kgggg" +
			"ggggD......................Dgggg" +
			"ggDKK.......................DDgg" +
			"gDK..........................KDg" +
			"ggDK........................KDgg" +
			"gggDK......................KDggg" +
			"gggDK......................KDggg" +
			"ggDK........................KDgg" +
			"gDK..........................KDg" +
			"ggDK........................KDgg" +
			"ggDK........................KDgg" +
			"gDK..........................KDg" +
			"ggDK........................KDgg" +
			"gggDK......................KDggg" +
			"gggDK......................KDggg" +
			"gDK..........................KDg" +
			"ggDK........................KDgg" +
			"gggDK......................KDggg" +
			"ggDK........................KDgg" +
			"ggKK.........................Dgg" +
			"gggDK......................KDggg" +
			"gggggK....................Kggggg" +
			"ggggDD.K................K.DDgggg" +
			"ggggDDKKK.KK.KKKKK.KKK.KKKDDDggg" +
			"gggggDKDDKDDKDDDDDKDDDKDDKDgDggg" +
			"ggggggDggDggDgggggDgggDggDgggggg",
	}
}

func tallGrassCorner() drawing {
	return drawing{
		width: 16, height: 16,
		colors: terrainColors(),
		dots: "" +
			"ggDK........KDgg" +
			"gD...........KDg" +
			"gh.K........KDhg" +
			"gh.DK.......DhDg" +
			"hD..........DD.h" +
			"D..............D" +
			"................" +
			"................" +
			"................" +
			"................" +
			"................" +
			"................" +
			"................" +
			"KK............KK" +
			"KD...........KDK" +
			"ggDK........KDgg",
	}
}
