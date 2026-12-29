package game

func okakujiraDrawing() drawing {
	return drawing{
		width: 64, height: 64,
		colors: shadedColors(),
		dots: "" +
			"................................................................" +
			"................................................................" +
			"................................................................" +
			"................................................................" +
			"........................................AAAAAA.................." +
			".......................................AEEDDDDA................." +
			"...................................AA.AEEEDDDDCA.AA............." +
			".................................AAEEAEECCDDDCCDADDAA..........." +
			"................................AEEEEEEDDCCCCCDDDDCCCA.........." +
			"...............................ADEEEDDDDDDCCDDDDDCCCCCA........." +
			"...............................ADDDDDDDDDDDDCDDDCCCCCCA........." +
			"..............................ADffffDDDDDDDDCCDCCBBCCCCA........" +
			"..............................AfjjjifDDCDDDDDBBBBBCCCCCA........" +
			"...............................fjfiifDCCDDDCCCCBBCCCCBA........." +
			"...............................aiiiifFFCCCCCCCCCCCCCBBA........." +
			"..............................FIffffHHHFCCCCCCCCCCBBBA.........." +
			"..............................FIIIHHHHHFCCCCCCCAABBAA..........." +
			"..............................FHHHHHHHHFCCCCCCA..AA............." +
			"...............................FFFFFFFFHBBBBBA.................." +
			".......................................FIIBBF..................." +
			"..................AAAAAAA..............FIIHHF..................." +
			"................AAEEEEEEEAAAAAA........FIIHHF..................." +
			"...............AEEEEEEEEEEEEEEEAAA.....FAAAAF..................." +
			"..............AEEEEEEEEEEEEEEEEDDDAAAAAADDDDAA.................." +
			".............AEEEEEEEEEEEMMEEEDDDDDDDDDDDDDDDDA................." +
			"............AEEEEEEEEEEEMiMMDDDDDDDDDDDDDDDDDDCA................" +
			"...........AEEEEEEEEEEEEMMMMDDDDDDDDDDDDDDDDDCCCA..............." +
			"..........ADEEVVEEEEEEDDDMMDDDDDDDDDDDDDDDDDCCCCCA.............." +
			"..........ADVVXXVVDDEDEDDDDDDDDDDDDDDDDDDDCCCCCCCCA............." +
			".........ADDVXXWWVDDDDDDDDDDDDDDDDDDDDDDDCCCCCCCCMK............." +
			".......ppADDVVWWVVDDDDDDDDDDDDDDDDDDDDEDECCCCCCCMiMK..pppp...pp." +
			"......pttADDDDVVDDDDDDDDDDDDDEDEDDDDCCCDCCCCCCCCMMMMApsssrp..pp." +
			"......ptttDDDDDDDDDAAAADDDDDDDDDDDCCCCCCCCCCCCCCCMMBArrrrrp.prp." +
			".....ptttttAADDDDAAssssDDDDDDDCCCCCCCCCCCCCCCCCCCCBBBApprrrprrp." +
			"....pttttttssAAAAssssrrrDDCCCCCCCCCCCCCCCCCCCCCEEEBBBA..prssrrp." +
			"....ptttttttsssssssssssssCCCCCCCCCCCCCCCCCCCCCBBDBBBBBA..pssrrp." +
			"....psttttttttssrrssssssssCCCCCCCCAAACCCCCCCBBBBBBBBBBA..psrrqp." +
			"...psssssssssssssssssssssssCCCCCAAqqqCCCCBBBBBBBBBBBBBBA.psrrqp." +
			"...pssssssssssssssssssssssssAAAAqqqqqqBBBBBBBBBBAAABBBBA.psrrp.." +
			"...pssssssssssssssssssssssssrrrqqqqrrrrAABBBBBAAqqqAABBA.psrrp.." +
			"..pssssssspppssssssssssssssssqqqqrrrrrrqqBBBBBqqqqqqqAAA.psrrp.." +
			"..psssssspooppssssssssspppprrrrrrrrrrrrrqqAAAqqqqrrrqqp.pssrqp.." +
			"..psssssspooppssssssssspooprrrrrrrrrrrrrrrqqqqqrrrrrqqp.psrrqp.." +
			"..psssssspppppssssssssspooprrrrrrrrrrrrrrrrqqqrrrrrqqqqpssrrp..." +
			"..psssssspqqqpsssssrrrrpppprrrrrrrrrrrrrrrrrrrrrrrqqqqqqsrrqp..." +
			"..prrrsssspppssrrNNNrrrpppprrrppppprrrrrrrrrrrrrrqqqqqqqsrrqp..." +
			"..prrrrrrrrrrrrrrMNMrrrrrrrrrpttssspprrrrrrrrrrrqqqqqqqqrrqp...." +
			"..plllrrrrrrrrrrrrrrrppprrrrrpssssssspprrrrrrrrqqqqqqqqqrqqp...." +
			"..plpppllrrrrrrrrrrppprrrrrrrpsssssssrrrrrrrrqqqqqqqqqqqqqp....." +
			"...knnppppllrpppppprrrrrrrrrrprrrrsssrrrrrrrqqqqqqqqqqqqqp......" +
			"...knnnooopppplllllllllllrrrrrrrrrrrrrrrrrqqqqqqqqqqqqqqqp......" +
			"...pnnnnllnnnppppnnnnnnnnllllllrrrrrrrrrrrpqqqqqqqqqqqqqp......." +
			"....knnnnllntttsrrnnnnnllnnnmmmmrrrrrrrrqqppqqqqqqqqqqqp........" +
			".....knnnnlpttssrrpnnnnnllmmmmmmmppqqqqqpprrpqqqqqqqqqp........." +
			".....pknnnnptsssrrplnnmmmmllmmmmmmmpppppssrrpqqqqqqqqp.........." +
			".......knnnpsssrrqpllmmmmmmllmmmmmmmlpsssrrrpqqqqqqqqp.........." +
			"........kkpsssrrrqpmmllmmmmmmllmmmlllpsssrrqpqqqqqqqqp.........." +
			"..........psssrrrqpmmmllmmmmmmlllllllpsssrrqpqqqrrqqqp.........." +
			"..........pssrrrqpmmmmmllmlllllllllqqpssrrrqpprrrrqqqp.........." +
			"..........prrrrrqpkkllllllkkkkkkpkpppprrrrrqp.pqqqqqqp.........." +
			"..........prrrrqqp..pqqqqp...........prrrrqqp..pqqqqp..........." +
			"...........prqqqp....pqqp.............prqqqp....pqqp............" +
			"............pppp......pp...............pppp......pp............." +
			"................................................................",
	}
}
