package battle

type Mentor uint8

const (
	NoMentor Mentor = iota
	Gou
	Iwa
	Haya
	MentorCount
)

var mentors = [...]struct {
	name, description string
	delta             Stats
}{
	NoMentor: {"なし", "ふつうの そだちかた", Stats{}},
	Gou:      {"ゴウ", "こうげきが のびやすく ぼうぎょが のびにくい", Stats{Attack: 1, Defense: -1}},
	Iwa:      {"イワ", "HPと ぼうぎょが のびやすく こうげきと すばやさが のびにくい", Stats{MaxHP: 2, Attack: -1, Defense: 1, Speed: -1}},
	Haya:     {"ハヤ", "すばやさが のびやすく HPが のびにくい", Stats{MaxHP: -2, Speed: 1}},
}

func (m Mentor) Name() string {
	return mentors[m].name
}

func (m Mentor) Description() string {
	return mentors[m].description
}

func (m Monster) WithMentor(mentor Mentor) Monster {
	m.Mentor = mentor
	return m
}

func (m Monster) GrowthDelta() Stats {
	return m.growthDelta
}

// RestoreGrowth は、保存した伸びの差が今のレベルまでに生じ得るか確かめ、能力を復元する。
func (m Monster) RestoreGrowth(mentor Mentor, delta Stats) (Monster, bool) {
	if mentor >= MentorCount || delta.Defense != -delta.Attack || delta.MaxHP != -2*delta.Speed {
		return Monster{}, false
	}
	// 攻撃の差はゴウの回数からイワの回数を引いた値。素早さの差もハヤとイワで同様。
	// 3人の回数がすべて非負になる最小のイワの回数で調べる。
	iwa := max(0, -delta.Attack, -delta.Speed)
	gou, haya := delta.Attack+iwa, delta.Speed+iwa
	if gou+iwa+haya > m.Level-1 {
		return Monster{}, false
	}
	m.Mentor, m.growthDelta = mentor, delta
	m.Stats = m.Species.statsAt(m.Level).add(delta)
	return m, true
}
