package assess

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/scrith/scene/voxel/carve"
)

// HullFamily is the family name of the suite a carved hull is
// assessed by.
const HullFamily = "hull"

// ErrHull is the error of a hull that cannot be assessed, or of
// options that make no sense: every error HullSuite and HullSubject
// give wraps it.
var ErrHull = errors.New("manufactory/assess: invalid hull")

// The codes a hull's findings carry. Each names one thing its maker
// can change. Every one was first a check made by eye or by hand on
// the A-12's forebody, 2026-12-15.
const (
	// CodeHullProportion is a ratio of two of the hull's measures
	// that is not the one its references give.
	CodeHullProportion = "hull-proportion"
	// CodeHullStepped is a skin whose faces do not lie the way the
	// carved form does there: the steps of cells showing through.
	CodeHullStepped = "hull-stepped"
	// CodeHullOff is a skin that stands away from the carved form.
	CodeHullOff = "hull-off"
	// CodeWallThin is a wall thinner than the least asked.
	CodeWallThin = "wall-thin"
	// CodeFeatureThin is a part only a cell or two thick, which a
	// coarser sample would lose.
	CodeFeatureThin = "feature-thin"
	// CodeSightBlocked is a line that should pass through an opening
	// and meets the hull.
	CodeSightBlocked = "sight-blocked"
	// CodeSightOpen is a line that should meet the hull, as through
	// a post or a bulkhead, and passes clear.
	CodeSightOpen = "sight-open"
	// CodeRoomTight is a room that something of the hull stands in.
	CodeRoomTight = "room-tight"
	// CodeHullLopsided is a hull that is not the same on both sides
	// of its middle.
	CodeHullLopsided = "hull-lopsided"
	// CodeHullOpen is a skin with an edge that no second face meets.
	CodeHullOpen = "hull-open"
	// CodeHullPieces is a skin in more separate pieces than asked.
	CodeHullPieces = "hull-pieces"
	// CodeLookCoarse is a look at a room, or at the two sides of the
	// hull, that the most places allowed held further apart than two
	// cells, so that a sill or a post between places could be missed.
	CodeLookCoarse = "look-coarse"
)

// The limits the suite uses when its options give none. Each was
// picked by the cockpit work, 2026-12-15, from the A-12's forebody
// carved at about a centimetre a cell, and none is measured.
const (
	// hullNormalDeg is the most a face may lean away from the carved
	// form's own surface there, in degrees, before it counts as a
	// step.
	hullNormalDeg = 12.0
	// hullSteppedShare is the most of the skin's area that may be
	// stepped.
	hullSteppedShare = 0.02
	// hullOffCells is how far a corner of the skin may stand from
	// the carved form, in cells of the pitch.
	hullOffCells = 0.5
	// hullWall is the least wall, in metres.
	hullWall = 0.02
	// hullWallCells is the least wall, in cells of the pitch.
	hullWallCells = 2.0
	// hullLopsidedShare is the most of the looked-at places that may
	// differ from their mirror.
	hullLopsidedShare = 0.002
	// hullLooks is the fewest places along each side of a box the
	// suite looks at, however small the box is.
	hullLooks = 24
	// hullGapCells is the furthest apart, in cells of the pitch, the
	// places of a look along a side of a box are to stand. Picked by
	// the cockpit work, 2026-12-15: a sill or a post of two cells is
	// then met by a place or between two, never stepped over.
	hullGapCells = 2.0
	// hullMostPlaces is the most places one look takes, in all three
	// sides. Picked by the cockpit work, 2026-12-15: a room of 2 m at a
	// pitch of a centimetre needs 101 places a side, 1030301 in all,
	// which this holds; at about a microsecond a place, for a form of
	// a few ops, a look is then a second at most. It must be over the
	// least looks cubed.
	hullMostPlaces = 1 << 20
	// hullFinish is how close an end of a chord or of a wall is found,
	// as a share of the pitch. Picked by the cockpit work, 2026-12-15:
	// a hundredth, which no one reads on a hull.
	hullFinish = 0.01
	// hullProjections is how many times a place is moved to the form's
	// surface along the form's outward direction by its distance from
	// it. Picked by the cockpit work, 2026-12-15: twice, the second
	// move putting right what the first left on a curved form.
	hullProjections = 2
	// hullMeet is how near, as a share of the pitch, two ends of edges
	// are taken to be one place. Picked by the cockpit work,
	// 2026-12-15: a millionth, far under any gap between corners of a
	// skin and far over the rounding of its arithmetic.
	hullMeet = 1e-6
	// hullDirection is how near, in a unit direction, two edges are
	// taken to lie the same way. Picked by the cockpit work,
	// 2026-12-15, with hullMeet.
	hullDirection = 1e-6
	// hullCanonX is the first part of the direction every edge is
	// turned to face along, so that a line has one direction whichever
	// end it is read from. Picked by the cockpit work, 2026-12-15: it
	// and the two after it are any three numbers above nought and unlike,
	// for no edge of a skin lies square to such a direction.
	hullCanonX = 0.5773
	// hullCanonY is the second part of that direction.
	hullCanonY = 0.3421
	// hullCanonZ is the third part of that direction.
	hullCanonZ = 0.7391
)

// The numbers and words the bodies below count in. Each is defined,
// being true by definition or by the specification above, unless it
// says it was picked by the cockpit work, 2026-12-15.
const (
	// hullHalf is one half, as in half a span.
	hullHalf = 0.5
	// hullQuarter is a quarter: the share of the pitch that each walk
	// steps by and each probe of the form stands off by.
	hullQuarter = 0.25
	// hullHalfTurn is the degrees in half a turn, so that a degree is
	// pi over this many radians.
	hullHalfTurn = 180.0
	// hullPercent is the number of hundredths in a whole, for a share
	// said as a percentage.
	hullPercent = 100.0
	// hullRegionCells is how far a finding's region reaches from its
	// focus, in cells of the pitch. Picked: a cell either side marks
	// the place without hiding the faces around it.
	hullRegionCells = 1.0
	// hullRecipeUp is the place of the recipe's up, z, among its dims
	// of east, north and up. Defined by the recipe's format.
	hullRecipeUp = 2
	// hullFormPart is the path of the part that is the carved form.
	hullFormPart = "form"
	// hullSkinPart is the path of the part that is the skin.
	hullSkinPart = "skin"
	// hullMetres is the unit of a length the findings measure.
	hullMetres = "m"
	// hullCells is the unit of a length counted in cells of the pitch.
	hullCells = "cells"
)

// The ids of the suite's criteria.
const (
	hullProportionsID = "hull.proportions"
	hullFairnessID    = "hull.fairness"
	hullWallsID       = "hull.walls"
	hullSightsID      = "hull.sights"
	hullRoomsID       = "hull.rooms"
	hullSymmetryID    = "hull.symmetry"
	hullClosedID      = "hull.closed"
)

// HullChord is one measure taken across a hull at a station: how
// much of a straight line through the hull is inside it. Station is
// where along the hull's length the line is. At is where the line
// crosses the section: its height when the line runs across, and its
// place across when the line runs up. Up says which.
//
// Station is a place on the frame's Z axis, At a place on its Y axis
// for a line across and on its X axis for a line up, all in metres,
// as HullSubject says. The line runs the whole of the hull's box.
//
// The measure is from the first place on the line inside the hull to
// the last, each end found to a hundredth of the pitch, so a line that
// crosses a room measures the hull's outside there. A line that meets
// no hull measures nought.
type HullChord struct {
	Station float64
	At      float64
	Up      bool
}

