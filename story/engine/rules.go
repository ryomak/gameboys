package engine

// 物語の規則。数値はすべてここで決める。
const (
	// SceneCount は場面の数。最後の場面の選択を終えると、必ず結末になる。
	SceneCount = 10

	// StatMin と StatMax は、体力と信頼の範囲。
	StatMin = 0
	StatMax = 10

	StartHealth = 7
	StartTrust  = 5

	// MaxChange は、1回の選択で体力と信頼がそれぞれ変わる量の上限。
	MaxChange = 3

	// MaxItems は、同時に持てる物の数。
	MaxItems = 5
)

// 結末を分ける境目。
const (
	highTrust     = 8
	lowTrust      = 2
	manyWounds    = 3
	manyTreasures = 3
)

// Ending は結末の種類。
type Ending string

const (
	EndingFallen    Ending = "fallen"    // 力尽きる
	EndingSacrifice Ending = "sacrifice" // 傷を重ねて、信頼に応える
	EndingBond      Ending = "bond"      // 絆を結ぶ
	EndingAlone     Ending = "alone"     // 信頼を失い、ひとりになる
	EndingTreasure  Ending = "treasure"  // 多くの物を持ち帰る
	EndingReturn    Ending = "return"    // 静かに帰る
)

// Endings は、結末の種類のすべてを返す。依頼では並びの番号で送るので、足すときは後ろに加える。
func Endings() []Ending {
	return []Ending{EndingFallen, EndingSacrifice, EndingBond, EndingAlone, EndingTreasure, EndingReturn}
}

// Ending は、最終状態と道のりから結末を決める。まだ終わっていなければ false を返す。
func (s State) Ending() (Ending, bool) {
	if !s.Finished() {
		return "", false
	}
	switch {
	case s.health == StatMin:
		return EndingFallen, true
	case s.trust >= highTrust && s.wounds() >= manyWounds:
		return EndingSacrifice, true
	case s.trust >= highTrust:
		return EndingBond, true
	case s.trust <= lowTrust:
		return EndingAlone, true
	case len(s.items) >= manyTreasures:
		return EndingTreasure, true
	default:
		return EndingReturn, true
	}
}

// wounds は、体力を減らす選択をした回数を返す。
func (s State) wounds() int {
	n := 0
	for _, e := range s.journey {
		if e.Choice.Effect.Health < 0 {
			n++
		}
	}
	return n
}
