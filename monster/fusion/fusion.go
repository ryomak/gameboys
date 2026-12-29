// Package fusion は、2匹の合成で生まれるモンスターを決める規則と、試した合成の記録。
// 手持ちと預かり所の増減は roster が行う。
package fusion

import "github.com/ryomak/gameboys/monster/battle"

// recipes は、決まった組み合わせ。one のどれかと other のどれかから child が生まれる。親の順番は問わない。
// 考え方は docs/README.md の「生まれる種類」にある。
var recipes = [...]struct {
	child      *battle.Species
	one, other []*battle.Species
}{
	{
		child: &battle.Mokuhitsuji,
		one:   []*battle.Species{&battle.Watapoko},
		other: []*battle.Species{&battle.Hidaneko, &battle.Akarimushi, &battle.Hiuchigame, &battle.Shizukurage, &battle.Kasagaeru, &battle.Tsuyuimori, &battle.Tsutamaru},
	},
	{
		child: &battle.Sunafukuro,
		one:   []*battle.Species{&battle.Soyosuzume, &battle.Soramonga, &battle.Kodamamori},
		other: []*battle.Species{&battle.Tsuchikoron, &battle.Nehorimogu, &battle.Kirayadori},
	},
	{
		child: &battle.Yugedanuki,
		one:   []*battle.Species{&battle.Hidaneko, &battle.Akarimushi, &battle.Hiuchigame},
		other: []*battle.Species{&battle.Shizukurage, &battle.Kasagaeru, &battle.Tsuyuimori},
	},
	{
		child: &battle.Hanajishi,
		one:   []*battle.Species{&battle.Soramonga, &battle.Kodamamori},
		other: []*battle.Species{&battle.Tsutamaru, &battle.Watapoko, &battle.Nemuridake, &battle.Kokedaruma},
	},
	{
		child: &battle.Dokiwani,
		one:   []*battle.Species{&battle.Hiuchigame, &battle.Yugedanuki},
		other: []*battle.Species{&battle.Tsuchikoron, &battle.Nehorimogu, &battle.Kirayadori},
	},
	{
		child: &battle.Dokiwani,
		one:   []*battle.Species{&battle.Kirayadori},
		other: []*battle.Species{&battle.Hidaneko, &battle.Akarimushi},
	},
	{
		child: &battle.Nijitobi,
		one:   []*battle.Species{&battle.Kodamamori},
		other: []*battle.Species{&battle.Shizukurage, &battle.Kasagaeru, &battle.Tsuyuimori, &battle.Mokuhitsuji},
	},
	{
		child: &battle.Nijitobi,
		one:   []*battle.Species{&battle.Tsuyuimori},
		other: []*battle.Species{&battle.Soyosuzume, &battle.Soramonga, &battle.Sunafukuro},
	},
	{
		child: &battle.Okakujira,
		one:   []*battle.Species{&battle.Mokuhitsuji, &battle.Hanajishi},
		other: []*battle.Species{&battle.Tsuchikoron, &battle.Nehorimogu, &battle.Kirayadori, &battle.Dokiwani},
	},
	{
		child: &battle.Noroshika,
		one:   []*battle.Species{&battle.Sunafukuro},
		other: []*battle.Species{&battle.Hidaneko, &battle.Akarimushi, &battle.Hiuchigame, &battle.Yugedanuki},
	},
	{
		child: &battle.Noroshika,
		one:   []*battle.Species{&battle.Yugedanuki},
		other: []*battle.Species{&battle.Soyosuzume, &battle.Soramonga, &battle.Kodamamori},
	},
}

// Result は、a と b の合成で生まれる種類を返す。順番を入れ替えても同じになる。
// recipes にない組では、親のどちらかと同じ種類になる。
func Result(a, b *battle.Species) *battle.Species {
	for _, r := range recipes {
		if contains(r.one, a) && contains(r.other, b) || contains(r.one, b) && contains(r.other, a) {
			return r.child
		}
	}
	if prevails(a, b) {
		return a
	}
	return b
}

func contains(group []*battle.Species, s *battle.Species) bool {
	for _, member := range group {
		if member == s {
			return true
		}
	}
	return false
}

// prevails は、a が b より優先されるかを返す。属性が有利なほう、能力の合計が高いほう、名前の順で先のほう、の順に決める。
func prevails(a, b *battle.Species) bool {
	switch a.Element.Against(b.Element) {
	case battle.Strong:
		return true
	case battle.Weak:
		return false
	}
	if x, y := total(a.Base), total(b.Base); x != y {
		return x > y
	}
	return a.Name < b.Name
}

func total(s battle.Stats) int {
	return s.MaxHP + s.Attack + s.Defense + s.Speed
}

// ChildLevel は、a と b から生まれる個体のレベルを返す。親の平均で、小数点以下は切り捨てる。
func ChildLevel(a, b battle.Monster) int {
	return (a.Level + b.Level) / 2
}

// Child は、a と b から生まれる個体を返す。moveA と moveB は、それぞれの親から受け継ぐ技。
// レベルは ChildLevel、HP は満タンになる。
// 技は、受け継いだ技のあとに、種類の最初の技を MaxMoves まで足す。同じ技は1つにまとめる。
func Child(a, b battle.Monster, moveA, moveB battle.Move) battle.Monster {
	child := battle.NewMonster(Result(a.Species, b.Species), ChildLevel(a, b))
	own := child.Moves
	child.Moves = []battle.Move{moveA}
	for _, m := range append([]battle.Move{moveB}, own...) {
		if !child.Knows(m) {
			child, _ = child.Learn(m)
		}
	}
	return child
}
