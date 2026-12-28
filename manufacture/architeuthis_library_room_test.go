// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The library, in the numbers its file is written in.
const (
	libraryRoom = "architeuthis-library"
	openingLow  = 3.2 // above this a case is up in the sail, past the hull
	// libraryFaces is the most triangles the room may be made of: more than
	// other rooms, as seven thousand books are 1.1 million, each its own, and
	// the lemon tree 1.2, each leaf its own. Picked.
	libraryFaces = 3_600_000
)

// libraryFloor is what of its floor there is to walk on.
var libraryFloor = [4]float64{-3.9, -3.3, 3.9, 3.1}

// wellPlot is the guard round the galley stair's well, which is a vehicle of
// its own that the scene puts in the room.
var wellPlot = plot{"the well's guard", [4]float64{1.43, 1.33, 3.27, 3.17}}

// Where somebody comes in, and what they come for.
var (
	fromTheCabin = [2]float64{2.60, -3.0}
	libraryFor   = map[string][2]float64{
		"the galley stair":         {2.05, 1.0},
		"the way up":               {-.50, 1.00},
		"the ladder":               {-1.30, 1.95},
		"the organ":                {1.00, -1.60},
		"the lemon tree":           {1.35, -.05},
		"the shelves to port":      {-3.50, .60},
		"the shelves astern":       {-3.40, 2.70},
		"the shelves to starboard": {3.55, 1.00},
		"the easy chair":           {2.30, -.90},
		"the sofa":                 {-1.05, -.60},
		"the ottoman":              {-1.55, -1.60},
		"the dogs' beds":           {-2.70, -2.45},
	}
)

// libraryStood is every piece of the library's floor that something stands on.
func libraryStood(t *testing.T) []plot {
	t.Helper()
	const ankle, brow = .05, 1.80
	// what is under one's feet or is the room itself
	shell := []string{"hull", "sail", "hatch", "fore", "aft", "sole"}
	taken := []plot{wellPlot}
	room := roomProfile(t, libraryRoom)
	for _, item := range room.parts {
		name := item.spec.Name
		family, _, _ := strings.Cut(name, "/")
		box := partBox(t, item)
		if family == "chair" {
			// it stands aslant, and a box round its box is far too wide
			box = closeBox(t, room, item)
		}
		if slices.Contains(shell, family) || box.Max.Y < ankle ||
			box.Min.Y > brow {
			continue
		}
		taken = append(taken, plot{name, [4]float64{box.Min.X, box.Min.Z,
			box.Max.X, box.Max.Z}})
	}
	return taken
}

// TestOneCanWalkTheLibrary
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: a person walks from the hallway to both stairs, the ladder, the
//	  organ, the tree, the shelves on every side and the dogs' corner
//	ft:id=manufacture.architeuthis_library_room.one_can_walk_the_library
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestOneCanWalkTheLibrary(t *testing.T) {
	taken := libraryStood(t)
	for name, to := range libraryFor {
		if stop := inTheWay(taken, to[0], to[1], personWide); stop != "" {
			t.Errorf("%s stands before %s", stop, name)
			continue
		}
		if !walks(libraryFloor, taken, fromTheCabin, to, personWide) {
			t.Errorf("one cannot walk to %s", name)
		}
	}
}

// TestACaseAcrossTheLibraryIsInTheWay
//
//	tests: walks, inTheWay
//	behaviour: with a case from side to side nobody gets past it to the ladder,
//	  and with a gap at its end they do
//	anti-test of: TestOneCanWalkTheLibrary
//	ft:id=manufacture.architeuthis_library_room.a_case_across_the_library
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestACaseAcrossTheLibraryIsInTheWay(t *testing.T) {
	taken := libraryStood(t)
	across := plot{"a case across", [4]float64{-3.95, .60, 3.95, .70}}
	ladder := libraryFor["the ladder"]
	if walks(libraryFloor, append(slices.Clone(taken), across), fromTheCabin,
		ladder, personWide) {
		t.Error("somebody walked through a bookcase")
	}
	across.at[0] = -3.2
	if !walks(libraryFloor, append(slices.Clone(taken), across), fromTheCabin,
		ladder, personWide) {
		t.Error("nobody got round the end of it")
	}
}

// proudOf is how far the corners of a case stand out past the sail's lining,
// above the opening. Under nought is inside.
func proudOf(t *testing.T, item vehiclePart, lining vehicleLining) float64 {
	t.Helper()
	box, err := item.localBounds()
	if err != nil {
		t.Fatal(err)
	}
	worst := math.Inf(-1)
	for i := range 8 {
		pick := func(bit int, low, high float64) float64 {
			if i>>bit&1 == 0 {
				return low
			}
			return high
		}
		at := item.frame.Out(maths.V(pick(0, box.Min.X, box.Max.X),
			pick(1, box.Min.Y, box.Max.Y), pick(2, box.Min.Z, box.Max.Z)))
		y := max(at.Y, openingLow)
		worst = max(worst, math.Abs(at.X)-lining.half(y, at.Z)+lining.Deep)
	}
	return worst
}