// HullRatio is one proportion a hull should have: the chord Of over
// the chord Over should be Want, give or take Within. A canopy's
// base over the chine's width at the windscreen's foot is one.
type HullRatio struct {
	Name     string
	Of, Over HullChord
	Want     float64
	Within   float64
}

// HullSight is a straight line from one place to another, in the
// hull's own frame, with a name to tell it by: the pilot's eye to a
// place outside a window, or one side of a post to the other.
type HullSight struct {
	Name     string
	From, To maths.Vec
}

// HullRoom is a box that has to be empty, with at least Margin
// between it and the hull all round: a cockpit's room, or the space
// an engine takes.
type HullRoom struct {
	Name   string
	Box    maths.Box
	Margin float64
}

// HullOptions is what the hull suite measures against. Everything is
// in the subject's own frame, metres, as HullSubject says. A limit
// of nought is the limit picked here, and a list left empty is not
// looked at.
//
// Ratios are the proportions to hold. Clear are lines that have to
// pass through openings, and Blocked lines that have to meet the
// hull. Rooms have to be empty. Mirrored is whether the hull should
// be the same on both sides of its middle across. Pieces is how many
// separate pieces the skin should be in, and nought is one.
//
// Pieces are faces joined through shared corners, so a sealed room,
// whose walls touch the outside nowhere, is a second piece, and a
// room open to the outside through a window is part of one piece.
// A room's Margin is not below nought and is finite.
type HullOptions struct {
	Ratios          []HullRatio
	Clear           []HullSight
	Blocked         []HullSight
	Rooms           []HullRoom
	Mirrored        bool
	Pieces          int
	MaxNormalDeg    float64 // a face against the form, in degrees
	MaxSteppedShare float64 // of the skin's area
	MaxOffCells     float64 // a corner from the form, in cells
	MinWallM        float64 // a wall, in metres
	MinWallCells    float64 // a wall, in cells of the pitch
	MaxLopsided     float64 // share of places unlike their mirror
}

// HullSubject is a carved hull as the suite reads it: the recipe's
// own form, and the skin a set would stage for it at a pitch. Size
// is how many metres one unit of the recipe is, pitch the width of
// a cell in metres, and smoothing the mesh smoothing, from nought to
// one, as a set's `mesh-smoothing` is.
//
// The subject's frame is the frame of the recipe's level set, as
// carve's Spec.LevelSet gives it, in metres, with the middle of the
// recipe's box at the origin: X is the recipe's east, Y is its up,
// and Z is its south, so that the recipe's north is toward minus Z.
//
// It is an aircraft's own frame, x to starboard, y up and the nose
// toward minus z, when the recipe's east is starboard and its north
// is the nose.
//
// The suite calls along the Z axis, across the X axis and up the Y
// axis: along is the recipe's north, across its east and up its up.
// The recipe's box is its dims at size, about the origin, and the
// skin is moved up by the half of what its cells overrun the recipe's
// height, so that its floor lies on the box's floor. The suite's
// options are read in this frame.
//
// The subject has two parts, "form" and "skin", both with the
// hull's box. It is an ErrHull when the name is empty, when size or
// pitch is not finite and above nought, when smoothing is not from
// nought to one, or when the recipe has no level set or no skin, and
// the error says which and why.
func HullSubject(name string, recipe carve.Spec, size, pitch,
	smoothing float64) (sassess.Subject, error) {
	return hullMake(name, recipe, size, pitch, smoothing, hullStage)
}

// hullStager stages a recipe's skin: the grid of cells and the painted
// surfaces, at a size in metres a unit, a pitch in metres a cell and a
// smoothing. It is hullStage, or a stand-in under test.
type hullStager func(recipe carve.Spec, size, pitch,
	smoothing float64) (*voxel.Grid, []voxel.PaintedSurface, error)

// hullMake is HullSubject with the staging given, so that a skin the
// subject cannot read can be reached without a recipe that makes one.
func hullMake(name string, recipe carve.Spec, size, pitch,
	smoothing float64, stage hullStager) (sassess.Subject, error) {
	if err := hullCheck(name, size, pitch, smoothing); err != nil {
		return nil, err
	}
	form, box, err := recipe.LevelSet(size)
	if err != nil {
		return nil, fmt.Errorf("%w: the recipe has no level set: %w",
			ErrHull, err)
	}
	grid, staged, err := stage(recipe, size, pitch, smoothing)
	if err != nil {
		return nil, fmt.Errorf("%w: the recipe has no skin: %w",
			ErrHull, err)
	}
	meshes, err := hullMeshes(staged)
	if err != nil {
		return nil, err
	}
	parts := []sassess.PartRef{
		{Path: hullFormPart, Bounds: box, Value: form},
		{Path: hullSkinPart, Bounds: box, Value: staged},
	}
	lift := hullLift(grid, recipe, size)
	return hullSubject{
		partSubject: partSubject{name: name, bounds: box, parts: parts},
		form:        form,
		skin:        hullWeld(meshes, lift),
		pitch:       pitch,
	}, nil
}

// hullCheck is nil for a subject that can be made, and otherwise an
// ErrHull saying which of its name, size, pitch or smoothing is wrong.
func hullCheck(name string, size, pitch, smoothing float64) error {
	switch {
	case name == "":
		return fmt.Errorf("%w: the subject has no name", ErrHull)
	case !hullPositive(size):
		return fmt.Errorf("%w: size is %v, and it must be finite and "+
			"above nought", ErrHull, size)
	case !hullPositive(pitch):
		return fmt.Errorf("%w: pitch is %v, and it must be finite and "+
			"above nought", ErrHull, pitch)
	case !(smoothing >= 0 && smoothing <= 1):
		return fmt.Errorf("%w: smoothing is %v, and it must be from "+
			"nought to one", ErrHull, smoothing)
	}
	return nil
}

// hullPositive is whether a number is finite and above nought.
func hullPositive(value float64) bool {
	return value > 0 && !math.IsInf(value, 0)
}

// hullStage is the skin a set would stage for the recipe, by the rule
// a set's SampleSurface has: the recipe contoured directly when it has
// a surface tolerance, and otherwise sampled into cells and fitted. The
// world's unit is the metre, so a cell's width in recipe units is the
// pitch over the size.
func hullStage(recipe carve.Spec, size, pitch,
	smoothing float64) (*voxel.Grid, []voxel.PaintedSurface, error) {
	if recipe.SurfaceTolerance != nil {
		return recipe.Surface(pitch/size, pitch, smoothing)
	}
	grid, err := recipe.Sample(pitch/size, pitch)
	if err != nil {
		return nil, nil, err
	}
	surfaces, err := grid.FittedSurface(smoothing)
	return grid, surfaces, err
}

// hullLift is how far up the staged skin is moved to lie in the
// subject's frame: the staged grid has its floor at the recipe's
// floor, and is centred on its own cells, which overrun the recipe's
// height by whatever the pitch does not divide. The frame is centred
// on the recipe's height, so the skin is moved up by half the overrun.
func hullLift(grid *voxel.Grid, recipe carve.Spec, size float64) float64 {
	drawn := grid.Dims().Y * grid.Size()
	carved := float64(recipe.Dims[hullRecipeUp]) * size
	return (drawn - carved) * hullHalf
}

