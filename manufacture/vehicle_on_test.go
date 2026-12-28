// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// hullWith builds a vehicle of one hull, ten long, with parts written on it.
// The hull is a round tube two in radius from z -5 to 0, and a cone from
// there to a radius of one at z 5.
func hullWith(t *testing.T, parts string) (vehicleProfile, error) {
	t.Helper()
	row, err := ReadVehicleProfile("laid.yaml", []byte(`version: 1
name: laid
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - name: hull
    shape: body
    ends: [flat, flat]
    crease: [1]
    sections: [[-5,2,-2,2],[0,2,-2,2],[5,1,-1,1]]
`+parts))
	if err != nil {
		return vehicleProfile{}, err
	}
	return vehicleProfileOf(row)
}

// onHull is hullWith where nothing should be refused; it gives what stands
// on the hull.
func onHull(t *testing.T, parts string) []vehiclePart {
	t.Helper()
	made, err := hullWith(t, parts)
	if err != nil {
		t.Fatal(err)
	}
	return made.parts[1:]
}

// tubeRadius is how far a point is from the middle line.
func tubeRadius(p maths.Vec) float64 { return math.Hypot(p.X, p.Y) }

// TestAPatchFollowsTheSkinItIsOn
//
//	tests: skinSheet.patch, skinSheet.walk
//	behaviour: every corner of a patch a third of the way round a tube is
//	as proud as asked, or sunk under the skin by its share
//	anti-test of: TestAPartOnTheSkinStandsOutOfIt
//	ft:id=manufacture.vehicle_on.a_patch_follows_the_skin
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPatchFollowsTheSkinItIsOn(t *testing.T) {
	const proud, near = .05, .004 // near: the tube is made of flats
	one := onHull(t, `
  - {name: belt, shape: patch, on: {part: hull, z: -2.5, up: 0}, size: [4,0.05,1]}
`)[0]
	over, under := 0, 0
	for _, face := range one.patch.surface {
		for _, p := range face {
			switch r := tubeRadius(p); {
			case math.Abs(r-2-proud) < near:
				over++
			case math.Abs(r-2+patchSink*proud) < near:
				under++
			default:
				t.Fatalf("a corner at %v is %v from the middle", p, r)
			}
		}
	}
	if over == 0 || under == 0 {
		t.Fatalf("%d corners over the skin and %d under", over, under)
	}
}

// TestAPatchKeepsItsShapeOnACone
//
//	tests: skinSheet.walk, skinSheet.spot, patchOutline
//	behaviour: on a taper a square patch keeps its area and its diagonals
//	stay alike; it is not sheared by the rings drawing in
//	ft:id=manufacture.vehicle_on.a_patch_keeps_its_shape
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPatchKeepsItsShapeOnACone(t *testing.T) {
	one := onHull(t, `
  - {name: square, shape: patch, on: {part: hull, z: 2.5, up: 0.8}, size: [0.6,0.01,0.6]}
`)[0]
	area, longest := 0.0, map[bool]float64{}
	middle := one.patchBounds.Min.Add(one.patchBounds.Max).Scale(.5)
	for i, face := range one.patch.surface {
		if face.normal().Dot(one.patch.corners[i][0]) < .99 ||
			face.normal().X < .5 {
			continue // the rim and the hidden side
		}
		area += face[1].Sub(face[0]).Cross(face[2].Sub(face[0])).Len() / 2
		for _, p := range face {
			off := p.Sub(middle)
			rising := off.Y*off.Z > 0
			longest[rising] = max(longest[rising], off.Len())
		}
	}
	if math.Abs(area-.36) > .006 {
		t.Errorf("a patch of 0.36 square metres has %v", area)
	}
	if apart := math.Abs(longest[true] - longest[false]); apart > .01 {
		t.Errorf("its diagonals differ by %v: %v", apart, longest)
	}
}

