package field

import (
	"gosim/entities"
	"gosim/position"
)

type Field struct {
	Rows      int
	Cols      int
	Cells     map[position.Position]entities.Occupier
	Creatures map[position.Position]entities.Creature
}

func NewField(rows, cols int) *Field {
	cells := make(map[position.Position]entities.Occupier, rows*cols)
	creatures := make(map[position.Position]entities.Creature)

	for y := 1; y <= rows; y++ {
		for x := 1; x <= cols; x++ {
			cells[position.Position{X: x, Y: y}] = nil
		}
	}
	return &Field{Rows: rows, Cols: cols, Cells: cells, Creatures: creatures}
}

func (f *Field) GetCellsAround(pos position.Position) []position.Position {
	cellsAround := make([]position.Position, 0)

	directions := []position.Position{
		{X: 0, Y: -1}, // вверх
		{X: 0, Y: 1},  // вниз
		{X: -1, Y: 0}, // влево
		{X: 1, Y: 0},  // вправо
	}

	for _, dir := range directions {
		cellAround := position.Position{
			X: pos.X + dir.X,
			Y: pos.Y + dir.Y,
		}
		if _, ok := f.Cells[cellAround]; ok {
			cellsAround = append(cellsAround, cellAround)
		}
	}

	return cellsAround
}
