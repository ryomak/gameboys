//go:build !tinygo

package game

import (
	"strconv"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/roster"
)

// このファイルは tools/artpreview のためのもので、ROM には入らない。
// make font に集められないよう、日本語の文字列は書かない。

// noBackup は、何もセーブしていない置き場所。
type noBackup struct{}

func (noBackup) Read([]byte, int)  {}
func (noBackup) Write(int, []byte) {}

// Picture は、名前を付けた絵か画面。
type Picture struct {
	Name string
	canvas.Image
}

// PreviewScenes は、見た目を比べるための主な画面を返す。何度呼んでも同じ画面になる。
func PreviewScenes() []Picture {
	var scenes []Picture
	for _, s := range previewScenes() {
		scenes = append(scenes, shoot(s.name, s.game))
	}
	return scenes
}

type previewScene struct {
	name string
	game *Game
}

func previewScenes() []previewScene {
	title, partner := New(noBackup{}), New(noBackup{})
	partner.Update(Input{Confirm: true})
	town, grassland := previewWalk(), previewWalk()
	grassland.walker.Position = field.Position{Map: field.Grassland, X: 11, Y: 9}

	three := battle.NewMonster(&battle.Hidaneko, partnerLevel)
	lesson := battle.Hidaneko.Learnset[0]
	four, _ := battle.NewMonster(&battle.Hidaneko, lesson.Level).Learn(lesson.Move)

	status := previewWalk()
	status.openStatus(0)

	return []previewScene{
		{"title", title},
		{"partner", partner},
		{"town", town},
		{"grassland", grassland},
		{"battle-message", previewBattle(three, 0)},
		{"battle-command", previewBattle(three, 1)},
		{"battle-moves3", previewBattle(three, 2)},
		{"battle-moves4", previewBattle(four, 2)},
		{"status", status},
	}
}

// PreviewWalk は、町で d に1マス歩く画面を返す。
// 先頭は歩く前で、そのあとに Update を1回呼ぶごとの画面が、着くまで並ぶ。
// 進む先に入れなければ、歩いていない画面を残さないよう panic にする。
func PreviewWalk(d field.Direction) []Picture {
	in := [field.DirectionCount]Input{
		field.Down: {Down: true}, field.Up: {Up: true}, field.Left: {Left: true}, field.Right: {Right: true},
	}[d]
	g := previewWalk()
	g.walker.Facing = d
	start := g.walker.Position
	frames := []Picture{shoot("", g)}
	for {
		g.Update(in)
		if g.walker.Position == start {
			panic("preview: the way is blocked")
		}
		frames = append(frames, shoot("", g))
		if g.walkLeft == 0 {
			return frames
		}
	}
}

// PreviewMonster は、s の名前と、相手の側と味方の側の絵を並べた札を返す。
func PreviewMonster(s *battle.Species) Picture {
	const margin = 4
	g := New(noBackup{})
	enemy, player := g.pictureOf(s, battle.Enemy), g.pictureOf(s, battle.Player)
	width, height := 2*pictureSize+3*margin, pictureSize+24
	c := canvas.New()
	c.Clear(colorGrass)
	font.Font.Draw(c, s.Name, margin, margin, colorOutline)
	drawStanding(c, enemy, margin, height-pictureSize-margin)
	drawStanding(c, player, 2*margin+pictureSize, height-pictureSize-margin)
	pix := make([]uint8, 0, width*height)
	for y := 0; y < height; y++ {
		pix = append(pix, c.Pix[y*canvas.Width:y*canvas.Width+width]...)
	}
	return Picture{Name: s.Name, Image: canvas.Image{Width: width, Height: height, Pix: pix}}
}

