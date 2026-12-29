module github.com/ryomak/gameboys/tools/artpreview

go 1.21

require (
	github.com/ryomak/gameboys/common v0.0.0
	github.com/ryomak/gameboys/monster v0.0.0
)

replace (
	github.com/ryomak/gameboys/common => ../../common
	github.com/ryomak/gameboys/monster => ../../monster
)
