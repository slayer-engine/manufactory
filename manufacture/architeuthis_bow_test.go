// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"io/fs"
	"math"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/submarines/architeuthis"
	"github.com/slayer-engine/scrith/maths"
)

// The bow glass in the ship's own metres: where along her the sphere's middle
// is, and its radius inside. Aft of the middle it is a tube of the same radius.
const (
	bowMiddle = -31.957
	bowInside = 5.53
)

// bowHeadroom is the least there may be under the upper deck, in metres.
const bowHeadroom = 2.1

// forwardDeck is the upper deck of the bow, forwardSettee what one sits on
// there, and lowerDecks begin the names of the files of the lower one.
const (
	forwardDeck   = "architeuthis-forward-deck"
	forwardSettee = "architeuthis-forward-settee"
	lowerDecks    = "architeuthis-command-deck-"
)

// bowRooms are the rooms of the two decks in the bow glass.
func bowRooms(t *testing.T) []architeuthis.Room {
	t.Helper()
	rooms, err := architeuthis.Rooms()
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(rooms, func(room architeuthis.Room) bool {
		return room.Kind != forwardDeck && room.Kind != forwardSettee &&
			room.Kind != bowGas && !strings.HasPrefix(room.Kind, lowerDecks)
	})
}

// outsideTheBow are the parts of a room whose middle is out through the glass,
// the room raised by lift.
func outsideTheBow(t *testing.T, room architeuthis.Room, lift float64) []string {
	t.Helper()
	var out []string
	sine, cosine := math.Sincos(room.TurnDeg * math.Pi / 180)
	for _, item := range roomProfile(t, room.Kind).parts {
		box := partBox(t, item)
		mid := box.Min.Add(box.Max).Scale(.5)
		at := maths.V(mid.X*cosine+mid.Z*sine, mid.Y,
			mid.Z*cosine-mid.X*sine).Add(vehicleVec(room.At))
		fore := min(0, at.Z-bowMiddle)
		if math.Hypot(math.Hypot(at.X, at.Y+lift), fore) > bowInside {
			out = append(out, item.spec.Name)
		}
	}
	return out
}

// TestBothDecksStandInsideTheGlass
//
//	tests: architeuthis.Rooms
//	behaviour: the bow has its two decks, every part of each has its middle
//	  inside the glass, and the upper one raised a metre would not
//	ft:id=manufacture.architeuthis_bow.both_decks_stand_inside
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestBothDecksStandInsideTheGlass(t *testing.T) {
	rooms := bowRooms(t)
	if len(rooms) != 12 {
		t.Fatalf("the bow has %d rows, want the upper deck, three settees, the "+
			"seven of the lower and the gas of both", len(rooms))
	}
	for _, room := range rooms {
		if out := outsideTheBow(t, room, 0); len(out) > 0 {
			t.Errorf("%s goes through the glass at %v", room.Kind, out)
		}
		if room.Kind == forwardDeck && len(outsideTheBow(t, room, 1)) == 0 {
			t.Error("a deck a metre too high was let through")
		}
	}
}

// TestOneCanWalkUnderTheUpperDeck
//
//	tests: architeuthis.Rooms, vehicleProfileOf
//	behaviour: nothing of the upper deck hangs lower than a tall man's head and
//	  a hat, and a deck half as high would
//	ft:id=manufacture.architeuthis_bow.one_can_walk_under
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestOneCanWalkUnderTheUpperDeck(t *testing.T) {
	upper, lower := 0.0, 0.0
	for _, room := range bowRooms(t) {
		if room.Kind == forwardDeck {
			upper = room.At[1]
		} else if room.Kind != forwardSettee {
			lower = room.At[1]
		}
	}
	apart := upper - lower
	lowest := math.Inf(1)
	for _, item := range roomProfile(t, forwardDeck).parts {
		lowest = min(lowest, partBox(t, item).Min.Y)
	}
	t.Logf("%.2f m clear", apart+lowest)
	if apart+lowest < bowHeadroom {
		t.Errorf("%.2f m under the upper deck", apart+lowest)
	}
	if apart/2+lowest > bowHeadroom {
		t.Error("a deck half as high was let through")
	}
}

