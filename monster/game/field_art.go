package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

// fieldArt は、マップの画面で使う絵。
type fieldArt struct {
	maps [field.MapCount]mapTiles
	hero [field.DirectionCount]canvas.Image
}

func newFieldArt() *fieldArt {
	art := &fieldArt{maps: newMapTiles()}
	right := heroRightDrawing().image()
	art.hero = [field.DirectionCount]canvas.Image{
		field.Down:  heroDownDrawing().image(),
		field.Up:    heroUpDrawing().image(),
		field.Left:  mirrored(right),
		field.Right: right,
	}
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
		field.Tree:        {patterns: grassPatterns(), object: treeDrawing()},
		field.Water:       {patterns: waterPatterns(), edge: &edge{sides: waterSides(), corner: waterCorner(), meets: grassy}},
		field.Roof:        {patterns: []drawing{roofDrawing()}},
		field.Wall:        {patterns: []drawing{wallDrawing()}},
		field.Door:        {patterns: []drawing{doorDrawing()}},
		field.RestSign:    {patterns: []drawing{restSignDrawing()}},
		field.ShopSign:    {patterns: []drawing{shopSignDrawing()}},
		field.StorageSign: {patterns: []drawing{storageSignDrawing()}},
		field.FusionSign:  {patterns: []drawing{fusionSignDrawing()}},
		field.Villager:    {patterns: grassPatterns(), object: villagerDrawing()},
		field.ForestFloor: {patterns: []drawing{forestFloorDrawing()}},
		field.Fern:        {patterns: []drawing{fernDrawing()}},
		field.Mushroom:    {patterns: []drawing{mushroomDrawing()}},
		field.Conifer:     {patterns: []drawing{coniferDrawing()}},
		field.Stump:       {patterns: []drawing{stumpDrawing()}},
	}
}

// grassy は、草の模様を地にして描く地形かを返す。
func grassy(t field.Tile) bool {
	switch t {
	case field.Ground, field.Flower, field.TallGrass, field.Tree, field.Villager:
		return true
	}
	return false
}
