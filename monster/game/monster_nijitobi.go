package game

func nijitobiDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			"................................................................" +
			"..................................aaa.....ff...................." +
			"...............AA................adda....fhf...................." +
			"...............ADAA.fff.........adddda.ffiiif..................." +
			"..........uu..ADDDDAgiif.......aedddddfiiiiif..................." +
			"..........uxuuBDDDDCgihhf......aedddddiiiiiif..................." +
			".........uxxxxBDDDCCghhhf.....aedddddgiiiiiiif.AAAAA............" +
			".........uxxxxxBDCCCghhhf.....aedddddgiiiiiiiBADDDDA............" +
			".........uxxxxwBCCCCghhhf.....addddddgiiiiiiiBDDDDDA............" +
			"......PPPSvxxwwwBCCCCghhf.....addddddgiiiiiiBDDDCDDA............" +
			"......PSSSvxwwwwBCCCCghhf.....adddddgiiiiiiiBDDDCDDA............" +
			"......PSSSSwwwwwwBCCCghhf.....adddddgiiiiiiBDDDDDDDA............" +
			"......PSSSRRvwwwwBCCCghhf.....adddddgiiiiiiBDDDDDDDDuuu........." +
			"......PSSRRRvwwwwwBBCCghf.....addddgiiiiiiBDDDDDDDDxxxxuuu......" +
			".......PRRRRRwwwwwBCCCggf.....addddgiiiiiiBDDDDDDDvxxxxxxu......" +
			"........PRRRRRwwwwBCCCghhf....addddgiiiiiBDDDDDDDDvxxxxxu......." +
			".........PRRRRRvwwwBCCghhf....addddgiiiiiBDDDDDDDxxxxwwwu......." +
			"..........PRRRRvwwwBBCgghf...adccdgiiiiiBDDDDDDDxxxxxxxwu......." +
			"...........PRRRRvvvvBBBggf...addddgiiiiiBDDDDDDxxxxxxxwwu......." +
			"............PRRRRvvvBBBggf...addddgiiiiBDDDDDDvxxxxxxxwwu......." +
			".............PRRRvvvvBBggf...addddgiiiiBDDDDDDvxxxxxxwwwSPP....." +
			"..............PRRQvvvBBggf...adddgiiiiBDDDDDDxxxwxxxwwwSSRRPP..." +
			"...............PQQQvvBBBgf...addcgiiiiBDDDDDxxxxwxxwwQQSSRRRP..." +
			"................PQQvvvBBgf...adccgiihBDDDDDxxxxxxxwwSSSSRRRRP..." +
			".................PQQvvBBgf...accgiihhBDDDDvxxxxxxxwSSSSRRRRP...." +
			"..................PQQvvBgf...accghhhBDDDDDvxxxxxxxSSSSSRRRRP...." +
			"..................pqqqqqqqpp.accgghhBDDCCxxxxxxxxSSSSSRRRRP....." +
			"...............ppptttttttttsacccghhBDDCCxxxxxxxQQSSSSRRRRRP....." +
			".............ppttttttttttttsbcbghhhBBCCxxxxxxxSSSSSRRRRRPP......" +
			"...........ppttttttttttttttsbcbghgBCCCvxxxxxxSSSSSSRRRPP........" +
			"..........ptttttttttttttttssbbbghgBCCCvxxxwwSSSSSSRRPP.........." +
			".........pttttttttttttttttssbbgggBCCCxxwxxQQSSSSSSPP............" +
			"........pttttttttttttttttsssbbgggBBBxxxwwSSSSSSSPP.............." +
			".......ptttttttttttttqtsssssbbggBCBvvwwwSSSSSSPP........aa......" +
			"......pttttttttttttttqssssssbbggBCBvvvvSSSSSPP.........addaa...." +
			".....pstttttttttttttsqqsssssbggBBCwvvQQSSSSP...........addda...." +
			".....psstttttttttsssssqsssssbggBBvvwSSSSQQrrp.........addddda..." +
			"....pssssspppsssssssssqsssqqqqBBvvvSQQQQrrrrrp.......adddddda..." +
			"....psssspooppssssssssqsssttssrwvvQQQQrrrrrrrrp......addddddf..." +
			"....psssspooppssssssssqqqttssrrqwQQQrqrrrrrrrrrp....acddddgggf.." +
			"....psssspppppssssssssqsqtsssrrqQQrrrqrrrrrrrrrrp..acddddiiiif.." +
			"....psssspqqqpssssssssqsqsssrrrqqrrrqqrrrrrrrrrrrp.adddggghhf..." +
			"....pssssspppsssssssssqsqssrrrrqqrrrrrrrrrqqrrrrrrpdddhihhhhf..." +
			".....psssssssssNNNsssqqrqrrrrrrqqrrrrrrrrrrqrrrrrqqqgggiiiif...." +
			".....knnspppsssMNMrrrqrrqrrrrrqqqrrrrrrrrrrqrrrrqqqqqiiiiiDA...." +
			".....ppppporrrrrrrrrrqrrrrrrqqqrrrrrrqqrrrqqrrrqqqqqqhBBBBDDA..." +
			"......kppooooorrrrrrrqrrrrqqqqrrrrrrrrqrrrrrrqqqqqqqqqDDDDDDA..." +
			"......knnooooonnnnrrrrrrrrrrrrrrrrrrrrqrrrrrqqqqqqqqqqCCCCBBBA.." +
			".......knnnnnnnnnnnnnnrrrrrrrrrrrrrrrqqrrrqqqqqqqqqqqDDDDCCCCA.." +
			"........knnnnnnnnnnnnnnnnnnrrrrrrrrrrrrrqqqqqqqqqqqqQQQQCCCCA..." +
			".........kknnnnnnnnnnnnnnnnnnmmmmmmmmmmmmmmqqqqqqppRRRSSQQQQA..." +
			"...........knnnnnnnnnnnnnbbmmmmmmmmmmmmmmmllqqqqp..PRRRSSRRRP..." +
			"............knnnnnnnmmmmbdddLLmmmmmmmmmmlllqqqpp....PSSQQRRRP..." +
			".............pkmmmmmmmmmbdddcLLLmmmmmlllllqppp.......PRRRQQP...." +
			"...............kkmmmmmmmmbddcbNMLmllllllppp...........PRRRQP...." +
			".................kkkmmmmmbddcbNMLlllkkpp...............PPPP....." +
			"....................kkkkkbddcbMMMMpp............................" +
			".........................adccaMMMK.............................." +
			".........................adca.KMMK.............................." +
			".........................abca..KMK.............................." +
			"..........................aa....KK.............................." +
			"................................................................",
	}
}
