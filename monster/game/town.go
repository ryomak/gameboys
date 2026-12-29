package game

import (
	"strconv"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/roster"
)

var quantities = [...]int{1, 5, 10}

var (
	quantityBox = window(100, 4, 136, 56)
	storageBox  = window(132, 4, 104, 56)
	restBox     = window(164, 4, 72, 40)
)

// 案内の文章。1つを1ページに収める。
var (
	townGuide = [...]string{
		"ようこそ！\nここは、旅のしたくをする町だよ。",
		"ハートの看板は休み所。\nモンスターが元気になるよ。\nお金はいらない。",
		"コインの看板は道具屋。\n足あとの看板は預かり所だよ。",
		"星の看板は合成所。\n2匹を合わせて、\n新しい1匹を生み出せるよ。",
		"STARTでメニューを開くと、\n手持ちと道具と図鑑を見られるよ。\nセーブも、そこでできるよ。",
	}
	gateGuide = [...]string{
		"この先は草原。草むらに入ると、\n野生のモンスターに出会うよ。",
		"勝つと、お金が手に入る。\n危なくなったら、逃げて町で休もう。",
		"草原の東は、森につながっている。\n森のモンスターは手ごわいから、\n育ててから行くといいよ。",
		"森の北東には、洞窟がある。\n中では、どこを歩いていても\nモンスターに出会うよ。",
		"草原、森、洞窟の奥には、\nライバルが1人ずついる。\n勝つまで、次の場所へは進めないよ。",
		"3人全員に勝ったら、町の北の門へ。\n王者の間で、\n最後の勝負が待っているよ。",
	}
	towerGuide = [...]string{
		"町の西の道を進むと、星の塔だよ。\n強いモンスターがいるから、\n仲間を育てるのにぴったりだ。",
	}
)

// examine は、向いている先のマスを調べる。何もなければ、何も起きない。
func (g *Game) examine() {
	switch g.walker.Ahead() {
	case field.RestHouse:
		g.openRest()
	case field.ItemShop:
		g.openShop()
	case field.StorageHouse:
		g.openStorage()
	case field.FusionHouse:
		g.openFusion()
	case field.TownGuide:
		g.announce(townGuide[:]...)
	case field.GateGuide:
		if g.partTwo {
			g.announce(towerGuide[:]...)
		} else {
			g.announce(gateGuide[:]...)
		}
	case field.GrasslandRival:
		g.talkTo(nagi)
	case field.ForestRival:
		g.talkTo(shida)
	case field.CaveRival:
		g.talkTo(ruri)
	case field.TowerTowa:
		g.announce(
			"トワ「わたしはヨミの弟子だ。\n　先生は、この塔の奥にいる」",
			"トワ「先生を止められなかった。\n　それがはずかしくて、きみにも\n　行き先をかくしていたんだ」",
			"トワ「もう、だまっていられない。\n　どうか、先生を止めてくれ」",
		)
	case field.TowerYomi:
		g.talkTo(yomi)
	case field.HallChampion:
		g.talkTo(champion)
	}
}

func (g *Game) openRest() {
	g.open(sheet{
		box:   restBox,
		items: fixed(yesNoItems...),
		prompt: func(int) string {
			return "ここは休み所。お金はいらないよ。\nモンスターたちを休ませる？"
		},
		pick: func(selected int) {
			g.back(1)
			if selected == yes {
				g.roster = g.roster.Rested()
				g.announce("手持ちのモンスターが、\nみんな元気になった！")
			}
		},
	})
}

func (g *Game) openShop() {
	g.open(sheet{
		box: partyBox,
		items: func() []string {
			lines := make([]string, len(battle.Items))
			for i, item := range battle.Items {
				lines[i] = padRight(item.Name(), allItemLetters) + " " + padLeft(item.Price(), 3) + "コイン " +
					padLeft(g.bag[item], 2) + "個"
			}
			return lines
		},
		prompt: func(selected int) string {
			return "道具屋だよ。どれを買う？\n" + battle.Items[selected].Description() + "\n" + g.purse()
		},
		pick: func(selected int) { g.openQuantity(battle.Items[selected]) },
	})
}

func (g *Game) openQuantity(item battle.Item) {
	lines := make([]string, len(quantities))
	for i, n := range quantities {
		lines[i] = padLeft(n, 2) + "個 " + padLeft(n*item.Price(), 4) + "コイン"
	}
	g.open(sheet{
		box:    quantityBox,
		items:  fixed(lines...),
		prompt: func(int) string { return item.Name() + "を何個買う？\n" + g.purse() },
		pick:   func(selected int) { g.buy(item, quantities[selected]) },
	})
}