// TestAPatchIsClosed
//
//	tests: skinSheet.patch, patchOutline
//	behaviour: with round corners, square ones, or a round outline, every
//	edge of a patch is shared by two faces, and it holds its volume
//	ft:id=manufacture.vehicle_on.a_patch_is_closed
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPatchIsClosed(t *testing.T) {
	for radius, area := range map[string]float64{
		"0": .8, "0.1": .8 - (4-math.Pi)*.01, "0.4": .8 - (4-math.Pi)*.16} {
		one := onHull(t, `
  - {name: lid, shape: patch, on: {part: hull, z: -2.5, out: 0}, size: [0.8,0.02,1], radius: `+radius+`}
`)[0]
		if open := looseEdges(one.patch.surface); open != 0 {
			t.Errorf("radius %s: %d open edges", radius, open)
		}
		want := area * .02 * (1 + patchSink)
		got := geometry.Volume(one.patch.surface)
		if math.Abs(got-want) > want*.02 {
			t.Errorf("radius %s: it holds %v, want %v", radius, got, want)
		}
	}
}

// looseEdges counts the edges that do not run once each way.
func looseEdges(faces []face) int {
	key := func(p maths.Vec) [3]int64 {
		const weld = 1e7
		return [3]int64{int64(math.Round(p.X * weld)),
			int64(math.Round(p.Y * weld)), int64(math.Round(p.Z * weld))}
	}
	runs := map[[2][3]int64]int{}
	for _, f := range faces {
		for k := range f {
			a, b := key(f[k]), key(f[(k+1)%3])
			if a != b {
				runs[[2][3]int64{a, b}]++
				runs[[2][3]int64{b, a}]--
			}
		}
	}
	open := 0
	for _, n := range runs {
		if n > 0 {
			open++
		}
	}
	return open
}

// TestEachCopyFindsTheSkinAgain
//
//	tests: vehicleProfile.addOn, vehiclePartSpec.stepped
//	behaviour: a row of rivets down a cone sits on the cone at each place,
//	on both sides
//	ft:id=manufacture.vehicle_on.each_copy_finds_the_skin
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEachCopyFindsTheSkinAgain(t *testing.T) {
	row := onHull(t, `
  - {name: rivet, shape: box, on: {part: hull, z: 1, up: 0.5}, repeat: 4, step: [0,0,1], size: [0.02,0.02,0.02], mirror: true}
`)
	if len(row) != 8 {
		t.Fatalf("%d rivets, want 8", len(row))
	}
	sides := 0.0
	for i, one := range row {
		at := one.frame.Out(maths.Vec{})
		z := 1 + float64(i/2)
		if math.Abs(at.Z-z) > 1e-6 || math.Abs(at.Y-.5) > 1e-6 {
			t.Errorf("rivet %d is at %v, want z %v and height 0.5", i, at, z)
		}
		if want := 2 - z/5; math.Abs(tubeRadius(at)-want) > .004 {
			t.Errorf("rivet %d is %v from the middle, want %v", i,
				tubeRadius(at), want)
		}
		sides += at.X
	}
	if math.Abs(sides) > 1e-9 {
		t.Errorf("the two sides do not mirror: %v left over", sides)
	}
}

// TestAPartOnTheSkinStandsOutOfIt
//
//	tests: skinSheet.spot, skinSpot.frame
//	behaviour: a part's y is out of the skin and its minus z forward, on
//	the side, on the top and beneath
//	ft:id=manufacture.vehicle_on.a_part_stands_out
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPartOnTheSkinStandsOutOfIt(t *testing.T) {
	for on, want := range map[string]maths.Vec{
		"up: 0":               {X: 1},
		"out: 0":              {Y: 1},
		"out: 0, under: true": {Y: -1},
	} {
		one := onHull(t, `
  - {name: peg, shape: box, on: {part: hull, z: -2.5, `+on+`}, size: [0.1,0.4,0.1]}
`)[0]
		at := one.frame.Out(maths.Vec{})
		out := one.frame.Out(maths.Vec{Y: 1}).Sub(at)
		fore := one.frame.Out(maths.Vec{Z: -1}).Sub(at)
		if out.Dot(want) < .999 || fore.Z > -.999 {
			t.Errorf("%s: out is %v and forward %v", on, out, fore)
		}
	}
}