// hullMeshes is every mesh in the staged surfaces: a surface is a
// mesh, or a group of them, and a shape of any other kind is an
// ErrHull.
func hullMeshes(staged []voxel.PaintedSurface) ([]*shape.Mesh, error) {
	var queue []shape.Shape
	for _, surface := range staged {
		queue = append(queue, surface.Mesh)
	}
	var meshes []*shape.Mesh
	for index := 0; index < len(queue); index++ {
		switch made := queue[index].(type) {
		case *shape.Mesh:
			meshes = append(meshes, made)
		case *shape.MeshGroup:
			for member := range made.MemberCount() {
				queue = append(queue, made.Member(member).Mesh)
			}
		default:
			return nil, fmt.Errorf("%w: the skin has a %T, "+
				"which is not a mesh", ErrHull, made)
		}
	}
	return meshes, nil
}

// hullSkin is the skin as the criteria walk it: its corners, in the
// subject's frame and welded, so that a corner two meshes share is one,
// and its faces, each three indices into the corners, turning
// counterclockwise seen from outside.
type hullSkin struct {
	points []maths.Vec
	faces  [][3]int
}

// hullWeld joins the meshes into one skin, a corner at the same place
// being the same corner, and moves it up by lift.
func hullWeld(meshes []*shape.Mesh, lift float64) hullSkin {
	var skin hullSkin
	known := make(map[maths.Vec]int)
	for _, each := range meshes {
		joined := make([]int, len(each.Vertices))
		for index, point := range each.Vertices {
			at, seen := known[point]
			if !seen {
				at = len(skin.points)
				known[point] = at
				skin.points = append(skin.points,
					point.Add(maths.V(0, lift, 0)))
			}
			joined[index] = at
		}
		for _, face := range each.Faces {
			skin.faces = append(skin.faces, [3]int{
				joined[face[0]], joined[face[1]],
				joined[face[2]],
			})
		}
	}
	return skin
}

// corners is the three corners of a face.
func (skin hullSkin) corners(face [3]int) (a, b, c maths.Vec) {
	return skin.points[face[0]], skin.points[face[1]], skin.points[face[2]]
}

// middle is the middle of a face: the mean of its corners.
func (skin hullSkin) middle(face [3]int) maths.Vec {
	a, b, c := skin.corners(face)
	return a.Add(b).Add(c).Scale(1 / float64(len(face)))
}

// cross is the cross of two of a face's edges: its normal, as long as
// twice its area.
func (skin hullSkin) cross(face [3]int) maths.Vec {
	a, b, c := skin.corners(face)
	return b.Sub(a).Cross(c.Sub(a))
}

// hullSubject is the subject HullSubject makes: the parts as any
// subject has them, the form as a field in metres, the skin as faces,
// and the pitch every walk is measured in.
type hullSubject struct {
	partSubject
	form  voxel.SurfaceField
	skin  hullSkin
	pitch float64
}

// distance is how far the form is from a place, in metres, below
// nought inside it.
func (hull hullSubject) distance(at maths.Vec) float64 {
	distance, _ := hull.form(at)
	return distance
}

// inside is whether a place is inside the form.
func (hull hullSubject) inside(at maths.Vec) bool {
	return hull.distance(at) < 0
}

// step is how far each walk goes at a time, a quarter of the pitch.
func (hull hullSubject) step() float64 {
	return hull.pitch * hullQuarter
}

// outward is the form's own outward direction at a place, one long:
// the way its distance grows fastest, worked from the distance a step
// either side along each axis.
func (hull hullSubject) outward(at maths.Vec) maths.Vec {
	reach := hull.step()
	slope := func(axis maths.Vec) float64 {
		return hull.distance(at.Add(axis)) - hull.distance(at.Sub(axis))
	}
	return maths.V(slope(maths.V(reach, 0, 0)), slope(maths.V(0, reach, 0)),
		slope(maths.V(0, 0, reach))).Unit()
}

// hullMeasure is a measurement of a quantity against its limit, in the
// unit given.
func hullMeasure(quantity, unit string, measured, limit float64,
	minimum bool) sassess.Measurement {
	return sassess.Measurement{
		Quantity: quantity, Unit: unit,
		Measured: measured, Limit: limit, Minimum: minimum,
	}
}

// report is a finding at a place of a part: its region is a cell
// either side of the place.
func (hull hullSubject) report(severity sassess.Severity, code, part string,
	at maths.Vec, measure sassess.Measurement,
	message, hint string) sassess.Finding {
	reach := hull.pitch * hullRegionCells
	return sassess.Finding{
		Code:        code,
		Severity:    severity,
		PartPath:    part,
		Region:      sassess.PointRegion(at, reach),
		Measurement: measure,
		Message:     message,
		Hint:        hint,
	}
}

// warn is a warning at a place of a part: as report, in a warning's
// severity.
func (hull hullSubject) warn(code, part string, at maths.Vec,
	measure sassess.Measurement, message, hint string) sassess.Finding {
	return hull.report(sassess.SeverityWarning, code, part, at, measure,
		message, hint)
}

// advise is an advisory at a place of a part: as report, in an
// advisory's severity.
func (hull hullSubject) advise(code, part string, at maths.Vec,
	measure sassess.Measurement, message, hint string) sassess.Finding {
	return hull.report(sassess.SeverityAdvisory, code, part, at, measure,
		message, hint)
}

// hullCriterion is a criterion of the hull suite: its id and what it
// finds in a subject made by HullSubject.
type hullCriterion struct {
	id   string
	find func(hull hullSubject) []sassess.Finding
}

// ID is the criterion's id.
func (criterion hullCriterion) ID() string { return criterion.id }

// Assess is what the criterion finds in the subject, or an error
// wrapping ErrInvalidSubject when the subject was not made by
// HullSubject.
func (criterion hullCriterion) Assess(_ context.Context,
	subject sassess.Subject) ([]sassess.Finding, error) {
	hull, ok := subject.(hullSubject)
	if !ok {
		return nil, fmt.Errorf("%w: criterion %q needs a subject made "+
			"by HullSubject, not a %T",
			ErrInvalidSubject, criterion.id, subject)
	}
	return criterion.find(hull), nil
}

// HullSuite is the suite a carved hull is assessed by. Like the
// instrument suite it never refuses a hull for being odd: each
// criterion gives findings with a code, a severity, where on the
// hull, what was measured against what, and a hint of what to
// change in the recipe or in how it is sampled.
//
// It is an ErrHull when a limit is below nought or not finite, when
// a ratio has no name, a Want not above nought or a Within below
// nought, when a sight or a room has no name, when a sight's two
// ends are one place, when a room's box is empty or its Margin is
// below nought or not finite, or when Pieces is below nought.
//
// A subject not made by HullSubject is an ErrInvalidSubject from each
// criterion.
//
// Its criteria, in order: proportions, fairness, walls, sights,
// rooms, symmetry and closed.
func HullSuite(opts HullOptions) (sassess.Suite, error) {
	if err := opts.check(); err != nil {
		return sassess.Suite{}, err
	}
	return sassess.NewSuite(HullFamily,
		hullProportions(slices.Clone(opts.Ratios)),
		hullFairness(hullLimit(opts.MaxNormalDeg, hullNormalDeg),
			hullLimit(opts.MaxSteppedShare, hullSteppedShare),
			hullLimit(opts.MaxOffCells, hullOffCells)),
		hullWalls(hullLimit(opts.MinWallM, hullWall),
			hullLimit(opts.MinWallCells, hullWallCells)),
		hullSights(slices.Clone(opts.Clear),
			slices.Clone(opts.Blocked)),
		hullRooms(slices.Clone(opts.Rooms)),
		hullSymmetry(opts.Mirrored,
			hullLimit(opts.MaxLopsided, hullLopsidedShare)),
		hullClosed(max(opts.Pieces, 1)),
	)
}

