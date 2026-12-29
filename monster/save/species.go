package save

import (
	"slices"

	"github.com/ryomak/gameboys/monster/battle"
)

// species は、保存する種類の番号。並びの位置が番号になる。
// 前のセーブを読めるよう、並べ替えたり削ったりせず、最後に足す。
var species = [...]*battle.Species{
	&battle.Hidaneko, &battle.Shizukurage, &battle.Tsutamaru,
	&battle.Soyosuzume, &battle.Tsuchikoron, &battle.Watapoko,
	&battle.Akarimushi, &battle.Kasagaeru, &battle.Soramonga, &battle.Nehorimogu, &battle.Nemuridake,
	&battle.Hiuchigame, &battle.Tsuyuimori, &battle.Kodamamori, &battle.Kirayadori, &battle.Kokedaruma,
	&battle.Mokuhitsuji, &battle.Sunafukuro, &battle.Yugedanuki, &battle.Hanajishi,
	&battle.Dokiwani, &battle.Nijitobi, &battle.Okakujira, &battle.Noroshika,
}

// speciesID は s の番号を返す。
func speciesID(s *battle.Species) byte {
	return byte(slices.Index(species[:], s))
}

func speciesOf(id byte) (*battle.Species, bool) {
	if int(id) >= len(species) {
		return nil, false
	}
	return species[id], true
}

// 技の番号は、技を持つ種類の番号と、その中の位置の2バイト。
// 位置は、最初の技が 0 から、レベルで覚える技が firstLesson からになる。
const firstLesson = 8

// moveID は、s が覚えている m の番号を返す。
// たいていは s 自身の技なので、先に調べる。ほかの種類の技は、合成で受け継いだもの。
func moveID(s *battle.Species, m battle.Move) (owner, slot byte) {
	if slot, ok := slotIn(s, m); ok {
		return speciesID(s), slot
	}
	for id, s := range species {
		if slot, ok := slotIn(s, m); ok {
			return byte(id), slot
		}
	}
	return noSpecies, 0
}

func slotIn(s *battle.Species, m battle.Move) (byte, bool) {
	for i := range s.Moves {
		if s.Moves[i] == m {
			return byte(i), true
		}
	}
	for i := range s.Learnset {
		if s.Learnset[i].Move == m {
			return byte(firstLesson + i), true
		}
	}
	return 0, false
}

// noSpecies は、どの種類でもない番号。復元で断られる。
const noSpecies = 0xFF

func moveOf(owner, slot byte) (battle.Move, bool) {
	s, ok := speciesOf(owner)
	if !ok {
		return battle.Move{}, false
	}
	if int(slot) < len(s.Moves) {
		return s.Moves[slot], true
	}
	if i := int(slot) - firstLesson; i >= 0 && i < len(s.Learnset) {
		return s.Learnset[i].Move, true
	}
	return battle.Move{}, false
}
