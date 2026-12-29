package game

func kodamamoriDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			".............PPPP..............................PPPP............." +
			"............PTTSSPP..........................PPTTRRP............" +
			"......PP....PTTSSSSPP......................PPTTTSRRP....PP......" +
			".....PQSP...PSSSSSSRRP....................PTTTTSSRRP...PQQP....." +
			".....PQSRP..PSSLLLSRRRP..................PTTTTLLLRQP..PRQQP....." +
			"....PSSQRRP.PSSLNNNRRRRP................PTTTTMMMLRQP.PRRQRRP...." +
			"....PSTQRRRPQSSLNNOORRRRP..............PTTTTMMMMLRQQPSQRQRRP...." +
			"....PSTTQRRQQSSLNOOOORRRP..............PTTTMMMMMLRQQQQRQRRRP...." +
			"...PSTTSQRRQQSSLNOOOONRRRP............PTTTMMMMMMLRQQQRRQQRRRP..." +
			"...PSTSSSRRRQRRLNNNNNNLRRRP..........PTTTLMMMMMMLRQQQQQQQQRRP..." +
			"..PSSTSSSRQQQRRSLNNNNNLRRRP..........PSTTLMMMMMLRQQQRQQQQQRRRP.." +
			"..PSSSSSRRQRRQSSLNNNNNNLRRP..........PSSLMMMMMMLRQQQRQQQQQQRRP.." +
			"..PSSSSSRRRQRQSSLNNNNNNLRRRP........PSSSLMMMMMLLRQQRQQQQQQQRRP.." +
			"..PSSRRRRRRQRQSSLNNNNNNNLRRP..PPP...PSSLMMMMLLLLRQQRQQQQQQQRRP.." +
			"..PSSRRRRRRRQQRRLMMMMMMMLQQQPPSSSPPPQQSLMMLLLLLLRQQQQQQQQQQRRP.." +
			"..PSSRRRRRRRRQRRRLMMMMQQQTTTTTSSSSSSSSQQQLLLLLLRQQQRQQQQQQQRRP.." +
			"..PSSRRRRRRRRQQRRLMMMTTTTTTTTTSSSSSSSSSRRRLLLLLRQQQRQQQQQQQRRP.." +
			"..PSSRRRRRRRRRQRRRMQQTTTTTTTTSSSSSSSSSRRRRQQLLRRQQRQQQQQQQQRRP.." +
			"..PSSRRRRRRRRRQRRRTTTTTTTTTTTSSSSSSSSSRRRRRRRRRQQQRQQQQQQQQRRP.." +
			"..PSSRRRRRRRRRRQRQTTTTTTTTTTSSSSSSSSSSRRRRRRRQRQQRQQQQQQQQQRRP.." +
			"..PSSRRRRRRRRRRQRQTTTTTTTTSSSSSSSSSSSRRRRRRRRQQQQRQQQQQQQQQRQP.." +
			"..PSSRRRRRRPPRRQQTTTTTTTTSSSSSSSSSSSRRRRRRRRRRQQQQQPPQQQQQQRQP.." +
			"..PSSRRRRPPPPPPQSTTTTllllSSSSSSSSSSSllllRRRRRRRQQPPPQPPQQQQRQP.." +
			"..PSSRRRRPRRRRPQSSSSooooooSSSSSSSSllnnnnllRRRRRQPPQQQQPQQQQRQP.." +
			"..PSSRRRPPRRRRQQSSlloooooooSSSSSSnnnnnnnnmmRRRRQPQQQQQPPQQQQQP.." +
			"..PSSRRRPRRRRQQQSlooooooooollSSSnnnnnnnnnmmmRRRQQQQQQQQPQQQQQP.." +
			"..PSSRRPRRRRQQQSSlooPPPooooonlllnnnnPPPnmmmmmRRQQQQQQQQQPQQQQP.." +
			"..PSSRRPRRRQQQQSlooPooPPoonnnnnnnnnPooPPmmmmmlQQQPQQQQQQPQQQQP.." +
			"..PSSRRPRRQQQPPQlnoPooPPnnnnnnnnnnnPooPPmmmmmlQQQQPQQQQQPQQQQP.." +
			"..PSSRPRRQQQQPQQlnnPPPPPnnnnnnnnnnnPPPPPmmmmmlQQQQPQQQQQQPQQQP.." +
			"..PRSPQQQQQQPQQQlnnPQQQPnnnnKKKnnnnPQQQPmmmmmlQQQQQPQQQQQQPQQP.." +
			"..PRRPQQQQQQPQQQlnnnPPPnnnnnnKnnnnnmPPPmmmmmlQQQQQQPQQQQQQPQQP.." +
			"..PRRPQQQQQQPQQQQlnnnnnnnnnnnnnnnmmmmmmmmmmmlQQQQQQPQQQQQQPQQP.." +
			"..PRPQQQQQQQPQQQQlNNNnnnnnnnnnmmmmmmmmmNNNmmQQQQQQQPQQQQQQQPQP.." +
			"..PRPQQRQQQPQQQQQQMNMnnnnnKKKKKKKmmmmmmMNMlQQQQQQQQQPQQQQQQPQP.." +
			"..PRPQRRRQQPQQQQQQQlmmmmmmKoMMMoKmmmmmmmmmlQQQQQQQQQPQQQQQQPQP.." +
			"..PPPRRRRQQPQQQQQQQllmmmmmmKLLLKmmmmmmmmllQQPQQQQQQQPQQQQQQPPP.." +
			"..PPRRPRRQQPQQRRQQQPQmmmmmmmKKKmmmmmmmllQQQQPQQQRRQQPQQQQPQQPP.." +
			"..PPRP.PRRQPQRRRRQPPQQlllmmmmmmmmmmlllQQQ2QQQPQRRRRQPQQQP.PQPP.." +
			"..PPP...PRPQQRRRQQPQQQ244llllllllllQQQ3322QQQPQRRRRQQPQP...PQP.." +
			"..PP....PRPQRRPPQQPQQS24444433QQQ333333222RQQPRRPPQQQPQP....PP.." +
			"........PRPRRP..PQPQQSS4443333333333333332RQQPRP..PQQPQP........" +
			".........PPRP...PQPQQSSS444444433344433332RQQPRP...PQPP........." +
			".........PPP.....PPQQSSSS2444444444443332RRQQPP.....PPP........." +
			".........PP......PPQQSSSS24444224444R3332RQQQPP......PP........." +
			"..................PQQSSSS24444RR232RRR22RQQQQP.................." +
			"..................PPQRRSRR242RRR232RRRRRRQQQQP.................." +
			"....................PRRRRR222RRRR22RRRRRQQQPP..................." +
			".....................PRRRR22RRRRR22RRRRQQQP....................." +
			".....................PRRRRRRRRRRR2RRRRQQQQP....................." +
			"......................PRRRRRRRRRRRRRRQQQQP......................" +
			"......................PRRRRRRRRRRRRRQQQQQP......................" +
			".......................PRRRRRRRRRRQQQQQQP......................." +
			"........................PRRRRRRRRQQQQQQP........................" +
			".........................PRRRRQQQQQQQQP........................." +
			"........................PQQQPQQQQQQPQQQP........................" +
			"........................PQQP.PPPPPP.PQQP........................" +
			".......................fffP..........Pfff......................." +
			".....................ffiiiff........ffhhhff....................." +
			".....................ffhhhff........ffgggff....................." +
			".......................fff............fff......................." +
			"................................................................",
	}
}
