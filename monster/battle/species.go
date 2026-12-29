package battle

// Starters は、最初に選べる相棒の候補。
var Starters = [...]*Species{&Hidaneko, &Shizukurage, &Tsutamaru}

// GrasslandSpecies は、草原で初めて出会う野生のモンスター。
var GrasslandSpecies = [...]*Species{&Soyosuzume, &Tsuchikoron, &Watapoko}

// ForestSpecies は、森で初めて出会う野生のモンスター。
var ForestSpecies = [...]*Species{&Akarimushi, &Kasagaeru, &Soramonga, &Nehorimogu, &Nemuridake}

// CaveSpecies は、洞窟で初めて出会う野生のモンスター。
var CaveSpecies = [...]*Species{&Hiuchigame, &Tsuyuimori, &Kodamamori, &Kirayadori, &Kokedaruma}

// FusionSpecies は、合成でだけ手に入るモンスター。
var FusionSpecies = [...]*Species{
	&Mokuhitsuji, &Sunafukuro, &Yugedanuki, &Hanajishi, &Dokiwani, &Nijitobi, &Okakujira, &Noroshika,
}

var TowerSpecies = [...]*Species{&Hoshigitsune, &Tsukiusagi, &Hoshimuri}

// AllSpecies は、登録済みのすべての種類を返す。
func AllSpecies() []*Species {
	all := append([]*Species{}, Starters[:]...)
	all = append(all, GrasslandSpecies[:]...)
	all = append(all, ForestSpecies[:]...)
	all = append(all, CaveSpecies[:]...)
	all = append(all, FusionSpecies[:]...)
	return append(all, TowerSpecies[:]...)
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
			{Level: 16, Move: Move{Name: "おおかがりび", Element: Fire, Power: 18, Unobservable: true}},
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
			{Level: 16, Move: Move{Name: "おおつぶしぐれ", Element: Water, Power: 18, Unobservable: true}},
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
			{Level: 16, Move: Move{Name: "もりのおおゆれ", Element: Grass, Power: 18, Unobservable: true}},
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
			{Level: 15, Move: Move{Name: "そらのおおうず", Element: Wind, Power: 16, Unobservable: true}},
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
			{Level: 15, Move: Move{Name: "おおだまくずし", Element: Earth, Power: 16, Unobservable: true}},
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
			{Level: 15, Move: Move{Name: "たねのおおあめ", Element: Grass, Power: 16, Unobservable: true}},
		},
	}

	Akarimushi = Species{
		Name:        "アカリムシ",
		Description: "おしりの明かりで森の夜道をてらす虫。明かりは、さわってもあつくない。",
		Element:     Fire,
		Base:        Stats{MaxHP: 48, Attack: 13, Defense: 8, Speed: 15},
		CatchRate:   50,
		ExpYield:    12,
		Moves: []Move{
			{Name: "ひのこちらし", Element: Fire, Power: 11},
			{Name: "はおとのかぜ", Element: Wind, Power: 9},
			{Name: "まぶしいあかり", Element: Fire, Inflicts: Numbed},
		},
		Learnset: []Lesson{
			{Level: 9, Move: Move{Name: "かれはあらし", Element: Grass, Power: 13}},
			{Level: 13, Move: Move{Name: "あかりをともす", Element: Fire, Stat: AttackStat, StageChange: 1}},
			{Level: 17, Move: Move{Name: "よるのおおあかり", Element: Fire, Power: 17, Unobservable: true}},
		},
	}
	Kasagaeru = Species{
		Name:        "カサガエル",
		Description: "大きな葉っぱをかさにするカエル。雨の日は、かさをとじて歌う。",
		Element:     Water,
		Base:        Stats{MaxHP: 62, Attack: 11, Defense: 11, Speed: 9},
		CatchRate:   50,
		ExpYield:    12,
		Moves: []Move{
			{Name: "あめだまはき", Element: Water, Power: 11},
			{Name: "はっぱはたき", Element: Grass, Power: 9},
			{Name: "にがいあぶく", Element: Water, Inflicts: Poisoned},
		},
		Learnset: []Lesson{
			{Level: 9, Move: Move{Name: "どろはねとび", Element: Earth, Power: 13}},
			{Level: 13, Move: Move{Name: "かさのかまえ", Element: Water, Stat: DefenseStat, StageChange: 1}},
			{Level: 17, Move: Move{Name: "たきつぼダイブ", Element: Water, Power: 17, Unobservable: true}},
		},
	}
	Soramonga = Species{
		Name:        "ソラモンガ",
		Description: "木から木へ風に乗ってわたるモモンガ。着地はすこし苦手。",
		Element:     Wind,
		Base:        Stats{MaxHP: 52, Attack: 12, Defense: 8, Speed: 14},
		CatchRate:   50,
		ExpYield:    12,
		Moves: []Move{
			{Name: "ひらりすべり", Element: Wind, Power: 11},
			{Name: "このみおとし", Element: Earth, Power: 9},
			{Name: "むかいかぜ", Element: Wind, Stat: SpeedStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 9, Move: Move{Name: "まさつしっぽ", Element: Fire, Power: 13}},
			{Level: 13, Move: Move{Name: "えだわたり", Element: Grass, Stat: SpeedStat, StageChange: 1}},
			{Level: 17, Move: Move{Name: "もりのつむじかぜ", Element: Wind, Power: 17, Unobservable: true}},
		},
	}
	Nehorimogu = Species{
		Name:        "ネホリモグ",
		Description: "木の根のまわりをほるモグラ。ほった土で小さな山を作る。",
		Element:     Earth,
		Base:        Stats{MaxHP: 60, Attack: 14, Defense: 11, Speed: 6},
		CatchRate:   45,
		ExpYield:    12,
		Moves: []Move{
			{Name: "つめでひとかき", Element: Earth, Power: 11},
			{Name: "わきみずかけ", Element: Water, Power: 9},
			{Name: "あしもとくずし", Element: Earth, Stat: DefenseStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 9, Move: Move{Name: "ねっこなげ", Element: Grass, Power: 13}},
			{Level: 13, Move: Move{Name: "つめをとぐ", Element: Earth, Stat: AttackStat, StageChange: 1}},
			{Level: 17, Move: Move{Name: "じめんのおおあな", Element: Earth, Power: 17, Unobservable: true}},
		},
	}
	Nemuridake = Species{
		Name:        "ネムリダケ",
		Description: "木かげで、いつもうとうとしているキノコ。ゆめを見ると、かさが光る。",
		Element:     Grass,
		Base:        Stats{MaxHP: 70, Attack: 10, Defense: 12, Speed: 5},
		CatchRate:   55,
		ExpYield:    12,
		Moves: []Move{
			{Name: "ほうしだま", Element: Grass, Power: 11},
			{Name: "ぬくぬくほうし", Element: Fire, Power: 9},
			{Name: "ねむたいこな", Element: Grass, Stat: AttackStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 9, Move: Move{Name: "あさつゆシャワー", Element: Water, Power: 13}},
			{Level: 13, Move: Move{Name: "しびれほうし", Element: Grass, Inflicts: Numbed}},
			{Level: 17, Move: Move{Name: "きのこのおおわ", Element: Grass, Power: 17, Unobservable: true}},
		},
	}

	Hiuchigame = Species{
		Name:        "ヒウチガメ",
		Description: "火打ち石のこうらを持つカメ。岩にこすって、暗い道に火花をちらす。",
		Element:     Fire,
		Base:        Stats{MaxHP: 64, Attack: 14, Defense: 14, Speed: 5},
		CatchRate:   40,
		ExpYield:    14,
		Moves: []Move{
			{Name: "ひばなとばし", Element: Fire, Power: 12},
			{Name: "いわころがし", Element: Earth, Power: 9},
			{Name: "いしのこうら", Element: Earth, Stat: DefenseStat, StageChange: 1},
		},
		Learnset: []Lesson{
			{Level: 13, Move: Move{Name: "ねっぷうといき", Element: Wind, Power: 14}},
			{Level: 17, Move: Move{Name: "ちからをためる", Element: Fire, Stat: AttackStat, StageChange: 1}},
			{Level: 21, Move: Move{Name: "ひうちのおおわざ", Element: Fire, Power: 18, Unobservable: true}},
		},
	}
	Tsuyuimori = Species{
		Name:        "ツユイモリ",
		Description: "岩からしみ出た水を飲むイモリ。しっぽの先に、いつも水玉をつけている。",
		Element:     Water,
		Base:        Stats{MaxHP: 60, Attack: 13, Defense: 9, Speed: 13},
		CatchRate:   40,
		ExpYield:    14,
		Moves: []Move{
			{Name: "みずたまなげ", Element: Water, Power: 12},
			{Name: "すきまかぜ", Element: Wind, Power: 9},
			{Name: "ぬるぬるゆか", Element: Water, Stat: SpeedStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 13, Move: Move{Name: "みずごけなげ", Element: Grass, Power: 14}},
			{Level: 17, Move: Move{Name: "するするはしり", Element: Water, Stat: SpeedStat, StageChange: 1}},
			{Level: 21, Move: Move{Name: "ちていのおおみず", Element: Water, Power: 18, Unobservable: true}},
		},
	}
	Kodamamori = Species{
		Name:        "コダマモリ",
		Description: "自分の歌のこだまと合唱するコウモリ。さかさまになると、よくねむれる。",
		Element:     Wind,
		Base:        Stats{MaxHP: 54, Attack: 13, Defense: 8, Speed: 16},
		CatchRate:   40,
		ExpYield:    14,
		Moves: []Move{
			{Name: "こだまのかぜ", Element: Wind, Power: 12},
			{Name: "しずくおとし", Element: Water, Power: 9},
			{Name: "ひびくうたごえ", Element: Wind, Inflicts: Numbed},
		},
		Learnset: []Lesson{
			{Level: 13, Move: Move{Name: "こいしのあめ", Element: Earth, Power: 14}},
			{Level: 17, Move: Move{Name: "みみをすます", Element: Wind, Stat: AttackStat, StageChange: 1}},
			{Level: 21, Move: Move{Name: "こだまのおおうず", Element: Wind, Power: 18, Unobservable: true}},
		},
	}
	Kirayadori = Species{
		Name:        "キラヤドリ",
		Description: "水晶を家にするヤドカリ。気に入った水晶を見つけると、すぐ引っこす。",
		Element:     Earth,
		Base:        Stats{MaxHP: 63, Attack: 13, Defense: 15, Speed: 5},
		CatchRate:   40,
		ExpYield:    14,
		Moves: []Move{
			{Name: "すいしょうパンチ", Element: Earth, Power: 12},
			{Name: "ひかりのねつ", Element: Fire, Power: 9},
			{Name: "きらきらめかくし", Element: Earth, Stat: AttackStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 13, Move: Move{Name: "わきみずのはさみ", Element: Water, Power: 14}},
			{Level: 17, Move: Move{Name: "すいしょうのかべ", Element: Earth, Stat: DefenseStat, StageChange: 1}},
			{Level: 21, Move: Move{Name: "すいしょうなだれ", Element: Earth, Power: 18, Unobservable: true}},
		},
	}
	Kokedaruma = Species{
		Name:        "コケダルマ",
		Description: "光るコケにつつまれた、まるい生きもの。ころんでも、ひとりで起き上がる。",
		Element:     Grass,
		Base:        Stats{MaxHP: 74, Attack: 12, Defense: 13, Speed: 6},
		CatchRate:   40,
		ExpYield:    14,
		Moves: []Move{
			{Name: "こけだまなげ", Element: Grass, Power: 12},
			{Name: "ころがりずつき", Element: Earth, Power: 9},
			{Name: "しめったほうし", Element: Grass, Inflicts: Poisoned},
		},
		Learnset: []Lesson{
			{Level: 13, Move: Move{Name: "ほたるびゴケ", Element: Fire, Power: 14}},
			{Level: 17, Move: Move{Name: "おきあがり", Element: Grass, Stat: DefenseStat, StageChange: 1}},
			{Level: 21, Move: Move{Name: "こけのおおなみ", Element: Grass, Power: 18, Unobservable: true}},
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
			{Level: 17, Move: Move{Name: "ひつじぐもの大雨", Element: Water, Power: 19, Unobservable: true}},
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
			{Level: 17, Move: Move{Name: "さばくのおおかぜ", Element: Wind, Power: 19, Unobservable: true}},
		},
	}
	Yugedanuki = Species{
		Name:        "ユゲダヌキ",
		Description: "おなかの茶がまで湯をわかすタヌキ。うれしいと、耳から湯気がふき出す。",
		Element:     Fire,
		Base:        Stats{MaxHP: 70, Attack: 14, Defense: 12, Speed: 9},
		CatchRate:   20,
		ExpYield:    16,
		Moves: []Move{
			{Name: "あつあつタックル", Element: Fire, Power: 13},
			{Name: "おゆかけ", Element: Water, Power: 10},
			{Name: "ゆげがくれ", Element: Fire, Stat: DefenseStat, StageChange: 1},
		},
		Learnset: []Lesson{
			{Level: 9, Move: Move{Name: "ちゃがまころがし", Element: Earth, Power: 14}},
			{Level: 13, Move: Move{Name: "ぽんぽこおどり", Element: Fire, Stat: AttackStat, StageChange: 1}},
			{Level: 18, Move: Move{Name: "ふっとうドカン", Element: Fire, Power: 19, Unobservable: true}},
		},
	}
	Hanajishi = Species{
		Name:        "ハナジシ",
		Description: "花びらのたてがみを持つシシ。ほえると、足もとに花がさく。",
		Element:     Grass,
		Base:        Stats{MaxHP: 64, Attack: 15, Defense: 10, Speed: 12},
		CatchRate:   20,
		ExpYield:    16,
		Moves: []Move{
			{Name: "はなたてがみ", Element: Grass, Power: 13},
			{Name: "かおるそよかぜ", Element: Wind, Power: 10},
			{Name: "うっとりかおり", Element: Grass, Stat: DefenseStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 9, Move: Move{Name: "ひだまりのきば", Element: Fire, Power: 14}},
			{Level: 13, Move: Move{Name: "まんかいポーズ", Element: Grass, Stat: AttackStat, StageChange: 1}},
			{Level: 18, Move: Move{Name: "はなのおたけび", Element: Grass, Power: 19, Unobservable: true}},
		},
	}
	Dokiwani = Species{
		Name:        "ドキワニ",
		Description: "焼いた土のよろいを着たワニ。ひびが入ると、どろをぬって自分で直す。",
		Element:     Earth,
		Base:        Stats{MaxHP: 72, Attack: 15, Defense: 15, Speed: 5},
		CatchRate:   20,
		ExpYield:    16,
		Moves: []Move{
			{Name: "どきのキバ", Element: Earth, Power: 13},
			{Name: "かまどのいき", Element: Fire, Power: 10},
			{Name: "やきかため", Element: Earth, Stat: DefenseStat, StageChange: 1},
		},
		Learnset: []Lesson{
			{Level: 13, Move: Move{Name: "どろぬりしっぽ", Element: Water, Power: 14}},
			{Level: 17, Move: Move{Name: "かけらまき", Element: Earth, Stat: SpeedStat, StageChange: -1}},
			{Level: 21, Move: Move{Name: "ちそうくずし", Element: Earth, Power: 19, Unobservable: true}},
		},
	}
	Nijitobi = Species{
		Name:        "ニジトビ",
		Description: "虹色のひれで空を飛ぶ魚。飛んだあとに、小さな虹がのこる。",
		Element:     Water,
		Base:        Stats{MaxHP: 58, Attack: 14, Defense: 9, Speed: 16},
		CatchRate:   20,
		ExpYield:    16,
		Moves: []Move{
			{Name: "なないろしぶき", Element: Water, Power: 13},
			{Name: "ひれのかぜきり", Element: Wind, Power: 10},
			{Name: "にじのまばゆさ", Element: Water, Inflicts: Numbed},
		},
		Learnset: []Lesson{
			{Level: 13, Move: Move{Name: "みずくさのムチ", Element: Grass, Power: 14}},
			{Level: 17, Move: Move{Name: "くもまでジャンプ", Element: Water, Stat: SpeedStat, StageChange: 1}},
			{Level: 21, Move: Move{Name: "にじのおおだき", Element: Water, Power: 19, Unobservable: true}},
		},
	}
	Okakujira = Species{
		Name:        "オカクジラ",
		Description: "丘をせおって陸を歩くクジラ。背中の木には、鳥が巣を作る。",
		Element:     Earth,
		Base:        Stats{MaxHP: 84, Attack: 13, Defense: 14, Speed: 4},
		CatchRate:   20,
		ExpYield:    16,
		Moves: []Move{
			{Name: "おかプレス", Element: Earth, Power: 13},
			{Name: "せなかのこのみ", Element: Grass, Power: 10},
			{Name: "どっしりかまえる", Element: Earth, Stat: DefenseStat, StageChange: 1},
		},
		Learnset: []Lesson{
			{Level: 13, Move: Move{Name: "しおふきシャワー", Element: Water, Power: 14}},
			{Level: 17, Move: Move{Name: "じひびきのうた", Element: Earth, Stat: AttackStat, StageChange: -1}},
			{Level: 21, Move: Move{Name: "おかのおおなだれ", Element: Earth, Power: 19, Unobservable: true}},
		},
	}
	Noroshika = Species{
		Name:        "ノロシカ",
		Description: "角からけむりをのぼらせるシカ。けむりの形で、遠くの仲間と話す。",
		Element:     Wind,
		Base:        Stats{MaxHP: 60, Attack: 14, Defense: 9, Speed: 17},
		CatchRate:   20,
		ExpYield:    16,
		Moves: []Move{
			{Name: "けむりのつの", Element: Wind, Power: 13},
			{Name: "のろしび", Element: Fire, Power: 10},
			{Name: "けむりだま", Element: Wind, Stat: AttackStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 13, Move: Move{Name: "かれきのひづめ", Element: Grass, Power: 14}},
			{Level: 17, Move: Move{Name: "かぜよみ", Element: Wind, Stat: SpeedStat, StageChange: 1}},
			{Level: 21, Move: Move{Name: "そらまでのろし", Element: Wind, Power: 19, Unobservable: true}},
		},
	}
	Hoshigitsune = Species{
		Name:        "ホシギツネ",
		Description: "流れ星のしっぽを持つキツネ。走ったあとに火の粉が光る。",
		Element:     Fire,
		Base:        Stats{MaxHP: 60, Attack: 15, Defense: 9, Speed: 14},
		CatchRate:   35,
		ExpYield:    15,
		Moves: []Move{
			{Name: "ほしび", Element: Fire, Power: 12},
			{Name: "かぜのきば", Element: Wind, Power: 9},
			{Name: "ひのこまく", Element: Fire, Stat: AttackStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 23, Move: Move{Name: "こいしはじき", Element: Earth, Power: 14}},
			{Level: 27, Move: Move{Name: "おにびのまい", Element: Fire, Stat: SpeedStat, StageChange: 1}},
			{Level: 31, Move: Move{Name: "りゅうせいび", Element: Fire, Power: 18, Unobservable: true}},
		},
	}
	Tsukiusagi = Species{
		Name:        "ツキウサギ",
		Description: "三日月にこしかけるウサギ。長い耳で夜風をつかむ。",
		Element:     Wind,
		Base:        Stats{MaxHP: 55, Attack: 13, Defense: 10, Speed: 17},
		CatchRate:   35,
		ExpYield:    15,
		Moves: []Move{
			{Name: "よかぜげり", Element: Wind, Power: 12},
			{Name: "つゆのつぶ", Element: Water, Power: 9},
			{Name: "みみあおぎ", Element: Wind, Stat: SpeedStat, StageChange: -1},
		},
		Learnset: []Lesson{
			{Level: 23, Move: Move{Name: "くさぶえ", Element: Grass, Power: 14}},
			{Level: 27, Move: Move{Name: "つきみのまい", Element: Wind, Stat: AttackStat, StageChange: 1}},
			{Level: 31, Move: Move{Name: "みかづきのうず", Element: Wind, Power: 18, Unobservable: true}},
		},
	}
	Hoshimuri = Species{
		Name:        "ホシムリ",
		Description: "星のからをせおうカタツムリ。夜空の星を数えながら歩く。",
		Element:     Earth,
		Base:        Stats{MaxHP: 76, Attack: 12, Defense: 15, Speed: 5},
		CatchRate:   35,
		ExpYield:    15,
		Moves: []Move{
			{Name: "ほしくずうち", Element: Earth, Power: 12},
			{Name: "しずくのつの", Element: Water, Power: 9},
			{Name: "からにこもる", Element: Earth, Stat: DefenseStat, StageChange: 1},
		},
		Learnset: []Lesson{
			{Level: 23, Move: Move{Name: "ひばなのつの", Element: Fire, Power: 14}},
			{Level: 27, Move: Move{Name: "ほしのまばたき", Element: Earth, Stat: DefenseStat, StageChange: 1}},
			{Level: 31, Move: Move{Name: "ほしくずなだれ", Element: Earth, Power: 18, Unobservable: true}},
		},
	}
)
