package battle

import "github.com/ryomak/gameboys/common/math"

// NewRivalBattle は、モンスターを順に出す相手との戦闘を返す。捕まえることも逃げることもできない。
// 相手の行動は RivalAction で、倒れた個体の代わりは SendNext で決める。
func NewRivalBattle(player, rival []Monster, bag Bag) Battle {
	b := NewBattle(player, rival)
	b.Bag = bag
	return b
}

// SendNext は、相手の場の個体がひんしなら、手持ちの順で次に戦える個体を場に出す。
// 代わりが要らなければ、b と空の出来事を返す。
func (b Battle) SendNext() (Battle, []Event) {
	for i := range b.Parties[Enemy].Members {
		if b.Parties[Enemy].CanSwitchTo(i) {
			return b.Replace(Enemy, i)
		}
	}
	return b, nil
}

// 技の選ばれやすさ。値の比が、選ぶ確率の比になる。
const (
	finishingWeight = 24 // 必ず倒せる攻撃
	supportWeight   = 3  // 効果のある補助
)

var affinityWeight = [...]int{Weak: 1, Normal: 4, Strong: 12}

// RivalAction は、相性と両者の状況を見て、相手が使う技を選ぶ。
// いつも同じ技だと先を読めてしまうので、よい技ほど選びやすくするだけにする。
// 場の個体は、攻撃の技を1つ以上持っていること。
func (b Battle) RivalAction(rng *math.Source) Action {
	user, target := b.Parties[Enemy].Current(), b.Parties[Player].Current()
	weights, total := make([]int, len(user.Moves)), 0
	for i, move := range user.Moves {
		weights[i] = moveWeight(user, target, move)
		total += weights[i]
	}
	roll, index := rng.Intn(total), 0
	for roll >= weights[index] {
		roll -= weights[index]
		index++
	}
	return Action{Kind: UseMove, Index: index}
}

func moveWeight(user, target Combatant, move Move) int {
	switch {
	case move.Power > 0 && damageBeforeBonus(user, target, move) >= target.HP:
		return finishingWeight
	case move.Power > 0:
		return affinityWeight[move.Element.Against(target.Species.Element)]
	case move.StageChange > 0 && user.Stages[move.Stat] < MaxStage,
		move.StageChange < 0 && target.Stages[move.Stat] > MinStage,
		move.Inflicts != Healthy && target.Ailment == Healthy:
		return supportWeight
	}
	return 0
}
