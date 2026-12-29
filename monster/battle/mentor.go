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

const mentorLimit = 2

// 旧セーブで上限を超えた差は残し、標準に近づく向きには動かせる。
func exceedsMentorLimit(current, step int) bool {
	next := current + step
	return (step > 0 && next > mentorLimit) || (step < 0 && next < -mentorLimit)
}

func (m Monster) nextGrowthDelta() Stats {
	d := m.growthDelta
	step := mentors[m.Mentor].delta
	if exceedsMentorLimit(d.Attack, step.Attack) {
		step.Attack, step.Defense = 0, 0
	}
	if exceedsMentorLimit(d.Speed, step.Speed) {
		step.Speed, step.MaxHP = 0, 0
	}
	return d.add(step)
}

func (m Monster) GrowthDelta() Stats {
	return m.growthDelta
}

// RestoreGrowth は、保存した伸びの差が今のレベルまでに生じ得るか確かめ、能力を復元する。
func (m Monster) RestoreGrowth(mentor Mentor, delta Stats) (Monster, bool) {
	if mentor >= MentorCount || delta.Defense != -delta.Attack || delta.MaxHP != -2*delta.Speed {
		return Monster{}, false
	}
	// 上限のなかった旧セーブも受け付ける。当時の攻撃の差はゴウの回数からイワの回数を引いた値。素早さの差もハヤとイワで同様。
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
