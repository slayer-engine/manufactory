package ferns

import (
	"cmp"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/manufacture/branching"
)

// Growth makes a fern crown carrying fronds, each bearing paired leaflets.
// body and leaf name the maker's material roles for stalk and blades.
func Growth(fronds, leaflets, body, leaf int) (branching.Growth, error) {
	const crownSides, stalkSides = 6, 4
	const crownSpan, lean, stray, uneven = 0.03, -35, 0.3, 0.2
	blade, bladeError := branching.NewLeaf([]branching.Joint{{OfGirth: 1}, {OfGirth: 0.2}}, leaf)
	stalk, stalkError := branching.NewSleeve([]branching.Joint{{OfGirth: 1}, {OfGirth: 0.15}}, stalkSides, body)
	pairs, pairsError := branching.NewWhorls(leaflets, 1, GrowthHabit())
	frond, frondError := branching.StemCarrying(1, 0, []branching.Sleeve{stalk}, pairs, 1, 0,
		[]branching.Sleeve{blade})
	stub, stubError := branching.NewSleeve([]branching.Joint{{OfGirth: 3}, {OfGirth: 3}}, crownSides, body)
	crown, crownError := branching.NewLimb(1, crownSpan, 0, stub)
	round, roundError := branching.NewRing(fronds, 0, measure.Degrees(lean).InRadians(), stray, uneven, 0)
	if err := cmp.Or(bladeError, stalkError, pairsError, frondError,
		stubError, crownError, roundError); err != nil {
		return branching.Growth{}, err
	}
	return branching.NewGrowth(crown, branching.Carried{Where: round, What: frond})
}