// barGap is the most there is between one bar and the next of a row of level
// ones, or from the lowest to the sole.
func barGap(t *testing.T, profile vehicleProfile, bars string) float64 {
	t.Helper()
	row := roomParts(profile, bars)
	if len(row) < 2 {
		t.Fatalf("%d parts are %s", len(row), bars)
	}
	at := make([]float64, 0, len(row))
	for _, item := range row {
		at = append(at, item.frame.Out(vehicleVec(item.spec.Points[0])).Y)
	}
	slices.Sort(at)
	radius := row[0].spec.Radius
	widest := at[0] - radius
	for i := range len(at) - 1 {
		widest = max(widest, at[i+1]-at[i]-2*radius)
	}
	return widest
}

// TestNoDogFallsFromTheUpperDeck
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: no gap in the low bars, in either gate or along the glass is
//	  over 45 mm, and the posts of the rail are further apart than that
//	ft:id=manufacture.architeuthis_bow.no_dog_falls
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoDogFallsFromTheUpperDeck(t *testing.T) {
	deck := roomProfile(t, forwardDeck)
	for _, bars := range []string{"low/in", "low/fore#", "low/fore-out",
		"low/fore-port", "low/port", "low/landing", "gate/bar",
		"ladder-gate/bar"} {
		if len(roomParts(deck, bars)) == 0 {
			bars = strings.TrimSuffix(bars, "#")
		}
		if gap := barGap(t, deck, bars); gap > dogGap {
			t.Errorf("%s has a gap of %.1f mm", bars, 1000*gap)
		}
	}
	glass := roomParts(deck, "gap/bar")[0].spec
	if gap := glass.Step[0] - 2*glass.Limb[0][3]; gap > dogGap {
		t.Errorf("the bars by the glass are %.1f mm apart", 1000*gap)
	}
	posts := roomParts(deck, "rail/baluster-in")[0].spec
	if posts.Step[2] < 4*dogGap {
		t.Error("the rail's posts alone would have done, so this proves nothing")
	}
}

// oldBow begin the names of the bare decks the hulls used to have in the bow.
var oldBow = []string{"bow/deck-", "bow/console-", "bow/stanchion",
	"bow/inner-stanchion"}

// TestTheHullsHaveNoDeckOfTheirOwnInTheBow
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: neither hull has a deck, a desk or a stanchion in the bow, where
//	  the rooms are, and both keep the glass and its hoops
//	ft:id=manufacture.architeuthis_bow.hulls_have_no_deck
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheHullsHaveNoDeckOfTheirOwnInTheBow(t *testing.T) {
	for _, name := range []string{"architeuthis-inner-hull",
		"architeuthis-outer-hull"} {
		hull := roomProfile(t, name)
		for _, item := range roomParts(hull, oldBow...) {
			t.Errorf("%s still has %s", name, item.spec.Name)
		}
		if len(roomParts(hull, "bow/transparent-sphere")) != 1 ||
			len(roomParts(hull, "bow/hoop")) != 3 {
			t.Errorf("%s has lost its glass or a hoop", name)
		}
	}
}

// interiorsFolder is where the assemblies fitted in rooms are kept.
const interiorsFolder = "interiors"

