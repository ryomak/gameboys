package battle

// Stat は、戦闘中に上げ下げできる能力。
type Stat uint8

const (
	AttackStat Stat = iota
	DefenseStat
	SpeedStat
	statCount
)

// 能力の変化の下限と上限。
const (
	MinStage = -2
	MaxStage = 2
)

// 段階ごとの能力の倍率（%）。MinStage から順に並べる。
var stagePercent = [MaxStage - MinStage + 1]int{50, 75, 100, 150, 200}

// Stages は、能力の変化の段階。Stat で引く。0 が変化なし。
type Stages [statCount]int

func (s Stages) percent(stat Stat) int {
	return stagePercent[s[stat]-MinStage]
}

// Ailment は状態の異常。1匹がかかるのは、同時に1つまで。
type Ailment uint8

const (
	Healthy  Ailment = iota
	Poisoned         // どく。ターンの終わりに HP が減る
	Numbed           // しびれ。技を使えないことがある
)

const (
	ailmentTurns       = 4
	poisonHPDivisor    = 8
	numbFailurePercent = 50
)
