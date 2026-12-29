package game

import (
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
)

// rivalID は、ライバルの番号。
type rivalID uint8

const (
	noRival rivalID = iota
	nagi
	shida
	ruri
	rivalCount
)

// rival は、ライバルの名前、手持ち、会話。会話は、1つを1ページに収める。
type rival struct {
	name      string // 戦闘の文章が1ページに収まるよう、2文字にする
	team      []teammate
	challenge []string // 戦う前
	defeat    []string // 負けたとき
	farewell  []string // 負けたあとに話しかけられたとき
}

// teammate は、ライバルの手持ちの1匹。先に書いた順に出る。
type teammate struct {
	species *battle.Species
	level   int
}

var rivals = [rivalCount]rival{
	nagi: {
		name: "ナギ",
		team: []teammate{{&battle.Soyosuzume, 5}, {&battle.Tsuchikoron, 6}},
		challenge: []string{
			"いい風だね。\nわたしはナギ。\n風の向くまま、旅をしているんだ。",
			"この先の森は、草原より手ごわいよ。\n進めるかどうか、\nわたしたちが確かめてあげる！",
		},
		defeat: []string{
			"ナギ「負けた！\n　でも、気持ちのいい勝負だったよ」",
			"ナギ「きみたちなら、だいじょうぶ。\n　森へ行っておいで」",
			"森へ進めるようになった！",
		},
		farewell: []string{"ナギ「シダは、みずのモンスターが\n　得意なんだ。かぜの技が効くよ！」"},
	},
	shida: {
		name: "シダ",
		team: []teammate{{&battle.Kasagaeru, 8}, {&battle.Akarimushi, 8}, {&battle.Mokuhitsuji, 9}},
		challenge: []string{
			"……しずかに。森がねむっている。\nわたしはシダ。\nこの森で、合成を調べている。",
			"洞窟の暗やみは、\n心の弱い者をまよわせる。\nきみの力を見せてほしい。",
		},
		defeat: []string{
			"シダ「……みごとだ。\n　森も、きみをみとめている」",
			"シダ「洞窟への道を開けよう。\n　足もとに気をつけて」",
			"洞窟へ進めるようになった！",
		},
		farewell: []string{"シダ「モクヒツジは、合成で生まれた。\n　きみも、町の合成所で試すといい」"},
	},
	ruri: {
		name: "ルリ",
		team: []teammate{
			{&battle.Kirayadori, 13}, {&battle.Kodamamori, 13}, {&battle.Yugedanuki, 13}, {&battle.Nijitobi, 14},
		},
		challenge: []string{
			"おっ、ここまで来たの？\nあたしはルリ。\n水晶をさがして、もぐってるんだ。",
			"みがけば光るのは、\n石もモンスターも同じ。\nどっちが光ってるか、勝負しよう！",
		},
		defeat: []string{
			"ルリ「まぶしい！\n　きみたち、すごく光ってるよ」",
			"3人のライバル全員に勝った！",
		},
		farewell: []string{"ルリ「きみたちに負けないくらい、\n　もっとみがいておくからね！」"},
	},
}

func (r rival) party() []battle.Monster {
	party := make([]battle.Monster, len(r.team))
	for i, t := range r.team {
		party[i] = battle.NewTrainedMonster(t.species, t.level)
	}
	return party
}

// talkTo は、id に話しかける。まだ勝っていなければ、話のあとに戦う。
func (g *Game) talkTo(id rivalID) {
	if g.defeated[id] {
		g.announce(rivals[id].farewell...)
		return
	}
	g.challenger = id
	g.announce(rivals[id].challenge...)
}

func (g *Game) startRivalFight() {
	id := g.challenger
	g.challenger = noRival
	g.fight = newRivalFight(battle.NewRivalBattle(g.roster.Party, rivals[id].party(), g.bag), id)
	g.scene = battleScene
}

// blocked は、to に進むために勝つ相手が残っていれば、理由を知らせて true を返す。
func (g *Game) blocked(to field.MapID) bool {
	switch {
	case to == field.Forest && !g.defeated[nagi]:
		g.announce("この先は森。\n草原のライバル、ナギに勝つまで\n進めない。道のすぐ北にいる。")
	case to == field.Cave && !g.defeated[shida]:
		g.announce("この先は洞窟。\n森のライバル、シダに勝つまで\n進めない。入り口のすぐ西にいる。")
	default:
		return false
	}
	return true
}
