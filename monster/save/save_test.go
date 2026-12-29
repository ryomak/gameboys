package save_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"os"
	"reflect"
	"testing"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/fusion"
	"github.com/ryomak/gameboys/monster/roster"
	"github.com/ryomak/gameboys/monster/save"
)

const sramSize = 32 * 1024

// full は、保存する項目がどれも上限まで埋まった状態を返す。
func full(t *testing.T) save.Data {
	d := fullWithSpecies(t, battle.AllSpecies())
	d.Rematches = 5
	d.MetMentors = 7
	d.Roster.Storage[roster.MaxStorage-1] = battle.NewMonster(&battle.Hidaneko, 1).WithMentor(battle.Haya).GainExp(1_000_000)
	return d
}

func fullWithSpecies(t *testing.T, all []*battle.Species) save.Data {
	t.Helper()
	d := save.Data{
		Bag:      battle.Bag{battle.CatchBell: battle.MaxItems, battle.HealBerry: 1, battle.CureHerb: 50},
		Money:    battle.MaxMoney,
		Wins:     save.BeatChampion,
		Position: field.Position{Map: field.Cave, X: 17, Y: 13},
		Facing:   field.Left,
	}
	for i := 0; i < roster.MaxParty+roster.MaxStorage; i++ {
		s, other := all[i%len(all)], all[(i+7)%len(all)]
		m := battle.NewTrainedMonster(s, 1+i*7%battle.MaxLevel)
		if i%3 == 0 {
			m = fusion.Child(m, battle.NewTrainedMonster(other, battle.MaxLevel), m.Moves[0], other.Learnset[i%len(other.Learnset)].Move)
		}
		if m.Level < battle.MaxLevel {
			m.Exp = battle.ExpToNext(m.Level) - 1
		}
		m.HP -= i
		if i == 1 {
			m.HP = 0
		}
		var place roster.Place
		if d.Roster, place = d.Roster.Add(m); place == roster.Nowhere {
			t.Fatalf("monster %d does not fit", i)
		}
	}
	// 試した順と、親の順番も残ることを見るため、番号の大きい種類から並べる。
	for i := len(all) - 1; i >= 0; i-- {
		for j := 0; j <= i; j++ {
			d.Record = d.Record.Try(all[i], all[j])
		}
	}
	pairs := len(all) * (len(all) + 1) / 2
	if n := len(d.Record.TriedPairs()); n != pairs {
		t.Fatalf("%d pairs tried, want %d", n, pairs)
	}
	return d
}

// start は、遊び始めたばかりの状態を返す。
func start() save.Data {
	first := battle.NewMonster(&battle.Tsutamaru, 5)
	return save.Data{
		Roster:   roster.Roster{Party: []battle.Monster{first}},
		Record:   fusion.Record{}.Find(first.Species),
		Position: field.Start().Position,
	}
}

func assertSame(t *testing.T, got, want save.Data) {
	t.Helper()
	for _, s := range battle.AllSpecies() {
		if got.Record.Found(s) != want.Record.Found(s) {
			t.Errorf("%s: found = %v, want %v", s.Name, got.Record.Found(s), want.Record.Found(s))
		}
	}
	if g, w := got.Record.TriedPairs(), want.Record.TriedPairs(); !reflect.DeepEqual(g, w) {
		t.Errorf("tried pairs = %v, want %v", g, w)
	}
	assertSameMonsters(t, "party", got.Roster.Party, want.Roster.Party)
	assertSameMonsters(t, "storage", got.Roster.Storage, want.Roster.Storage)
	got.Record, want.Record = fusion.Record{}, fusion.Record{}
	got.Roster, want.Roster = roster.Roster{}, roster.Roster{}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func assertSameMonsters(t *testing.T, where string, got, want []battle.Monster) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d monsters, want %d", where, len(got), len(want))
	}
	for i := range want {
		if got[i].Species != want[i].Species || !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("%s %d: got %+v, want %+v", where, i, got[i], want[i])
		}
	}
}

