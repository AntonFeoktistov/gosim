package main

import (
	"gosim/actions"
	"gosim/field"
	"gosim/render"
	"time"
)

func main() {
	fld := field.NewField(10, 10)
	actions.InitField(fld)
	render.PrintField(*fld)
	isFinished, _ := actions.IsGameOver(fld)
	for !isFinished {
		actions.MakeAllMove(fld)
		render.PrintField(*fld)
		time.Sleep(2 * time.Second)
		isFinished, _ = actions.IsGameOver(fld)
	}

}
