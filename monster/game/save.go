package game

import (
	"bytes"
	"errors"

	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/save"
)

// Backup は、電源を切っても残るセーブの置き場所。どちらも先頭から len バイトを扱う。
type Backup interface {
	Read(dst []byte)
	Write(src []byte)
}

// errNotWritten は、書いた内容と、読み直した内容が違うことを表す。
var errNotWritten = errors.New("game: save data was not written correctly")

// hasSave は、続きから遊べる、正しいセーブがあるかを返す。
func (g *Game) hasSave() bool {
	return g.saveErr == nil
}

func (g *Game) readBackup() []byte {
	b := make([]byte, save.Size)
	g.backup.Read(b)
	return b
}

// writeSave は、いまの状態をセーブし、正しく書けたかを、読み直して確かめる。
// GBA のメモリに余裕がないので、書けたときは復元まではしない。
func (g *Game) writeSave() error {
	want := save.Encode(g.snapshot())
	g.backup.Write(want)
	got := g.readBackup()
	if !bytes.Equal(got, want) {
		_, g.saveErr = save.Decode(got)
		return errNotWritten
	}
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
	if g.hasSave() || g.saveErr == save.ErrVersion {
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
					"前のセーブも、\n消えてしまったかもしれない。",
					"冒険は、このまま続けられる。\nもう一度セーブを試すこともできる。")
				return
			}
			g.announce("セーブした！\nタイトルの「つづきから」で、\nここから再開できる。")
		},
	})
}