// hullLimit is the limit an option gives, or the one picked when the
// option is nought.
func hullLimit(given, picked float64) float64 {
	if given == 0 {
		return picked
	}
	return given
}

// check is nil for options that make sense, and otherwise an ErrHull
// saying which option is wrong and what it is.
func (opts HullOptions) check() error {
	for _, limit := range []struct {
		field string
		value float64
	}{
		{"MaxNormalDeg", opts.MaxNormalDeg},
		{"MaxSteppedShare", opts.MaxSteppedShare},
		{"MaxOffCells", opts.MaxOffCells},
		{"MinWallM", opts.MinWallM},
		{"MinWallCells", opts.MinWallCells},
		{"MaxLopsided", opts.MaxLopsided},
	} {
		if math.IsNaN(limit.value) || math.IsInf(limit.value, 0) ||
			limit.value < 0 {
			return fmt.Errorf("%w: %s is %v, and a limit must be "+
				"a finite number not below nought",
				ErrHull, limit.field, limit.value)
		}
	}
	if opts.Pieces < 0 {
		return fmt.Errorf("%w: Pieces is %d, which is below nought",
			ErrHull, opts.Pieces)
	}
	for index, ratio := range opts.Ratios {
		if err := ratio.check(index); err != nil {
			return err
		}
	}
	for _, list := range []struct {
		field  string
		sights []HullSight
	}{{"Clear", opts.Clear}, {"Blocked", opts.Blocked}} {
		for index, sight := range list.sights {
			if err := sight.check(list.field, index); err != nil {
				return err
			}
		}
	}
	for index, room := range opts.Rooms {
		if err := room.check(index); err != nil {
			return err
		}
	}
	return nil
}

// check is nil for a ratio that makes sense, and otherwise an ErrHull
// saying what is wrong with the ratio at that place in the list.
func (ratio HullRatio) check(index int) error {
	switch {
	case ratio.Name == "":
		return fmt.Errorf("%w: Ratios[%d] has no name", ErrHull, index)
	case !(ratio.Want > 0):
		return fmt.Errorf("%w: Ratios[%d] %q: Want is %v, and it "+
			"must be above nought", ErrHull, index, ratio.Name,
			ratio.Want)
	case !(ratio.Within >= 0):
		return fmt.Errorf("%w: Ratios[%d] %q: Within is %v, and it "+
			"must not be below nought", ErrHull, index, ratio.Name,
			ratio.Within)
	}
	return nil
}

// check is nil for a sight that makes sense, and otherwise an ErrHull
// saying what is wrong with the sight at that place in the named list.
func (sight HullSight) check(list string, index int) error {
	switch {
	case sight.Name == "":
		return fmt.Errorf("%w: %s[%d] has no name", ErrHull, list,
			index)
	case sight.From == sight.To:
		return fmt.Errorf("%w: %s[%d] %q starts and ends in one "+
			"place, %v", ErrHull, list, index, sight.Name,
			sight.From)
	}
	return nil
}

// check is nil for a room that makes sense, and otherwise an ErrHull
// saying what is wrong with the room at that place in the list.
func (room HullRoom) check(index int) error {
	box := room.Box
	switch {
	case room.Name == "":
		return fmt.Errorf("%w: Rooms[%d] has no name", ErrHull, index)
	case !(box.Max.X > box.Min.X && box.Max.Y > box.Min.Y &&
		box.Max.Z > box.Min.Z):
		return fmt.Errorf("%w: Rooms[%d] %q: its box is empty, "+
			"from %v to %v", ErrHull, index, room.Name, box.Min,
			box.Max)
	case math.IsNaN(room.Margin) || math.IsInf(room.Margin, 0) ||
		room.Margin < 0:
		return fmt.Errorf("%w: Rooms[%d] %q: Margin is %v, and it "+
			"must be a finite number not below nought", ErrHull,
			index, room.Name, room.Margin)
	}
	return nil
}

// hullSpan is the first place and the last place of a line that are
// inside the hull. A line that meets no hull has both at its middle.
type hullSpan struct {
	first, last maths.Vec
}

// length is how long the span is: nought for a line that meets no hull.
func (span hullSpan) length() float64 {
	return span.last.Sub(span.first).Len()
}

// middle is the middle of the span.
func (span hullSpan) middle() maths.Vec {
	return span.first.Add(span.last).Scale(hullHalf)
}

// line is where a chord runs: its start on the hull's box, the unit
// direction it runs in, and how far it runs, to the box's other side.
func (hull hullSubject) line(chord HullChord) (start, along maths.Vec,
	reach float64) {
	box := hull.bounds
	if chord.Up {
		return maths.V(chord.At, box.Min.Y, chord.Station),
			maths.V(0, 1, 0), box.Max.Y - box.Min.Y
	}
	return maths.V(box.Min.X, chord.At, chord.Station),
		maths.V(1, 0, 0), box.Max.X - box.Min.X
}

// surface is where a line leaves the form between a place outside it
// and a place inside it, given as distances along the line from its
// start: the gap is halved, keeping the end that is inside as inside,
// until it is under hullFinish of the pitch, and the middle of what is
// left is the answer. It is within half that of the form's surface.
func (hull hullSubject) surface(at func(float64) maths.Vec,
	outside, inside float64) float64 {
	finish := hull.pitch * hullFinish
	for math.Abs(inside-outside) > finish {
		middle := (outside + inside) * hullHalf
		if hull.inside(at(middle)) {
			inside = middle
		} else {
			outside = middle
		}
	}
	return (outside + inside) * hullHalf
}

// chord walks a chord across the hull's box in steps, finds the first
// place on it inside the form and the last, and finds each end to a
// hundredth of the pitch by halving between that place and the one
// before or after it on the walk.
func (hull hullSubject) chord(chord HullChord) hullSpan {
	start, along, reach := hull.line(chord)
	at := func(distance float64) maths.Vec {
		return start.Add(along.Scale(distance))
	}
	step := hull.step()
	last := int(math.Ceil(reach / step))
	place := func(index int) float64 {
		return math.Min(float64(index)*step, reach)
	}
	first, end := -1, -1
	for index := 0; index <= last; index++ {
		if !hull.inside(at(place(index))) {
			continue
		}
		if first < 0 {
			first = index
		}
		end = index
	}
	if first < 0 {
		middle := at(reach * hullHalf)
		return hullSpan{first: middle, last: middle}
	}
	before, after := max(first-1, 0), min(end+1, last)
	return hullSpan{
		first: at(hull.surface(at, place(before), place(first))),
		last:  at(hull.surface(at, place(after), place(end))),
	}
}

