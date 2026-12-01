package actions

import (
	"gosim/entities"
	"gosim/field"
)

type Stats struct {
	CountHerbivores int
	CountPredators  int
	CountGrass      int
}

func NewStats() *Stats {
	return &Stats{}
}

func (c *Stats) Update(fld *field.Field) {
	c.CountHerbivores = 0
	c.CountPredators = 0
	c.CountGrass = 0

	for _, occ := range fld.Cells {
		if occ != nil && occ.Type() == entities.TypeGrass {
			c.CountGrass++
		}
	}

	for _, cr := range fld.Creatures {
		if cr == nil {
			continue
		}
		switch cr.Type() {
		case entities.TypeHerbivore:
			c.CountHerbivores++
		case entities.TypePredator:
			c.CountPredators++
		}
	}
}