// PreviewArt は、ゲームが使うすべての絵を返す。モンスターは相手の側の絵を返す。
func PreviewArt() []Picture {
	g := New(noBackup{})
	var art []Picture
	for d, name := range [field.DirectionCount]string{
		field.Down: "hero down", field.Up: "hero up", field.Left: "hero left", field.Right: "hero right",
	} {
		art = append(art,
			Picture{name, g.art.hero[d]},
			Picture{name + " step 1", g.art.steps[d][0]},
			Picture{name + " step 2", g.art.steps[d][1]},
		)
	}
	terrains := newTerrains()
	for t, name := range [field.TileCount]string{
		field.Ground: "ground", field.Path: "path", field.Flower: "flower", field.TallGrass: "tall grass",
		field.Tree: "tree", field.Water: "water", field.Roof: "roof", field.Wall: "wall", field.Door: "door",
		field.RestSign: "rest sign", field.ShopSign: "shop sign", field.StorageSign: "storage sign",
		field.FusionSign: "fusion sign", field.Villager: "villager",
		field.ForestFloor: "forest floor", field.Fern: "fern", field.Mushroom: "mushroom", field.Conifer: "conifer", field.Stump: "stump",
		field.CaveMouth: "cave mouth", field.CaveFloor: "cave floor", field.GlowMoss: "glow moss",
		field.CaveWall: "cave wall", field.Stalagmite: "stalagmite", field.Crystal: "crystal",
		field.GrasslandRivalFigure: "grassland rival", field.ForestRivalFigure: "forest rival", field.CaveRivalFigure: "cave rival",
		field.HallFloor: "hall floor", field.Carpet: "carpet", field.HallWall: "hall wall", field.Pillar: "pillar",
		field.ChampionFigure: "champion", field.YomiFigure: "yomi",
		field.TowerFloor: "tower floor", field.TowerWall: "tower wall", field.TowerWindow: "tower window",
	} {
		if name == "" {
			panic("preview: a tile has no name")
		}
		if field.Tile(t) == field.GrasslandRivalFigure {
			art = append(art, Picture{name, g.art.maps[field.Grassland].person})
			continue
		}
		if field.Tile(t) == field.Villager {
			art = append(art, Picture{name, g.art.maps[field.Town].person})
			continue
		}
		if style, ok := houseStyleFor(field.Tile(t)); ok {
			pix := make([]uint8, housePixels)
			style.draw(pix)
			art = append(art, Picture{"house " + name, canvas.Image{Width: houseWidth, Height: houseHeight, Pix: pix}})
			continue
		}
		if field.Tile(t) == field.Tree {
			continue // 木は、草の模様の上に別に重ねる
		}
		art = append(art, terrainPictures("tile "+name, &terrains[t])...)
	}
	for shape, name := range [treeShapeCount]string{tallTree: "tree tall", wideTree: "tree wide", lowTree: "tree low"} {
		if treeShape(shape) != noTree {
			art = append(art, Picture{name, g.art.trees[shape]})
		}
	}
	for _, s := range battle.AllSpecies() {
		art = append(art, Picture{s.Name, g.drawingOf(s).image()})
	}
	return art
}

// terrainPictures は、t の模様ごとの絵と、境目の絵を返す。
func terrainPictures(name string, t *terrain) []Picture {
	var pictures []Picture
	for i, p := range t.decode().patterns {
		numbered := name
		if len(t.patterns) > 1 {
			numbered += " " + strconv.Itoa(i+1)
		}
		pictures = append(pictures, Picture{numbered, canvas.Image{Width: canvas.TileSize, Height: canvas.TileSize, Pix: p}})
	}
	if t.edge != nil {
		pictures = append(pictures, Picture{name + " sides", t.edge.sides.image()}, Picture{name + " corner", t.edge.corner.image()})
	}
	return pictures
}

// previewWalk は、最初の候補を相棒に選び、町に立った状態を返す。
func previewWalk() *Game {
	g := New(noBackup{})
	for g.scene != walkScene {
		g.Update(Input{Confirm: true})
	}
	return g
}

// previewBattle は、partner が野生のモンスターに出会い、A を confirms 回押した状態を返す。
func previewBattle(partner battle.Monster, confirms int) *Game {
	g := previewWalk()
	g.roster = roster.Roster{Party: []battle.Monster{partner}}
	g.fight = newFight(battle.NewWildBattle(g.roster.Party, battle.NewMonster(&battle.Soyosuzume, 3), g.bag, true))
	g.scene = battleScene
	for i := 0; i < confirms; i++ {
		g.Update(Input{Confirm: true})
	}
	return g
}

func shoot(name string, g *Game) Picture {
	c := canvas.New()
	g.Draw(c)
	return Picture{Name: name, Image: canvas.Image{Width: canvas.Width, Height: canvas.Height, Pix: c.Pix[:]}}
}
