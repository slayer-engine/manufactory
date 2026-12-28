// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"cmp"
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// dogGap is the widest gap a small dog cannot put its head through, in metres:
// the smaller one's skull is six centimetres wide.
const dogGap = .045

// TestTheWayUpMeetsTheGalleryAndTheHatch
//
//	tests: vehicleSpiral.at, vehicleSpiral.place, vehicleProfileOf
//	behaviour: the tread one steps off at is level with the galleries and a step
//	  from the landing, and the stair comes up in the middle of the hatch, one
//	  riser below the deck and clear of the coaming
//	ft:id=manufacture.architeuthis_stairs.the_way_up_meets
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheWayUpMeetsTheGalleryAndTheHatch(t *testing.T) {
	profile := roomProfile(t, libraryRoom)
	stair := roomParts(profile, "stair/spiral")[0]
	made := *stair.spec.Spiral
	high, turn := made.at(float64(made.Landing))
	gallery := partBox(t, roomParts(profile, "gallery/bar-1")[0]).Max.Y
	if off := math.Abs(high - gallery); off > .005 {
		t.Errorf("the landing tread is %.3f m off the gallery", off)
	}
	edge := stair.frame.Out(made.place(made.Radius, high, turn))
	landing := partBox(t, roomParts(profile, "landing/tie")[0])
	if gap := landing.Min.X - edge.X; gap > .10 || edge.Z < landing.Min.Z {
		t.Errorf("one steps %.3f m over the drop to the landing, at z %.2f",
			gap, edge.Z)
	}
	lining := *roomParts(profile, "sail/deck")[0].spec.Lining
	x, z := lining.Hole[0]-stair.spec.At[0], lining.Hole[1]-stair.spec.At[2]
	if math.Hypot(x, z) > 1e-9 || lining.Hole[2] < made.Radius+.03 ||
		math.Abs(made.Rise-lining.Top) > 1e-9 {
		t.Errorf("a stair of %.2f m up %.2f comes to a hatch of %.2f at %.2f",
			made.Radius, made.Rise, lining.Hole[2], lining.Top)
	}
}

// guardGap is the most there is between one part and the next of a row of
// round bars, in the order the file puts them, and to the posts at its ends.
func guardGap(t *testing.T, profile vehicleProfile, bars string,
	ends ...maths.Vec) float64 {
	t.Helper()
	row := roomParts(profile, bars)
	if len(row) < 2 {
		t.Fatalf("%d parts are %s", len(row), bars)
	}
	var at []maths.Vec
	for _, item := range row {
		if item.spec.Shape != "beam" {
			continue // the ring that ties them
		}
		foot := item.frame.Out(vehicleVec(item.spec.Points[0]))
		at = append(at, maths.V(foot.X, 0, foot.Z))
	}
	widest := 0.0
	for i := range len(at) - 1 {
		widest = max(widest, at[i+1].Sub(at[i]).Len())
	}
	for i, end := range ends {
		near := at[0]
		if i == 1 {
			near = at[len(at)-1]
		}
		widest = max(widest, near.Sub(maths.V(end.X, 0, end.Z)).Len())
	}
	return widest - 2*row[0].spec.Radius
}

// rodGap is the most there is between one level rod of a guard and the next, from
// a floor up to where a dog's back is.
func rodGap(rods []maths.Box, floor float64) float64 {
	const back = .45
	widest, under := 0.0, floor
	slices.SortFunc(rods, func(a, b maths.Box) int {
		return cmp.Compare(a.Min.Y, b.Min.Y)
	})
	for _, rod := range rods {
		if under < floor+back {
			widest = max(widest, rod.Min.Y-under)
		}
		under = max(under, rod.Max.Y)
	}
	return max(widest, floor+back-under)
}