func TestDecodeRestoresEverything(t *testing.T) {
	for name, want := range map[string]save.Data{"full": full(t), "start": start()} {
		t.Run(name, func(t *testing.T) {
			encoded := save.Encode(want)
			if len(encoded) != save.Size || 2*save.Size > sramSize {
				t.Fatalf("encoded into %d bytes, save.Size = %d, SRAM = %d", len(encoded), save.Size, sramSize)
			}
			sram := bytes.Repeat([]byte{0xFF}, sramSize)
			copy(sram, encoded)
			got, err := save.Decode(sram)
			if err != nil {
				t.Fatal(err)
			}
			assertSame(t, got, want)
		})
	}
}

func TestEverySpeciesAndMoveCanBeSaved(t *testing.T) {
	for _, s := range battle.AllSpecies() {
		moves := append([]battle.Move(nil), s.Moves...)
		for _, l := range s.Learnset {
			moves = append(moves, l.Move)
		}
		for _, move := range moves {
			want := start()
			m := battle.NewMonster(s, 1)
			m.Moves = []battle.Move{s.Moves[0]}
			if move != s.Moves[0] {
				m.Moves = append(m.Moves, move)
			}
			want.Roster.Party = []battle.Monster{m}
			got, err := save.Decode(save.Encode(want))
			if err != nil {
				t.Fatalf("%s %s: %v", s.Name, move.Name, err)
			}
			assertSame(t, got, want)
		}
	}
}

func TestVersion1ChampionIsUnsupported(t *testing.T) {
	b, err := os.ReadFile("testdata/v1.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := save.Decode(b); err != save.ErrVersion {
		t.Fatalf("champion: got %v, want ErrVersion", err)
	}
	b[winsAt] |= 0x50
	reseal(b)
	if _, err := save.Decode(b); err != save.ErrVersion {
		t.Fatalf("rematches: got %v, want ErrVersion", err)
	}
	b[partyAt] = 0
	reseal(b)
	if _, err := save.Decode(b); err != save.ErrBroken {
		t.Fatalf("invalid party: got %v, want ErrBroken", err)
	}
}

func version1FirstPart(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/v1.bin")
	if err != nil {
		t.Fatal(err)
	}
	b[winsAt] = byte(save.BeatForestRival)
	reseal(b)
	return b
}

func TestSaveWrittenByVersion1StillLoads(t *testing.T) {
	b := version1FirstPart(t)
	got, err := save.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	v1Species := []*battle.Species{
		&battle.Hidaneko, &battle.Shizukurage, &battle.Tsutamaru,
		&battle.Soyosuzume, &battle.Tsuchikoron, &battle.Watapoko,
		&battle.Akarimushi, &battle.Kasagaeru, &battle.Soramonga, &battle.Nehorimogu, &battle.Nemuridake,
		&battle.Hiuchigame, &battle.Tsuyuimori, &battle.Kodamamori, &battle.Kirayadori, &battle.Kokedaruma,
		&battle.Mokuhitsuji, &battle.Sunafukuro, &battle.Yugedanuki, &battle.Hanajishi,
		&battle.Dokiwani, &battle.Nijitobi, &battle.Okakujira, &battle.Noroshika,
	}
	want := fullWithSpecies(t, v1Species)
	want.Wins = save.BeatForestRival
	assertSame(t, got, want)
	got, err = save.Decode(append(b, make([]byte, save.Size-len(b))...))
	if err != nil {
		t.Fatal(err)
	}
	assertSame(t, got, want)
	updated := save.Encode(got)
	if binary.LittleEndian.Uint16(updated[versionAt:]) != 2 {
		t.Fatal("expected version 2 after saving again")
	}
	got, err = save.Decode(updated)
	if err != nil {
		t.Fatal(err)
	}
	assertSame(t, got, want)
}

func TestBlankMemoryIsNoSave(t *testing.T) {
	for _, fill := range []byte{0xFF, 0x00} {
		if _, err := save.Decode(bytes.Repeat([]byte{fill}, sramSize)); !errors.Is(err, save.ErrNoSave) {
			t.Errorf("filled with %#x: err = %v, want ErrNoSave", fill, err)
		}
	}
}

