package manufacture

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// The kind and the limits of a pierced plate. The limits were picked
// by the cockpit work, 2026-12-15, and none is measured.
const (
	// mechanismPierced is the kind of solid a pierced plate is.
	mechanismPierced = "pierced"
	// piercedAround is the fewest sides a round outline or a round
	// hole is cut into, however coarsely the plate is cut. At a
	// fifteenth of a turn a side, a gauge's window reads as round.
	piercedAround = 24
	// piercedMost is the most sides a round outline or a round hole is cut
	// into, however finely the plate is cut: the most sides cutInto gives
	// a cut, 64, so that a panel of sixty gauges has 3844 corners, well
	// inside geometry.PierceMostPoints, and no cut makes more.
	piercedMost = 64
	// piercedWeb is the least metal left between two holes, and
	// between a hole and the plate's edge, in metres: a hundredth
	// of a millimetre, the least length a solid may have.
	piercedWeb = 0.00001
	// piercedMostCorners is the most corners an outline may have.
	piercedMostCorners = 512
)

// A corner a pierced plate may have lies inside what geometry.Pierced
// takes. This is checked as the program is built.
const _ uint = geometry.PierceMostReach - piercedReach

// The least and most a length of a pierced plate may be, and the
// furthest a corner may lie from the origin, in metres. Each is the
// bound validate's own check puts on a solid's lengths, picked by the
// cockpit work, 2026-12-15: a hundredth of a millimetre, and a thousand
// metres.
const (
	piercedShortest = piercedWeb
	piercedLongest  = 1000
	piercedReach    = 1000
	// piercedLeastCorners is the fewest corners an outline may have. It
	// is defined: a triangle is the plainest ring.
	piercedLeastCorners = 3
	// piercedHalf is a half. It is defined.
	piercedHalf = .5
)

// mechanismHole is one hole through a pierced plate. At is its middle
// on the plate, x then y, in metres from the plate's own middle. A
// round hole has a Radius above nought and no Size. A square one has
// a Size, its width then its height, both above nought, and no
// Radius.
type mechanismHole struct {
	At     [2]float64 `yaml:"at"`
	Radius float64    `yaml:"radius,omitempty"`
	Size   [2]float64 `yaml:"size,omitempty"`
}

// The reasons a pierced plate has no shape that need no figures.
var (
	errPiercedStray = errors.New("a pierced plate has no bore, sweep, " +
		"taper, profile or path")
	errPiercedBox = errors.New("a box plate has a size and no radius, " +
		"length or outline")
	errPiercedSize = errors.New("a box plate's size is not one a solid " +
		"can have")
	errPiercedDisc = errors.New("a disc plate has a radius and a length " +
		"and no size or outline")
	errPiercedNone = errors.New("a pierced plate has a size, a radius " +
		"and length, or an outline and length")
	errPiercedHole = errors.New("is round, with a radius, or square, " +
		"with a size, and not both")
)

// piercedLength is whether a length is one a pierced plate may have.
func piercedLength(length float64) bool {
	return length >= piercedShortest && length <= piercedLongest
}

// piercedPlace is whether a corner or a hole's middle is finite and
// within reach of the origin.
func piercedPlace(at [2]float64) bool {
	return math.Abs(at[0]) <= piercedReach &&
		math.Abs(at[1]) <= piercedReach
}

