package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

// fieldArt は、マップの画面で使う絵。
type fieldArt struct {
	tiles [field.TileCount]canvas.Tile
	hero  [field.DirectionCount]canvas.Image
}

func newFieldArt() *fieldArt {
	art := &fieldArt{}
	for i, d := range tileDrawings() {
		art.tiles[i] = canvas.NewTile(d.pixels())
	}
	right := heroRightDrawing().image()
	art.hero = [field.DirectionCount]canvas.Image{
		field.Down:  heroDownDrawing().image(),
		field.Up:    heroUpDrawing().image(),
		field.Left:  mirrored(right),
		field.Right: right,
	}
	return art
}

// tileDrawings は、地形ごとの絵を返す。大きさは、どれも canvas.Tile と同じにする。
func tileDrawings() [field.TileCount]drawing {
	return [field.TileCount]drawing{
		field.Ground:               groundDrawing(),
		field.Path:                 pathDrawing(),
		field.Flower:               flowerDrawing(),
		field.TallGrass:            tallGrassDrawing(),
		field.Tree:                 treeDrawing(),
		field.Water:                waterDrawing(),
		field.Roof:                 roofDrawing(),
		field.Wall:                 wallDrawing(),
		field.Door:                 doorDrawing(),
		field.RestSign:             restSignDrawing(),
		field.ShopSign:             shopSignDrawing(),
		field.StorageSign:          storageSignDrawing(),
		field.FusionSign:           fusionSignDrawing(),
		field.Villager:             villagerDrawing(),
		field.ForestFloor:          forestFloorDrawing(),
		field.Fern:                 fernDrawing(),
		field.Mushroom:             mushroomDrawing(),
		field.Conifer:              coniferDrawing(),
		field.Stump:                stumpDrawing(),
		field.CaveMouth:            caveMouthDrawing(),
		field.CaveFloor:            caveFloorDrawing(),
		field.GlowMoss:             glowMossDrawing(),
		field.CaveWall:             caveWallDrawing(),
		field.Stalagmite:           stalagmiteDrawing(),
		field.Crystal:              crystalDrawing(),
		field.GrasslandRivalFigure: grasslandRivalFigureDrawing(),
		field.ForestRivalFigure:    forestRivalFigureDrawing(),
		field.CaveRivalFigure:      caveRivalFigureDrawing(),
		field.HallFloor:            hallFloorDrawing(),
		field.Carpet:               carpetDrawing(),
		field.HallWall:             hallWallDrawing(),
		field.Pillar:               pillarDrawing(),
		field.ChampionFigure:       championFigureDrawing(),
	}
}
