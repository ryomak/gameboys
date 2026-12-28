// Package background は、場面に出す背景の一覧と、ROM に入れた絵を提供する。
//
// 絵のデータは cmd/backgrounds の描画手順から作る。作り方は docs/backgrounds.md にある。
package background

//go:generate go run ../cmd/backgrounds -out backgrounds.bin

// ID は背景の番号。物語の出どころが選ぶ値なので、使う前に Valid で確かめる。
// 番号は物語のデータに残るので、意味を変えず、足すときは後ろに加える。
type ID int

const (
	// None は背景なし。絵を持たないので、Valid は false を返す。
	None ID = iota

	MansionHall
	MansionRoom
	MansionStairs
	MansionClockwork

	ShipCorridor
	ShipCockpit
	ShipEngine
	ShipSpace
	ShipCargo

	KingdomMeadow
	KingdomCastle
	KingdomForest
	KingdomCave
	KingdomSpring

	end
)

// Count は背景の数。有効な番号は 1 から Count まで。
const Count = int(end) - 1

// Info は背景1つの説明。
type Info struct {
	ID   ID
	Name string
	Mood string // 雰囲気の短い説明
}

// Valid は、id が一覧にある背景かどうかを返す。
func (id ID) Valid() bool { return id > None && id < end }

// List は、選べる背景のすべてを番号順に返す。
func List() []Info {
	return []Info{
		{MansionHall, "洋館の広間", "止まった柱時計と霧の窓。静かで不気味"},
		{MansionRoom, "洋館の部屋", "本棚とろうそくの明かり。古びて親密"},
		{MansionStairs, "石の階段", "暗い石壁と細い明かり。冷たく、追いつめられる"},
		{MansionClockwork, "時計塔の機械室", "大きな文字盤と歯車。夜明け前の緊張"},
		{ShipCorridor, "宇宙船の通路", "赤い非常灯がつづく。孤独と危険"},
		{ShipCockpit, "操縦室", "計器の光と窓の星雲。見通しと決断"},
		{ShipEngine, "機関室", "炉の熱い光と太い管。力強く、あぶない"},
		{ShipSpace, "宇宙空間", "星の海と船の外壁。広く、心細い"},
		{ShipCargo, "貨物室", "脈うつ青い結晶。神秘と発見"},
		{KingdomMeadow, "灰色の花畑", "色をなくした花と二つの月。さびしく、おだやか"},
		{KingdomCastle, "谷と城", "石橋の先の城。旅と、行く手の重さ"},
		{KingdomForest, "ささやきの森", "太い木々と差しこむ光。迷いと秘密"},
		{KingdomCave, "氷の洞くつ", "青い氷とつらら。冷たく、神聖"},
		{KingdomSpring, "塔の泉", "浮かぶ水の玉と柱。奇跡と結びの時"},
	}
}
