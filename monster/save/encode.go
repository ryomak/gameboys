package save

import (
	"encoding/binary"
	"hash/crc32"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/roster"
)

const (
	magic   = "MNST"
	version = 2

	// 先頭の部分。版が変わっても、この並びは変えない。
	versionAt  = 4
	sizeAt     = 6
	checksumAt = 8
	headerSize = 12

	// 種類と道具を足しても大きさが変わらないよう、余りを持たせた数。
	speciesSlots = 32
	itemSlots    = 16
	pairSlots    = speciesSlots * (speciesSlots + 1) / 2

	monsterSlots  = roster.MaxParty + roster.MaxStorage
	v1MonsterSize = 6 + 2*battle.MaxMoves
	monsterSize   = v1MonsterSize + 5
	fixedSize     = 7 + 4 + itemSlots + speciesSlots/8 + 2

	v1Size = headerSize + fixedSize + monsterSlots*v1MonsterSize + pairSlots*2

	// Size は、保存するバイト列の大きさ。中身によらず同じになる。
	Size = headerSize + fixedSize + 1 + monsterSlots*monsterSize + pairSlots*2
)

var order = binary.LittleEndian

// Encode は、d を Size バイトに変換する。
func Encode(d Data) []byte {
	pairs := d.Record.TriedPairs()

	b := make([]byte, headerSize, Size)
	b = append(b, byte(d.Position.Map), byte(d.Position.X), byte(d.Position.Y), byte(d.Facing),
		byte(d.Wins)|d.Rematches<<4, byte(len(d.Roster.Party)), byte(len(d.Roster.Storage)))
	b = order.AppendUint32(b, uint32(d.Money))
	var items [itemSlots]byte
	for i, n := range d.Bag {
		items[i] = byte(n)
	}
	b = append(b, items[:]...)
	var found uint32
	for id, s := range species {
		if d.Record.Found(s) {
			found |= 1 << id
		}
	}
	b = order.AppendUint32(b, found)
	b = order.AppendUint16(b, uint16(len(pairs)))
	b = append(b, d.MetMentors)
	for _, m := range d.Roster.Party {
		b = appendMonster(b, m)
	}
	for _, m := range d.Roster.Storage {
		b = appendMonster(b, m)
	}
	unused := monsterSlots - len(d.Roster.Party) - len(d.Roster.Storage)
	b = append(b, make([]byte, unused*monsterSize)...)
	for _, p := range pairs {
		b = append(b, speciesID(p.A), speciesID(p.B))
	}
	b = b[:Size]

	copy(b, magic)
	order.PutUint16(b[versionAt:], version)
	order.PutUint16(b[sizeAt:], Size)
	order.PutUint32(b[checksumAt:], checksum(b))
	return b
}

// appendMonster は、m を monsterSize バイトにして加える。
func appendMonster(b []byte, m battle.Monster) []byte {
	b = append(b, speciesID(m.Species), byte(m.Level))
	b = order.AppendUint16(b, uint16(m.HP))
	b = order.AppendUint16(b, uint16(m.Exp))
	for i := 0; i < battle.MaxMoves; i++ {
		owner, slot := byte(noSpecies), byte(emptySlot)
		if i < len(m.Moves) {
			owner, slot = moveID(m.Species, m.Moves[i])
		}
		b = append(b, owner, slot)
	}
	delta := m.GrowthDelta()
	return append(b, byte(m.Mentor), byte(delta.MaxHP), byte(delta.Attack), byte(delta.Defense), byte(delta.Speed))
}

// checksum は、検査値の欄を除いた b の CRC-32 を返す。
func checksum(b []byte) uint32 {
	// crc32 の関数は、初回に 8KB の表をヒープに作って残す。GBA のメモリに余裕がないので使わない。
	sum := ^uint32(0)
	for _, part := range [...][]byte{b[:checksumAt], b[headerSize:]} {
		for _, v := range part {
			sum = crc32.IEEETable[byte(sum)^v] ^ sum>>8
		}
	}
	return ^sum
}
