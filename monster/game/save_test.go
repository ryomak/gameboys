package game

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"reflect"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/fusion"
	"github.com/ryomak/gameboys/monster/roster"
	"github.com/ryomak/gameboys/monster/save"
)

// 食い違うと、正しく遊んだセーブが壊れていると判定される。
func TestSaveLoadsExactlyWhereTheWayIsOpen(t *testing.T) {
	maps := 0
	for id := field.MapID(0); ; id++ {
		at, ok := somewhereIn(id)
		if !ok {
			break
		}
		maps++
		for wins := noRival; wins <= champion; wins++ {
			g := New(&memory{})
			data := save.Data{
				Roster:   roster.Roster{Party: []battle.Monster{strongest()}},
				Wins:     save.Wins(wins),
				Position: at,
			}
			g.restore(data)
			_, err := save.Decode(save.Encode(data))
			if open := !g.blocked(id); open != (err == nil) {
				t.Errorf("map %d after %d wins: open = %v, loading: %v", id, wins, open, err)
			}
		}
	}
	if maps != int(field.MapCount) {
		t.Errorf("checked %d maps, want %d", maps, field.MapCount)
	}
}

// somewhereIn は、id のマップで立ち止まれるマスを1つ返す。マップがなければ false を返す。
func somewhereIn(id field.MapID) (field.Position, bool) {
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			if at := (field.Position{Map: id, X: x, Y: y}); at.Standable() {
				return at, true
			}
		}
	}
	return field.Position{}, false
}

// memory は、SRAM の代わり。ゼロ値は、まだ何も書いていない状態。
type memory struct {
	data    [32 * 1024]byte
	writes  int
	corrupt func(before, src []byte) []byte // 書いた結果を変える。nil なら、そのまま書く
}

func (m *memory) Read(dst []byte, offset int) { copy(dst, m.data[offset:]) }

func (m *memory) Write(offset int, src []byte) {
	m.writes++
	if m.corrupt != nil {
		src = m.corrupt(m.data[offset:offset+len(src)], src)
	}
	copy(m.data[offset:], src)
}

// veteran は、保存するすべての項目が最初と違う状態で、草原に立つ。
func veteran(t *testing.T, m *memory) *Game {
	t.Helper()
	g := New(m)
	play(t, g, pressA, pressA, pressA, release)
	hear(t, g)
	members := party(6)
	members[0].HP, members[1].HP, members[4].Exp = 3, 0, 7
	g.roster = roster.Roster{Party: members[:4:4], Storage: members[4:]}
	for _, m := range members {
		g.record = g.record.Find(m.Species)
	}
	g.record = g.record.Try(&battle.Hidaneko, &battle.Watapoko)
	g.bag = battle.Bag{battle.CatchBell: 1, battle.HealBerry: 22, battle.CureHerb: 99}
	g.money = 4321
	g.defeated[nagi], g.defeated[shida] = true, true
	g.walker = field.Walker{Position: field.Position{Map: field.Grassland, X: 11, Y: 9}, Facing: field.Left}
	return g
}

const saveItem = 3 // START のメニューの「セーブ」

// saveGame は、START のメニューからセーブし、出た文章を返す。
func saveGame(t *testing.T, g *Game) string {
	t.Helper()
	play(t, g, pressStart, release)
	pick(t, g, saveItem)
	pick(t, g, yes)
	said := hear(t, g)
	play(t, g, pressB, release)
	if g.scene != walkScene {
		t.Fatalf("scene %d after saving, want to be walking", g.scene)
	}
	return said
}

func assertSameProgress(t *testing.T, got, want *Game) {
	t.Helper()
	a, b := got.snapshot(), want.snapshot()
	sameRecord := reflect.DeepEqual(a.Record.TriedPairs(), b.Record.TriedPairs())
	for _, s := range battle.AllSpecies() {
		sameRecord = sameRecord && a.Record.Found(s) == b.Record.Found(s)
	}
	a.Record, b.Record = fusion.Record{}, fusion.Record{}         // 見つけた順は保存しない
	if len(a.Roster.Storage) == 0 && len(b.Roster.Storage) == 0 { // nil と空の違いは問わない
		a.Roster.Storage, b.Roster.Storage = nil, nil
	}
	if !sameRecord || !reflect.DeepEqual(a, b) || got.defeated != want.defeated {
		t.Errorf("got %+v\nwant %+v\nsame record: %v", a, b, sameRecord)
	}
}

