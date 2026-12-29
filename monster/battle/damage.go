package battle

import "github.com/ryomak/gameboys/common/math"

// 不利を 1 倍とし、整数の倍率だけで表す。割り算の切り捨てで、相性やレベルの差が消えないようにするため。
var affinityScale = [...]int{Weak: 1, Normal: 2, Strong: 4}

// maxBonusPercent は、乱数で増えるダメージの上限。
// 相性の倍率の差（2倍）より小さいので、乱数で相性の順序は入れ替わらない。
const maxBonusPercent = 15

// Damage は、攻撃の技が与えるダメージを返す。レベルが 1 以上なら、必ず 1 以上になる。
func Damage(attacker, target Combatant, move Move, rng *math.Source) int {
	return damageBeforeBonus(attacker, target, move) * (100 + rng.Intn(maxBonusPercent+1)) / 100
}

// damageBeforeBonus は、乱数で増える前のダメージを返す。Damage はこれより小さくならない。
func damageBeforeBonus(attacker, target Combatant, move Move) int {
	attack := attacker.Stats.Attack * attacker.Stages.percent(AttackStat)
	defense := target.Stats.Defense * target.Stages.percent(DefenseStat)
	base := attacker.Level + move.Power*attack/defense
	return base * affinityScale[move.Element.Against(target.Species.Element)]
}