// hullProportions is the criterion hull.proportions. For each ratio
// it measures both chords on the form, not the skin, by walking each
// line across the hull's box in steps of a quarter of the pitch and
// taking the first and the last place inside, each end then found to
// a hundredth of the pitch by halving between it and its neighbour.
//
// A ratio whose Of over Over is further from Want than Within is one
// warning, CodeHullProportion, named "form", at the middle of the Of
// chord, measuring the ratio against Want. Its message gives both
// chords in metres, the ratio and the ratio wanted, and its hint
// says which of the two to make longer or shorter.
//
// A ratio whose Over chord measures nought is one warning of the
// same code, saying that the line meets no hull.
func hullProportions(ratios []HullRatio) sassess.Criterion {
	each := func(hull hullSubject) []sassess.Finding {
		var found []sassess.Finding
		for _, ratio := range ratios {
			found = append(found, hull.proportion(ratio)...)
		}
		return found
	}
	return hullCriterion{id: hullProportionsID, find: each}
}

// proportion is the warning of a ratio the hull does not hold, or
// nothing for one it does.
func (hull hullSubject) proportion(ratio HullRatio) []sassess.Finding {
	of, over := hull.chord(ratio.Of), hull.chord(ratio.Over)
	long, short := of.length(), over.length()
	if short == 0 {
		message := fmt.Sprintf("ratio %q: its Over chord measures "+
			"nought, for the line meets no hull; its Of chord is "+
			"%.3f m", ratio.Name, long)
		hint := fmt.Sprintf("move the Over chord of %q to a station "+
			"and a place where the hull is", ratio.Name)
		return []sassess.Finding{hull.warn(CodeHullProportion,
			hullFormPart, of.middle(), sassess.Measurement{},
			message, hint)}
	}
	got := long / short
	if math.Abs(got-ratio.Want) <= ratio.Within {
		return nil
	}
	measure := hullMeasure("ratio of chords", "", got, ratio.Want,
		got < ratio.Want)
	message := fmt.Sprintf("ratio %q: the Of chord is %.3f m and the "+
		"Over chord %.3f m, a ratio of %.4f where %.4f is wanted, "+
		"within %.4f", ratio.Name, long, short, got, ratio.Want,
		ratio.Within)
	return []sassess.Finding{hull.warn(CodeHullProportion, hullFormPart,
		of.middle(), measure, message,
		hullProportionHint(ratio.Name, got, ratio.Want))}
}

// hullProportionHint says which of a ratio's chords to make longer or
// shorter to bring the ratio got to the ratio wanted.
func hullProportionHint(name string, got, want float64) string {
	if got < want {
		return fmt.Sprintf("make the Of chord longer or the Over "+
			"chord shorter in %q, or pass a larger Within", name)
	}
	return fmt.Sprintf("make the Of chord shorter or the Over chord "+
		"longer in %q, or pass a larger Within", name)
}

// hullFairness is the criterion hull.fairness, of how truly the skin
// follows the form. For each face of the skin it takes the form's
// own outward direction at the face's middle, the mean of its corners,
// which is the way the form's distance grows fastest there, worked
// from the distance a quarter of the pitch either side along each
// axis.
//
// A face that leans more than the most degrees from that direction
// is stepped. When the stepped faces' share of the skin's whole area
// is above the most share, it is one warning, CodeHullStepped, named
// "skin", at the middle of the stepped faces weighted by their area,
// measuring the share against the most. Its hint says to raise the
// smoothing, give the recipe a surface tolerance, or sample finer.
//
// A corner of the skin further from the form than the most cells of
// the pitch is off. All such corners are one warning, CodeHullOff,
// named "skin", at the worst of them, measuring its distance in
// metres against the most. Its hint says to lower the smoothing.
func hullFairness(normalDeg, share, offCells float64) sassess.Criterion {
	each := func(hull hullSubject) []sassess.Finding {
		stepped := hull.stepped(normalDeg, share)
		return append(stepped, hull.off(offCells)...)
	}
	return hullCriterion{id: hullFairnessID, find: each}
}

// lean is how far a face leans from the form's outward direction at
// its middle, in degrees, and the face's area.
func (hull hullSubject) lean(face [3]int) (degrees, area float64) {
	cross := hull.skin.cross(face)
	out := hull.outward(hull.skin.middle(face))
	turn := math.Atan2(cross.Cross(out).Len(), cross.Dot(out))
	return turn * hullHalfTurn / math.Pi, cross.Len() * hullHalf
}

// stepped is the warning of a skin whose stepped faces are more than
// the share of its area, or nothing.
func (hull hullSubject) stepped(most, limit float64) []sassess.Finding {
	var whole, leaning float64
	var weighted maths.Vec
	count := 0
	for _, face := range hull.skin.faces {
		degrees, area := hull.lean(face)
		whole += area
		if degrees > most {
			count++
			leaning += area
			middle := hull.skin.middle(face)
			weighted = weighted.Add(middle.Scale(area))
		}
	}
	share := leaning / whole
	if share <= limit {
		return nil
	}
	measure := hullMeasure("stepped share of the skin's area", "",
		share, limit, false)
	message := fmt.Sprintf("%d of %d faces of the skin, %.1f per cent "+
		"of its area, lean more than %.1f degrees from the carved "+
		"form there, as the steps of cells do", count,
		len(hull.skin.faces), share*hullPercent, most)
	hint := "raise the smoothing, give the recipe a surface-tolerance, " +
		"or sample at a finer pitch, or pass a higher MaxSteppedShare"
	return []sassess.Finding{hull.warn(CodeHullStepped, hullSkinPart,
		weighted.Scale(1/leaning), measure, message, hint)}
}

// off is the warning of the corners of the skin that stand further
// from the form than the most cells of the pitch, or nothing.
func (hull hullSubject) off(cells float64) []sassess.Finding {
	limit := cells * hull.pitch
	var worst float64
	var at maths.Vec
	count := 0
	for _, point := range hull.skin.points {
		gap := math.Abs(hull.distance(point))
		if gap > limit {
			count++
		}
		if gap > worst {
			worst, at = gap, point
		}
	}
	if count == 0 {
		return nil
	}
	measure := hullMeasure("skin's distance from the form", hullMetres,
		worst, limit, false)
	message := fmt.Sprintf("%d corners of the skin stand more than "+
		"%.4f m from the carved form, the furthest %.4f m", count,
		limit, worst)
	hint := "lower the smoothing, or sample at a finer pitch, or pass " +
		"a higher MaxOffCells"
	return []sassess.Finding{hull.warn(CodeHullOff, hullSkinPart, at,
		measure, message, hint)}
}

// hullWalls is the criterion hull.walls. At the middle of each face
// of the skin it first moves to the form's own surface, along the
// form's outward direction there by the form's distance, twice over,
// for a face may stand off the form.
//
// From there it walks into the hull, against that direction, in steps
// of a quarter of the pitch, until it comes out of the form or has
// gone further than the greater of the two limits. The wall there is
// how far it went, the end found to a hundredth of the pitch by
// halving when it came out of the form.
//
// The thinnest wall below the least metres is one warning,
// CodeWallThin, named "form", at that place, measuring it against
// the least; its message says how many faces are on walls that thin.
// When no wall is that thin, the thinnest below the least cells of
// the pitch is one advisory, CodeFeatureThin, measured in cells,
// whose hint says to sample finer before trusting a coarser draw.
func hullWalls(leastM, leastCells float64) sassess.Criterion {
	each := func(hull hullSubject) []sassess.Finding {
		return hull.walls(leastM, leastCells)
	}
	return hullCriterion{id: hullWallsID, find: each}
}

