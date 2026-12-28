package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// An element of a wing is drawn as it is built: a frame of carbon, which is a
// stiff nose, a tail, a band at each end of a section, two spars and a rib every
// metre or so, and a skin stretched over it. Through a clear skin the frame is
// seen, and through any other it is not there.

// The skins a wing may have.
const (
	wingClear  = "clear"
	wingCloth  = "cloth"
	wingCarbon = "carbon"
)

// How a wing's frame and skin are laid out.
const (
	wingAcross  = 40   // places from nose to tail on one side
	wingStiff   = .11  // of an element: its nose is carbon as far back as this
	wingStrip   = .965 // of it: and its tail is from here
	wingBand    = .07  // metres: the carbon band at each end of a section
	wingRows    = 6    // rows between two bands
	wingApart   = .016 // metres between two sections
	wingRibs    = 1.15 // metres from rib to rib, or a little less
	wingRibFat  = .022 // metres
	wingInside  = .965 // how much of the thickness a rib fills
	wingHoles   = 6    // in one rib
	wingRound   = 28   // places round a hole or a spar
	wingSmall   = 1e-3 // the share a slope is measured over
	wingSparFat = .60  // a spar's thickness, of the element's there
)

// wingSkins are what a skin is made of. The film is clear plastic drawn tight:
// what little it keeps back is its colour. All picked by eye.
var wingSkins = map[string]thing.Material{
	wingClear: {Name: "clear wing film", Colour: maths.RGB(.62, .68, .72),
		Gloss: .85, Index: 1.12, Through: .80},
	wingCloth: {Name: "wing cloth", Colour: maths.RGB(.76, .76, .74),
		Gloss: .30, Index: 1.45, Satin: .35},
}

// wingDrawn collects an element's frame and its skin.
type wingDrawn struct {
	*wingFilled
	frame, skin sailPile
}

// wing draws one element.
func (spec vehiclePartSpec) wing(b *showcaseBuild) error {
	made, err := spec.Wing.filled()
	if err != nil {
		return err
	}
	drawn := &wingDrawn{wingFilled: made}
	low := 0.0
	for _, tall := range made.Sections {
		from := (low + wingApart/2) / made.Height
		to := (low + tall - wingApart/2) / made.Height
		drawn.covered(from, to)
		if err := drawn.ribbed(from, to); err != nil {
			return err
		}
		if arm := wingArmFrom / made.Height; made.Element == wingFlapWord {
			drawn.hung(min(from+arm, to))
			drawn.hung(max(to-arm, from))
		}
		low += tall
	}
	carbon := b.object.dressed[showcaseCarbon]
	cover := carbon
	if made.Skin != wingCarbon {
		look := wingSkins[made.Skin]
		if made.Colour != nil {
			c := *made.Colour
			look.Colour = maths.RGB(c[0], c[1], c[2])
			look.Name = fmt.Sprintf("%s, %.4f %.4f %.4f", look.Name, c[0],
				c[1], c[2])
		}
		cover = &look
	}
	for _, one := range []struct {
		pile *sailPile
		of   *thing.Material
	}{{&drawn.frame, carbon}, {&drawn.skin, cover}} {
		shape, err := mesh.New(one.pile.corners, one.pile.faces,
			one.pile.normals, true)
		if err != nil {
			return fmt.Errorf("a wing's %s: %w", one.of.Name, err)
		}
		piece := thing.Thing{Shape: shape, Material: one.of,
			Motion: thing.Still(maths.Local())}
		piece.Attrs.Clear = one.of.Through > 0
		b.object.native = append(b.object.native, piece)
	}
	return nil
}

