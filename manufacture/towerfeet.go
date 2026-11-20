package manufacture

import (
	"github.com/janearc/slayer/manufacture/cities"
	"github.com/janearc/slayer/maths"
)

// retailTowerSalt is mixed into the seed of the shops a tower carries, so
// that they are not the seeds of its signs or its gargoyles. A choice.
const retailTowerSalt = 0x53484f50544f5752

// retailStretchShift is how far a face's number is shifted up in the seed
// of a stretch of it, clear of the stretch's own number. A choice.
const retailStretchShift = 8

// retailed is the good with shops at the foot of a tower, if its recipe pins
// retail on: on each wall of the tower's lowest segment that fronts open
// ground, a podium of units from the retail data, as a block has, stood
// against the wall in each stretch of it that no other part of the plan
// covers. The units are the shared ones of retail_ground.go. A tower whose
// recipe does not pin retail on, or that has no wall that fronts open
// ground, is returned as it is.
func retailed(made good, spec TowerSpec, tower *cities.Tower, from seed,
	detail string) (good, error) {
	if spec.Retail == nil || !*spec.Retail {
		return made, nil
	}
	if retailBookError != nil {
		return good{}, retailBookError
	}
	faces, err := tower.FootFaces()
	if err != nil {
		return good{}, err
	}
	all := []good{made}
	level := max(retailLevel(detail), 0)
	for number, face := range faces {
		for stretch, span := range footStretches(face) {
			strip := sow(from.number ^ retailTowerSalt ^
				uint64(number<<retailStretchShift|stretch))
			shops, found, err := retailStrip(strip, level, span[1]-span[0])
			if err != nil {
				return good{}, err
			}
			if !found {
				continue
			}
			placed, err := shops.placed(maths.NewSubspace(
				face.Mid.Add(face.Along.Scale(span[0])), maths.Orientation{
					X: face.Along, Y: maths.Up, Z: face.Out}, spaceOne))
			if err != nil {
				return good{}, err
			}
			all = append(all, placed)
		}
	}
	if len(all) == 1 {
		return made, nil
	}
	return gather(all...)
}

// footStretches are the stretches of a face that shops may stand in, as
// distances from its middle along it: the stretches nothing covers, or all
// of it.
func footStretches(face cities.FootFace) [][2]float64 {
	if len(face.Clear) == 0 {
		return [][2]float64{{-face.Length * spaceHalf, face.Length * spaceHalf}}
	}
	return face.Clear
}

// retailStrip is a podium of units a seed draws, as wide as a stretch of
// wall, standing on the ground with its back at the origin and its front
// out along z, its left end at the origin: the same units, stood the same
// way, as a block's. It says whether there was room for a unit.
func retailStrip(from seed, level int, width float64) (good, bool, error) {
	grounds := retailBookRead.Grounds
	placed, used, err := retailBlockRow{}.placed(from, level,
		width-2*grounds.Margin)
	if err != nil || len(placed) == 0 {
		return good{}, false, err
	}
	box := maths.Box{Min: maths.V(0, 0, 0), Max: maths.V(width, 0, 0)}
	shops, err := retailBlockRow{}.podium(placed, box, used)
	return shops, err == nil, err
}