// walls is the finding of the thinnest wall under the least, in metres
// or else in cells, or nothing.
func (hull hullSubject) walls(leastM, leastCells float64) []sassess.Finding {
	reach := math.Max(leastM, leastCells*hull.pitch)
	thinnest, count := math.Inf(1), 0
	var at maths.Vec
	for _, face := range hull.skin.faces {
		middle := hull.skin.middle(face)
		wall := hull.wall(middle, reach)
		if wall < leastM {
			count++
		}
		if wall < thinnest {
			thinnest, at = wall, middle
		}
	}
	if thinnest < leastM {
		return hull.thin(at, thinnest, leastM, count)
	}
	if cells := thinnest / hull.pitch; cells < leastCells {
		return hull.fine(at, cells, leastCells)
	}
	return nil
}

// thin is the warning of count faces on walls under the least metres,
// the thinnest being at a place.
func (hull hullSubject) thin(at maths.Vec, thinnest, least float64,
	count int) []sassess.Finding {
	measure := hullMeasure("thinnest wall", hullMetres, thinnest, least,
		true)
	message := fmt.Sprintf("%d faces are on walls thinner than %.4f m, "+
		"the thinnest %.4f m", count, least, thinnest)
	hint := "thicken the wall in the recipe, or pass a lower MinWallM"
	return []sassess.Finding{hull.warn(CodeWallThin, hullFormPart, at,
		measure, message, hint)}
}

// fine is the advisory of a thinnest wall under the least cells of the
// pitch, at a place.
func (hull hullSubject) fine(at maths.Vec, cells,
	least float64) []sassess.Finding {
	measure := hullMeasure("thinnest wall", hullCells, cells, least, true)
	message := fmt.Sprintf("the thinnest wall is %.2f cells of the "+
		"pitch %.4f m, under %.2f cells, and a coarser sample could "+
		"lose it", cells, hull.pitch, least)
	hint := "sample finer before trusting a coarser draw, or thicken " +
		"the part, or pass a lower MinWallCells"
	return []sassess.Finding{hull.advise(CodeFeatureThin, hullFormPart,
		at, measure, message, hint)}
}

// onSurface is a place moved to the form's surface: along the form's
// outward direction there, back by the form's distance, which is
// nought on the surface, positive outside it and negative inside. It
// is done hullProjections times.
func (hull hullSubject) onSurface(at maths.Vec) maths.Vec {
	for range hullProjections {
		at = at.Sub(hull.outward(at).Scale(hull.distance(at)))
	}
	return at
}

// wall is how far the form goes in from a place on the skin: from the
// form's surface nearest it, against the form's outward direction
// there, the walk's steps taken until one is out of the form, the end
// then found by halving, or until the walk is inside past reach.
func (hull hullSubject) wall(middle maths.Vec, reach float64) float64 {
	start := hull.onSurface(middle)
	into := hull.outward(start).Neg()
	at := func(distance float64) maths.Vec {
		return start.Add(into.Scale(distance))
	}
	step := hull.step()
	for index := 1; ; index++ {
		walked := float64(index) * step
		if !hull.inside(at(walked)) {
			return hull.surface(at, walked, walked-step)
		}
		if walked > reach {
			return walked
		}
	}
}

// hullSights is the criterion hull.sights. It walks each line on the
// form in steps of a quarter of the pitch, both ends included. How
// much of a line's length is inside is the places inside, times the
// space between places.
//
// A clear line with any place inside the hull is one warning,
// CodeSightBlocked, named "form", at the first such place, measuring
// how much of the line's length is inside, in metres, against
// nought. A blocked line with no place inside is one warning,
// CodeSightOpen, named "form", at the line's middle, with no
// measurement. Each message names the line.
func hullSights(clear, blocked []HullSight) sassess.Criterion {
	each := func(hull hullSubject) []sassess.Finding {
		var found []sassess.Finding
		for _, sight := range clear {
			found = append(found, hull.blocked(sight)...)
		}
		for _, sight := range blocked {
			found = append(found, hull.open(sight)...)
		}
		return found
	}
	return hullCriterion{id: hullSightsID, find: each}
}

// walk walks a sight in steps, both ends included, and gives how many
// of the places are inside the form, the first of them, and the space
// between places.
func (hull hullSubject) walk(sight HullSight) (count int, first maths.Vec,
	spacing float64) {
	line := sight.To.Sub(sight.From)
	steps := float64(int(math.Ceil(line.Len() / hull.step())))
	spacing = line.Len() / steps
	for index := 0.0; index <= steps; index++ {
		at := sight.From.Add(line.Scale(index / steps))
		if !hull.inside(at) {
			continue
		}
		if count == 0 {
			first = at
		}
		count++
	}
	return count, first, spacing
}

// blocked is the warning of a clear sight that meets the hull, or
// nothing.
func (hull hullSubject) blocked(sight HullSight) []sassess.Finding {
	count, first, spacing := hull.walk(sight)
	if count == 0 {
		return nil
	}
	inside := float64(count) * spacing
	measure := hullMeasure("length of the sight inside the hull",
		hullMetres, inside, 0, false)
	message := fmt.Sprintf("sight %q should pass clear, and %.4f m of "+
		"its %.4f m is inside the hull", sight.Name, inside,
		sight.To.Sub(sight.From).Len())
	hint := fmt.Sprintf("open the way for %q: carve the opening wider "+
		"or move the sight", sight.Name)
	return []sassess.Finding{hull.warn(CodeSightBlocked, hullFormPart,
		first, measure, message, hint)}
}

// open is the warning of a blocked sight that passes clear, or nothing.
func (hull hullSubject) open(sight HullSight) []sassess.Finding {
	count, _, _ := hull.walk(sight)
	if count > 0 {
		return nil
	}
	middle := sight.From.Add(sight.To).Scale(hullHalf)
	message := fmt.Sprintf("sight %q should meet the hull, and passes "+
		"clear", sight.Name)
	hint := fmt.Sprintf("close the way for %q: carve the post or "+
		"bulkhead it should meet, or move the sight", sight.Name)
	return []sassess.Finding{hull.warn(CodeSightOpen, hullFormPart,
		middle, sassess.Measurement{}, message, hint)}
}

// hullTotal is how many places there are in all in a look of the
// counts given along each side.
func hullTotal(counts [3]int) float64 {
	return float64(counts[0]) * float64(counts[1]) * float64(counts[2])
}

// hullAxes is how many places a look takes along each side of a box of
// the span given: as many as put them no more than the gap apart, and
// never fewer than hullLooks.
//
// When all three sides' places are more than most, every side that has
// more than hullLooks is cut by one share, the share whose power of the
// number of such sides brings the whole to most, and the cut is made
// again until the whole is within most. It says whether it cut. The
// most must be over hullLooks cubed, or a look could not be held to it.
func hullAxes(span maths.Vec, gap float64, most int) (counts [3]int,
	capped bool) {
	for axis, length := range [3]float64{span.X, span.Y, span.Z} {
		counts[axis] = max(hullLooks, int(math.Ceil(length/gap))+1)
	}
	for whole := hullTotal(counts); whole > float64(most); whole =
		hullTotal(counts) {
		capped = true
		long := 0
		for _, count := range counts {
			if count > hullLooks {
				long++
			}
		}
		share := math.Pow(float64(most)/whole, 1/float64(long))
		for axis, count := range counts {
			if count > hullLooks {
				cut := int(float64(count) * share)
				counts[axis] = max(hullLooks, cut)
			}
		}
	}
	return counts, capped
}

