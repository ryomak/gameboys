// Package fusion は、2匹の合成で生まれるモンスターを決める規則と、試した合成の記録。
// 手持ちと預かり所の増減は roster が行う。
package fusion

import "github.com/ryomak/gameboys/monster/battle"

// recipes は、決まった組み合わせ。親の順番は問わない。
// 相棒は1匹しか選べないので、合成でだけ手に入る種類は、どの相棒で始めても作れるようにする。
var recipes = [...]struct{ a, b, child *battle.Species }{
	{&battle.Hidaneko, &battle.Watapoko, &battle.Mokuhitsuji},
	{&battle.Shizukurage, &battle.Watapoko, &battle.Mokuhitsuji},
	{&battle.Tsutamaru, &battle.Watapoko, &battle.Mokuhitsuji},
	{&battle.Soyosuzume, &battle.Tsuchikoron, &battle.Sunafukuro},
}

// Result は、a と b の合成で生まれる種類を返す。順番を入れ替えても同じになる。
// recipes にない組では、親のどちらかと同じ種類になる。
func Result(a, b *battle.Species) *battle.Species {
	for _, r := range recipes {
		if r.a == a && r.b == b || r.a == b && r.b == a {
			return r.child
		}
	}
	if prevails(a, b) {
		return a
	}
	return b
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

// Child は、a と b から生まれる個体を返す。moveA と moveB は、それぞれの親から受け継ぐ技。
// レベルは親の平均（切り捨て）、HP は満タンになる。
// 技は、受け継いだ技のあとに、種類の最初の技を MaxMoves まで足す。同じ技は1つにまとめる。
func Child(a, b battle.Monster, moveA, moveB battle.Move) battle.Monster {
	child := battle.NewMonster(Result(a.Species, b.Species), (a.Level+b.Level)/2)
	own := child.Moves
	child.Moves = []battle.Move{moveA}
	for _, m := range append([]battle.Move{moveB}, own...) {
		if !knows(child, m) {
			child, _ = child.Learn(m)
		}
	}
	return child
}

func knows(m battle.Monster, move battle.Move) bool {
	for _, known := range m.Moves {
		if known == move {
			return true
		}
	}
	return false
}