// TestAPlaceThatIsNotOnTheSkinIsRefused
//
//	tests: vehiclePartSpec.checkOn, vehicleProfile.addOn
//	behaviour: what has no skin to stand on is refused in words that say
//	what to change
//	ft:id=manufacture.vehicle_on.no_skin_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPlaceThatIsNotOnTheSkinIsRefused(t *testing.T) {
	for on, want := range map[string]string{
		"on: {part: hull, z: 9, up: 0}":                           "past the end",
		"on: {part: hull, z: 0, up: 3}":                           "no skin at z",
		"on: {part: hull, z: 4.9, up: 0}":                         "goes past the end",
		"on: {part: tail, z: 0, up: 0}":                           "written above",
		"on: {part: hull, z: 0, up: 0}, at: [1,0,0]":              "leave out at",
		"on: {part: hull, z: 0, up: 0, port: true}, mirror: true": "not both",
		"at: [0,0,0]": "say which with on",
	} {
		_, err := hullWith(t, `
  - {name: lid, shape: patch, `+on+`, size: [0.4,0.02,0.4]}
`)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want a refusal saying %q, got %v", on, want, err)
		}
	}
}

// TestTheGuidesExamplesHaveNothingToAnswerFor
//
//	tests: ReadVehicleProfile, AssessVehicle
//	behaviour: what the guides teach builds, and assess finds nothing
//	buried, floating, cut into flats or swept through another in it
//	ft:id=manufacture.vehicle_on.the_guides_examples_pass
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheGuidesExamplesHaveNothingToAnswerFor(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{
		"features": massess.FeaturesExample, "shaping": massess.ShapingExample,
		"coachwork": massess.CoachworkExample,
		"joints":    massess.JointsExample} {
		row, err := ReadVehicleProfile("example.yaml", []byte(text))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, one := range found(t, row, massess.CodePartBuried,
			massess.CodePartFloating, massess.CodePartFaceted,
			massess.CodeSweptThrough) {
			t.Errorf("%s: %s", name, one.Message)
		}
	}
}

// TestAPortPartIsThePortHalfOfAPair
//
//	tests: vehicleProfile.addOn
//	behaviour: port puts one part where mirror's second would go, and
//	nothing to starboard
//	anti-test of: TestEachCopyFindsTheSkinAgain
//	ft:id=manufacture.vehicle_on.port_is_half_a_pair
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPortPartIsThePortHalfOfAPair(t *testing.T) {
	for _, shape := range []string{"patch", "box"} {
		rest := `shape: ` + shape + `, size: [0.4,0.02,0.4]`
		pair := onHull(t, `
  - {name: lid, on: {part: hull, z: 1, up: 0.5}, mirror: true, `+rest+`}
`)
		port := onHull(t, `
  - {name: lid, on: {part: hull, z: 1, up: 0.5, port: true}, `+rest+`}
`)
		if len(port) != 1 || len(pair) != 2 {
			t.Fatalf("%s: %d and %d parts", shape, len(port), len(pair))
		}
		if port[0].frame != pair[1].frame ||
			port[0].patchBounds != pair[1].patchBounds {
			t.Errorf("%s: port is not the port one of a pair", shape)
		}
		if shape == "patch" && port[0].patchBounds.Max.X >= 0 {
			t.Errorf("the port patch reaches %v", port[0].patchBounds.Max)
		}
	}
}