func TestTruncatedDataIsBroken(t *testing.T) {
	encoded := save.Encode(full(t))
	for n := range encoded {
		if _, err := save.Decode(encoded[:n]); !errors.Is(err, save.ErrBroken) {
			t.Errorf("first %d bytes: err = %v, want ErrBroken", n, err)
		}
		// 書き込みの途中で電源が切れると、続きには前の内容が残る。
		for _, fill := range []byte{0xFF, 0x00} {
			sram := bytes.Repeat([]byte{fill}, sramSize)
			copy(sram, encoded[:n])
			if bytes.Equal(sram[:save.Size], encoded) {
				continue // 残りの中身が、続きとたまたま同じ
			}
			if _, err := save.Decode(sram); err == nil {
				t.Errorf("first %d bytes, then %#x: accepted", n, fill)
			}
		}
	}
}

func TestAnyChangedByteIsBroken(t *testing.T) {
	encoded := save.Encode(full(t))
	// 長さの欄が実際より大きくなっても読めるよう、SRAM 全体を渡す。
	sram := make([]byte, sramSize)
	copy(sram, encoded)
	for i, original := range encoded {
		for change := 1; change < 256; change++ {
			sram[i] = original ^ byte(change)
			if _, err := save.Decode(sram); !errors.Is(err, save.ErrBroken) {
				t.Fatalf("byte %d changed from %#x to %#x: err = %v, want ErrBroken", i, original, sram[i], err)
			}
		}
		sram[i] = original
	}
}

// 位置は docs/README.md の「セーブの形式」の表と同じ。
const (
	versionAt  = 4
	sizeAt     = 6
	checksumAt = 8
	bodyAt     = 12
	mapAt      = 12
	xAt        = 13
	yAt        = 14
	facingAt   = 15
	winsAt     = 16
	partyAt    = 17
	storageAt  = 18
	moneyAt    = 19
	itemsAt    = 23
	foundAt    = 39
	pairsAt    = 43
	metAt      = 45
	monsterAt  = 46
	pairAt     = 692
)

// reseal は、書き換えた b の検査値を正しく直す。
func reseal(b []byte) {
	covered := append(append([]byte(nil), b[:checksumAt]...), b[bodyAt:]...)
	binary.LittleEndian.PutUint32(b[checksumAt:], crc32.ChecksumIEEE(covered))
}

func TestImpossibleValuesAreBrokenEvenWithAValidChecksum(t *testing.T) {
	const level, hp, exp, moves = monsterAt + 1, monsterAt + 2, monsterAt + 4, monsterAt + 6
	for name, change := range map[string]map[int]byte{
		"unknown mentor met":           {metAt: 8},
		"unknown mentor":               {monsterAt + 14: 4},
		"impossible growth":            {monsterAt + 15: 2},
		"too many levels with Gou":     {monsterAt + 16: 5, monsterAt + 17: 251},
		"unknown map":                  {mapAt: 255},
		"tower before champion":        {mapAt: byte(field.Tower)},
		"inside a tree":                {xAt: 0, yAt: 0},
		"on an exit":                   {xAt: 19, yAt: 6},
		"outside the map":              {xAt: 200},
		"forest without a win":         {mapAt: byte(field.Forest), xAt: 1, yAt: 9},
		"cave with one win":            {mapAt: byte(field.Cave), xAt: 11, yAt: 18, winsAt: 1},
		"hall with two wins":           {mapAt: byte(field.Hall), xAt: 7, yAt: 10, winsAt: 2},
		"unknown direction":            {facingAt: 4},
		"rematch before champion":      {winsAt: 0x13},
		"unknown rematch":              {winsAt: 0x84},
		"too many wins":                {winsAt: 5},
		"no party":                     {partyAt: 0},
		"party of five":                {partyAt: 5},
		"too many in storage":          {storageAt: 31},
		"empty slot in storage":        {storageAt: 1},
		"too much money":               {moneyAt: 0xA0, moneyAt + 1: 0x86, moneyAt + 2: 0x01},
		"money beyond 31 bits":         {moneyAt + 3: 0xFF},
		"100 items":                    {itemsAt: 100},
		"unknown item":                 {itemsAt + 3: 1},
		"unknown species found":        {foundAt + 3: 8},
		"too many pairs":               {pairsAt: 0xFF, pairsAt + 1: 0xFF},
		"unknown species in a pair":    {pairsAt: 1, pairAt: 27},
		"same pair twice":              {pairsAt: 2, pairAt: 1, pairAt + 3: 1},
		"unknown species":              {monsterAt: 27},
		"level 0":                      {level: 0},
		"level 51":                     {level: 51},
		"HP above the maximum":         {hp: 99},
		"everyone fainted":             {hp: 0},
		"experience of the next level": {exp: 60},
		"experience at the top level":  {level: 50, exp: 1},
		"unknown move owner":           {moves: 27},
		"unknown move":                 {moves + 1: 3},
		"unknown lesson":               {moves + 1: 11},
		"no moves":                     {moves: 0xFF, moves + 1: 0, moves + 2: 0xFF, moves + 3: 0, moves + 4: 0xFF, moves + 5: 0},
		"gap between moves":            {moves + 2: 0xFF, moves + 3: 0},
		"same move twice":              {moves + 3: 0},
		"no attack":                    {moves: 0xFF, moves + 1: 0, moves + 2: 0xFF, moves + 3: 0},
	} {
		t.Run(name, func(t *testing.T) {
			b := save.Encode(start())
			for at, v := range change {
				b[at] = v
			}
			reseal(b)
			if _, err := save.Decode(b); !errors.Is(err, save.ErrBroken) {
				t.Errorf("err = %v, want ErrBroken", err)
			}
		})
	}
}

