package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
)

// walkSpeed は、1回の更新で進む画素数。Canvas.DrawTile に合わせて4の倍数にする。
const walkSpeed = 4

func (g *Game) updateWalk(in Input) bool {
	d, held := g.steer(in)
	g.asked.Menu = g.asked.Menu || in.Menu
	g.asked.Confirm = g.asked.Confirm || in.Confirm
	if g.walkLeft == 0 {
		if g.answer() {
			return true
		}
		if !held {
			return false
		}
		next, moved := g.walker.Step(d)
		if !moved {
			turned := next.Facing != g.walker.Facing
			g.walker = next
			return turned
		}
		if to, leaving := next.Exit(); leaving && g.blocked(to) {
			g.walker.Facing = next.Facing
			return true
		}
		g.walker = next
		g.walkLeft = canvas.TileSize
	}
	g.walkLeft -= walkSpeed
	if g.walkLeft == 0 {
		g.arrive()
	}
	return true
}

// answer は、押されていた START か A に応え、歩く画面から移ったかを返す。
func (g *Game) answer() bool {
	asked := g.asked
	g.asked = Input{}
	switch {
	case asked.Menu:
		g.openStartMenu()
	case asked.Confirm:
		g.examine()
	}
	return g.scene != walkScene
}

func (g *Game) arrive() {
	walker, wild, met := g.walker.Arrive(g.rng)
	g.walker = walker
	if met {
		g.record = g.record.Find(wild.Species)
		g.fight = newFight(battle.NewWildBattle(g.roster.Party, wild, g.bag, g.roster.HasRoom()))
		g.scene = battleScene
		g.asked = Input{}
	}
}

// steer は、最後に押した向きを g.heading に記録し、進む向きを返す。
// 2つ以上押しているときは、あとから押したほうにする。
// 歩いている途中に押した向きを取りこぼさないよう、向きを使わないフレームでも呼ぶ。
func (g *Game) steer(in Input) (field.Direction, bool) {
	held, before := in.directions(), g.prev.directions()
	for d := range held {
		if held[d] && !before[d] {
			g.heading = field.Direction(d)
		}
	}
	if held[g.heading] {
		return g.heading, true
	}
	for d := range held {
		if held[d] {
			g.heading = field.Direction(d)
			return g.heading, true
		}
	}
	return g.heading, false
}

func (in Input) directions() [field.DirectionCount]bool {
	return [field.DirectionCount]bool{
		field.Down: in.Down, field.Up: in.Up, field.Left: in.Left, field.Right: in.Right,
	}
}

func (g *Game) drawField(c *canvas.Canvas) {
	const size = canvas.TileSize
	m := g.walker.Map.Get()
	width, height := m.Size()
	tiles := &g.art.maps[g.walker.Map]

	dx, dy := g.walker.Facing.Delta()
	heroX, heroY := g.walker.X*size-dx*g.walkLeft, g.walker.Y*size-dy*g.walkLeft
	cameraX := scroll(heroX, canvas.Width, width*size)
	cameraY := scroll(heroY, canvas.Height, height*size)

	for y := cameraY / size; y*size < cameraY+canvas.Height; y++ {
		for x := cameraX / size; x*size < cameraX+canvas.Width; x++ {
			c.DrawTile(tiles.at(x, y), x*size-cameraX, y*size-cameraY)
		}
	}
	hero := g.art.heroFrame(g.walker.Facing, g.walkLeft)
	g.art.drawHero(c, tiles, hero, heroX, heroY, cameraX, cameraY)
	// 主人公が奥を通るときだけ、地形に重ねておいた町の人を描き直す。
	for _, v := range tiles.villagers {
		x, y := v.X*size, v.Y*size
		if heroY < y && heroY+2*size > y && heroX+size > x && heroX < x+size {
			c.DrawImage(&g.art.villager, x-cameraX, y-size-cameraY)
		}
	}
}

// scroll は、主人公を画面の中央に置く表示の始まりを返す。マップの外は映さない。
func scroll(hero, screen, size int) int {
	return min(max(hero+canvas.TileSize/2-screen/2, 0), size-screen)
}