func TestContinueRestoresEverythingAfterARestart(t *testing.T) {
	m := &memory{}
	g := veteran(t, m)
	assertContains(t, saveGame(t, g), "セーブした")

	again := New(m)
	play(t, again, pressA, release)
	assertSameProgress(t, again, g)
	if render(again) != render(g) {
		t.Error("the screen differs from the one that was saved")
	}
	hold(t, again, Input{Right: true})
	if again.walker.X != g.walker.X+1 {
		t.Error("cannot walk on after continuing")
	}
}

func TestWithoutASaveOnlyANewGameCanBeChosen(t *testing.T) {
	g := New(&memory{})
	title := render(g)
	play(t, g, pressDown, release, Input{Up: true}, release)
	if render(g) != title {
		t.Error("something else can be chosen")
	}
	play(t, g, pressA, pressA, pressA)
	hear(t, g)
	if g.walker != field.Start() || g.scene != walkScene {
		t.Error("could not start a new game")
	}
}

func TestSaveFitsBeforeSlotStamp(t *testing.T) {
	if save.Size > stampAt {
		t.Fatalf("save needs %d bytes, only %d available before stamp", save.Size, stampAt)
	}
}

func TestSecondSlotWithoutStamp(t *testing.T) {
	for _, fill := range []byte{0, 0xFF} {
		m := &memory{}
		for i := range m.data {
			m.data[i] = fill
		}
		if err := New(m).saveErr; err != save.ErrNoSave {
			t.Errorf("empty SRAM filled with %02x: %v", fill, err)
		}
		m.data[slotSize+save.Size-1] ^= 1
		if err := New(m).saveErr; err != save.ErrBroken {
			t.Errorf("partial second save with %02x stamp: got %v, want ErrBroken", fill, err)
		}
	}
}

func TestUnreadableSaveIsReportedAndANewGameStarts(t *testing.T) {
	saved := &memory{}
	saveGame(t, veteran(t, saved))
	for name, tt := range map[string]struct {
		damage func(b []byte)
		want   string
	}{
		"blank header": {func(b []byte) { clear(b[:12]) }, brokenSaveText},
		"zeroed legacy header": {func(b []byte) {
			clear(b[:12])
			clear(b[stampAt:slotSize])
		}, brokenSaveText},
		"erased legacy header": {func(b []byte) {
			for i := range b[:12] {
				b[i] = 0xFF
			}
			for i := stampAt; i < slotSize; i++ {
				b[i] = 0xFF
			}
		}, brokenSaveText},
		"broken":        {func(b []byte) { b[100] ^= 1 }, brokenSaveText},
		"other version": {func(b []byte) { asOtherVersion(b[:save.Size]) }, versionSaveText},
		"second save without stamp": {func(b []byte) {
			copy(b[slotSize:], b[:save.Size])
			clear(b[:slotSize])
		}, brokenSaveText},
	} {
		m := &memory{data: saved.data}
		tt.damage(m.data[:])
		before := m.data
		g := New(m)
		want := canvas.New()
		want.Pix = render(g)
		messageBox.Draw(want, &font.Font, strings.Split(tt.want, "\n"))
		if render(g) != want.Pix {
			t.Errorf("%s: the title does not say so", name)
		}
		play(t, g, pressDown, release, pressA, pressA, pressA, release)
		hear(t, g)
		if g.walker != field.Start() || g.scene != walkScene {
			t.Fatalf("%s: could not start a new game", name)
		}
		play(t, g, pressStart, release)
		pick(t, g, saveItem)
		play(t, g, pressA, release)
		if m.data != before || m.writes != 0 {
			t.Fatalf("%s: default choice overwrote unreadable save", name)
		}
		pick(t, g, saveItem)
		play(t, g, pressB, release, pressB, release)
		if m.data != before || m.writes != 0 {
			t.Fatal("unreadable save changed without confirmation")
		}
		assertContains(t, saveGame(t, g), "セーブした")
		if again := New(m); !again.hasSave() {
			t.Errorf("%s: saving again gave %v", name, again.saveErr)
		}
	}
}

// asOtherVersion は、b を、検査値の正しい、別の版のセーブに変える。
func asOtherVersion(b []byte) {
	b[4]++
	sum := crc32.NewIEEE()
	sum.Write(b[:8])
	sum.Write(b[12:])
	binary.LittleEndian.PutUint32(b[8:], sum.Sum32())
}

