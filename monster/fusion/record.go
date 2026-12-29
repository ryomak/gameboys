package fusion

import (
	"slices"

	"github.com/ryomak/gameboys/monster/battle"
)

// Record は、見つけた種類と、試した組み合わせの記録。どの操作も元の Record を変えない。
type Record struct {
	found []*battle.Species
	tried []Pair
}

// Pair は、合成を試した2種。A が先に選んだ親。
type Pair struct{ A, B *battle.Species }

// RestoreRecord は、保存しておいた found と tried から Record を作る。どちらも重なりがないこと。
// tried の親と、生まれた種類は、found に入れておく。
func RestoreRecord(found []*battle.Species, tried []Pair) Record {
	return Record{found: slices.Clone(found), tried: slices.Clone(tried)}
}

// Find は、s を見つけた種類に加えた Record を返す。
func (r Record) Find(s *battle.Species) Record {
	if r.Found(s) {
		return r
	}
	r.found = append(append([]*battle.Species(nil), r.found...), s)
	return r
}

// Found は、s を見つけたかを返す。
func (r Record) Found(s *battle.Species) bool {
	for _, f := range r.found {
		if f == s {
			return true
		}
	}
	return false
}

// Try は、a と b の合成を試したことを加えた Record を返す。親の2種と、生まれた種類も見つけたことになる。
func (r Record) Try(a, b *battle.Species) Record {
	r = r.Find(a).Find(b).Find(Result(a, b))
	if r.Tried(a, b) {
		return r
	}
	r.tried = append(append([]Pair(nil), r.tried...), Pair{a, b})
	return r
}

// Tried は、a と b の合成を試したかを返す。順番は問わない。
func (r Record) Tried(a, b *battle.Species) bool {
	for _, p := range r.tried {
		if p == (Pair{a, b}) || p == (Pair{b, a}) {
			return true
		}
	}
	return false
}

// TriedPairs は、試した組み合わせを、はじめて試した順に返す。
func (r Record) TriedPairs() []Pair {
	return append([]Pair(nil), r.tried...)
}