// validPierced is nil when a pierced plate has a shape, and otherwise
// says what is wrong with it. A pierced plate lies in its own x and
// y, with its thickness along z and its middle at the origin. Its
// edge is given in exactly one of three ways.
//
// As a box: Size, its width, height and thickness, with no Radius,
// Length or Outline. As a disc: Radius and Length, the thickness,
// with no Size or Outline. As an outline: Outline, at least three and
// at most piercedMostCorners corners, and Length, the thickness, with
// no Size or Radius.
//
// Every length is one a solid may have, as validate's own check has
// it, and every corner of an outline is finite and within a thousand
// metres. Bore, SweepDeg, Taper, Profile and Path are nought or
// empty. A plate may have no holes, and at most
// geometry.PierceMostHoles.
//
// Each hole is round or square as mechanismHole says, with every
// size one a solid may have. A hole whose shape is wrong is told by
// its place in the list, counted from nought.
//
// The plate must be one geometry.Pierced can cut, with at least
// piercedWeb left between any two holes and between each hole and
// the edge. A plate it refuses is told with its reason.
//
// Its corners, counted with every round ring cut into piercedMost sides,
// the most any cut gives, are no more than geometry.PierceMostPoints.
// What is checked holds for every cut: see piercedShapes.
func (solid mechanismSolid) validPierced() error {
	if solid.Bore != 0 || solid.SweepDeg != 0 || solid.Taper != 0 ||
		len(solid.Profile) != 0 || len(solid.Path) != 0 {
		return errPiercedStray
	}
	if err := solid.validPiercedEdge(); err != nil {
		return err
	}
	if len(solid.Holes) > geometry.PierceMostHoles {
		return fmt.Errorf("%d holes, more than the most, %d",
			len(solid.Holes), geometry.PierceMostHoles)
	}
	for index, hole := range solid.Holes {
		if err := hole.valid(); err != nil {
			return fmt.Errorf("hole %d %w", index, err)
		}
	}
	if total := solid.piercedCorners(); total > geometry.PierceMostPoints {
		return fmt.Errorf("%d corners at the most sides, over %d",
			total, geometry.PierceMostPoints)
	}
	edge, holes := solid.piercedShapes(piercedAround, true)
	if _, err := geometry.Pierced(edge, holes); err != nil {
		return fmt.Errorf("the plate cannot be cut: %w", err)
	}
	return piercedWebs(edge, holes)
}

// validPiercedEdge is nil when a plate's edge is given in exactly one of
// the three ways, with the lengths and corners that way needs.
func (solid mechanismSolid) validPiercedEdge() error {
	switch {
	case solid.Size != [3]float64{}:
		if solid.Radius != 0 || solid.Length != 0 ||
			len(solid.Outline) != 0 {
			return errPiercedBox
		}
		for _, length := range solid.Size {
			if !piercedLength(length) {
				return errPiercedSize
			}
		}
	case solid.Radius != 0:
		if len(solid.Outline) != 0 || !piercedLength(solid.Radius) ||
			!piercedLength(solid.Length) {
			return errPiercedDisc
		}
	case len(solid.Outline) != 0:
		return solid.validOutline()
	default:
		return errPiercedNone
	}
	return nil
}

// validOutline is nil when a plate given by its outline has a length a
// solid can have and between three and piercedMostCorners corners, each
// finite and within reach.
func (solid mechanismSolid) validOutline() error {
	if !piercedLength(solid.Length) {
		return fmt.Errorf("the length %g is not one a solid can have",
			solid.Length)
	}
	if len(solid.Outline) < piercedLeastCorners ||
		len(solid.Outline) > piercedMostCorners {
		return fmt.Errorf("an outline has %d corners, not from %d "+
			"to %d", len(solid.Outline), piercedLeastCorners,
			piercedMostCorners)
	}
	for _, at := range solid.Outline {
		if !piercedPlace(at) {
			return fmt.Errorf("the corner %v is not within "+
				"%g metres", at, float64(piercedReach))
		}
	}
	return nil
}

// valid is nil when a hole is round, with a radius a solid can have, or
// square, with such a size.
func (hole mechanismHole) valid() error {
	round := hole.Radius != 0
	switch {
	case round && hole.Size == [2]float64{} && piercedLength(hole.Radius):
		return nil
	case !round && piercedLength(hole.Size[0]) &&
		piercedLength(hole.Size[1]):
		return nil
	}
	return errPiercedHole
}

// piercedWebs is nil when every two rings of a plate, its edge and then
// its holes, are at least piercedWeb apart.
func piercedWebs(edge [][2]float64, holes [][][2]float64) error {
	rings := append([][][2]float64{edge}, holes...)
	spans := make([][2][2]float64, len(rings))
	for index, ring := range rings {
		spans[index] = piercedSpan(ring)
	}
	for i := range rings {
		for j := i + 1; j < len(rings); j++ {
			if piercedNear(spans[i], spans[j]) &&
				piercedGap(rings[i], rings[j]) < piercedWeb {
				return piercedCrowded(i, j)
			}
		}
	}
	return nil
}