// hullLooked is a look at a box: the places, how far apart the widest
// apart of them stand, along the side that has them so, and whether
// the most places cut the look, so that they stand further apart than
// the gap asked.
type hullLooked struct {
	places  []maths.Vec
	spacing float64
	capped  bool
}

// look is the places looked at in a box, from its low corner to its
// high one, hullAxes along each side, the ends included, in every
// combination. The first axis changes slowest and the last fastest.
func (hull hullSubject) look(low, high maths.Vec) hullLooked {
	span := high.Sub(low)
	counts, capped := hullAxes(span, hullGapCells*hull.pitch,
		hullMostPlaces)
	places := make([]maths.Vec, 0, int(hullTotal(counts)))
	for x := range counts[0] {
		for y := range counts[1] {
			for z := range counts[2] {
				places = append(places, maths.V(
					hullLook(low.X, span.X, x, counts[0]),
					hullLook(low.Y, span.Y, y, counts[1]),
					hullLook(low.Z, span.Z, z, counts[2])))
			}
		}
	}
	gaps := maths.V(span.X/float64(counts[0]-1),
		span.Y/float64(counts[1]-1), span.Z/float64(counts[2]-1))
	return hullLooked{
		places:  places,
		spacing: math.Max(gaps.X, math.Max(gaps.Y, gaps.Z)),
		capped:  capped,
	}
}

// hullLook is the place of one look along an axis of count looks, from
// its low end across the span, the last look being at the span's far
// end.
func hullLook(low, span float64, index, count int) float64 {
	return low + span*float64(index)/float64(count-1)
}

// coarse is the advisory of a look that the most places cut, at a
// place, or nothing for one that was not: what was looked at, the
// places taken, and how far apart they stand against the two cells
// asked, so that a coarse look is never silent.
func (hull hullSubject) coarse(what string, at maths.Vec,
	looked hullLooked) []sassess.Finding {
	if !looked.capped {
		return nil
	}
	asked := hullGapCells * hull.pitch
	measure := hullMeasure("spacing of the places looked at", hullMetres,
		looked.spacing, asked, false)
	message := fmt.Sprintf("%s: the look was held to the most places, "+
		"%d of them, which stand %.4f m apart where %.4f m was asked",
		what, len(looked.places), looked.spacing, asked)
	hint := "look at a smaller room or half of the box, or sample at " +
		"a coarser pitch; a sill or a post between places can be missed"
	return []sassess.Finding{hull.advise(CodeLookCoarse, hullFormPart,
		at, measure, message, hint)}
}

// hullRooms is the criterion hull.rooms. It looks at places along each
// side of each room's box, as many along a side as put them no more
// than two cells of the pitch apart and no fewer than hullLooks, the
// ends of a side included, to at most hullMostPlaces in all, and at
// each asks the form how far the hull is.
//
// The places are every combination of the looks along the three sides,
// so the room's inside is looked at as well as its faces.
//
// A room with any place nearer the hull than its margin, or inside
// it, is one warning, CodeRoomTight, named "form", at the worst
// place, measuring the least distance found against the margin, as
// a least, with a place inside the hull counted below nought. Its
// message names the room and says how many of the places looked at
// are too near.
//
// When the most places held a room's look further apart than two cells
// it is also one advisory, CodeLookCoarse, named "form", at the room's
// middle, measuring how far apart the places stand against two cells.
func hullRooms(rooms []HullRoom) sassess.Criterion {
	each := func(hull hullSubject) []sassess.Finding {
		var found []sassess.Finding
		for _, room := range rooms {
			found = append(found, hull.room(room)...)
		}
		return found
	}
	return hullCriterion{id: hullRoomsID, find: each}
}

// room is the warning of a room with a place nearer the hull than its
// margin, and the advisory of a coarse look at it, or nothing.
func (hull hullSubject) room(room HullRoom) []sassess.Finding {
	looked := hull.look(room.Box.Min, room.Box.Max)
	least, near := math.Inf(1), 0
	var worst maths.Vec
	for _, place := range looked.places {
		gap := hull.distance(place)
		if gap < room.Margin {
			near++
		}
		if gap < least {
			least, worst = gap, place
		}
	}
	var found []sassess.Finding
	if near > 0 {
		measure := hullMeasure("room's clearance from the hull",
			hullMetres, least, room.Margin, true)
		all := len(looked.places)
		message := fmt.Sprintf("room %q: %d of %d places looked at "+
			"are nearer the hull than its margin %.4f m, the "+
			"nearest %.4f m", room.Name, near, all, room.Margin,
			least)
		hint := fmt.Sprintf("clear the room %q in the recipe, or move "+
			"or shrink it, or lower its Margin", room.Name)
		found = append(found, hull.warn(CodeRoomTight, hullFormPart,
			worst, measure, message, hint))
	}
	middle := room.Box.Min.Add(room.Box.Max).Scale(hullHalf)
	what := fmt.Sprintf("room %q", room.Name)
	return append(found, hull.coarse(what, middle, looked)...)
}

// hullSymmetry is the criterion hull.symmetry, looked at only when
// mirrored is asked. It looks at places along each side of the hull's
// box, on one side of the middle across, as many along a side as put
// them no more than two cells of the pitch apart and no fewer than
// hullLooks, to at most hullMostPlaces in all, and at each asks
// whether the place and its mirror are both in the form or both out.
//
// The places are every combination of the looks along the three
// sides, the side across running from the box's low end to its
// middle.
//
// When the share of places unlike their mirror is above the most,
// it is one warning, CodeHullLopsided, named "form", at the first
// such place, measuring the share against the most. When the most
// places held the look further apart than two cells it is also one
// advisory, CodeLookCoarse, named "form", at the box's middle.
func hullSymmetry(mirrored bool, share float64) sassess.Criterion {
	each := func(hull hullSubject) []sassess.Finding {
		if !mirrored {
			return nil
		}
		return hull.lopsided(share)
	}
	return hullCriterion{id: hullSymmetryID, find: each}
}

// lopsided is the warning of a hull whose places on the low side of
// its middle across differ from their mirrors by more than the share,
// and the advisory of a coarse look, or nothing.
func (hull hullSubject) lopsided(limit float64) []sassess.Finding {
	box := hull.bounds
	middle := (box.Min.X + box.Max.X) * hullHalf
	looked := hull.look(box.Min,
		maths.V(middle, box.Max.Y, box.Max.Z))
	unlike := 0
	var first maths.Vec
	for _, place := range looked.places {
		mirror := maths.V(box.Min.X+box.Max.X-place.X, place.Y, place.Z)
		if hull.inside(place) == hull.inside(mirror) {
			continue
		}
		if unlike == 0 {
			first = place
		}
		unlike++
	}
	var found []sassess.Finding
	all := len(looked.places)
	if share := float64(unlike) / float64(all); share > limit {
		measure := hullMeasure("share of places unlike their "+
			"mirror", "", share, limit, false)
		message := fmt.Sprintf("%d of %d places on one side of the "+
			"middle across are not like their mirror", unlike, all)
		hint := "make the recipe the same on both sides of its " +
			"middle across, or leave Mirrored unsaid"
		found = append(found, hull.warn(CodeHullLopsided, hullFormPart,
			first, measure, message, hint))
	}
	centre := box.Min.Add(box.Max).Scale(hullHalf)
	return append(found, hull.coarse("the mirror look", centre, looked)...)
}

