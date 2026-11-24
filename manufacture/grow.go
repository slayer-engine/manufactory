package manufacture

import (
	"cmp"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/manufacture/branching"
	"github.com/janearc/slayer/manufacture/plants/ferns"
	"github.com/janearc/slayer/maths"
)

// slot is which of a thing's matters a part is made of. body is what
// a thing is mainly made of: a stone's stone, a can's metal, a plant's
// wood. leaf is what a plant's leaves are.
type slot int

const (
	body slot = iota
	leaf
)

// form is what one part of a thing is shaped like: a rule for a
// surface, cut as finely as asked. a tube and a lump are forms.
type form interface {
	skin(fine cut) surface
}

// part is one piece of a made thing: a form, where it sits in the
// thing's space, how finely it is cut, and which matter it is of.
type part struct {
	shape    form
	space    maths.Subspace
	fine     cut
	of       slot
	terminal bool // foliage carried by a terminal branchlet
	rigTurn  bool // upper enclosure; metadata only, no change to the specimen
}

// skin is the part's surface in the thing's space.
func (one part) skin() surface {
	return one.shape.skin(one.fine).placed(one.space)
}

// Joint and sleeve geometry is shared with branching forms.
type joint = branching.Joint
type sleeve = branching.Sleeve

var errSleeve = branching.ErrSleeve

func newSleeve(joints []joint, fine cut, of slot) (sleeve, error) {
	return branching.NewSleeve(joints, fine.around, int(of))
}

func newLeaf(joints []joint, of slot) (sleeve, error) {
	return branching.NewLeaf(joints, int(of))
}

// Limb state and placement belong to the shared branching engine.
type limb = branching.Limb

var errLimb = branching.ErrLimb
var newLimb = branching.NewLimb
var scaleOf = branching.ScaleOf

// along is the limb's parts on runs already worked out, for a limb of
// a size: every piece in every sleeve, piece by piece, and within a
// piece sleeve by sleeve, which is ninja's order.
func limbAlong(made limb, of size, runs []place) ([]part, error) {
	var parts []part
	for piece, run := range runs {
		for _, skin := range made.Skins {
			one, err := sleevePiece(skin, piece, of, run)
			if err != nil {
				return nil, err
			}
			parts = append(parts, one)
		}
	}
	return parts, nil
}

// piece is one piece of the sleeve on a limb of a size: a tube from
// one joint's radius to the next's, where the piece runs.
func sleevePiece(skin sleeve, index int, of size, run place) (part, error) {
	door := newTube
	if skin.Flat {
		door = newBlade
	}
	shape, err := door(run.Size.Length,
		measure.Metres(skin.Joints[index].Radius(inScene(of.Length), inScene(of.Girth))),
		measure.Metres(skin.Joints[index+1].Radius(inScene(of.Length), inScene(of.Girth))))
	if err != nil {
		return part{}, err
	}
	return part{shape: shape, space: run.Space, fine: cut{around: skin.Sides},
		of: slot(skin.Role), terminal: skin.Terminal}, nil
}

// Recursive growth and arrangements belong to the shared branching engine.
type arrangement = branching.Arrangement
type carried = branching.Carried
type growth = branching.Growth

var errGrowth = branching.ErrGrowth
var newGrowth = branching.NewGrowth

func grownParts(grown growth, on place, from seed) ([]part, error) {
	return branching.Parts(grown, on, from, limbAlong)
}

// sleeved is a round sleeve cut so many sides round.
func sleeved(joints []joint, around int, of slot) (sleeve, error) {
	fine, err := cutInto(around)
	if err != nil {
		return sleeve{}, err
	}
	return newSleeve(joints, fine, of)
}

// stemCarrying is a stem of so many pieces in its sleeves, each piece
// carrying limbs of so many pieces in theirs, set by an arrangement.
func stemCarrying(stemPieces int, stemDroop float64, stemSkins []sleeve,
	where arrangement, pieces int, droop float64,
	skins []sleeve) (growth, error) {
	stem, stemError := newLimb(stemPieces, 1, stemDroop, stemSkins...)
	bough, boughError := newLimb(pieces, 1, droop, skins...)
	borne, growthError := newGrowth(bough)
	if err := cmp.Or(stemError, boughError, growthError); err != nil {
		return growth{}, err
	}
	return newGrowth(stem, carried{Where: where, What: borne})
}

// trunkCarrying is a trunk carrying whorls of a growth up its height.
func trunkCarrying(trunk sleeve, count, lowest int, set habit,
	what growth) (growth, error) {
	stem, err := newLimb(1, 1, 0, trunk)
	if err != nil {
		return growth{}, err
	}
	whorled, err := newWhorls(count, lowest, set)
	if err != nil {
		return growth{}, err
	}
	return newGrowth(stem, carried{Where: whorled, What: what})
}

// norwayShoots is how a norway spruce sets its branchlets along each
// piece of a branch: one at a time, each half a turn from the last, so
// they stand in two rows, leaning out from the branch, shorter toward
// its tip. set by eye, mine, 2026-10-14; none is measured.
func norwayShoots() habit {
	return habit{
		Turn:  measure.Radians(fullTurn / 2),
		Start: 0.15, Top: 0.95,
		Thinning: 0, Fewest: 1,
		Stray: 0.05,
		Low:   measure.Degrees(65), Lift: measure.Degrees(10),
		Sway:  measure.Degrees(8),
		Reach: 1.1, Shortening: 0.4, Uneven: 0.2,
		Girth: 0.4, Least: 0.01,
	}
}

// fernGrowth is how a fern is grown: a short crown carrying a ring of fronds
// leaning out, each a tapering stalk carrying leaflets, each a blade.
//
// the size it is grown at is a frond's length and its stalk's radius at the
// foot. the numbers are set by eye, mine, 2026-10-06, and are not in the fern's
// row yet, as the spruce's now are (families step 4).
//
// only newWhorls and newRing can refuse here, for a count a row got
// wrong; the rest is made of this function's own numbers.
func fernGrowth(fronds, leaflets int) (growth, error) {
	const crownSides, stalkSides = 6, 4
	const crownSpan, lean, stray, uneven = 0.03, -35, 0.3, 0.2
	blade, bladeError := newLeaf([]joint{{OfGirth: 1}, {OfGirth: 0.2}}, leaf)
	stalk, stalkError := sleeved([]joint{{OfGirth: 1}, {OfGirth: 0.15}},
		stalkSides, body)
	pairs, pairsError := newWhorls(leaflets, 1, ferns.GrowthHabit())
	frond, frondError := stemCarrying(1, 0, []sleeve{stalk}, pairs, 1, 0,
		[]sleeve{blade})
	stub, stubError := sleeved([]joint{{OfGirth: 3}, {OfGirth: 3}},
		crownSides, body)
	crown, crownError := newLimb(1, crownSpan, 0, stub)
	round, roundError := newRing(fronds, measure.Metres(0),
		measure.Degrees(lean), stray, uneven, 0)
	// These constructors are pure. Return the first refusal in the same
	// order as the recipe, before any provisional growth is used.
	if err := cmp.Or(bladeError, stalkError, pairsError, frondError,
		stubError, crownError, roundError); err != nil {
		return growth{}, err
	}
	return newGrowth(crown, carried{Where: round, What: frond})
}
