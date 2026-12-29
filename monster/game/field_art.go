package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

// fieldArt は、マップの画面で使う絵。
type fieldArt struct {
	maps   [field.MapCount]mapTiles
	trees  [treeShapeCount]canvas.Image
	hero   [field.DirectionCount]canvas.Image
	behind canvas.Image // 木の奥にいる主人公を描くたびに使い回す
}

func newFieldArt() *fieldArt {
	art := &fieldArt{trees: newTrees()}
	art.maps = newMapTiles(&art.trees)
	left, right := heroRightDrawing().image(), heroRightDrawing().image()
	mirror(left)
	art.hero = [field.DirectionCount]canvas.Image{
		field.Down:  heroDownDrawing().image(),
		field.Up:    heroUpDrawing().image(),
		field.Left:  left,
		field.Right: right,
	}
	art.behind = right
	art.behind.Pix = make([]uint8, len(right.Pix))
	return art
}

// newTerrains は、地形ごとの絵を返す。
func newTerrains() [field.TileCount]terrain {
	return [field.TileCount]terrain{
		field.Ground: {patterns: grassPatterns()},
		field.Path:   {patterns: pathPatterns(), edge: &edge{sides: pathSides(), corner: pathCorner(), meets: grassy}},
		field.Flower: {patterns: grassPatterns(), object: flowerDrawing()},
		field.TallGrass: {patterns: tallGrassPatterns(), edge: &edge{
			sides: tallGrassSides(), corner: tallGrassCorner(),
			meets: func(t field.Tile) bool { return t != field.TallGrass },
		}},
		field.Tree:                 {patterns: grassPatterns()[:1]}, // 木の重なりとの組み合わせで絵が増え、EWRAM と起動時間を使うので、1種類に絞る
		field.Water:                {patterns: waterPatterns(), edge: &edge{sides: waterSides(), corner: waterCorner(), meets: grassy}},
		field.Roof:                 {patterns: []drawing{roofDrawing()}},
		field.Wall:                 {patterns: []drawing{wallDrawing()}},
		field.Door:                 {patterns: []drawing{doorDrawing()}},
		field.RestSign:             {patterns: []drawing{restSignDrawing()}},
		field.ShopSign:             {patterns: []drawing{shopSignDrawing()}},
		field.StorageSign:          {patterns: []drawing{storageSignDrawing()}},
		field.FusionSign:           {patterns: []drawing{fusionSignDrawing()}},
		field.Villager:             {patterns: grassPatterns(), object: villagerDrawing()},
		field.ForestFloor:          {patterns: []drawing{forestFloorDrawing()}},
		field.Fern:                 {patterns: []drawing{fernDrawing()}},
		field.Mushroom:             {patterns: []drawing{mushroomDrawing()}},
		field.Conifer:              {patterns: []drawing{coniferDrawing()}},
		field.Stump:                {patterns: []drawing{stumpDrawing()}},
		field.CaveMouth:            {patterns: []drawing{caveMouthDrawing()}},
		field.CaveFloor:            {patterns: []drawing{caveFloorDrawing()}},
		field.GlowMoss:             {patterns: []drawing{glowMossDrawing()}},
		field.CaveWall:             {patterns: []drawing{caveWallDrawing()}},
		field.Stalagmite:           {patterns: []drawing{stalagmiteDrawing()}},
		field.Crystal:              {patterns: []drawing{crystalDrawing()}},
		field.GrasslandRivalFigure: {patterns: grassPatterns(), object: grasslandRivalFigureDrawing()},
		field.ForestRivalFigure:    {patterns: []drawing{forestRivalFigureDrawing()}},
		field.CaveRivalFigure:      {patterns: []drawing{caveRivalFigureDrawing()}},
		field.HallFloor:            {patterns: []drawing{hallFloorDrawing()}},
		field.Carpet:               {patterns: []drawing{carpetDrawing()}},
		field.HallWall:             {patterns: []drawing{hallWallDrawing()}},
		field.Pillar:               {patterns: []drawing{pillarDrawing()}},
		field.ChampionFigure:       {patterns: []drawing{championFigureDrawing()}},
	}
}

// grassy は、草の模様を地にして描く地形かを返す。
func grassy(t field.Tile) bool {
	switch t {
	case field.Ground, field.Flower, field.TallGrass, field.Tree, field.Villager, field.GrasslandRivalFigure:
		return true
	}
	return false
}
