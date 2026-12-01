package actions

import (
	"fmt"
	"gosim/entities"
	"gosim/field"
	"maps"
	"slices"
)

func MakeAllMove(fld *field.Field) {
	creatures := getAllCreatures(fld)
	for _, creature := range creatures {
		//проверка, не съедено ли уже животное
		if _, ok := fld.Creatures[creature.Pos()]; !ok {
			continue
		}
		MakeMove(fld, creature)
	}
	makeAllFullSpeed(fld)
}

func makeAllFullSpeed(fld *field.Field) {
	creatures := getAllCreatures(fld)
	for _, creature := range creatures {
		creature.SetEnergy(entities.MaxHerbivoreEnergy)
	}
}

func IsGameOver(fld *field.Field) (bool, entities.EntityType) {
	stats := NewStats()
	stats.Update(fld)
	fmt.Println(stats)
	if stats.CountHerbivores == 0 {
		return true, entities.TypePredator
	}
	if stats.CountGrass == 0 {
		return true, entities.TypeHerbivore
	}
	return false, ""
}

func getAllCreatures(fld *field.Field) []entities.Creature {
	return slices.Collect(maps.Values(fld.Creatures))
}
