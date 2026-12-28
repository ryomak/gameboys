package battle

const (
	// MaxMoney は、持てるお金の上限。
	MaxMoney = 99999

	prizePerLevel = 10
)

var itemPrices = [itemCount]int{CatchBell: 60, HealBerry: 30, CureHerb: 20}

// Price は、道具1個の値段を返す。
func (i Item) Price() int {
	return itemPrices[i]
}

// Prize は、終わった戦闘で Player が得るお金を返す。相手を倒して勝ったときだけ得る。
func (b Battle) Prize() int {
	if winner, decided := b.Winner(); !decided || winner != Player {
		return 0
	}
	prize := 0
	for _, m := range b.Parties[Enemy].Members {
		prize += prizePerLevel * m.Level
	}
	return prize
}
