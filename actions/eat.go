package actions

import (
	"gosim/entities"
	"gosim/field"
)

func Eat(fld *field.Field, creature entities.Creature) bool {
	targetEntity, ok := findFoodAround(fld, creature)
	if !ok {
		return false
	}

	for creature.GetEnergy() > 0 && targetEntity.GetHp() > 0 {
		targetEntity.SetHp(targetEntity.GetHp() - 1)
		creature.SetEnergy(creature.GetEnergy() - 1)
	}

	if targetEntity.GetHp() <= 0 {
		foodPos := targetEntity.Pos()
		if targetEntity.Type() == entities.TypeGrass {
			fld.Cells[foodPos] = entities.NewRock(foodPos)
		} else {
			delete(fld.Creatures, foodPos)
		}

		newHp := creature.GetHp() + 4
		if newHp > entities.MaxHerbivoreHp {
			newHp = entities.MaxHerbivoreHp
		}
		creature.SetHp(newHp)
	}

	return targetEntity.GetHp() <= 0
}

func findFoodAround(fld *field.Field, creature entities.Creature) (entities.Eatable, bool) {
	targetType := creature.Target()
	if targetType == "" {
		return nil, false
	}

	for _, cell := range fld.GetCellsAround(creature.Pos()) {
		if occ, ok := fld.Cells[cell]; ok && occ != nil {
			if occ.Type() == targetType {
				if eatable, ok := occ.(entities.Eatable); ok && eatable.GetHp() > 0 {
					return eatable, true
				}
			}
		}
		if cr, ok := fld.Creatures[cell]; ok && cr != nil {
			if cr.Type() == targetType {
				if eatable, ok := cr.(entities.Eatable); ok && eatable.GetHp() > 0 {
					return eatable, true
				}
			}
		}
	}

	return nil, false
}
