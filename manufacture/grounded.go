package manufacture

import (
	"fmt"

	"github.com/janearc/slayer/manufacture/cities"
)

// SlopeAware is whether a kind of building can be stood on a slope: it is
// drawn by package cities with a plinth under each of its buildings, from
// the ground it is told. The terraces, the condominium, the village and
// its house are.
func SlopeAware(name string) bool {
	row, err := kindNamed(name)
	if err != nil {
		return false
	}
	switch row.how.(type) {
	case terraceRow, condominiumRow, villageHouseRow, villageRow:
		return true
	}
	return false
}

// Grounded is a kind of building stood on a ground, in the building's own
// frame, so that each of its buildings stands on the ground under it, on a
// plinth to the lowest of it. It refuses a kind that is not slope aware,
// and a ground there is not.
func Grounded(row Kind, ground cities.Terrain) (Kind, error) {
	if ground == nil {
		return Kind{}, fmt.Errorf("manufacture: %s was given no ground to "+
			"stand on", row.name)
	}
	switch how := row.how.(type) {
	case terraceRow:
		how.ground = ground
		return Kind{name: row.name, how: how}, nil
	case condominiumRow:
		how.ground = ground
		return Kind{name: row.name, how: how}, nil
	case villageHouseRow:
		how.ground = ground
		return Kind{name: row.name, how: how}, nil
	case villageRow:
		how.ground = ground
		return Kind{name: row.name, how: how}, nil
	}
	return Kind{}, fmt.Errorf("manufacture: %s is not a kind that can be "+
		"stood on a slope", row.name)
}
