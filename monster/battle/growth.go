package battle

const (
	// MaxLevel は、経験値で上がるレベルの上限。
	MaxLevel = 50
	// MaxMoves は、1匹が覚えていられる技の数。
	MaxMoves = 4

	hpPerLevel   = 6
	statPerLevel = 2
)

// Lesson は、Level に上がったときに覚える技。
type Lesson struct {
	Level int
	Move  Move
}

// ExpToNext は、level から次のレベルに上がるのに必要な経験値を返す。
func ExpToNext(level int) int {
	return 2*level*level + 10
}

func (s Stats) add(other Stats) Stats {
	return Stats{
		MaxHP:   s.MaxHP + other.MaxHP,
		Attack:  s.Attack + other.Attack,
		Defense: s.Defense + other.Defense,
		Speed:   s.Speed + other.Speed,
	}
}

func (s *Species) statsAt(level int) Stats {
	return Stats{
		MaxHP:   s.Base.MaxHP + hpPerLevel*level,
		Attack:  s.Base.Attack + statPerLevel*level,
		Defense: s.Base.Defense + statPerLevel*level,
		Speed:   s.Base.Speed + statPerLevel*level,
	}
}

// MovesLearned は、before から after にレベルが上がったときに覚える技を、覚える順に返す。
func (s *Species) MovesLearned(before, after int) []Move {
	var moves []Move
	for _, l := range s.Learnset {
		if before < l.Level && l.Level <= after {
			moves = append(moves, l.Move)
		}
	}
	return moves
}

// GainExp は、経験値を得た個体を返す。レベルが上がると、最大 HP が増えた分だけ HP も増える。
// 技は増えない。覚える技は MovesLearned で分かる。ひんしの個体には使わない。
func (m Monster) GainExp(exp int) Monster {
	if m.Level >= MaxLevel {
		return m
	}
	m.Exp += exp
	for m.Level < MaxLevel && m.Exp >= ExpToNext(m.Level) {
		m.Exp -= ExpToNext(m.Level)
		m.Level++
		m.growthDelta = m.growthDelta.add(mentors[m.Mentor].delta)
	}
	if m.Level == MaxLevel {
		m.Exp = 0
	}
	stats := m.Species.statsAt(m.Level).add(m.growthDelta)
	m.HP += stats.MaxHP - m.Stats.MaxHP
	m.Stats = stats
	return m
}

// NewTrainedMonster は、level までに覚える技も、MaxMoves に収まるだけ順に覚えた個体を返す。
func NewTrainedMonster(s *Species, level int) Monster {
	m := NewMonster(s, level)
	for _, move := range s.MovesLearned(0, level) {
		m, _ = m.Learn(move)
	}
	return m
}

// Knows は、move を覚えているかを返す。
func (m Monster) Knows(move Move) bool {
	for _, known := range m.Moves {
		if known == move {
			return true
		}
	}
	return false
}

// Learn は、技を1つ加えた個体を返す。技が MaxMoves あるときは断る。
func (m Monster) Learn(move Move) (Monster, bool) {
	if len(m.Moves) >= MaxMoves {
		return m, false
	}
	m.Moves = append(append([]Move(nil), m.Moves...), move)
	return m, true
}

// ReplaceMove は、index 番の技を忘れて move を覚えた個体を返す。
// 攻撃の技が1つもなくなるときは、野生に勝てなくなるので断る。
func (m Monster) ReplaceMove(index int, move Move) (Monster, bool) {
	moves := append([]Move(nil), m.Moves...)
	moves[index] = move
	for _, kept := range moves {
		if kept.Power > 0 {
			m.Moves = moves
			return m, true
		}
	}
	return m, false
}

// ExpFor は、終わった戦闘で Player の手持ちの member 番に入る経験値を返す。
// 勝つか捕まえたときに、場に出て倒れなかった全員に同じ値が入る。
func (b Battle) ExpFor(member int) int {
	winner, decided := b.Winner()
	won := decided && winner == Player
	m := b.Parties[Player].Members[member]
	if !(won || b.Caught) || !m.Fought || m.Fainted() {
		return 0
	}
	exp := 0
	for _, m := range b.Parties[Enemy].Members {
		exp += m.Species.ExpYield * m.Level
	}
	return exp
}
