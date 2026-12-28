// Package roster は、プレイヤーのモンスターを、手持ちと預かり所に分けて管理する。
package roster

import "github.com/ryomak/gameboys/monster/battle"

const (
	// MaxParty は、手持ちの上限。
	MaxParty = 4
	// MaxStorage は、預かり所の上限。セーブの容量の見積もりは docs/README.md にある。
	MaxStorage = 30
)

// Roster は、プレイヤーのモンスター。どの操作も元の Roster を変えず、断ったときは元のまま返す。
type Roster struct {
	Party   []battle.Monster
	Storage []battle.Monster
}

// Place は、個体のいる場所。加えた個体の行き先と、合成の親の指定に使う。
// Nowhere は、どこにも加えなかったことを表し、親の指定には使えない。
type Place uint8

const (
	Nowhere Place = iota
	InParty
	InStorage
)

// HasRoom は、もう1匹加えられるかを返す。
func (r Roster) HasRoom() bool {
	return len(r.Party) < MaxParty || len(r.Storage) < MaxStorage
}

// Add は m を手持ちに加える。手持ちがいっぱいなら預かり所に、どちらもいっぱいならどこにも加えない。
func (r Roster) Add(m battle.Monster) (Roster, Place) {
	switch {
	case len(r.Party) < MaxParty:
		r.Party = with(r.Party, m)
		return r, InParty
	case len(r.Storage) < MaxStorage:
		r.Storage = with(r.Storage, m)
		return r, InStorage
	}
	return r, Nowhere
}

// AfterBattle は、r.Party で始めた戦闘の結果を映した Roster と、捕まえた個体の行き先を返す。
// 手持ちの HP、経験値、レベル、能力、技は、b が持つ値になる。捕まえていなければ、行き先は Nowhere。
func (r Roster) AfterBattle(b battle.Battle) (Roster, Place) {
	members := b.Parties[battle.Player].Members
	r.Party = make([]battle.Monster, len(members))
	for i, c := range members {
		r.Party[i] = c.Monster
	}
	if !b.Caught {
		return r, Nowhere
	}
	return r.Add(b.Parties[battle.Enemy].Current().Monster)
}

// Rested は、手持ちの全員の HP を満タンにした Roster を返す。
func (r Roster) Rested() Roster {
	r.Party = with(r.Party)
	for i := range r.Party {
		r.Party[i].HP = r.Party[i].Stats.MaxHP
	}
	return r
}

// Deposit は、手持ちの index 番を預かり所の最後に預ける。
// 預かり所がいっぱいのときと、手持ちに戦える個体が残らないときは断る。
func (r Roster) Deposit(index int) (Roster, bool) {
	if !inRange(r.Party, index) || len(r.Storage) >= MaxStorage {
		return r, false
	}
	party := without(r.Party, index)
	if !canFight(party) {
		return r, false
	}
	return Roster{Party: party, Storage: with(r.Storage, r.Party[index])}, true
}

// Withdraw は、預かり所の index 番を手持ちの最後に加える。手持ちがいっぱいのときは断る。
func (r Roster) Withdraw(index int) (Roster, bool) {
	if !inRange(r.Storage, index) || len(r.Party) >= MaxParty {
		return r, false
	}
	return Roster{Party: with(r.Party, r.Storage[index]), Storage: without(r.Storage, index)}, true
}

// Swap は、手持ちの party 番と預かり所の storage 番を入れ替える。どちらもいっぱいでも使える。
// 手持ちに戦える個体が残らないときは断る。
func (r Roster) Swap(party, storage int) (Roster, bool) {
	if !inRange(r.Party, party) || !inRange(r.Storage, storage) {
		return r, false
	}
	swapped := Roster{Party: with(r.Party), Storage: with(r.Storage)}
	swapped.Party[party], swapped.Storage[storage] = r.Storage[storage], r.Party[party]
	if !canFight(swapped.Party) {
		return r, false
	}
	return swapped, true
}

// Reorder は、手持ちの a 番と b 番の順番を入れ替える。
func (r Roster) Reorder(a, b int) (Roster, bool) {
	if !inRange(r.Party, a) || !inRange(r.Party, b) {
		return r, false
	}
	r.Party = with(r.Party)
	r.Party[a], r.Party[b] = r.Party[b], r.Party[a]
	return r, true
}

// WithMember は、手持ちの index 番を m に置き換えた Roster を返す。
func (r Roster) WithMember(index int, m battle.Monster) Roster {
	r.Party = with(r.Party)
	r.Party[index] = m
	return r
}

func canFight(party []battle.Monster) bool {
	for _, m := range party {
		if !m.Fainted() {
			return true
		}
	}
	return false
}

func inRange(monsters []battle.Monster, index int) bool {
	return index >= 0 && index < len(monsters)
}

// with は、monsters の複製に added を足して返す。
func with(monsters []battle.Monster, added ...battle.Monster) []battle.Monster {
	copied := make([]battle.Monster, 0, len(monsters)+len(added))
	return append(append(copied, monsters...), added...)
}

// without は、monsters の複製から index 番を除いて返す。
func without(monsters []battle.Monster, index int) []battle.Monster {
	return with(monsters[:index], monsters[index+1:]...)
}