// piercedCrowded is the refusal of two rings of a plate, by their places in
// the list of the edge and then the holes, that are under piercedWeb apart.
func piercedCrowded(first, second int) error {
	return fmt.Errorf("%s and hole %d are less than %g metres apart",
		piercedName(first), second-1, float64(piercedWeb))
}

// piercedName is what a plate's ring is called in a refusal: ring nought
// is the edge, and the others are holes, counted from nought.
func piercedName(index int) string {
	if index == 0 {
		return "the edge"
	}
	return fmt.Sprintf("hole %d", index-1)
}

// piercedSpan is the least and the most of a ring's corners, each x then y.
func piercedSpan(ring [][2]float64) (span [2][2]float64) {
	span[0], span[1] = ring[0], ring[0]
	for _, at := range ring {
		for axis := range at {
			span[0][axis] = min(span[0][axis], at[axis])
			span[1][axis] = max(span[1][axis], at[axis])
		}
	}
	return span
}

// piercedNear is whether two spans are within piercedWeb of each other,
// or overlap: the rings in them may be too close.
func piercedNear(a, b [2][2]float64) bool {
	for axis := range a[0] {
		if a[0][axis] > b[1][axis]+piercedWeb ||
			b[0][axis] > a[1][axis]+piercedWeb {
			return false
		}
	}
	return true
}

// piercedGap is how far apart two rings are that do not touch: the least
// distance from a corner of one to an edge of the other, either way round.
func piercedGap(a, b [][2]float64) float64 {
	least := math.Inf(1)
	for _, pair := range [2][2][][2]float64{{a, b}, {b, a}} {
		for _, at := range pair[0] {
			for index, from := range pair[1] {
				to := pair[1][(index+1)%len(pair[1])]
				least = min(least, piercedReachOf(at, from, to))
			}
		}
	}
	return least
}

// piercedReachOf is how far a place is from the nearest place on a
// segment: the distance to the foot of the perpendicular when the foot
// is on the segment, and to the nearer end when it is not.
func piercedReachOf(at, from, to [2]float64) float64 {
	along := [2]float64{to[0] - from[0], to[1] - from[1]}
	share := ((at[0]-from[0])*along[0] + (at[1]-from[1])*along[1]) /
		(along[0]*along[0] + along[1]*along[1])
	share = max(0, min(1, share))
	return math.Hypot(from[0]+share*along[0]-at[0],
		from[1]+share*along[1]-at[1])
}

// piercedBox is the four corners of a rectangle about a middle, from the
// one at least x and least y, wound anticlockwise.
func piercedBox(middle, size [2]float64) [][2]float64 {
	across, up := size[0]*piercedHalf, size[1]*piercedHalf
	return [][2]float64{{middle[0] - across, middle[1] - up},
		{middle[0] + across, middle[1] - up},
		{middle[0] + across, middle[1] + up},
		{middle[0] - across, middle[1] + up}}
}

// piercedCircle is a circle about a middle as that many corners, evenly
// spaced and wound anticlockwise, the first on the middle's own x axis
// to its right.
func piercedCircle(middle [2]float64, radius float64,
	around int) [][2]float64 {
	ring := make([][2]float64, around)
	for index := range ring {
		turn := fullTurn * float64(index) / float64(around)
		sin, cos := math.Sincos(turn)
		ring[index] = [2]float64{middle[0] + radius*cos,
			middle[1] + radius*sin}
	}
	return ring
}

// piercedRings is a pierced plate's edge and its holes as rings of
// corners, in metres, each wound anticlockwise seen from in front,
// with x to the right and y up.
//
// A box's edge is its four corners, from the one at least x and least
// y. A disc's edge, and a round hole, is as many corners as the cut
// has sides around, but no fewer than piercedAround and no more than
// piercedMost, evenly spaced on the circle, the first on the ring's
// middle's own x axis, to its right. An outline's edge is its corners
// as given, turned about when they were given clockwise.
//
// A square hole is its four corners, from the one at least x and
// least y. Holes are in the order the plate lists them.
func (solid mechanismSolid) piercedRings(
	fine cut) (edge [][2]float64, holes [][][2]float64) {
	around := min(max(fine.around, piercedAround), piercedMost)
	return solid.piercedShapes(around, false)
}

