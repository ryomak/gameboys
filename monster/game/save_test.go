package game

import (
	"testing"

	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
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
		for wins := noRival; wins < rivalCount; wins++ {
			g := New()
			for rival := nagi; rival <= wins; rival++ {
				g.defeated[rival] = true
			}
			_, err := save.Decode(save.Encode(save.Data{
				Roster:   roster.Roster{Party: []battle.Monster{strongest()}},
				Wins:     save.Wins(wins),
				Position: at,
			}))
			if open := !g.blocked(id); open != (err == nil) {
				t.Errorf("map %d after %d wins: open = %v, loading: %v", id, wins, open, err)
			}
		}
	}
	if maps <= int(field.Hall) {
		t.Errorf("only %d maps were checked", maps)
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