func TestNewGameKeepsTheOldSaveUntilTheOverwriteIsConfirmed(t *testing.T) {
	m := &memory{}
	old := veteran(t, m)
	saveGame(t, old)
	before, writes := m.data, m.writes

	g := New(m)
	play(t, g, pressDown, release)
	title := render(g)
	play(t, g, pressA, release)
	notice := canvas.New()
	notice.Pix = render(g)
	messageBox.Draw(notice, &font.Font, strings.Split(keptSaveText, "\n"))
	if render(g) != notice.Pix {
		t.Fatal("not told when the old save is overwritten")
	}
	play(t, g, pressB, release)
	if render(g) != title {
		t.Fatal("B did not return to the title")
	}
	play(t, g, pressA, pressA, pressA, pressA, release)
	hear(t, g)
	if g.walker != field.Start() || len(g.roster.Party) != 1 {
		t.Fatal("did not start a new game")
	}

	play(t, g, pressStart, release)
	pick(t, g, saveItem)
	assertContains(t, g.sheets[len(g.sheets)-1].prompt(0), "上書き")
	play(t, g, pressA, release) // 勢いで A を押しただけでは、上書きしない
	pick(t, g, saveItem)
	play(t, g, pressB, release, pressB, release)
	if m.data != before || m.writes != writes {
		t.Fatal("the old save changed before the overwrite was confirmed")
	}
	again := New(m)
	play(t, again, pressA, release)
	assertSameProgress(t, again, old)

	saveGame(t, g)
	again = New(m)
	play(t, again, pressA, release)
	assertSameProgress(t, again, g)
}

func TestFailedSaveIsNotCalledASuccessAndTheGameGoesOn(t *testing.T) {
	for name, corrupt := range map[string]func(before, src []byte) []byte{
		"nothing written": func(before, _ []byte) []byte { return before },
		"one bit differs": func(_, src []byte) []byte {
			if len(src) != save.Size {
				return src
			}
			b := bytes.Clone(src)
			b[len(b)-1] ^= 1
			return b
		},
	} {
		for _, overwriting := range []bool{false, true} {
			m := &memory{}
			g := veteran(t, m)
			if overwriting {
				saveGame(t, g)
				g.money++
			}
			m.corrupt = corrupt
			said := saveGame(t, g)
			assertContains(t, said, "失敗")
			if strings.Contains(said, "セーブした") {
				t.Errorf("%s: called a success: %q", name, said)
			}
			x := g.walker.X
			hold(t, g, Input{Right: true})
			if g.walker.X != x+1 {
				t.Errorf("%s: cannot walk on", name)
			}
			m.corrupt = nil
			assertContains(t, saveGame(t, g), "セーブした")
		}
	}
}

// 書き込みの途中で電源が切れても、混ざった状態で再開することはない。
func TestPowerLossWhileOverwritingNeverLoadsAMixture(t *testing.T) {
	m := &memory{}
	g := veteran(t, m)
	saveGame(t, g)
	for i := 0; i < 2; i++ {
		before := m.data
		old := g.snapshot()
		g.money++
		g.walker.X = 12 + i
		m.corrupt = func(dst, src []byte) []byte {
			for j, v := range src {
				dst[j] = v
				reboot := Game{backup: m}
				d, err := reboot.loadSave()
				previous := d.Money == old.Money && d.Position == old.Position
				latest := d.Money == g.money && d.Position == g.walker.Position
				if err != nil || !previous && !latest {
					t.Fatalf("write %d byte %d: money %d, position %+v, error %v", m.writes, j, d.Money, d.Position, err)
				}
			}
			return src
		}
		assertContains(t, saveGame(t, g), "セーブした")
		m.corrupt = nil
		start := i * slotSize
		if !bytes.Equal(m.data[start:start+slotSize], before[start:start+slotSize]) {
			t.Fatal("previous save overwritten")
		}
	}
}

func TestContinueAfterTheEndingReturnsToTheLastSave(t *testing.T) {
	m := &memory{}
	g := veteran(t, m)
	saveGame(t, g)
	want := g.snapshot()
	g.money = 9
	g.startEnding()
	for g.scene == endingScene {
		play(t, g, pressA, release)
	}
	play(t, g, pressA, release)
	if g.scene != walkScene || g.money != want.Money || g.walker.Position != want.Position {
		t.Errorf("scene %d, money %d at %+v", g.scene, g.money, g.walker.Position)
	}
}