// TestTheHighShelvesAreInsideTheSail
//
//	tests: vehicleLining.half, vehicleProfileOf
//	behaviour: the four gallery cases and the tall wall stand clear of the
//	  lining, and one of them pushed a hand outboard does not
//	ft:id=manufacture.architeuthis_library_room.the_high_shelves_are_inside
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheHighShelvesAreInsideTheSail(t *testing.T) {
	profile := roomProfile(t, libraryRoom)
	lining := *roomParts(profile, "sail/sides")[0].spec.Lining
	cases := roomParts(profile, "gallery/case", "books/tall")
	const up = 7 // four round the gallery, and three about the arch aft
	if len(cases) != up {
		t.Fatalf("%d cases go up into the sail, want %d", len(cases), up)
	}
	for _, item := range cases {
		proud := proudOf(t, item, lining)
		t.Logf("%s is %.3f m inside the lining", item.spec.Name, -proud)
		if proud > 0 {
			t.Errorf("%s goes %.3f m through the lining", item.spec.Name, proud)
		}
	}
	for _, out := range cases[1:] {
		if out.spec.Name != "gallery/case-1" {
			continue
		}
		out.frame.Origin.X += .20
		if proud := proudOf(t, out, lining); proud <= 0 {
			t.Error("a case pushed into the wall is not seen")
		}
	}
}

// TestTheLadderReachesAndRuns
//
//	tests: vehiclePartSpec.shelves, vehicleProfileOf
//	behaviour: the ladder's top is over its rail and within a reach of the top
//	  shelf, every rung is on the stiles, and nothing on the floor is in its run
//	ft:id=manufacture.architeuthis_library_room.the_ladder_reaches_and_runs
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheLadderReachesAndRuns(t *testing.T) {
	profile := roomProfile(t, libraryRoom)
	rail := partBox(t, roomParts(profile, "ladder/rail")[0])
	stile := partBox(t, roomParts(profile, "ladder/stile")[0])
	rungs := roomParts(profile, "ladder/rung")
	top := partBox(t, rungs[len(rungs)-1])
	tall := roomParts(profile, "books/tall")[0].spec
	shelves := tall.shelves()
	const reach = 1.4 // from the rung one stands on, two below the top
	if highest := shelves[len(shelves)-1].y; stile.Max.Y < rail.Max.Y ||
		top.Max.Y+reach < highest {
		t.Errorf("the ladder ends at %.2f, its rail is at %.2f and the top "+
			"shelf at %.2f", stile.Max.Y, rail.Max.Y, highest)
	}
	for _, rung := range rungs {
		box := partBox(t, rung)
		share := (box.Min.Y + .015 - stile.Min.Y) / (stile.Max.Y - stile.Min.Y)
		on := stile.Min.Z + .02 + share*(stile.Max.Z-stile.Min.Z-.04)
		if off := (box.Min.Z+box.Max.Z)/2 - on; math.Abs(off) > .02 {
			t.Errorf("a rung at %.2f m is %.3f off its stiles", box.Min.Y, off)
		}
	}
	for _, one := range libraryStood(t) {
		if !strings.HasPrefix(one.name, "ladder/") &&
			one.at[0] < rail.Max.X && one.at[2] > rail.Min.X &&
			one.at[1] < stile.Max.Z && one.at[3] > stile.Min.Z {
			t.Errorf("%s stands in the ladder's run", one.name)
		}
	}
}

// TestTheLibraryIsNotTooHeavy
//
//	tests: vehicleProfile.made, KindNamed
//	behaviour: the room with its books and its tree is under its own limit, and
//	  its heaviest parts are told
//	ft:id=manufacture.architeuthis_library_room.the_library_is_not_too_heavy
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-ceiling
//	added: 2026-12-24
func TestTheLibraryIsNotTooHeavy(t *testing.T) {
	t.Parallel()
	made, err := roomProfile(t, libraryRoom).made(Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	row, err := KindNamed(libraryRoom)
	if err != nil {
		t.Fatal(err)
	}
	const told = 24
	parts, _ := partFaces(t, row)
	names := slices.SortedFunc(maps.Keys(parts), func(a, b string) int {
		return parts[b] - parts[a]
	})
	for _, name := range names[:told] {
		t.Logf("%8d %s", parts[name], name)
	}
	t.Logf("%8d in all", made.faces())
	if made.faces() > libraryFaces {
		t.Errorf("%d faces, want %d or fewer", made.faces(), libraryFaces)
	}
}
