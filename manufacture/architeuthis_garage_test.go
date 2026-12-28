// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// outsidePart is one part of the ship's outer hull.
func outsidePart(t *testing.T, name string) (vehicleProfile, vehiclePart) {
	t.Helper()
	kind, err := VehicleNamed("architeuthis-outer-hull")
	if err != nil {
		t.Fatal(err)
	}
	row, err := vehicleProfileOf(kind)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range row.parts {
		if item.spec.Name == name {
			return row, item
		}
	}
	t.Fatalf("the hull has no %s", name)
	return row, vehiclePart{}
}

// hullFaces are the triangles of one part of the ship's outer hull.
func hullFaces(t *testing.T, name string) [][3]maths.Vec {
	t.Helper()
	row, item := outsidePart(t, name)
	made, err := row.solidPart(item, nil)
	if err != nil {
		t.Fatal(err)
	}
	return made.Faces
}

// step is how far two deckhouses are from flush where one ends and the next
// begins, at the worst place up their sides under a height.
func step(one, next vehicleHouse, under float64) float64 {
	_, at := one.span()
	a, b := one.at(at), next.at(at)
	return max(math.Abs(a.wide-b.wide), math.Abs(a.foot-b.foot),
		math.Abs(a.out-b.out), math.Abs(a.down-b.down),
		max(0, under-min(a.top-a.shoulder, b.top-b.shoulder)))
}

// holds is whether a place is inside a deckhouse: under its top, and between its
// sides, which turn out toward their feet where it has a flare, and outside her
// plate.
func (made vehicleHouse) holds(p maths.Vec) bool {
	cut := made.at(p.Z)
	wide := cut.wide
	if drop := cut.foot - p.Y; drop > 0 && cut.flare > 0 {
		wide += cut.flare - math.Sqrt(max(cut.flare*cut.flare-drop*drop, 0))
	}
	return math.Abs(p.X) < wide && p.Y > cut.down && p.Y < cut.top &&
		math.Hypot(p.X, p.Y) > made.radius(p.Z)
}

// struck is where some triangles go through a deckhouse's upright sides or its
// top: a face partly inside there and partly out in the sea. The cage's legs are
// welded to her plate, and where a side turns out over one the leg stands through
// that curve, as it would through any plate laid round it; so a place inside the
// curve is neither in nor out.
func (made vehicleHouse) struck(faces [][3]maths.Vec) (maths.Vec, bool) {
	from, to := made.span()
	for _, face := range faces {
		under, out := 0, 0
		for _, p := range face {
			if p.Z < from || p.Z > to {
				continue
			}
			switch in := made.holds(p); {
			case in && p.Y > made.at(p.Z).foot:
				under++
			case !in && math.Hypot(p.X, p.Y) > made.radius(p.Z):
				out++
			}
		}
		if under > 0 && out > 0 {
			return face[0], true
		}
	}
	return maths.Vec{}, false
}

// showingUnder is how far, at the worst, a deckhouse's foot stands off the
// plate that is really there, dents and all: over nought, light shows.
func showingUnder(house vehicleHouse, plate [][3]maths.Vec) float64 {
	// the plate's least radius in each cell of a grid along her and round her
	const long, round = .25, 2.0
	type cell [2]int
	cellAt := func(p maths.Vec) cell {
		return cell{int(math.Floor(p.Z / long)),
			int(math.Floor(math.Atan2(p.Y, p.X) / maths.Degree / round))}
	}
	least := map[cell]float64{}
	for _, face := range plate {
		for _, p := range face {
			r := math.Hypot(p.X, p.Y)
			if at, known := least[cellAt(p)]; r > 0 && (!known || r < at) {
				least[cellAt(p)] = r
			}
		}
	}
	from, to := house.span()
	worst := math.Inf(-1)
	for _, z := range house.stations(from, to) {
		for _, hand := range []float64{1, -1} {
			foot, _ := house.place(z, 0)
			foot.X *= hand
			if r, known := least[cellAt(foot)]; known {
				worst = max(worst, math.Hypot(foot.X, foot.Y)-r)
			}
		}
	}
	return worst
}