func TestMoveOfNoSpeciesIsNotSilentlyDropped(t *testing.T) {
	d := start()
	m := &d.Roster.Party[0]
	m.Moves = append(append([]battle.Move(nil), m.Moves...), battle.Move{Name: "だれのでもない技", Power: 1})
	if _, err := save.Decode(save.Encode(d)); !errors.Is(err, save.ErrBroken) {
		t.Errorf("err = %v, want ErrBroken", err)
	}
}

// 合成の規則を変えると、前のセーブでは、試した合成から生まれる種類がまだ見つかっていないことがある。
func TestChildOfATriedPairIsFoundEvenIfTheSaveLacksIt(t *testing.T) {
	want := start()
	want.Record = fusion.Record{}.Try(&battle.Hidaneko, &battle.Shizukurage)
	b := save.Encode(want)
	binary.LittleEndian.PutUint32(b[foundAt:], 0b11) // 親の2種だけ
	reseal(b)
	got, err := save.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Record.Found(&battle.Yugedanuki) {
		t.Error("the child of the tried pair is not found")
	}
	assertSame(t, got, want)
}

func TestOtherVersionIsNotCalledBroken(t *testing.T) {
	for name, size := range map[string]int{"same size": save.Size, "shorter": 100, "longer": 5000} {
		t.Run(name, func(t *testing.T) {
			b := append(save.Encode(start()), make([]byte, 5000)...)[:size]
			b[versionAt]++
			binary.LittleEndian.PutUint16(b[sizeAt:], uint16(size))
			reseal(b)
			if _, err := save.Decode(b); !errors.Is(err, save.ErrVersion) {
				t.Errorf("err = %v, want ErrVersion", err)
			}
		})
	}
}

func FuzzDecodeNeverPanics(f *testing.F) {
	f.Add(save.Encode(start())[bodyAt:])
	f.Fuzz(func(t *testing.T, body []byte) {
		b := save.Encode(start())
		copy(b[bodyAt:], body)
		reseal(b)
		d, err := save.Decode(b)
		if err != nil {
			return
		}
		again, err := save.Decode(save.Encode(d))
		if err != nil {
			t.Fatal(err)
		}
		assertSame(t, again, d)
	})
}

func TestVersion1RosterLayout(t *testing.T) {
	b := version1FirstPart(t)
	d, err := save.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Roster.Party) != 4 || len(d.Roster.Storage) != 30 || len(d.Record.TriedPairs()) != 300 {
		t.Fatal("wrong version 1 roster or pair count")
	}
	for _, party := range []byte{3, 5} {
		b[partyAt], b[storageAt] = party, 34-party
		reseal(b)
		if _, err := save.Decode(b); err != save.ErrBroken {
			t.Errorf("party %d, storage %d: got %v, want ErrBroken", party, 34-party, err)
		}
	}
}
