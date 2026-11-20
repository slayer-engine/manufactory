package manufacture

import "github.com/janearc/slayer/manufacture/cities"

// concreteSkin is the name of the tower skin that is cast concrete; the
// gargoyles of a tower of that skin are concrete too, and those of every
// other skin are granite.
const concreteSkin = "concrete"

// gargoyleStoneOf is the stone the gargoyles of a tower of a skin are cut
// from: concrete for a concrete tower, granite for the rest.
func gargoyleStoneOf(skin string) string {
	if skin == concreteSkin {
		return concreteSkin
	}
	return "granite"
}

// gargoyled is a tower with the gargoyles under its ledges, each on its
// corbel set into the face, if its recipe pins them on; any other tower
// is as it was. The gargoyles are the cities package's mounts of the
// tower, which are the places of kinds of this package, made from seeds
// drawn from the tower's.
func (row towerRow) gargoyled(made good, tower *cities.Tower, from seed,
	detail string) (good, error) {
	if row.spec.Gargoyles == nil || !*row.spec.Gargoyles {
		return made, nil
	}
	mounts, err := tower.GargoyleMounts(gargoyleStoneOf(row.spec.Skin))
	if err != nil {
		return good{}, err
	}
	return gargoyleCorniceRow{}.withGargoyles(made, mounts, from, detail)
}