// TestNoDogGoesOffTheGallery
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: each run of guard round the gallery, the bridge and the landing has
//	  no gap over 45 mm as high as a dog's back, and with the thin rods out it has;
//	  and the threshold covers the joint in the floor from the hallway
//	ft:id=manufacture.architeuthis_stairs.no_dog_goes_off
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=both-in-one
//	added: 2026-12-24
func TestNoDogGoesOffTheGallery(t *testing.T) {
	const gallery = 2.49
	room := roomProfile(t, libraryRoom)
	for low, high := range map[string]string{
		"gallery/low-1": "gallery/wire-1", "gallery/low-2": "gallery/wire-2",
		"gallery/low-3": "gallery/wire-3", "gallery/low-4": "gallery/wire-4",
		"gallery/low-bridge": "gallery/bridge-wire", "landing/low": "landing/wire",
		"gallery/low-bridge-fore": "gallery/bridge-wire-fore"} {
		var rods, wires []maths.Box
		for _, item := range room.parts {
			switch item.spec.Name {
			case low:
				rods = append(rods, partBox(t, item))
			case high:
				wires = append(wires, partBox(t, item))
			}
		}
		if gap := rodGap(append(rods, wires...), gallery); gap > dogGap {
			t.Errorf("%s leaves a gap of %.1f mm", low, 1000*gap)
		}
		if gap := rodGap(wires, gallery); gap < 4*dogGap {
			t.Errorf("%s alone has a gap of only %.1f mm", high, 1000*gap)
		}
	}
	joint := partBox(t, roomParts(room, "sole/threshold")[0])
	if joint.Min.Z > -3.36 || joint.Max.Z < -3.30 || joint.Max.Y > .01 {
		t.Errorf("the threshold runs %.3f to %.3f", joint.Min, joint.Max)
	}
}

// TestTheGateAtTheStairsHeadShuts
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: the leaf where the stair comes to the gallery reaches from its
//	  rod to its post, and near enough to the floor, that no dog goes by; one a
//	  tenth of a metre shorter would not
//	ft:id=manufacture.architeuthis_stairs.the_gate_shuts
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=both-in-one
//	added: 2026-12-24
func TestTheGateAtTheStairsHeadShuts(t *testing.T) {
	const gallery, shorter = 2.49, .1
	room := roomProfile(t, libraryRoom)
	leaf := partBox(t, roomParts(room, "arrival/gate-frame")[0])
	rod := partBox(t, roomParts(room, "landing/rod")[0])
	post := partBox(t, roomParts(room, "arrival/post")[0])
	widest := max(leaf.Min.Z-post.Max.Z, rod.Min.Z-leaf.Max.Z,
		leaf.Min.Y-gallery)
	if widest > dogGap {
		t.Errorf("the gate leaves a gap of %.3f m", widest)
	}
	if widest+shorter <= dogGap {
		t.Error("a shorter one would have done, so this proves nothing")
	}
}

// TestNoDogGoesThroughTheGuards
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: round the galley stair's well and in each gate no gap is over 45
//	  mm, and the posts that carry the guard's own rail are further apart than that
//	ft:id=manufacture.architeuthis_stairs.no_dog_goes_through
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoDogGoesThroughTheGuards(t *testing.T) {
	stair := roomProfile(t, "architeuthis-spiral-stair")
	first, last := maths.V(.1871, 0, -.8803), maths.V(-.6688, 0, -.6022)
	for name, gap := range map[string]float64{
		"the well":  guardGap(t, stair, "guard/picket", last, first),
		"its gate":  guardGap(t, stair, "gate/head-picket", first, last),
		"the foot":  guardGap(t, stair, "gate/foot-picket"),
		"the other": guardGap(t, roomProfile(t, libraryRoom), "stair/gate-picket"),
	} {
		t.Logf("%s: %.1f mm at the widest", name, 1000*gap)
		if gap > dogGap {
			t.Errorf("%s has a gap of %.1f mm", name, 1000*gap)
		}
	}
	if gap := guardGap(t, stair, "guard/post"); gap < 4*dogGap {
		t.Errorf("the guard's posts are %.3f m apart, which was no danger", gap)
	}
}