// TestEveryFittingIsBuilt
//
//	tests: architeuthis.Rooms, readEmbeddedMechanism
//	behaviour: every fitting a room names is an assembly that is built, no file
//	  of them asks for a font by its place on one machine, and a fitting that is
//	  not there is an error
//	ft:id=manufacture.architeuthis_bow.every_fitting_is_built
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestEveryFittingIsBuilt(t *testing.T) {
	count := 0
	for _, room := range bowRooms(t) {
		for _, name := range room.Fittings {
			count++
			file := path.Join(interiorsFolder, name+".yaml")
			spec, err := readEmbeddedMechanism(file)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			view, err := mechanismSelection(spec, "assembled")
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if _, err := view.madeAt(sow(1), "quick"); err != nil {
				t.Errorf("%s: %v", name, err)
			}
			raw, err := fs.ReadFile(GadgetAssemblyAssets(), file)
			if err != nil || strings.Contains(string(raw), "/System/") {
				t.Errorf("%s wants a file of one machine's, or %v", name, err)
			}
		}
	}
	if count != 5 {
		t.Errorf("the bow has %d fittings, want 5", count)
	}
	if _, err := readEmbeddedMechanism(interiorsFolder + "/nothing.yaml"); err == nil {
		t.Error("a fitting that is not there was read")
	}
}

// dialPart is a dial of a radius, for a test.
func dialPart(radius float64, says vehicleDial) vehiclePartSpec {
	return vehiclePartSpec{Shape: "dial", Radius: radius, Dial: &says}
}

// TestADialSaysWhatCanBeRead
//
//	tests: vehiclePartSpec.checkDial
//	behaviour: a dial with a word and a scale is taken, about as wide as it is
//	  told, and one that is too small, has no scale, reads off its end or is
//	  lettered in small letters is refused
//	ft:id=manufacture.vehicle_dial.says_what_can_be_read
//	ft:role=correctness
//	ft:inputs=table
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADialSaysWhatCanBeRead(t *testing.T) {
	good := vehicleDial{Word: "TEA", Most: 4, Reads: dialReads{value: 1.6},
		Major: 1, Minor: 2}
	box, err := dialPart(.05, good).checkDial()
	if err != nil {
		t.Fatal(err)
	}
	if wide := box.Max.X - box.Min.X; wide < .09 || wide > .13 {
		t.Errorf("a dial of 5 cm is %.3f m across", wide)
	}
	small, flat, past, quiet := good, good, good, good
	flat.Most, past.Reads.value, quiet.Word = 0, 9, "tea"
	for name, part := range map[string]vehiclePartSpec{
		"too small": dialPart(.002, small), "no scale": dialPart(.05, flat),
		"off its end": dialPart(.05, past), "lower case": dialPart(.05, quiet),
		"no dial": {Shape: "dial", Radius: .05},
	} {
		if _, err := part.checkDial(); err == nil {
			t.Errorf("a dial that is %s was taken", name)
		}
	}
}

// TestTheLiftHasItsPlaceAtTheRail
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: where the dogs' lift comes up to port the rail and the low bars
//	  are open and nothing stands, and a metre further aft they are not
//	ft:id=manufacture.architeuthis_bow.the_lift_has_its_place
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheLiftHasItsPlaceAtTheRail(t *testing.T) {
	deck := roomProfile(t, forwardDeck)
	in := func(shift float64) (found []string) {
		// the lift, in the deck's own metres, from over the deck's lip to a
		// man's waist, and inside the feet of the posts at either side
		least := maths.V(-3.85, .03, -.355+shift)
		most := maths.V(-2.50, 1, .355+shift)
		for _, item := range deck.parts {
			box := partBox(t, item)
			// a rail that turns a corner has a box wider than itself
			if len(item.spec.Points) > 2 {
				continue
			}
			if box.Min.X < most.X && box.Max.X > least.X && box.Min.Y < most.Y &&
				box.Max.Y > least.Y && box.Min.Z < most.Z && box.Max.Z > least.Z {
				found = append(found, item.spec.Name)
			}
		}
		return found
	}
	if there := in(0); len(there) > 0 {
		t.Errorf("in the way of the lift: %v", there)
	}
	if len(in(1)) == 0 {
		t.Error("the rail aft of the lift was not found")
	}
}
