// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// The observation deck, in its own metres: nought is on the teak.
const (
	bridgeRoom   = "architeuthis-observation-deck"
	bridgeStands = -.50 // where the captain stands, along z
	bridgeElbows = .50  // how far round him must be empty
	bridgeTall   = 1.90 // up to over his cap
	bridgeReach  = .75  // how far off a rail may be and still have hands on it
	bridgeRail   = 1.05 // glass comes no lower than the cap rail it stands on
)

// bridgeFaces are the triangles of some parts of the deck, by the first letters
// of their names, where they stand in it; none named is all of them.
func bridgeFaces(t *testing.T, names ...string) map[string][]face {
	t.Helper()
	profile := roomProfile(t, bridgeRoom)
	faces := map[string][]face{}
	for _, item := range profile.parts {
		wanted := len(names) == 0
		for _, name := range names {
			wanted = wanted || strings.HasPrefix(item.spec.Name, name)
		}
		if !wanted {
			continue
		}
		// as it is drawn: a solid part has its openings filled
		drawn, err := profile.drawn(item)
		if err != nil {
			t.Fatal(err)
		}
		var made massess.SolidPart
		solidPieces(&made, drawn)
		for _, one := range made.Faces {
			faces[item.spec.Name] = append(faces[item.spec.Name], one)
		}
	}
	if len(faces) == 0 {
		t.Fatalf("the deck has no %q", names)
	}
	return faces
}

// planOff is how far a triangle is from an upright line, seen from above: nought
// where it is over or under it.
func planOff(one face, x, z float64) float64 {
	if overThePlace(bentSkin{surface: []face{one}}, x, z) > 0 {
		return 0
	}
	least := math.Inf(1)
	for i, a := range one {
		b := one[(i+1)%len(one)]
		way := maths.V(b.X-a.X, 0, b.Z-a.Z)
		to := maths.V(x-a.X, 0, z-a.Z)
		share := 0.0
		if long := way.Dot(way); long > 0 {
			share = min(max(to.Dot(way)/long, 0), 1)
		}
		least = min(least, to.Sub(way.Scale(share)).Len())
	}
	return least
}

// closestTo is the part that comes nearest to somebody standing at a place, from
// his ankles to over his cap, and how far off it is.
func closestTo(faces map[string][]face, x, z float64) (float64, string) {
	least, which := math.Inf(1), ""
	for name, all := range faces {
		for _, one := range all {
			low := min(one[0].Y, one[1].Y, one[2].Y)
			high := max(one[0].Y, one[1].Y, one[2].Y)
			if high < .05 || low > bridgeTall {
				continue
			}
			if off := planOff(one, x, z); off < least {
				least, which = off, name
			}
		}
	}
	return least, which
}

// TestTheCaptainHasRoomOnHisBridge
//
//	tests: vehicleProfileOf, vehicleProfile.drawn
//	behaviour: where the captain stands nothing comes within half a metre of his
//	  middle from his ankles to over his cap, and the cap rail is before him near
//	  enough to put his hands on; half a metre to starboard the binnacle is in him
//	ft:id=manufacture.architeuthis_observation_deck.the_captain_has_room
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheCaptainHasRoomOnHisBridge(t *testing.T) {
	t.Parallel()
	all := bridgeFaces(t)
	off, which := closestTo(all, 0, bridgeStands)
	t.Logf("%s is the nearest, %.3f m off", which, off)
	if off < bridgeElbows {
		t.Errorf("%s is %.3f m from the middle of him", which, off)
	}
	rail, _ := closestTo(map[string][]face{"cap/rail": all["cap/rail"]}, 0,
		bridgeStands)
	t.Logf("the rail is %.3f m off", rail)
	if rail > bridgeReach {
		t.Errorf("the rail is %.3f m off, out of his reach", rail)
	}
	if off, _ := closestTo(all, .5, bridgeStands-.2); off >= bridgeElbows {
		t.Error("beside the binnacle there is as much room, so this proves nothing")
	}
}

// lowestGlass is how low some glass comes.
func lowestGlass(faces map[string][]face) float64 {
	low := math.Inf(1)
	for _, all := range faces {
		for _, one := range all {
			low = min(low, one[0].Y, one[1].Y, one[2].Y)
		}
	}
	return low
}

