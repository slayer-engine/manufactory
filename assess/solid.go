package assess

import (
	"fmt"
	"math"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// SolidPart is the Value of a subject's part for the buried and floating
// checks and the stations table: what the part is, where it stands. Any
// family may give one; a part with another kind of Value is not looked at.
type SolidPart struct {
	// Faces are the triangles of its closed outer skin.
	Faces [][3]maths.Vec
	// Fields are its solids that have no triangles, only a distance.
	Fields []Field
	// Filled is a ring's hollow filled in, or nil for a part with none.
	Filled [][3]maths.Vec
	// Open are the boxes in which the eye gets into the part, as a cockpit.
	Open []maths.Box
	// Glass is seen through, so it hides nothing.
	Glass bool
	// Meant says it is made to be inside: a power unit, or a bay's guest.
	Meant bool
	// Curved says its skin is a curve that a flat thing does not fit: a
	// hull, a car body, a wing.
	Curved bool
	// Works says it is one of the inner works of a machine, which its
	// casing rightly covers: it is asked what floats, not what is buried.
	Works bool
	// Cockpit is an open tub, seen into from above.
	Cockpit bool
	// Foil is its two edges, when it is a wing or a fin.
	Foil *FoilEdges
	// Cloth says it is a sail, and where its edge is.
	Cloth *ClothPart
}

// Field is a solid known by its distance, placed where it stands.
type Field struct {
	Shape shape.Shape
	At    maths.Subspace
}

// FoilEdges are the two ends of a foil: at each, where its leading edge
// and its trailing edge are.
type FoilEdges struct {
	Root, Tip [2]maths.Vec // leading, then trailing
}

// distance is how far a point is from the field's skin, less than nought
// inside it, and never more than the truth.
func (field Field) distance(point maths.Vec) float64 {
	scale := field.At.Scale
	if scale == 0 {
		scale = 1
	}
	return field.Shape.Distance(field.At.In(point)) * scale
}

// box is the box the field stays inside, where it stands.
func (field Field) box() maths.Box {
	local := field.Shape.Bounds()
	var made maths.Box
	for corner := range 8 {
		at := local.Min
		if corner&1 != 0 {
			at.X = local.Max.X
		}
		if corner&2 != 0 {
			at.Y = local.Max.Y
		}
		if corner&4 != 0 {
			at.Z = local.Max.Z
		}
		out := field.At.Out(at)
		if corner == 0 {
			made = maths.NewBox(out, out)
		}
		made = joined(made, maths.NewBox(out, out))
	}
	return made
}

// The counts a solid is measured by.
const (
	// surfaceSamples is how many places on a skin are asked about. Ninety
	// six puts the tenth that is asked for at nine or ten of them.
	surfaceSamples = 96
	// fieldLattice is how finely a field's box is searched for its skin.
	fieldLattice = 10
	// fieldSettle is how many steps a place is walked to the skin.
	fieldSettle = 3
	// thrice is how many rays are cast to say what is inside, two of which
	// must agree: a skin with a gap or an open edge fools one.
	thrice = 3
)

// lean are the directions the three rays go, leaning so that none runs
// along a face of a part drawn square to the axes.
var lean = [thrice]maths.Vec{
	maths.V(.8017, .5345, .2673), maths.V(-.3015, .9045, -.3015),
	maths.V(.2357, -.2357, .9428),
}

// solid is one part, made ready to be asked things.
type solid struct {
	ref     sassess.PartRef
	part    SolidPart
	skin    *tree
	filled  *tree
	box     maths.Box
	samples []maths.Vec
	laid    []flat // its flat faces, once they are wanted
}

// solidOf reads a part's value. A placed Warp solid is a distance, and
// which are glass its name must say, for a solid has no finish.
func solidOf(value any) (SolidPart, bool) {
	switch part := value.(type) {
	case SolidPart:
		return part, true
	case warp.PlacedPart:
		return SolidPart{Curved: true, Fields: []Field{{Shape: part.Solid, At: part.Space}},
			Glass: strings.Contains(part.Path, "glass") ||
				strings.Contains(part.Path, "canopy")}, true
	}
	return SolidPart{}, false
}

// CodePartsUnread is a check that was handed parts and could read none of
// them, so that its silence is not taken for a pass.
const CodePartsUnread = "parts-unread"

// unread is the finding for a check that could read nothing.
func unread(subject sassess.Subject, parts []*solid) []sassess.Finding {
	count := len(subject.Parts())
	if count == 0 || len(parts) > 0 {
		return nil
	}
	return []sassess.Finding{{Code: CodePartsUnread,
		Severity: sassess.SeverityWarning, PartPath: subject.Parts()[0].Path,
		Region: regionOf(subject.Bounds()),
		Measurement: sassess.Measurement{Quantity: "parts-read", Unit: "count",
			Measured: 0, Limit: 1, Minimum: true},
		Message: fmt.Sprintf("none of the %d parts could be read, so nothing "+
			"is known of what is buried or floating", count),
		Hint: "give each part a SolidPart for its Value, or assess a Warp " +
			"assembly."}}
}

// solidsOf readies every part of a subject that says what it is.
func solidsOf(subject sassess.Subject) []*solid {
	var made []*solid
	for _, ref := range subject.Parts() {
		part, ok := solidOf(ref.Value)
		if !ok || len(part.Faces) == 0 && len(part.Fields) == 0 {
			continue
		}
		made = append(made, readied(ref, part))
	}
	return made
}

// readied is one part, with its skins sorted and places picked on it.
func readied(ref sassess.PartRef, part SolidPart) *solid {
	one := &solid{ref: ref, part: part, skin: grow(part.Faces),
		box: ref.Bounds}
	if len(part.Filled) > 0 {
		one.filled = grow(part.Filled)
	}
	one.samples = spread(part.Faces, surfaceSamples)
	for _, field := range part.Fields {
		one.samples = append(one.samples, settled(field)...)
	}
	return one
}

// walled is whether a point is within the part's own material.
func (one *solid) walled(point maths.Vec) bool {
	if !holds(one.box, point) {
		return false
	}
	if one.skin.inside(point) {
		return true
	}
	for _, field := range one.part.Fields {
		if field.distance(point) < 0 {
			return true
		}
	}
	return false
}

// within is whether a point is in the part or in the hollow it rings.
func (one *solid) within(point maths.Vec) bool {
	return one.walled(point) ||
		one.filled != nil && holds(one.box, point) && one.filled.inside(point)
}

// spread picks places on a skin, as many to each share of its area.
func spread(faces [][3]maths.Vec, count int) []maths.Vec {
	total := 0.0
	for _, face := range faces {
		total += area(face)
	}
	if total == 0 {
		return nil
	}
	step := total / float64(count)
	next, run := step/2, 0.0
	made := make([]maths.Vec, 0, count)
	for _, face := range faces {
		run += area(face)
		for ; next < run && len(made) < count; next += step {
			made = append(made, within(face, len(made)))
		}
	}
	return made
}

// within is a place inside a face, a different one for each count, by the
// two golden steps of a Roberts sequence.
func within(face [3]maths.Vec, count int) maths.Vec {
	const first, second = .7548776662, .5698402909
	_, u := math.Modf(first * float64(count+1))
	_, v := math.Modf(second * float64(count+1))
	if u+v > 1 {
		u, v = 1-u, 1-v
	}
	return face[0].Add(face[1].Sub(face[0]).Scale(u)).
		Add(face[2].Sub(face[0]).Scale(v))
}

// settled are places on a field's skin: a lattice over its box, each near
// one walked onto the skin.
func settled(field Field) []maths.Vec {
	box := field.box()
	size := box.Max.Sub(box.Min)
	cell := max(size.X, size.Y, size.Z) / fieldLattice
	var made []maths.Vec
	steps := func(long float64) int { return int(long/cell) + 1 }
	for i := range steps(size.X) {
		for j := range steps(size.Y) {
			for k := range steps(size.Z) {
				at := box.Min.Add(maths.V(float64(i)+.5, float64(j)+.5,
					float64(k)+.5).Scale(cell))
				if on, ok := walk(field, at, cell); ok {
					made = append(made, on)
				}
			}
		}
	}
	return made
}

// walk takes a place within a cell of a field's skin down onto it.
func walk(field Field, at maths.Vec, cell float64) (maths.Vec, bool) {
	far := field.distance(at)
	if far > cell/2 || far < -cell/2 {
		return at, false
	}
	nudge := cell / 100
	for range fieldSettle {
		slope := func(way maths.Vec) float64 {
			return field.distance(at.Add(way.Scale(nudge))) -
				field.distance(at.Sub(way.Scale(nudge)))
		}
		down := maths.V(slope(maths.XAxis), slope(maths.YAxis),
			slope(maths.ZAxis))
		if down.Len() == 0 {
			return at, false
		}
		at = at.Sub(down.Unit().Scale(field.distance(at)))
	}
	left := field.distance(at)
	return at, left < cell/10 && left > -cell/10
}
