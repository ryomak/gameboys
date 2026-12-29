package roster

import (
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/fusion"
)

// MinToFuse は、合成に要る手持ちと預かり所の合計。合成したあとに2匹以上残るようにする。
const MinToFuse = 3

// Parent は、合成に使う1匹と、受け継がせる技。
type Parent struct {
	Place Place // InParty か InStorage
	Index int   // Place の中の番号
	Move  int   // 受け継がせる技の番号
}

// FusionRefusal は、合成できない理由。
type FusionRefusal uint8

const (
	FusionAllowed  FusionRefusal = iota
	TooFewMonsters               // 手持ちと預かり所の合計が2匹以下
	NoSuchMonster                // いない個体を指している
	SameMonster                  // 同じ1匹を2回選んでいる
	NoSuchMove                   // 親が持っていない技を指している
)

// CanFuse は、合成できるだけの数がいるかを返す。親を選ぶ前に確かめられる。
func (r Roster) CanFuse() bool {
	return len(r.Party)+len(r.Storage) >= MinToFuse
}

// CheckFusion は、a と b を合成できるかを返す。
func (r Roster) CheckFusion(a, b Parent) FusionRefusal {
	switch {
	case !r.CanFuse():
		return TooFewMonsters
	case !inRange(r.At(a.Place), a.Index) || !inRange(r.At(b.Place), b.Index):
		return NoSuchMonster
	case a.Place == b.Place && a.Index == b.Index:
		return SameMonster
	case !r.hasMove(a) || !r.hasMove(b):
		return NoSuchMove
	}
	return FusionAllowed
}

// ChildPlace は、a と b から生まれた1匹が入る場所を返す。どちらかが手持ちにいれば手持ち、どちらも預かり所にいれば預かり所になる。
func ChildPlace(a, b Parent) Place {
	if a.Place == InParty || b.Place == InParty {
		return InParty
	}
	return InStorage
}

// Fuse は、a と b がいなくなり、生まれた1匹が ChildPlace の最後に加わった Roster を返す。
func (r Roster) Fuse(a, b Parent) (Roster, FusionRefusal) {
	if refusal := r.CheckFusion(a, b); refusal != FusionAllowed {
		return r, refusal
	}
	ma, mb := r.At(a.Place)[a.Index], r.At(b.Place)[b.Index]
	child := fusion.Child(ma, mb, ma.Moves[a.Move], mb.Moves[b.Move])
	fused := Roster{Party: r.remaining(InParty, a, b), Storage: r.remaining(InStorage, a, b)}
	if ChildPlace(a, b) == InParty {
		fused.Party = append(fused.Party, child)
	} else {
		fused.Storage = append(fused.Storage, child)
	}
	return fused, FusionAllowed
}

// At は、p にいる個体を返す。
func (r Roster) At(p Place) []battle.Monster {
	switch p {
	case InParty:
		return r.Party
	case InStorage:
		return r.Storage
	}
	return nil
}

// hasMove は、p の指す個体が、p の指す技を持っているかを返す。個体はいるものとする。
func (r Roster) hasMove(p Parent) bool {
	moves := r.At(p.Place)[p.Index].Moves
	return p.Move >= 0 && p.Move < len(moves)
}

// remaining は、place にいる個体の複製から、a と b を除いて返す。
func (r Roster) remaining(place Place, a, b Parent) []battle.Monster {
	var left []battle.Monster
	for i, m := range r.At(place) {
		if (a.Place == place && a.Index == i) || (b.Place == place && b.Index == i) {
			continue
		}
		left = append(left, m)
	}
	return left
}
