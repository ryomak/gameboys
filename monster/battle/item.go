package battle

import "strconv"

// Item は道具の種類。
type Item uint8

const (
	CatchBell Item = iota // 野生のモンスターを捕まえる
	HealBerry             // HP を HealAmount 回復する
	CureHerb              // 状態の異常を治す
	itemCount
)

var itemNames = [itemCount]string{
	CatchBell: "なかよしのすず",
	HealBerry: "いやしのみ",
	CureHerb:  "すっきりそう",
}

// Items は、すべての道具。
var Items = [...]Item{CatchBell, HealBerry, CureHerb}

// Name は、画面に出す名前を返す。
func (i Item) Name() string {
	return itemNames[i]
}

var itemDescriptions = [itemCount]string{
	CatchBell: "野生のモンスターを捕まえる",
	HealBerry: "HPを" + strconv.Itoa(HealAmount) + "回復する",
	CureHerb:  "戦いの中で、どくやしびれを治す",
}

// Description は、画面に出す1行の説明を返す。
func (i Item) Description() string {
	return itemDescriptions[i]
}

const (
	// HealAmount は、HealBerry で回復する HP。
	HealAmount = 40
	// MaxItems は、1種類の道具を持てる数の上限。
	MaxItems = 99
)

// Bag は、持っている道具の個数。Item で引く。
type Bag [itemCount]int

// Add は、道具を n 個足した Bag を返す。n は 0 以上。上限を超えるときは、足さずに false を返す。
func (b Bag) Add(item Item, n int) (Bag, bool) {
	if b[item]+n > MaxItems {
		return b, false
	}
	b[item] += n
	return b, true
}

// useful は、道具を c に使うと効果があるかを返す。
func (i Item) useful(c Combatant) bool {
	switch i {
	case HealBerry:
		return !c.Fainted() && c.HP < c.Stats.MaxHP
	case CureHerb:
		return c.Ailment != Healthy
	}
	return false
}

// UsableOutsideBattle は、戦闘の外で使える道具かを返す。
// 状態の異常は戦闘の外に残らないので、CureHerb は使えない。
func (i Item) UsableOutsideBattle() bool {
	return i == HealBerry
}

// UseOn は、戦闘の外で m に道具を使った個体を返す。使えない道具か、効果がなければ、m と false を返す。
func (i Item) UseOn(m Monster) (Monster, bool) {
	if !i.UsableOutsideBattle() || !i.useful(Combatant{Monster: m}) {
		return m, false
	}
	return m.eatBerry(), true
}

func (m Monster) eatBerry() Monster {
	m.HP = min(m.HP+HealAmount, m.Stats.MaxHP)
	return m
}