// piercedCorners is how many corners a pierced plate's rings have between
// them with every round ring cut into piercedMost sides.
func (solid mechanismSolid) piercedCorners() int {
	edge, holes := solid.piercedRings(cut{around: piercedMost})
	total := len(edge)
	for _, hole := range holes {
		total += len(hole)
	}
	return total
}

// piercedFit is how far in a regular polygon of piercedAround sides, cut
// in a circle, comes at its flats: the cosine of half a side's turn. It
// is defined by that, and is under one.
var piercedFit = math.Cos(math.Pi / piercedAround)

// piercedShapes is piercedRings for a cut of around sides, or, when safe,
// the rings that stand for the plate at every cut from piercedAround sides
// up.
//
// A polygon of n sides cut in a circle lies inside the circle and,
// for n from piercedAround up, outside the circle a piercedFit of its
// radius. So a round hole's ring of piercedAround sides, cut in a circle
// a piercedFit larger, holds the hole at every such cut, and a disc's
// ring, cut in a circle a piercedFit smaller, lies inside the disc at
// every such cut. Square holes and outlines do not change with the cut.
//
// If these rings can be cut with piercedWeb to spare, so can the plate.
func (solid mechanismSolid) piercedShapes(around int,
	safe bool) (edge [][2]float64, holes [][][2]float64) {
	inner, outer := 1.0, 1.0
	if safe {
		inner, outer = piercedFit, 1/piercedFit
	}
	switch {
	case solid.Size != [3]float64{}:
		wide := [2]float64{solid.Size[0], solid.Size[1]}
		edge = piercedBox([2]float64{}, wide)
	case solid.Radius != 0:
		edge = piercedCircle([2]float64{}, solid.Radius*inner, around)
	default:
		edge = append(edge, solid.Outline...)
		if piercedArea(edge) < 0 {
			slices.Reverse(edge)
		}
	}
	for _, hole := range solid.Holes {
		if hole.Radius != 0 {
			radius := hole.Radius * outer
			ring := piercedCircle(hole.At, radius, around)
			holes = append(holes, ring)
		} else {
			holes = append(holes, piercedBox(hole.At, hole.Size))
		}
	}
	return edge, holes
}

// piercedArea is the area a ring encloses by the shoelace sum, positive
// when it is wound anticlockwise.
func piercedArea(ring [][2]float64) float64 {
	sum := 0.0
	for index, from := range ring {
		to := ring[(index+1)%len(ring)]
		sum += from[0]*to[1] - to[0]*from[1]
	}
	return sum * piercedHalf
}

// piercedThick is a pierced plate's thickness: the last of a box's size,
// and the length of a disc or an outline.
func (solid mechanismSolid) piercedThick() float64 {
	if solid.Size != [3]float64{} {
		return solid.Size[2]
	}
	return solid.Length
}

// pierced is a pierced plate's skin, in its own space: what
// geometry.PiercedPlate makes of piercedRings, as thick as the
// plate. A plate that validates always has one.
func (solid mechanismSolid) pierced(fine cut) surface {
	edge, holes := solid.piercedRings(fine)
	thick := solid.piercedThick()
	// A plate that validates is cut at every cut, so there is no error;
	// were there one, PiercedPlate gives no faces: an empty surface.
	skin, _ := geometry.PiercedPlate[face](edge, holes, thick)
	return skin
}

// piercedBounds is the box a pierced plate fills in its own space:
// half its width and half its height either side of the origin for a
// box, its radius either side for a disc, and for an outline the
// least and the most of its corners, each with half the thickness in
// front and behind.
func (solid mechanismSolid) piercedBounds() maths.Box {
	half := solid.piercedThick() * piercedHalf
	var least, most [2]float64
	switch {
	case solid.Size != [3]float64{}:
		most = [2]float64{solid.Size[0] * piercedHalf,
			solid.Size[1] * piercedHalf}
		least = [2]float64{-most[0], -most[1]}
	case solid.Radius != 0:
		most = [2]float64{solid.Radius, solid.Radius}
		least = [2]float64{-most[0], -most[1]}
	default:
		span := piercedSpan(solid.Outline)
		least, most = span[0], span[1]
	}
	return maths.NewBox(maths.V(least[0], least[1], -half),
		maths.V(most[0], most[1], half))
}
