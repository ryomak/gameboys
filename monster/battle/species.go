package battle

// Starters は、最初に選べる相棒の候補。
var Starters = [...]*Species{&Hidaneko, &Shizukurage, &Tsutamaru}

// GrasslandSpecies は、草原に出る野生のモンスター。
var GrasslandSpecies = [...]*Species{&Soyosuzume, &Tsuchikoron, &Watapoko}

// FusionSpecies は、合成でだけ手に入るモンスター。
var FusionSpecies = [...]*Species{&Mokuhitsuji, &Sunafukuro}

// AllSpecies は、登録済みのすべての種類を返す。
func AllSpecies() []*Species {
	all := append([]*Species{}, Starters[:]...)
	all = append(all, GrasslandSpecies[:]...)
	return append(all, FusionSpecies[:]...)
}

var (
	Hidaneko = Species{
		Name:        "ヒダネコ",
		Description: "しっぽの先に小さな火をともすネコ。うれしいと火が大きくなる。",
		Element:     Fire,
		Base:        Stats{MaxHP: 54, Attack: 14, Defense: 9, Speed: 13},
		CatchRate:   30,
		ExpYield:    14,
		Moves: []Move{
			{Name: "しっぽび", Element: Fire, Power: 12},
			{Name: "すなけり", Element: Earth, Power: 9},
			{Name: "けをさかだてる", Element: Fire, Stat: AttackStat, StageChange: 1},
		},
		Learnset: []Lesson{
			{Level: 7, Move: Move{Name: "つむじひっかき", Element: Wind, Power: 13}},
			{Level: 11, Move: Move{Name: "ひだまりダッシュ", Element: Fire, Stat: SpeedStat, StageChange: 1}},
			{Level: 16, Move: Move{Name: "おおかがりび", Element: Fire, Power: 18}},
		},
	}
	Shizukurage = Species{
		Name:        "シズクラゲ",
		Description: "雨のしずくから生まれたクラゲ。かわいた日は木かげで休む。",
		Element:     Water,
		Base:        Stats{MaxHP: 72, Attack: 12, Defense: 12, Speed: 10},
		CatchRate:   30,
		ExpYield:    14,
		Moves: []Move{
			{Name: "しずくうち", Element: Water, Power: 12},
			{Name: "かさあおぎ", Element: Wind, Power: 9},
			{Name: "しびれしょくしゅ", Element: Water, Inflicts: Numbed},
		},
		Learnset: []Lesson{
			{Level: 7, Move: Move{Name: "どろみずかけ", Element: Earth, Power: 13}},
			{Level: 11, Move: Move{Name: "あまぐもカーテン", Element: Water, Stat: DefenseStat, StageChange: 1}},
			{Level: 16, Move: Move{Name: "おおつぶしぐれ", Element: Water, Power: 18}},
		},
	}
	Tsutamaru = Species{
		Name:        "ツタマル",
		Description: "こうらにツタをはやしたカメ。春になると背中に花がさく。",
		Element:     Grass,
		Base:        Stats{MaxHP: 68, Attack: 12, Defense: 13, Speed: 7},
		CatchRate:   30,
		ExpYield:    14,
		Moves: []Move{
			{Name: "ツタたたき", Element: Grass, Power: 12},
			{Name: "こいしとばし", Element: Earth, Power: 9},
			{Name: "こうらごもり", Element: Grass, Stat: DefenseStat, StageChange: 1},
		},
		Learnset: []Lesson{
			{Level: 7, Move: Move{Name: "はなびらまき", Element: Wind, Power: 13}},
			{Level: 11, Move: Move{Name: "しめつけツタ", Element: Grass, Stat: SpeedStat, StageChange: -1}},
			{Level: 16, Move: Move{Name: "もりのおおゆれ", Element: Grass, Power: 18}},
		},
	}

	Soyosuzume = Species{
		Name:        "ソヨスズメ",
		Description: "そよ風に乗って草原をわたる鳥。風のない日はよく歩く。",
		Element:     Wind,
		Base:        Stats{MaxHP: 44, Attack: 10, Defense: 7, Speed: 14},
		CatchRate:   60,
		ExpYield:    10,
		Moves: []Move{
			{Name: "はねつむじ", Element: Wind, Power: 10},
			{Name: "こえだなげ", Element: Grass, Power: 8},
			{Name: "やさしいうた", Element: Wind, Stat: AttackStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 6, Move: Move{Name: "つばさぼこり", Element: Earth, Power: 11}},
			{Level: 10, Move: Move{Name: "おいかぜにのる", Element: Wind, Stat: SpeedStat, StageChange: 1}},
			{Level: 15, Move: Move{Name: "そらのおおうず", Element: Wind, Power: 16}},
		},
	}
	Tsuchikoron = Species{
		Name:        "ツチコロン",
		Description: "土の玉をころがして育てる虫。玉の大きさがじまん。",
		Element:     Earth,
		Base:        Stats{MaxHP: 50, Attack: 11, Defense: 11, Speed: 5},
		CatchRate:   70,
		ExpYield:    10,
		Moves: []Move{
			{Name: "つちだまころがし", Element: Earth, Power: 10},
			{Name: "こすりび", Element: Fire, Power: 8},
			{Name: "たまのり", Element: Earth, Stat: SpeedStat, StageChange: 1},
		},
		Learnset: []Lesson{
			{Level: 6, Move: Move{Name: "どろしぶき", Element: Water, Power: 11}},
			{Level: 10, Move: Move{Name: "つちのよろい", Element: Earth, Stat: DefenseStat, StageChange: 1}},
			{Level: 15, Move: Move{Name: "おおだまくずし", Element: Earth, Power: 16}},
		},
	}
	Watapoko = Species{
		Name:        "ワタポコ",
		Description: "わた毛につつまれた草のモンスター。つゆをためてのどをうるおす。",
		Element:     Grass,
		Base:        Stats{MaxHP: 50, Attack: 9, Defense: 9, Speed: 9},
		CatchRate:   80,
		ExpYield:    8,
		Moves: []Move{
			{Name: "たねとばし", Element: Grass, Power: 10},
			{Name: "つゆはじき", Element: Water, Power: 8},
			{Name: "どくわたげ", Element: Grass, Inflicts: Poisoned},
		},
		Learnset: []Lesson{
			{Level: 6, Move: Move{Name: "わたげつむじ", Element: Wind, Power: 11}},
			{Level: 10, Move: Move{Name: "ふわふわガード", Element: Grass, Stat: DefenseStat, StageChange: 1}},
			{Level: 15, Move: Move{Name: "たねのおおあめ", Element: Grass, Power: 16}},
		},
	}

	Mokuhitsuji = Species{
		Name:        "モクヒツジ",
		Description: "わた毛が雲になったヒツジ。ねむくなると小さな雨をふらせる。",
		Element:     Water,
		Base:        Stats{MaxHP: 78, Attack: 13, Defense: 13, Speed: 7},
		CatchRate:   20,
		ExpYield:    16,
		Moves: []Move{
			{Name: "あまだれずつき", Element: Water, Power: 13},
			{Name: "ひなたごろん", Element: Fire, Power: 10},
			{Name: "もくもくまくら", Element: Water, Stat: DefenseStat, StageChange: 1},
		},
		Learnset: []Lesson{
			{Level: 8, Move: Move{Name: "わかくさダイブ", Element: Grass, Power: 14}},
			{Level: 12, Move: Move{Name: "ねむけのきり", Element: Water, Stat: SpeedStat, StageChange: -1}},
			{Level: 17, Move: Move{Name: "ひつじぐもの大雨", Element: Water, Power: 19}},
		},
	}
	Sunafukuro = Species{
		Name:        "スナフクロ",
		Description: "はねに砂をためたフクロウ。夜になると砂で絵をかいて遊ぶ。",
		Element:     Wind,
		Base:        Stats{MaxHP: 58, Attack: 14, Defense: 10, Speed: 14},
		CatchRate:   20,
		ExpYield:    16,
		Moves: []Move{
			{Name: "よかぜのつめ", Element: Wind, Power: 13},
			{Name: "すなぶくろおとし", Element: Earth, Power: 10},
			{Name: "すなえのまほう", Element: Earth, Stat: DefenseStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 8, Move: Move{Name: "こがらしおとし", Element: Grass, Power: 14}},
			{Level: 12, Move: Move{Name: "つきよのねらい", Element: Wind, Stat: AttackStat, StageChange: 1}},
			{Level: 17, Move: Move{Name: "さばくのおおかぜ", Element: Wind, Power: 19}},
		},
	}
)
