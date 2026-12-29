// Package battle は、モンスターと技のデータと、場に1匹ずつ出すターン制戦闘の計算。
// ハードウェアにも描画にも依存しない。
package battle

// Move は技。Power が 0 なら、ダメージを与えない補助の技。
// 補助の効果は必ず起きる。ただし、技のダメージで相手がひんしになったときは起きない。
type Move struct {
	Name         string
	Element      Element // 補助の効果には影響しない
	Power        int
	Stat         Stat    // StageChange で変わる能力
	StageChange  int     // 正なら使う側の能力が上がり、負なら相手の能力が下がる
	Inflicts     Ailment // 相手にかける異常
	Unobservable bool    // みやぶれない技
}

// Stats は能力。
type Stats struct {
	MaxHP   int
	Attack  int
	Defense int
	Speed   int
}

// Species はモンスターの種類。
type Species struct {
	Name        string
	Description string
	Element     Element
	Base        Stats // レベルによる成長を足す前の能力
	CatchRate   int   // 捕まえやすさ。1 以上 100 以下。CatchChance で使う
	ExpYield    int   // この種類を倒すか捕まえた側が得る経験値の、この種類のレベル1あたりの値
	Moves       []Move
	Learnset    []Lesson // レベルが上がると覚える技。Level の順に並べる
}

// Monster はモンスターの個体。
type Monster struct {
	Species *Species
	Level   int
	Exp     int // いまのレベルになってから得た経験値
	Stats   Stats
	HP      int
	Moves   []Move

	Mentor      Mentor
	growthDelta Stats // これまでのレベルアップで積み上げた標準の伸びとの差
}

// NewMonster は、HP が満タンで、種類の最初の技だけを覚えた個体を返す。level は 1 以上。
func NewMonster(s *Species, level int) Monster {
	stats := s.statsAt(level)
	return Monster{Species: s, Level: level, Stats: stats, HP: stats.MaxHP, Moves: s.Moves}
}

// Fainted は、ひんしかを返す。
func (m Monster) Fainted() bool {
	return m.HP == 0
}
