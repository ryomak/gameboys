package field

import (
	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/monster/battle"
)

// Direction は向き。
type Direction uint8

const (
	Down Direction = iota
	Up
	Left
	Right
	DirectionCount
)

// Delta は、1マス進んだときの座標の差を返す。
func (d Direction) Delta() (dx, dy int) {
	switch d {
	case Up:
		return 0, -1
	case Left:
		return -1, 0
	case Right:
		return 1, 0
	}
	return 0, 1
}

const calmSteps = 4 // 出会ったあと、出会わずに歩ける歩数

// Walker は、マップを歩く主人公。
type Walker struct {
	Position
	Facing Direction
	calm   int // 出会わずに歩ける残りの歩数
}

// Start は、町から始める主人公を返す。
func Start() Walker {
	return Walker{Position: Position{Map: Town, X: 9, Y: 7}}
}

// Step は d を向き、1マス進む。進む先に入れなければ、向きだけを変えて false を返す。
// 進んだら、次の Step の前に Arrive を呼ぶ。
func (w Walker) Step(d Direction) (Walker, bool) {
	w.Facing = d
	dx, dy := d.Delta()
	if !w.Map.Get().At(w.X+dx, w.Y+dy).Walkable() {
		return w, false
	}
	w.X += dx
	w.Y += dy
	return w, true
}

// Ahead は、向いている先のマスを調べると起きることを返す。
func (w Walker) Ahead() Spot {
	dx, dy := w.Facing.Delta()
	return w.Map.Get().spotAt(w.X+dx, w.Y+dy)
}

// Exit は、出入り口に立っていれば、行き先のマップと true を返す。Arrive で移る前に、通ってよいかを決めるのに使う。
func (w Walker) Exit() (MapID, bool) {
	to, ok := w.Map.Get().exitAt(w.X, w.Y)
	return to.Map, ok
}

// Arrive は、進んだ先のマスで起きることを決める。
// 出入り口なら行き先に移る。野生のモンスターに出会ったら、その個体と true を返す。
func (w Walker) Arrive(rng *math.Source) (Walker, battle.Monster, bool) {
	m := w.Map.Get()
	if to, ok := m.exitAt(w.X, w.Y); ok {
		w.Position = to
		return w, battle.Monster{}, false
	}
	if w.calm > 0 {
		w.calm--
		return w, battle.Monster{}, false
	}
	percent := m.At(w.X, w.Y).encounterPercent()
	if percent == 0 || rng.Intn(100) >= percent {
		return w, battle.Monster{}, false
	}
	w.calm = calmSteps
	return w, pick(m.wilds, rng), true
}
