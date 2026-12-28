package field

import (
	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/monster/battle"
)

// wild は出現表の1行。
type wild struct {
	species            *battle.Species
	minLevel, maxLevel int
	percent            int // 出会ったときに、この種類になる割合。表の合計を 100 にする
}

// pick は、出現表の割合に従って1匹を選ぶ。
func pick(table []wild, rng *math.Source) battle.Monster {
	roll := rng.Intn(100)
	i := 0
	for roll >= table[i].percent {
		roll -= table[i].percent
		i++
	}
	w := table[i]
	return battle.NewMonster(w.species, w.minLevel+rng.Intn(w.maxLevel-w.minLevel+1))
}
