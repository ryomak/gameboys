package battle

type Mentor uint8

const (
	NoMentor Mentor = iota
	Gou
	Iwa
	Haya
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
