package battle

// CatchChanceScale は、CatchChance の分母。
// 乱数の範囲と同じにし、余りの偏りで実際の確率がずれないようにする。
const CatchChanceScale = 1 << 16

// CatchChance は、CatchBell で m を捕まえられる確率を、CatchChanceScale を分母とする値で返す。
// HP がほぼ 0 なら種類の CatchRate %、満タンならその 1/3 で、間は HP に比例して変わる。
func CatchChance(m Monster) int {
	weight := int64(3*m.Stats.MaxHP - 2*m.HP)
	// GBA の int は 32 ビットで、途中の積があふれるので int64 で計算する。
	return int(CatchChanceScale * int64(m.Species.CatchRate) * weight / (100 * 3 * int64(m.Stats.MaxHP)))
}