func TestContinueWithMentorsAndObservedMove(t *testing.T) {
	m := battle.NewMonster(&battle.Hidaneko, 3).WithMentor(battle.Iwa).GainExp(battle.ExpToNext(3))
	m = m.WithMentor(battle.Gou).GainExp(battle.ExpToNext(4) + 7)
	move := battle.Tsuchikoron.Moves[0]
	g := observeMove(t, m, move, 1)
	read(t, g)
	choose(t, g, commandFlee)
	assertContains(t, read(t, g), move.Name+"を覚えた")

	mem := &memory{}
	before := veteran(t, mem)
	before.roster.Party[0] = g.roster.Party[0]
	before.partTwo = true
	before.defeated[ruri], before.defeated[champion] = true, true
	before.defeated[nagiRematch], before.defeated[ruriRematch] = true, true
	before.metMentors = 3
	assertContains(t, saveGame(t, before), "セーブした")
	after := New(mem)
	play(t, after, pressA, release)
	assertSameProgress(t, after, before)
	if !after.partTwo || after.metMentors != before.metMentors {
		t.Fatal("lost second part or mentor encounters")
	}
	exp := battle.ExpToNext(m.Level)
	if got, want := after.roster.Party[0].GainExp(exp), before.roster.Party[0].GainExp(exp); !reflect.DeepEqual(got, want) {
		t.Fatalf("after leveling: got %+v, want %+v", got, want)
	}
}

func TestContinueFallsBackToPreviousSave(t *testing.T) {
	m := &memory{}
	g := veteran(t, m)
	for i := 0; i < 4; i++ {
		g.money++
		assertContains(t, saveGame(t, g), "セーブした")
		again := New(m)
		play(t, again, pressA, release)
		assertSameProgress(t, again, g)
		if i > 0 {
			for _, offset := range []int{100, stampAt, stampAt + 1, stampAt + 2} {
				damaged := &memory{data: m.data}
				damaged.data[(i%2)*slotSize+offset] ^= 1
				previous := New(damaged)
				play(t, previous, pressA, release)
				if previous.scene != walkScene || previous.money != g.money-1 {
					t.Fatalf("save %d damaged at %d: previous save unavailable", i+1, offset)
				}
			}
		}
		g = again
	}
}

func TestContinueWithMissingFirstSlotStamp(t *testing.T) {
	m := &memory{}
	g := veteran(t, m)
	for i := 0; i < 4; i++ {
		g.money++
		assertContains(t, saveGame(t, g), "セーブした")
	}
	for _, fill := range []byte{0, 0xFF} {
		damaged := &memory{data: m.data}
		for i := stampAt; i < slotSize; i++ {
			damaged.data[i] = fill
		}
		again := New(damaged)
		play(t, again, pressA, release)
		if again.scene != walkScene || again.money != g.money {
			t.Errorf("stamp filled with %02x: got %d coins, want %d", fill, again.money, g.money)
			continue
		}
		again.money++
		assertContains(t, saveGame(t, again), "セーブした")
		if !bytes.Equal(damaged.data[slotSize:], m.data[slotSize:]) {
			t.Errorf("stamp filled with %02x: overwrote the latest valid save", fill)
		}
	}
}

func TestContinueLegacySaveAndKeepItOnFirstWrite(t *testing.T) {
	m := &memory{}
	g := veteran(t, m)
	old := save.Encode(g.snapshot())
	copy(m.data[:], old)
	again := New(m)
	play(t, again, pressA, release)
	assertSameProgress(t, again, g)
	again.money++
	assertContains(t, saveGame(t, again), "セーブした")
	if !bytes.Equal(m.data[:save.Size], old) {
		t.Fatal("lost legacy save")
	}
	latest := New(m)
	play(t, latest, pressA, release)
	assertSameProgress(t, latest, again)
}

func TestContinueAfterGenerationWrap(t *testing.T) {
	m := &memory{}
	g := veteran(t, m)
	for i := 0; i < 258; i++ {
		g.money++
		if err := g.writeSave(); err != nil {
			t.Fatal(err)
		}
		if i >= 255 {
			again := New(m)
			play(t, again, pressA, release)
			assertSameProgress(t, again, g)
			g = again
		}
	}
}