// TestAPatchLiesOnANacelle
//
//	tests: vehicleProfile.host, evenly, spaced
//	behaviour: on the flat side, the round shoulder and the belly of a
//	duct a patch lies on the outer wall, to within a few millimetres, and
//	its twin on the other nacelle
//	ft:id=manufacture.vehicle_on.a_patch_lies_on_a_nacelle
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPatchLiesOnANacelle(t *testing.T) {
	// a box with round corners at the front, and a round pipe at the back
	const nacelle = `
  - name: nacelle
    shape: duct-loft
    at: [4,0,0]
    mirror: true
    sections: [[-3,0,0,1,0.8,0.2,0.05,0],[0,0,0,1,0.8,0.2,0.05,0],[3,0,0,0.8,0.8,0.8,0.05,0]]
`
	// how far a point is out of the front half's wall
	proud := func(p maths.Vec) float64 {
		x, y := math.Abs(math.Abs(p.X)-4)-.8, math.Abs(p.Y)-.6
		return math.Hypot(max(x, 0), max(y, 0)) + min(max(x, y), 0) - .2
	}
	for _, on := range []string{"up: 0.1", "up: 0.72", "out: 0",
		"out: 0.4, under: true"} {
		row := onHull(t, nacelle+`
  - {name: panel, shape: patch, on: {part: nacelle, z: -1.8, `+on+`}, size: [0.5,0.02,0.6], radius: 0.05, mirror: true}
`)
		lids := row[len(row)-2:]
		for _, lid := range lids {
			most := 0.0
			for _, face := range lid.patch.surface {
				for _, p := range face {
					most = max(most, proud(p))
				}
			}
			if math.Abs(most-.02) > .004 {
				t.Errorf("%s: it stands %v out, want 0.02", on, most)
			}
		}
		if lids[0].patchBounds.Min.X < 2 || lids[1].patchBounds.Max.X > -2 {
			t.Errorf("%s: not one on each nacelle", on)
		}
	}
	// and where the wall goes from square to round
	onHull(t, nacelle+`
  - {name: panel, shape: patch, on: {part: nacelle, z: 2.2, up: 0.3}, size: [0.8,0.02,1.2], radius: 0.1}
`)
}

// TestAPatchBentFarHasMorePieces
//
//	tests: skinSheet.bends, skinSheet.patch
//	behaviour: a strip half way round a hull shows no flats, and a small
//	flat lid is not cut finer than it needs
//	ft:id=manufacture.vehicle_on.a_bent_patch_has_more_pieces
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPatchBentFarHasMorePieces(t *testing.T) {
	row, err := ReadVehicleProfile("bow.yaml", []byte(`version: 1
name: bow
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - {name: hull, shape: body, sections: [[-5,0.2,-0.2,0.2],[-3,1,-1,1],[5,1,-1,1]]}
  - {name: bow, shape: patch, on: {part: hull, z: 0, out: 0}, size: [3.4,0.02,0.08]}
`))
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found(t, row, massess.CodePartFaceted) {
		t.Error(one.Message)
	}
	count := func(size string) int {
		return len(onHull(t, `
  - {name: lid, shape: patch, on: {part: hull, z: -2.5, out: 0}, size: `+size+`}
`)[0].patch.surface)
	}
	if small, bent := count("[0.2,0.01,0.2]"), count("[5,0.01,0.2]"); bent < 4*small {
		t.Errorf("a bent strip has %d faces and a small lid %d", bent, small)
	}
}

// TestABandKeepsItsStation
//
//	tests: skinSheet.belt, skinSheet.patch
//	behaviour: on a cone a band stays at its z all the way round, and the
//	same strip laid straight does not
//	ft:id=manufacture.vehicle_on.a_band_keeps_its_station
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABandKeepsItsStation(t *testing.T) {
	long := func(band string) float64 {
		one := onHull(t, `
  - {name: joint, shape: patch, on: {part: hull, z: 2.5, out: 0, band: `+band+`}, size: [4,0.01,0.02]}
`)[0]
		if open := looseEdges(one.patch.surface); open != 0 {
			t.Errorf("band %s: %d open edges", band, open)
		}
		return one.patchBounds.Max.Z - one.patchBounds.Min.Z
	}
	if got := long("true"); got > .03 {
		t.Errorf("a band 0.02 long covers %v of the hull", got)
	}
	if got := long("false"); got < .1 {
		t.Errorf("a straight strip covers only %v: the test shows nothing", got)
	}
}

