// Package save は、遊んだ状態を、セーブ用のバイト列に変換し、復元する。
// SRAM には触れない。形式の表は docs/README.md の「セーブの形式」にある。
package save

import (
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/fusion"
	"github.com/ryomak/gameboys/monster/roster"
)

// Data は、保存する状態。
type Data struct {
	Roster     roster.Roster
	Record     fusion.Record // 見つけた種類と、試した合成
	Bag        battle.Bag
	Money      int
	Wins       Wins
	Rematches  uint8 // 下位からナギ、シダ、ルリの再戦に勝った印
	MetMentors uint8 // 下位からゴウ、イワ、ハヤに会った印
	Position   field.Position
	Facing     field.Direction
}

// Wins は、第一部でどこまで勝ち進んだか。先へ進むには手前の相手に勝つ必要があり、
// 勝つ順番は決まっているので、勝った人数で表せる。
type Wins uint8

const (
	NoWins Wins = iota
	BeatGrasslandRival
	BeatForestRival
	BeatCaveRival
	BeatChampion
	winsCount
)

// opens は、id のマップに入れるところまで勝ち進んだかを返す。
// 条件は、game の Game.blocked と合わせる。
func (w Wins) opens(id field.MapID) bool {
	switch id {
	case field.Forest:
		return w >= BeatGrasslandRival
	case field.Cave:
		return w >= BeatForestRival
	case field.Tower:
		return w >= BeatChampion
	case field.Hall:
		return w >= BeatCaveRival
	}
	return true
}

// valid は、遊んでいて起こりうる状態かを返す。
// 1匹ずつの値と、図鑑、合成の記録は、復元するときに確かめる。
func (d Data) valid() bool {
	for _, n := range d.Bag {
		if n > battle.MaxItems {
			return false
		}
	}
	return d.Money <= battle.MaxMoney &&
		d.Wins < winsCount &&
		d.MetMentors < 1<<(battle.MentorCount-1) &&
		(d.Rematches == 0 || d.Wins == BeatChampion && d.Rematches <= 7) &&
		d.Position.Standable() && d.Wins.opens(d.Position.Map) &&
		d.Facing < field.DirectionCount &&
		d.canWalk()
}

// canWalk は、手持ちに戦えるモンスターがいるかを返す。いない手持ちで歩くことはない。
func (d Data) canWalk() bool {
	for _, m := range d.Roster.Party {
		if !m.Fainted() {
			return true
		}
	}
	return false
}
