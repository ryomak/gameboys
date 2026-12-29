package game

import (
	"strings"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
)

// rivalID は、ライバルと王者の番号。
type rivalID uint8

const (
	noRival rivalID = iota
	nagi
	shida
	ruri
	champion // ここより前の全員に勝つと挑める。勝つとエンディングになる
	nagiRematch
	shidaRematch
	ruriRematch
	yomi
	rivalCount
)

// rival は、ライバルか王者の名前、手持ち、会話。会話は、1つを1ページに収める。
type rival struct {
	rematch   rivalID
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
		rematch: nagiRematch,
		name:    "ナギ",
		team:    []teammate{{&battle.Soyosuzume, 5}, {&battle.Tsuchikoron, 6}},
		challenge: []string{
			"いい風だね。\nわたしはナギ。\n風の向くまま、旅をしているんだ。",
			"ヨミ？　風の便りに聞いたよ。\n森のシダに、何かを\nあずけていったんだって。",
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
		rematch: shidaRematch,
		name:    "シダ",
		team:    []teammate{{&battle.Kasagaeru, 8}, {&battle.Akarimushi, 8}, {&battle.Mokuhitsuji, 9}},
		challenge: []string{
			"……しずかに。森がねむっている。\nわたしはシダ。\nこの森で、合成を調べている。",
			"ヨミからあずかった合成の記録だ。\n最後のページに、ひとこと。\n「洞窟の奥で、星が鳴る」",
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
		rematch: ruriRematch,
		name:    "ルリ",
		team: []teammate{
			{&battle.Kirayadori, 13}, {&battle.Kodamamori, 13}, {&battle.Yugedanuki, 13}, {&battle.Nijitobi, 14},
		},
		challenge: []string{
			"おっ、ここまで来たの？\nあたしはルリ。\n水晶をさがして、もぐってるんだ。",
			"あっ、その鈴の星のもよう！\nヨミと洞窟の奥で見つけた\n星の形の水晶にそっくりだよ！",
			"みがけば光るのは、\n石もモンスターも同じ。\nどっちが光ってるか、勝負しよう！",
		},
		defeat: []string{
			"ルリ「まぶしい！\n　きみたち、すごく光ってるよ」",
			"3人のライバル全員に勝った！\n町の北の門から、\n王者の間へ進めるようになった！",
		},
		farewell: []string{"ルリ「きみたちに負けないくらい、\n　もっとみがいておくからね！」"},
	},
	champion: {
		name: "トワ",
		team: []teammate{
			{&battle.Noroshika, 16}, {&battle.Okakujira, 16}, {&battle.Nijitobi, 17}, {&battle.Hidaneko, 18},
		},
		challenge: []string{
			"ようこそ、王者の間へ。\nわたしはトワ。\nここで、きみたちを待っていた。",
			"……その鈴、まだ持っていたのか。\nヨミなら、よく知っている。\nでも、今どこにいるかは話せない。",
			"わたしの旅も、\n1匹のヒダネコと、あの町から\n始まったんだ。",
			"風、大地、水、そして火。\n1つの力だけでは、こえられないよ。\nさあ、最後の勝負だ！",
		},
		defeat: []string{
			"トワ「……見事だ。\n　こんなに楽しい勝負は、\n　ひさしぶりだったよ」",
			"トワ「今日からは、\n　きみたちが王者だ。おめでとう！」",
		},
	},
	nagiRematch: {
		name: "ナギ",
		team: []teammate{{&battle.Soyosuzume, 19}, {&battle.Tsuchikoron, 20}, {&battle.Nijitobi, 21}},
		challenge: []string{
			"ナギ「ひさしぶり！　あれから何年？\n　今は旅の案内人だよ。\n　風を読んで、みんなを導くんだ」",
			"ナギ「きみとなら、目をつぶっても\n　次の技がわかるかも。\n　もう一度、勝負しよう！」",
		},
		defeat: []string{
			"ナギ「うわっ、読みが外れた！\n　……ねえ、ちょっと耳をすまして」",
			"ナギ「洞窟からの風にまじって\n　鈴みたいな音がするんだ。\n　ヨミもここで耳をすましてたよ」",
		},
		farewell: []string{"ナギ「ほら、また鳴った。\n　風がやむと聞こえなくなるよ」"},
	},
	shidaRematch: {
		name: "シダ",
		team: []teammate{{&battle.Kasagaeru, 21}, {&battle.Akarimushi, 22}, {&battle.Mokuhitsuji, 23}},
		challenge: []string{
			"シダ「……足音でわかったよ。\n　今は合成所の研究者だ。\n　森には、声を録りに来ている」",
			"シダ「その子の声も変わったね。\n　どれほど強くなったか、\n　もう一度、手合わせを頼む」",
		},
		defeat: []string{
			"シダ「……みごとだ。\n　きみに聞かせたい声がある」",
			"シダ「ヨミの記録にある産声と、\n　洞窟の水晶が鳴る音は、\n　時刻も高さも同じなんだ」",
		},
		farewell: []string{"シダ「合成で仲間が生まれるたび、\n　わたしも声を記録しているよ」"},
	},
	ruriRematch: {
		name: "ルリ",
		team: []teammate{{&battle.Kirayadori, 23}, {&battle.Kodamamori, 24}, {&battle.Yugedanuki, 24}, {&battle.Nijitobi, 25}},
		challenge: []string{
			"ルリ「おっ、その鈴、なつかしい！\n　あたし、とうとう一人前の\n　水晶の職人になったよ！」",
			"ルリ「あの日からずっと、\n　この子たちもみがいてきたんだ。\n　今度こそ、あたしたちが勝つよ！」",
		},
		defeat: []string{
			"ルリ「くやしい！　でも、いい輝き！\n　……星の水晶も、あんな色だった」",
			"ルリ「石を掘る人が増えて、\n　落石が起きたんだ。ヨミは体を張って\n　星の水晶を守ったよ」",
		},
		farewell: []string{"ルリ「水晶を傷つけずに\n　岩をどけるなら、あたしに任せて！」"},
	},
	yomi: {
		name: "ヨミ",
		team: []teammate{{&battle.Tsukiusagi, 26}, {&battle.Hoshimuri, 27}, {&battle.Tsuyuimori, 27}, {&battle.Hoshigitsune, 28}},
		challenge: []string{
			"ヨミ「大きくなったね。\n　あの鈴を、ずっと持っていて\n　くれたのかい？」",
			"ヨミ「その鈴には玉がない。\n　星の水晶のかけらを\n　とめてあるんだ」",
			"ヨミ「もとの水晶のそばでしか、\n　音を返さない。だから、いくら\n　ふっても鳴らなかったんだよ」",
			"ヨミ「合成で仲間が生まれるたび、\n　洞窟の水晶に産声がひびく。\n　でも、親の声はもう聞けない」",
			"ヨミ「だから水晶をここに運んだ。\n　これで、すべてのモンスターを\n　1つに合わせるんだ」",
			"ヨミ「そうすれば、もう二度と\n　別れはない。……止めるのかい？\n　なら、きみたちの力を見せてごらん」",
		},
		defeat: []string{
			"ヨミ「きみが名前を呼ぶたびに、\n　ちがう声が返ってくる。\n　どの声も、消したくないね」",
			"ヨミ「みんなを1つにするのはやめた。\n　……おや、この声は？」",
		},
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
	if g.partTwo && rivals[id].rematch != noRival {
		id = rivals[id].rematch
	}
	if id == yomi {
		if left := g.undefeated(nagiRematch, yomi); len(left) > 0 {
			g.announce("ヨミに挑むには、\n3人との再戦に勝つ必要がある。\n残りは、" + strings.Join(left, "、") + "。")
			return
		}
	}
	if g.defeated[id] {
		if lines := rivals[id].farewell; len(lines) > 0 {
			g.announce(lines...)
		}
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
// 条件は、save の Wins.opens と合わせる。
func (g *Game) blocked(to field.MapID) bool {
	switch {
	case to == field.Tower && !g.partTwo:
		g.announce("この先は星の塔。\n王者トワに勝つまで進めない。")
	case to == field.Forest && !g.defeated[nagi]:
		g.announce("この先は森。\n草原のライバル、ナギに勝つまで\n進めない。道のすぐ北にいる。")
	case to == field.Cave && !g.defeated[shida]:
		g.announce("この先は洞窟。\n森のライバル、シダに勝つまで\n進めない。入り口のすぐ西にいる。")
	case to == field.Hall && len(g.undefeated(nagi, champion)) > 0:
		g.announce("この先は王者の間。\n3人のライバルに勝つまで進めない。\n残りは、" + strings.Join(g.undefeated(nagi, champion), "、") + "。")
	default:
		return false
	}
	return true
}

// undefeated は、まだ勝っていないライバルの名前を返す。
func (g *Game) undefeated(first, end rivalID) []string {
	var names []string
	for id := first; id < end; id++ {
		if !g.defeated[id] {
			names = append(names, rivals[id].name)
		}
	}
	return names
}