// buy は item を n 個買う。買えなければ、理由を出して何も変えない。
func (g *Game) buy(item battle.Item, n int) {
	price := n * item.Price()
	if price > g.money {
		g.announce("お金が足りない")
		return
	}
	bag, ok := g.bag.Add(item, n)
	if !ok {
		g.announce("そんなに持てない。\n1種類につき" + strconv.Itoa(battle.MaxItems) + "個まで")
		return
	}
	g.bag = bag
	g.money -= price
	g.back(1)
	g.announce(item.Name() + "を" + strconv.Itoa(n) + "個買った！")
}

func (g *Game) openStorage() {
	actions := [...]func(){g.openDeposit, g.openWithdraw, g.openSwap}
	g.open(sheet{
		box:   storageBox,
		items: fixed("預ける", "引き取る", "入れ替える"),
		prompt: func(int) string {
			return "モンスターの預かり所だよ。\n" + g.occupancy()
		},
		pick: func(selected int) { actions[selected]() },
	})
}

func (g *Game) occupancy() string {
	return "手持ち" + strconv.Itoa(len(g.roster.Party)) + "/" + strconv.Itoa(roster.MaxParty) +
		"匹　預かり中" + strconv.Itoa(len(g.roster.Storage)) + "/" + strconv.Itoa(roster.MaxStorage) + "匹"
}

func (g *Game) openDeposit() {
	g.open(sheet{
		box:    partyBox,
		items:  g.partyLines,
		prompt: func(int) string { return "だれを預ける？\n" + g.occupancy() },
		pick: func(member int) {
			name := g.roster.Party[member].Species.Name
			next, ok := g.roster.Deposit(member)
			if !ok {
				g.announce(depositRefusal(g.roster))
				return
			}
			g.roster = next
			g.announce(name + "を預けた")
		},
	})
}

// depositRefusal は、選んだ1匹を預けられない理由を文章にする。
func depositRefusal(r roster.Roster) string {
	switch {
	case len(r.Party) == 1:
		return "最後の1匹は預けられない"
	case len(r.Storage) >= roster.MaxStorage:
		return "預かり所がいっぱいで、預けられない"
	}
	return noFighterText
}

const noFighterText = "手持ちに、戦えるモンスターが\nいなくなってしまう"

func (g *Game) openWithdraw() {
	g.openStored("だれを引き取る？", func(stored int) {
		name := g.roster.Storage[stored].Species.Name
		next, ok := g.roster.Withdraw(stored)
		if !ok {
			g.announce("手持ちが" + strconv.Itoa(roster.MaxParty) + "匹なので引き取れない。\n入れ替えることはできる")
			return
		}
		g.roster = next
		g.announce(name + "を引き取った！")
	})
}

func (g *Game) openSwap() {
	if g.nobodyStored() {
		return
	}
	g.open(sheet{
		box:    partyBox,
		items:  g.partyLines,
		prompt: func(int) string { return "手持ちのだれを預ける？" },
		pick: func(member int) {
			name := g.roster.Party[member].Species.Name
			g.openStored(name+"のかわりに、だれを引き取る？", func(stored int) { g.swap(member, stored) })
		},
	})
}

func (g *Game) swap(member, stored int) {
	left, joined := g.roster.Party[member].Species.Name, g.roster.Storage[stored].Species.Name
	next, ok := g.roster.Swap(member, stored)
	if !ok {
		g.announce(noFighterText)
		return
	}
	g.roster = next
	g.back(1)
	g.announce(left + "を預けて、\n" + joined + "を引き取った！")
}

// openStored は、預けている中から1匹を選ぶメニューを開く。
func (g *Game) openStored(question string, pick func(stored int)) {
	if g.nobodyStored() {
		return
	}
	g.open(sheet{
		box:   partyBox,
		items: func() []string { return monsterLines(g.roster.Storage) },
		prompt: func(selected int) string {
			return question + "\n" + strconv.Itoa(selected+1) + "/" + strconv.Itoa(len(g.roster.Storage)) + "匹目"
		},
		pick: pick,
	})
}

// nobodyStored は、預けているモンスターがいなければ、そう知らせて true を返す。
func (g *Game) nobodyStored() bool {
	if len(g.roster.Storage) > 0 {
		return false
	}
	g.announce("預けているモンスターはいない")
	return true
}