// facing is the way out of an element's skin at a place on it.
func (made *wingFilled) facing(up, along, side float64) maths.Vec {
	fore, aft := max(along-wingSmall, 0), min(along+wingSmall, 1)
	way := made.at(up, aft, side).Sub(made.at(up, fore, side))
	rise := made.at(min(up+wingSmall, 1), along, side).
		Sub(made.at(max(up-wingSmall, 0), along, side))
	out := way.Cross(rise).Unit()
	if out.X*side < 0 {
		out = out.Neg()
	}
	if along == 0 {
		return maths.V(0, 0, -1)
	}
	return out
}

// covered lays the skin of one section, and the stiff parts of it in carbon.
func (drawn *wingDrawn) covered(from, to float64) {
	band := wingBand / drawn.Height
	ups := []float64{from, from + band}
	for i := 1; i < wingRows; i++ {
		ups = append(ups, mixedShare(from+band, to-band,
			float64(i)/wingRows))
	}
	ups = append(ups, to-band, to)
	lay := func(pile *sailPile, ups []float64, fore, aft float64) {
		for _, side := range []float64{1, -1} {
			first := len(pile.corners)
			for _, up := range ups {
				for i := range wingAcross + 1 {
					// closer together toward the nose, which is round
					share := float64(i) / wingAcross
					along := fore + (aft-fore)*share
					if fore == 0 {
						along = aft * share * share
					}
					pile.corners = append(pile.corners,
						drawn.at(up, along, side))
					pile.normals = append(pile.normals,
						drawn.facing(up, along, side))
				}
			}
			pile.grid(first, len(ups)-1, wingAcross)
		}
	}
	last := len(ups) - 1
	lay(&drawn.frame, ups, 0, wingStiff)
	lay(&drawn.frame, ups, wingStrip, 1)
	lay(&drawn.frame, ups[:2], wingStiff, wingStrip)
	lay(&drawn.frame, ups[last-1:], wingStiff, wingStrip)
	lay(&drawn.skin, ups[1:last], wingStiff, wingStrip)
}

// ribbed puts the ribs in one section, and its spars. Only the ribs at its ends
// are seen where the skin is not clear.
func (drawn *wingDrawn) ribbed(from, to float64) error {
	tall := (to - from) * drawn.Height
	many := max(1, int(math.Ceil(tall/wingRibs)))
	for i := range many + 1 {
		if drawn.Skin != wingClear && i > 0 && i < many {
			continue
		}
		up := mixedShare(from, to, float64(i)/float64(many))
		// a rib at an end lies wholly inside it
		half := wingRibFat / 2 / drawn.Height
		if err := drawn.rib(min(max(up, from+half), to-half)); err != nil {
			return err
		}
	}
	if drawn.Skin == wingClear {
		drawn.spar(from, to, .27)
		drawn.spar(from, to, .74)
	}
	return nil
}

// rib is a plate across an element, cut away in a row of holes.
func (drawn *wingDrawn) rib(up float64) error {
	var holes [][][2]float64
	for i := range wingHoles {
		middle := .10 + .155*float64(i)
		if math.Abs(middle-.27) < .05 || math.Abs(middle-.74) < .05 {
			continue // a spar goes through there
		}
		holes = append(holes, drawn.hole(up, middle))
	}
	plate, err := geometry.PiercedPlate[face](drawn.edge(up), holes,
		wingRibFat)
	if err != nil {
		return fmt.Errorf("a rib: %w", err)
	}
	high := up * drawn.Height
	normals := geometry.Creased(plate)
	for i, one := range plate {
		// the plate is made lying in x and y, and is stood in x and z
		stood := func(p maths.Vec) maths.Vec { return maths.V(p.X, high-p.Z, p.Y) }
		first := len(drawn.frame.corners)
		for k, p := range one {
			out := normals[i][k]
			drawn.frame.corners = append(drawn.frame.corners, stood(p))
			drawn.frame.normals = append(drawn.frame.normals,
				maths.V(out.X, -out.Z, out.Y))
		}
		drawn.frame.faces = append(drawn.frame.faces,
			[3]int{first, first + 1, first + 2})
	}
	return nil
}

