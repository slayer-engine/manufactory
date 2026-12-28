package manufacture

import (
	"github.com/slayer-engine/manufactory/manufacture/clothing"
	"github.com/slayer-engine/scrith/maths"
)

// droppedClothes is the row of a bra lying where it was dropped.
type droppedClothes struct{ bra clothing.Bra }

// owner is the package that sews it.
func (droppedClothes) owner() string { return packagePath[clothing.Bra]() }

// made is the bra with the checked seed.
func (row droppedClothes) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	row.bra.Seed = from.number
	pieces, err := row.bra.Dropped()
	if err != nil {
		return good{}, err
	}
	var box maths.Box
	for i, one := range pieces {
		room, ok := one.Shape.(interface{ Bounds() maths.Box })
		if !ok {
			return good{}, errGood
		}
		have := room.Bounds()
		if i == 0 {
			box = have
		}
		box.Min = maths.V(min(box.Min.X, have.Min.X), min(box.Min.Y, have.Min.Y), min(box.Min.Z, have.Min.Z))
		box.Max = maths.V(max(box.Max.X, have.Max.X), max(box.Max.Y, have.Max.Y), max(box.Max.Z, have.Max.Z))
	}
	return good{native: pieces, extent: &box}, nil
}

// droppedRows are the clothes that nobody is wearing.
func droppedRows() map[string]maker {
	table := clothing.DefaultBra()
	table.Table = .234 // the round table in the owner's cabin
	return map[string]maker{
		"bra":               droppedClothes{bra: clothing.DefaultBra()},
		"bra-on-side-table": droppedClothes{bra: table},
	}
}