// TestTheCanopysGlassStandsOnItsRail
//
//	tests: vehicleProfileOf, vehicleProfile.drawn
//	behaviour: no pane of the canopy or of its ends comes lower than the rail it
//	  stands on, so that none lies in the deck and shows through it in rags; the
//	  closed bubble that was there before comes down to the deck
//	ft:id=manufacture.architeuthis_observation_deck.the_glass_stands_on_its_rail
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheCanopysGlassStandsOnItsRail(t *testing.T) {
	low := lowestGlass(bridgeFaces(t, "canopy/pane", "ends/pane"))
	t.Logf("the lowest glass is at %.3f", low)
	if low < bridgeRail {
		t.Errorf("the glass comes down to %.3f m, under the rail at %.2f", low,
			bridgeRail)
	}
	bubble, err := ReadVehicleProfile("bubble.yaml", []byte("version: 1\n"+
		"name: bubble\npaint: [0.1,0.1,0.1]\ntrim: [0.1,0.1,0.1]\nparts:\n"+
		"  - {name: glass, shape: body, finish: clear-glass, sections: "+
		"[[-2.30,0.85,-0.04,0.99],[1.30,1.32,-0.04,1.66],[4.70,1.32,-0.04,1.66],"+
		"[8.30,0.78,-0.04,0.86]]}\n"))
	if err != nil {
		t.Fatal(err)
	}
	row, err := vehicleProfileOf(bubble)
	if err != nil {
		t.Fatal(err)
	}
	made, err := row.solidPart(row.parts[0], nil)
	if err != nil {
		t.Fatal(err)
	}
	var was []face
	for _, one := range made.Faces {
		was = append(was, one)
	}
	if low := lowestGlass(map[string][]face{"glass": was}); low > 0 {
		t.Errorf("the old bubble is said to stop at %.3f", low)
	}
}

// inTheHatch are the parts with a face over the middle of the hatch, from under
// its lid down to the floor in the sail, and how high it is there.
func inTheHatch(faces map[string][]face, x, z float64) map[string]float64 {
	const floor, lid = -2.95, .03
	found := map[string]float64{}
	for name, all := range faces {
		for _, one := range all {
			if y := one[0].Y; y > floor && y < lid &&
				overThePlace(bentSkin{surface: []face{one}}, x, z) > 0 {
				found[name] = y
			}
		}
	}
	return found
}

// TestTheHatchGoesDownIntoTheSail
//
//	tests: vehicleProfile.drawn, vehicleLetIn.besideWay
//	behaviour: under the hatch's lid nothing is in the way as far as the floor
//	  inside the sail, neither the deck's own nor either hull's sail; beside the
//	  hatch there is a deck, and a sail
//	ft:id=manufacture.architeuthis_observation_deck.the_hatch_goes_down
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheHatchGoesDownIntoTheSail(t *testing.T) {
	t.Parallel()
	const x, z = .80, .80 // the hatch, on the deck
	const up, aft = 10.56, -12.50
	all := bridgeFaces(t)
	for _, off := range [][2]float64{{0, 0}, {.2, .1}, {-.2, .1}, {0, .25}} {
		if found := inTheHatch(all, x+off[0], z+off[1]); len(found) > 0 {
			t.Errorf("in the hatch, %v from its middle, is %v", off, found)
		}
	}
	if len(inTheHatch(all, -x, z)) == 0 {
		t.Error("to port of it there is no deck, so this proves nothing")
	}
	for _, ship := range []string{"architeuthis-outer-hull",
		"architeuthis-inner-hull"} {
		var sail bentSkin
		corners := finCorners(t, ship, true)
		for i := 0; i+2 < len(corners); i += 3 {
			if one := (face{corners[i], corners[i+1], corners[i+2]}); one[0].Y >
				up-3 {
				sail.surface = append(sail.surface, one)
			}
		}
		if overThePlace(sail, x, z+aft) > 0 {
			t.Errorf("%s's sail is shut under the hatch", ship)
		}
		if overThePlace(sail, -x, z+aft) == 0 {
			t.Errorf("%s's sail is open to port too", ship)
		}
	}
}
