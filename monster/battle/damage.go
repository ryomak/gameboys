package battle

import "github.com/ryomak/gameboys/common/math"

// 不利を 1 倍とし、整数の倍率だけで表す。割り算の切り捨てで、相性やレベルの差が消えないようにするため。
var affinityScale = [...]int{Weak: 1, Normal: 2, Strong: 4}

// maxBonusPercent は、乱数で増えるダメージの上限。
// 相性の倍率の差（2倍）より小さいので、乱数で相性の順序は入れ替わらない。
const maxBonusPercent = 15

// Damage は、技が与えるダメージを返す。レベルが 1 以上なら、必ず 1 以上になる。
func Damage(attacker, target Monster, move Move, rng *math.Source) int {
	base := attacker.Level + move.Power*attacker.Stats.Attack/target.Stats.Defense
	scaled := base * affinityScale[move.Element.Against(target.Species.Element)]
	return scaled * (100 + rng.Intn(maxBonusPercent+1)) / 100
}