// inside is a place in a rib: so far along the element, and out from its middle
// by a share of the half thickness it has at a place that may be another.
func (drawn *wingDrawn) inside(up, along, thick, out float64) [2]float64 {
	side := math.Copysign(1, out)
	skin, middle := drawn.at(up, thick, side), drawn.at(up, thick, 0)
	p := drawn.at(up, along, 0).Add(skin.Sub(middle).Scale(math.Abs(out)))
	return [2]float64{p.X, p.Z}
}

// edge is the outline of a rib, from the nose round and back to it. The nose is
// one place, a little inside the skin's, and the rib has the skin's own curve
// from there, with its corners closer together where that is round.
func (drawn *wingDrawn) edge(up float64) [][2]float64 {
	const fore, aft, steps = .002, .985, 72
	line := [][2]float64{drawn.inside(up, fore, 0, 0)}
	for _, side := range []float64{1, -1} {
		for i := range steps {
			step := i + 1
			if side < 0 {
				step = steps - i
			}
			thick := float64(step*step) / (steps * steps)
			line = append(line, drawn.inside(up, fore+(aft-fore)*thick, thick,
				side*wingInside))
		}
	}
	return line
}

// hole is an oval in a rib about a place along it. Its corners are where it has
// turned by equal angles, so that a long thin one is as round at its ends.
func (drawn *wingDrawn) hole(up, middle float64) [][2]float64 {
	const long, high, corners = .056, .64, 40
	chord := drawn.at(up, 1, 0).Sub(drawn.at(up, 0, 0)).Len()
	half := drawn.at(up, middle, 1).Sub(drawn.at(up, middle, 0)).Len()
	line := make([][2]float64, corners)
	for i := range line {
		sine, cosine := math.Sincos(fullTurn * (float64(i) + .5) / corners)
		along, out := long*chord*cosine, high*half*sine
		size := math.Hypot(along, out)
		line[i] = drawn.inside(up, middle+long*along/size, middle,
			high*out/size)
	}
	return line
}

// The arms the flap is hung on, in metres.
const (
	wingArmHalf = .022 // half its width
	wingArmFrom = .10  // from the end of a section
	wingArmInto = .06  // how far into the flap it goes, of the flap
)

// hung is an arm from the line the flap turns on, inside the element ahead, to
// the inside of its own nose, across the slot.
func (drawn *wingDrawn) hung(up float64) {
	foot := maths.V(0, up*drawn.Height, 0)
	nose := drawn.at(up, wingArmInto, 0)
	along := nose.Sub(foot).Unit()
	aside := maths.V(0, 1, 0).Cross(along)
	first := len(drawn.frame.corners)
	for _, place := range []maths.Vec{foot, nose} {
		for i := range wingRound + 1 {
			sine, cosine := math.Sincos(fullTurn * float64(i) / wingRound)
			out := aside.Scale(cosine).Add(maths.V(0, sine, 0))
			drawn.frame.corners = append(drawn.frame.corners,
				place.Add(out.Scale(wingArmHalf)))
			drawn.frame.normals = append(drawn.frame.normals, out)
		}
	}
	drawn.frame.grid(first, 1, wingRound)
}

// spar is a round tube up a section, so far along the element.
func (drawn *wingDrawn) spar(from, to, along float64) {
	first := len(drawn.frame.corners)
	for _, up := range []float64{from, (from + to) / 2, to} {
		middle := drawn.at(up, along, 0)
		half := drawn.at(up, along, 1).Sub(middle).Len() * wingSparFat
		for i := range wingRound + 1 {
			sine, cosine := math.Sincos(fullTurn * float64(i) / wingRound)
			out := maths.V(cosine, 0, sine)
			drawn.frame.corners = append(drawn.frame.corners,
				middle.Add(out.Scale(half)))
			drawn.frame.normals = append(drawn.frame.normals, out)
		}
	}
	drawn.frame.grid(first, 2, wingRound)
}
