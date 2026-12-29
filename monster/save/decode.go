package save

import (
	"errors"
	"slices"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/fusion"
	"github.com/ryomak/gameboys/monster/roster"
)

type layout struct {
	size, items, party, storage, moves, stride int
	hasMentors                                 bool
}

var (
	// ErrNoSave は、まだ一度も保存していないことを表す。
	ErrNoSave = errors.New("save: no save data")
	// ErrBroken は、データが壊れているか、遊んでいて起こらない状態を含むことを表す。
	ErrBroken = errors.New("save: broken save data")
	// ErrVersion は、壊れてはいないが、この版では読めない形式であることを表す。
	ErrVersion = errors.New("save: unsupported version")
)

// Decode は、Encode で作ったバイト列から状態を復元する。b は Size より長くてもよく、余りは見ない。
// 復元できないときは、ErrNoSave、ErrBroken、ErrVersion のどれかを返す。
func Decode(b []byte) (Data, error) {
	if len(b) < headerSize {
		return Data{}, ErrBroken
	}
	if IsBlank(b[:headerSize]) {
		return Data{}, ErrNoSave
	}
	size := int(order.Uint16(b[sizeAt:]))
	v := order.Uint16(b[versionAt:])
	if string(b[:versionAt]) != magic || size < headerSize || size > len(b) {
		return Data{}, ErrBroken
	}
	b = b[:size]
	if checksum(b) != order.Uint32(b[checksumAt:]) {
		return Data{}, ErrBroken
	}
	var l layout
	switch v {
	case 1:
		l = layout{size: 1577, items: 16, party: 4, storage: 30, moves: 4, stride: 14}
	case version:
		l = layout{
			size: Size, items: itemSlots, party: roster.MaxParty, storage: roster.MaxStorage,
			moves: battle.MaxMoves, stride: monsterSize, hasMentors: true,
		}
	default:
		return Data{}, ErrVersion
	}
	if size != l.size {
		return Data{}, ErrBroken
	}
	d, ok := decodeBody(b[headerSize:], l)
	if !ok || !d.valid() {
		return Data{}, ErrBroken
	}
	if v == 1 && d.Wins == BeatChampion {
		return Data{}, ErrVersion
	}
	return d, nil
}

// IsBlank は、SRAM から読んだ範囲がすべて 0xFF か、すべて 0x00 かを返す。
func IsBlank(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	for _, v := range b {
		if v != b[0] {
			return false
		}
	}
	return b[0] == 0xFF || b[0] == 0x00
}

func decodeBody(b []byte, l layout) (Data, bool) {
	r := reader{b}
	var d Data
	d.Position = field.Position{Map: field.MapID(r.byte()), X: int(r.byte()), Y: int(r.byte())}
	d.Facing = field.Direction(r.byte())
	wins := r.byte()
	d.Wins, d.Rematches = Wins(wins&0x0f), wins>>4
	party, storage := int(r.byte()), int(r.byte())

	// GBA の int は 32bit なので、大きな値が負にならないよう、変換する前に確かめる。
	money := r.uint32()
	if money > battle.MaxMoney {
		return Data{}, false
	}
	d.Money = int(money)

	for i, n := range r.take(l.items) {
		if i < len(d.Bag) {
			d.Bag[i] = int(n)
		} else if n != 0 {
			return Data{}, false
		}
	}
	found, pairs := r.uint32(), int(r.uint16())

	if l.hasMentors {
		d.MetMentors = r.byte()
	}
	monsters := r.take((l.party + l.storage) * l.stride)
	var ok bool
	if d.Roster, ok = decodeRoster(monsters, party, storage, l); !ok {
		return Data{}, false
	}
	d.Record, ok = decodeRecord(found, r.rest, pairs)
	return d, ok
}