// TestTheGarageIsPartOfHer
//
//	tests: VehicleNamed, vehicleHouse.span
//	behaviour: the casing, the garage and the landing are flush where they meet;
//	  their feet are in her plate all the way, dents and all; the casing begins
//	  inside the sail's tail; the roof's leaves and the stern door lie
//	  flush in their openings; and nothing of the cage goes through an upright
//	  side or a top, though its welded legs may stand through the curve at a
//	  side's foot. A casing a hand narrower, a foot a hand higher, or a garage a
//	  metre wider, is found
//	ft:id=manufacture.architeuthis_garage.the_garage_is_part_of_her
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheGarageIsPartOfHer(t *testing.T) {
	t.Parallel()
	const flush = .001
	var houses []vehicleHouse
	for _, name := range []string{"garage/casing", "garage/house", "garage/landing"} {
		_, item := outsidePart(t, name)
		houses = append(houses, *item.spec.House)
	}
	casing, house, landing := houses[0], houses[1], houses[2]
	if off := step(casing, house, 6.2); off > flush {
		t.Errorf("the casing and the garage are %.4f m from flush", off)
	}
	if off := step(house, landing, 5.3); off > flush {
		t.Errorf("the garage and the landing are %.4f m from flush", off)
	}

	plate := hullFaces(t, "hull/pressure-lozenge")
	cage := hullFaces(t, "exoskeleton/bimota-trellis")
	for i, one := range houses {
		if off := showingUnder(one, plate); off > 0 || math.IsInf(off, -1) {
			t.Errorf("run %d stands %.3f m off her plate", i, off)
		}
		if at, struck := one.struck(cage); struck {
			t.Errorf("the cage goes through run %d at %v", i, at)
		}
	}

	tail := math.Inf(-1)
	for _, face := range hullFaces(t, "sail/limousine-fin") {
		for _, p := range face {
			if p.Y < casing.Sections[0][2] {
				tail = max(tail, p.Z)
			}
		}
	}
	if from, _ := casing.span(); from >= tail {
		t.Errorf("the casing begins at %.3f, abaft the sail's tail at %.3f", from, tail)
	}

	_, top := facesSpan(hullFaces(t, "garage/leaf-plate"))
	if off := math.Abs(top.Y - house.Sections[0][2]); off > flush {
		t.Errorf("the roof's leaves are %.4f m from flush", off)
	}
	_, aft := facesSpan(hullFaces(t, "garage/door-plate"))
	if _, end := house.span(); math.Abs(aft.Z-end) > flush {
		t.Errorf("the stern door is %.4f m from flush", aft.Z-end)
	}

	narrow, high := casing, house
	narrow.Sections = slices.Clone(casing.Sections)
	narrow.Sections[len(narrow.Sections)-1][1] -= .1
	if step(narrow, house, 6.2) <= flush {
		t.Error("a casing a hand narrower than the garage was called flush")
	}
	wide := house
	wide.Sections = slices.Clone(house.Sections)
	for i := range wide.Sections {
		wide.Sections[i][1] += 1
	}
	if _, struck := wide.struck(cage); !struck {
		t.Error("a garage a metre wider each side was said to clear the cage")
	}
	high.Lap = -.1
	if showingUnder(high, plate) <= 0 {
		t.Error("a garage a hand clear of the hull was said to stand on it")
	}
}

// facesSpan is the least and the most of some triangles.
func facesSpan(faces [][3]maths.Vec) (low, high maths.Vec) {
	low, high = faces[0][0], faces[0][0]
	for _, face := range faces {
		for _, p := range face {
			low = maths.V(min(low.X, p.X), min(low.Y, p.Y), min(low.Z, p.Z))
			high = maths.V(max(high.X, p.X), max(high.Y, p.Y), max(high.Z, p.Z))
		}
	}
	return low, high
}