// TestAPatchTurnsOnTheSpot
//
//	tests: skinSpot.turned, vehiclePartSpec.checkOn
//	behaviour: a quarter turn swaps a patch's width and length, and a turn
//	that would lift it off the skin is refused
//	ft:id=manufacture.vehicle_on.a_patch_turns_on_the_spot
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPatchTurnsOnTheSpot(t *testing.T) {
	lid := func(rest string) maths.Vec {
		box := onHull(t, `
  - {name: slot, shape: patch, on: {part: hull, z: -2.5, up: 0}, size: `+rest+`}
`)[0].patchBounds
		return box.Max.Sub(box.Min)
	}
	turned := lid("[0.1,0.01,0.6], turn-deg: [0,90,0]")
	if swapped := lid("[0.6,0.01,0.1]"); turned.Sub(swapped).Len() > .005 {
		t.Errorf("turned it measures %v, want %v", turned, swapped)
	}
	// 30 degrees lifts the front of a slot to starboard or drops it, as it
	// does any other part that stands on the skin
	peg := onHull(t, `
  - {name: peg, shape: box, on: {part: hull, z: -2.5, up: 0}, size: [0.1,0.1,1], turn-deg: [0,30,0]}
`)[0].frame
	fore := peg.Out(maths.Vec{Z: -1}).Sub(peg.Out(maths.Vec{}))
	slot := onHull(t, `
  - {name: slot, shape: patch, on: {part: hull, z: -2.5, up: 0}, size: [0.02,0.01,1], turn-deg: [0,30,0]}
`)[0]
	first := slot.patch.surface[0][0]
	for _, face := range slot.patch.surface {
		if face[0].Z < first.Z {
			first = face[0]
		}
	}
	if first.Y*fore.Y <= 0 {
		t.Errorf("a slot's front goes to %v, a peg's to %v", first.Y, fore.Y)
	}
	if _, err := hullWith(t, `
  - {name: slot, shape: patch, on: {part: hull, z: -2.5, up: 0}, size: [0.1,0.01,0.6], turn-deg: [20,0,0]}
`); err == nil || !strings.Contains(err.Error(), "middle turn") {
		t.Errorf("a patch tipped off the skin gave %v", err)
	}
}

// TestAThinPatchStandsClearOfATwistedSkin
//
//	tests: skinSheet.drawn
//	behaviour: where a hull goes from flat to tall between two far
//	sections, thin glass is never under the triangles that are drawn
//	ft:id=manufacture.vehicle_on.thin_glass_stands_clear
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAThinPatchStandsClearOfATwistedSkin(t *testing.T) {
	made := bodySheet(vehiclePartSpec{Shape: "body", Count: 24,
		Ends:     []string{endFlat, endFlat},
		Sections: [][]float64{{0, 6, -1, 1}, {6, 3, -2, 5}, {12, 1, -5, 6}}})
	skin := skinSheet{sheet: made, sides: len(made.rings[0])}
	twist := 0.0
	for k := range made.quads {
		for i := range skin.sides {
			p, _ := made.quad(k, i)
			span := made.at[k+1] - made.at[k]
			for _, at := range [][2]float64{{.7, .3}, {.3, .7}} {
				got, _ := skin.drawn(skinPlace{made.at[k] + span*at[0],
					float64(i) + at[1]})
				a, b, c := p[0], p[1], p[2]
				if at[1] < at[0] {
					b, c = p[2], p[3]
				}
				normal := b.Sub(a).Cross(c.Sub(a)).Unit()
				if off := math.Abs(got.Sub(a).Dot(normal)); off > 1e-9 {
					t.Fatalf("%v off the triangle drawn there", off)
				}
				smooth, _ := made.point(k, i, made.at[k]+span*at[0],
					float64(i)+at[1], 0)
				twist = max(twist, math.Abs(smooth.Sub(a).Dot(normal)))
			}
		}
	}
	if twist < 1e-4 {
		t.Errorf("this hull is not twisted, %v, so it shows nothing", twist)
	}
}
