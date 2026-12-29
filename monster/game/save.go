package game

import (
	"bytes"
	"errors"

	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/save"
)

// Backup は、電源を切っても残るセーブの置き場所。32KB を使う。
type Backup interface {
	Read(dst []byte, offset int)
	Write(offset int, src []byte)
}

// errNotWritten は、書いた内容と、読み直した内容が違うことを表す。
var errNotWritten = errors.New("game: save data was not written correctly")

// hasSave は、続きから遊べる、正しいセーブがあるかを返す。
func (g *Game) hasSave() bool {
	return g.saveErr == nil
}

const (
	slotSize = 16 * 1024
	stampAt  = slotSize - 3
	complete = 0xA5
	writing  = 0x55
)

type saveSlot struct {
	offset int
	stamp  [3]byte
}

func (g *Game) readSlot(offset int) saveSlot {
	slot := saveSlot{offset: offset}
	g.backup.Read(slot.stamp[:], offset+stampAt)
	if slot.stamp == [3]byte{255, 255, 255} {
		slot.stamp = [3]byte{}
	}
	return slot
}

func (s saveSlot) generation() byte {
	return s.stamp[1]
}

func (s saveSlot) decode(backup Backup, buf []byte) (save.Data, error) {
	// 世代の印がない従来のセーブは先頭だけにあり、世代 0 として扱う。
	blank := s.stamp == [3]byte{}
	if !blank && (s.stamp[0] != complete || s.stamp[1] != ^s.stamp[2]) {
		return save.Data{}, save.ErrBroken
	}
	backup.Read(buf, s.offset)
	if blank && s.offset != 0 {
		if save.IsBlank(buf) {
			return save.Data{}, save.ErrNoSave
		}
		return save.Data{}, save.ErrBroken
	}
	d, err := save.Decode(buf)
	if err == save.ErrNoSave && (!blank || !save.IsBlank(buf)) {
		err = save.ErrBroken
	}
	return d, err
}

func (g *Game) loadSave() (save.Data, error) {
	a, b := g.readSlot(0), g.readSlot(slotSize)
	// 先頭の印が消えると従来形式と区別できないため、後半を先に検査する。
	// 両方に印があれば世代は連続する。255 の次は 0。
	if a.stamp == [3]byte{} || b.generation() == a.generation()+1 {
		a, b = b, a
	}
	buf := make([]byte, save.Size)
	result := save.ErrNoSave
	for _, slot := range [...]saveSlot{a, b} {
		d, err := slot.decode(g.backup, buf)
		if err == nil {
			g.lastSave = slot
			return d, nil
		}
		if err == save.ErrVersion || result == save.ErrNoSave {
			result = err
		}
	}
	return save.Data{}, result
}

// 完了の印は本文と世代を照合してから最後に書く。途中で止まっても前の世代には触れない。
func (g *Game) writeSave() error {
	var offset int
	var generation byte
	if g.hasSave() {
		offset = slotSize - g.lastSave.offset
		generation = g.lastSave.generation() + 1
	}
	want := save.Encode(g.snapshot())
	got := make([]byte, len(want))
	stamp := [3]byte{writing, generation, ^generation}
	at := offset + stampAt
	g.backup.Write(at, stamp[:])
	g.backup.Read(got[:3], at)
	if !bytes.Equal(got[:3], stamp[:]) {
		return errNotWritten
	}
	g.backup.Write(offset, want)
	g.backup.Read(got, offset)
	if !bytes.Equal(got, want) {
		return errNotWritten
	}
	stamp[0] = complete
	g.backup.Write(at, stamp[:1])
	next := g.readSlot(offset)
	if next.stamp != stamp {
		return errNotWritten
	}
	g.lastSave = next
	g.saveErr = nil
	return nil
}

func (g *Game) snapshot() save.Data {
	wins := noRival
	for wins < champion && g.defeated[wins+1] {
		wins++
	}
	var rematches uint8
	for id := nagiRematch; id < yomi; id++ {
		if g.defeated[id] {
			rematches |= 1 << (id - nagiRematch)
		}
	}
	return save.Data{
		Rematches:  rematches,
		MetMentors: g.metMentors,
		Roster:     g.roster, Record: g.record, Bag: g.bag, Money: g.money,
		Wins: save.Wins(wins), Position: g.walker.Position, Facing: g.walker.Facing,
	}
}

// restore は、セーブした状態から歩き始める。
func (g *Game) restore(d save.Data) {
	g.roster, g.record, g.bag, g.money = d.Roster, d.Record, d.Bag, d.Money
	for id := nagi; id <= rivalID(d.Wins); id++ {
		g.defeated[id] = true
	}
	for id := nagiRematch; id < yomi; id++ {
		g.defeated[id] = d.Rematches&(1<<(id-nagiRematch)) != 0
	}
	g.metMentors = d.MetMentors
	g.partTwo = d.Wins == save.BeatChampion
	g.walker = field.Walker{Position: d.Position, Facing: d.Facing}
	g.scene = walkScene
}

func (g *Game) openSave() {
	question, first := "ここまでの冒険をセーブする？", yes
	if g.saveErr != save.ErrNoSave {
		// 前のセーブは取り戻せないので、「いいえ」から選び始める。
		question, first = "前のセーブに上書きする？\n前のセーブは消えて、元に戻せない。", no
	}
	g.open(sheet{
		box:    restBox,
		items:  fixed(yesNoItems...),
		first:  first,
		prompt: func(int) string { return question },
		pick: func(selected int) {
			g.back(1)
			if selected == no {
				return
			}
			if g.writeSave() != nil {
				g.announce("セーブに失敗した！\n正しく書きこめなかった。",
					"冒険は、このまま続けられる。\nもう一度セーブを試すこともできる。")
				return
			}
			g.announce("セーブした！\nタイトルの「つづきから」で、\nここから再開できる。")
		},
	})
}