// TestTheGarageOpens
//
//	tests: PosedKind, vehicleProfileOf
//	behaviour: open, her stern door lies down on the landing's timbers and the
//	  roof's leaves stand up clear of the way; shut, neither does
//	ft:id=manufacture.architeuthis_garage.the_garage_opens
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheGarageOpens(t *testing.T) {
	const lies = .02 // m the door may be off the timbers; picked
	span := func(pose, name string) (low, high maths.Vec) {
		kind, err := PosedKind("architeuthis-outer-hull", pose, "")
		if err != nil {
			t.Fatal(err)
		}
		row, err := vehicleProfileOf(kind)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range row.parts {
			if item.spec.Name != name {
				continue
			}
			made, err := row.solidPart(item, nil)
			if err != nil {
				t.Fatal(err)
			}
			return facesSpan(made.Faces)
		}
		t.Fatalf("no %s", name)
		return low, high
	}
	_, timber := span("garage-open", "garage/landing-timber")
	door, far := span("garage-open", "garage/door-plate")
	if off := math.Abs(door.Y - timber.Y); off > lies || far.Z < 23 {
		t.Errorf("the door is %.3f m off the timbers, and out to %.2f", off, far.Z)
	}
	if leaf, _ := span("garage-open", "garage/leaf-plate"); leaf.X < 2.2 {
		t.Errorf("a leaf of the roof is still over the way, at %.2f", leaf.X)
	}
	if _, shut := span("", "garage/door-plate"); shut.Z > 20.11 {
		t.Errorf("shut, the door is out to %.2f", shut.Z)
	}
}

// wireGap is the most there is between a plate round the stair's opening and
// the first wire over it, or from one wire to the next, taking every
// so-manieth wire.
func wireGap(t *testing.T, row vehicleProfile, plate, wires string,
	every int) float64 {
	t.Helper()
	top := partBox(t, roomParts(row, plate)[0]).Max.Y
	widest := 0.0
	for i, item := range roomParts(row, wires) {
		if item.spec.Name != wires || (i+1)%every != 0 {
			continue
		}
		box := partBox(t, item)
		widest = max(widest, box.Min.Y-top)
		top = box.Max.Y
	}
	return widest
}

// TestNoDogFallsDownTheGarageStair
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: round the stair's opening a plate stands on the floor, and from
//	  it up to 0.45 m no gap is over 45 mm, nor in the gate at the stair's
//	  head, or beside it; with every other wire gone one is
//	ft:id=manufacture.architeuthis_garage.no_dog_falls_down_the_stair
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoDogFallsDownTheGarageStair(t *testing.T) {
	row := roomProfile(t, "architeuthis-garage")
	for _, plate := range roomParts(row, "well/kick") {
		if low := partBox(t, plate).Min.Y; low > 1e-9 {
			t.Errorf("%s stands %g m off the floor", plate.spec.Name, low)
		}
	}
	highest := 0.0
	for _, wire := range roomParts(row, "well/wire") {
		if wire.spec.Name == "well/wire" {
			highest = max(highest, partBox(t, wire).Max.Y)
		}
	}
	if highest < .45 {
		t.Errorf("the top wire is only %.3f m up", highest)
	}
	for plate, wires := range map[string]string{"well/kick": "well/wire",
		"well/gate-plate": "well/gate-wire"} {
		if gap := wireGap(t, row, plate, wires, 1); gap > dogGap {
			t.Errorf("a gap of %.3f m in %s", gap, wires)
		}
		if wireGap(t, row, plate, wires, 2) <= dogGap {
			t.Errorf("%s with every other one gone were let through", wires)
		}
	}
	// the gate goes from post to post, and under it is no more room than that
	gate := partBox(t, roomParts(row, "well/gate-plate")[0])
	if gap := gate.Min.Y; gap > dogGap {
		t.Errorf("a gap of %.3f m under the gate", gap)
	}
	before := partBox(t, roomParts(row, "well/gate-post")[0]).Max.Z
	after := partBox(t, roomParts(row, "well/wire-post")[0]).Min.Z
	if gate.Min.Z-before > dogGap || after-gate.Max.Z > dogGap {
		t.Errorf("the gate stands %.3f and %.3f m from its posts",
			gate.Min.Z-before, after-gate.Max.Z)
	}
}