// decodeRoster は、手持ちの party 匹と、続く預かり所の storage 匹を読む。
func decodeRoster(b []byte, party, storage int, l layout) (roster.Roster, bool) {
	if party > l.party || storage > l.storage {
		return roster.Roster{}, false
	}
	monsters := make([]battle.Monster, party+storage)
	r := reader{b}
	for i := range monsters {
		m, ok := decodeMonster(r.take(l.stride), l)
		if !ok {
			return roster.Roster{}, false
		}
		monsters[i] = m
	}
	return roster.Roster{Party: monsters[:party:party], Storage: monsters[party:]}, true
}

func decodeMonster(b []byte, l layout) (battle.Monster, bool) {
	r := reader{b}
	s, known := speciesOf(r.byte())
	level, hp, exp := int(r.byte()), int(r.uint16()), int(r.uint16())
	if !known || level < 1 || level > battle.MaxLevel {
		return battle.Monster{}, false
	}
	m := battle.NewMonster(s, level)
	moves := r.take(2 * l.moves)
	if l.hasMentors {
		mentor := battle.Mentor(r.byte())
		delta := battle.Stats{MaxHP: r.signed(), Attack: r.signed(), Defense: r.signed(), Speed: r.signed()}
		var ok bool
		if m, ok = m.RestoreGrowth(mentor, delta); !ok {
			return battle.Monster{}, false
		}
	}
	if hp > m.Stats.MaxHP || exp >= battle.ExpToNext(level) || level == battle.MaxLevel && exp != 0 {
		return battle.Monster{}, false
	}
	m.HP, m.Exp = hp, exp
	var ok bool
	m.Moves, ok = decodeMoves(moves)
	return m, ok
}

// decodeMoves は、前から詰めて並ぶ技を読む。攻撃の技が1つもない、同じ技が2つあるなど、遊んでいて起こらない組は断る。
func decodeMoves(b []byte) ([]battle.Move, bool) {
	var moves []battle.Move
	attacks, ended := false, false
	for r := (reader{b}); len(r.rest) > 0; {
		owner, slot := r.byte(), r.byte()
		if owner == noSpecies && slot == emptySlot {
			ended = true
			continue
		}
		move, known := moveOf(owner, slot)
		if !known || ended || slices.Contains(moves, move) {
			return nil, false
		}
		moves = append(moves, move)
		attacks = attacks || move.Power > 0
	}
	return moves, attacks
}

// decodeRecord は、見つけた種類の印と、試した合成の count 組から、記録を作り直す。
// 生まれた種類が見つけた種類になければ、断らずに足す。合成の規則を変えたあとも、前のセーブを読めるようにするため。
// fusion.Record.Try で1組ずつ足すと、300組で2秒以上かかるので、確かめてからまとめて渡す。
func decodeRecord(found uint32, b []byte, count int) (fusion.Record, bool) {
	if found>>len(species) != 0 || count > len(b)/2 {
		return fusion.Record{}, false
	}
	pairs := make([]fusion.Pair, count)
	var tried [len(species)]uint32 // 親の番号ごとの、試した相手の印
	r := reader{b}
	for i := range pairs {
		first, second := r.byte(), r.byte()
		parentA, ok1 := speciesOf(first)
		parentB, ok2 := speciesOf(second)
		if !ok1 || !ok2 || tried[first]&(1<<second) != 0 {
			return fusion.Record{}, false
		}
		// 合成を試すと、親は見つけたことになる。
		if parents := uint32(1<<first | 1<<second); found&parents != parents {
			return fusion.Record{}, false
		}
		tried[first] |= 1 << second
		tried[second] |= 1 << first
		pairs[i] = fusion.Pair{A: parentA, B: parentB}
		found |= 1 << speciesID(fusion.Result(parentA, parentB))
	}
	var seen []*battle.Species
	for id, s := range species {
		if found&(1<<id) != 0 {
			seen = append(seen, s)
		}
	}
	return fusion.RestoreRecord(seen, pairs), true
}