// hullClosed is the criterion hull.closed, of the skin as a surface.
// An edge of the skin that belongs to one face alone is open, unless
// the edges of other faces lie along it end to end, or it lies along a
// longer one: the exact wrap joins cells into rectangles, and where a
// rectangle's side is met by the smaller sides of another plane's
// rectangles they close one another.
//
// Any open edges are one warning, CodeHullOpen, named "skin", at the
// middle of the first, measuring how many there are against none.
//
// A skin in more separate pieces than asked, pieces being faces
// joined through shared corners, is one warning, CodeHullPieces,
// named "skin", at the middle of the smallest piece, measuring the
// count against the count asked. Its hint says a floating piece is
// often noise or a part too thin for the pitch. A sealed room is a
// piece of its own.
func hullClosed(pieces int) sassess.Criterion {
	each := func(hull hullSubject) []sassess.Finding {
		return append(hull.openEdges(), hull.pieces(pieces)...)
	}
	return hullCriterion{id: hullClosedID, find: each}
}

// hullEdge is an edge of a face as its two corners, the lower index
// first, so that two faces name a shared edge alike.
func hullEdge(a, b int) [2]int {
	return [2]int{min(a, b), max(a, b)}
}

// openEdges is the warning of the edges that belong to one face alone
// and that no other edges close, or nothing.
func (hull hullSubject) openEdges() []sassess.Finding {
	faces := make(map[[2]int]int)
	var order [][2]int
	for _, face := range hull.skin.faces {
		for corner := range face {
			next := face[(corner+1)%len(face)]
			edge := hullEdge(face[corner], next)
			if faces[edge] == 0 {
				order = append(order, edge)
			}
			faces[edge]++
		}
	}
	var alone [][2]int
	for _, edge := range order {
		if faces[edge] == 1 {
			alone = append(alone, edge)
		}
	}
	open := hull.skin.uncovered(alone, hull.pitch*hullMeet)
	if len(open) == 0 {
		return nil
	}
	points := hull.skin.points
	middle := points[open[0][0]].Add(points[open[0][1]]).Scale(hullHalf)
	measure := hullMeasure("open edges of the skin", "",
		float64(len(open)), 0, false)
	message := fmt.Sprintf("%d edges of the skin belong to one face "+
		"alone, and no other edge lies along them, the first at the "+
		"place marked", len(open))
	hint := "close the skin: a part thinner than a cell is lost " +
		"between samples, so sample finer or thicken it"
	return []sassess.Finding{hull.warn(CodeHullOpen, hullSkinPart,
		middle, measure, message, hint)}
}

// hullStretch is an edge of a skin laid on its line: which edge of the
// list it is, and where along the line it starts and ends.
type hullStretch struct {
	edge      int
	low, high float64
}

// uncovered is the edges of the list that the others of the list do
// not close: each edge is laid on its line, found by its direction,
// turned to face the one way, and its foot, the place on the line
// nearest the origin.
//
// Along a line the other edges are met in order of where they start,
// and the edge is closed when they run on from its start, no gap wider
// than eps, to its end. A longer edge closes a shorter one lying along
// it, and shorter ones end to end close a longer.
func (skin hullSkin) uncovered(edges [][2]int, eps float64) [][2]int {
	lines := make(map[[6]int64][]hullStretch)
	canon := maths.V(hullCanonX, hullCanonY, hullCanonZ)
	for index, edge := range edges {
		from, to := skin.points[edge[0]], skin.points[edge[1]]
		line := to.Sub(from).Unit()
		line = line.Scale(math.Copysign(1, line.Dot(canon)))
		foot := from.Sub(line.Scale(from.Dot(line)))
		key := [6]int64{
			hullQuantum(line.X, hullDirection),
			hullQuantum(line.Y, hullDirection),
			hullQuantum(line.Z, hullDirection),
			hullQuantum(foot.X, eps), hullQuantum(foot.Y, eps),
			hullQuantum(foot.Z, eps),
		}
		start, end := from.Dot(line), to.Dot(line)
		lines[key] = append(lines[key], hullStretch{
			edge: index, low: math.Min(start, end),
			high: math.Max(start, end),
		})
	}
	closed := make([]bool, len(edges))
	for _, stretches := range lines {
		slices.SortFunc(stretches, func(a, b hullStretch) int {
			return cmp.Compare(a.low, b.low)
		})
		for _, own := range stretches {
			reached := own.low
			for _, other := range stretches {
				if other.edge == own.edge {
					continue
				}
				if other.low > reached+eps {
					break
				}
				reached = math.Max(reached, other.high)
			}
			closed[own.edge] = reached >= own.high-eps
		}
	}
	var open [][2]int
	for index, edge := range edges {
		if !closed[index] {
			open = append(open, edge)
		}
	}
	return open
}

// hullQuantum is a number in whole steps of a size, so that numbers
// within a step of one another are, but for rounding at a step's edge,
// the same whole number.
func hullQuantum(value, size float64) int64 {
	return int64(math.Round(value / size))
}

// hullPiece is one separate piece of the skin: how many faces it has
// and the box that holds its corners.
type hullPiece struct {
	faces     int
	low, high maths.Vec
}

// take adds a face's corners to a piece: one more face, and a box that
// holds them too.
func (piece *hullPiece) take(corners ...maths.Vec) {
	piece.faces++
	for _, point := range corners {
		low, high := piece.low, piece.high
		piece.low = maths.V(math.Min(low.X, point.X),
			math.Min(low.Y, point.Y), math.Min(low.Z, point.Z))
		piece.high = maths.V(math.Max(high.X, point.X),
			math.Max(high.Y, point.Y), math.Max(high.Z, point.Z))
	}
}

// pieces is the skin's pieces, faces joined through shared corners, in
// the order of their first faces.
func (skin hullSkin) pieces() []hullPiece {
	parent := make([]int, len(skin.points))
	for index := range parent {
		parent[index] = index
	}
	root := func(index int) int {
		for parent[index] != index {
			parent[index] = parent[parent[index]]
			index = parent[index]
		}
		return index
	}
	for _, face := range skin.faces {
		for _, corner := range face[1:] {
			parent[root(corner)] = root(face[0])
		}
	}
	var pieces []hullPiece
	at := make(map[int]int)
	for _, face := range skin.faces {
		piece, known := at[root(face[0])]
		a, b, c := skin.corners(face)
		if !known {
			piece = len(pieces)
			at[root(face[0])] = piece
			pieces = append(pieces, hullPiece{low: a, high: a})
		}
		pieces[piece].take(a, b, c)
	}
	return pieces
}

// pieces is the warning of a skin in more separate pieces than asked,
// or nothing.
func (hull hullSubject) pieces(asked int) []sassess.Finding {
	all := hull.skin.pieces()
	if len(all) <= asked {
		return nil
	}
	smallest := all[0]
	for _, each := range all[1:] {
		if each.faces < smallest.faces {
			smallest = each
		}
	}
	middle := smallest.low.Add(smallest.high).Scale(hullHalf)
	measure := hullMeasure("separate pieces of the skin", "",
		float64(len(all)), float64(asked), false)
	message := fmt.Sprintf("the skin is in %d pieces and %d were "+
		"asked; faces in the smallest piece: %d", len(all), asked,
		smallest.faces)
	hint := "a floating piece is often noise or a part too thin for " +
		"the pitch: sample finer, thicken it, or pass Pieces"
	return []sassess.Finding{hull.warn(CodeHullPieces, hullSkinPart,
		middle, measure, message, hint)}
}
