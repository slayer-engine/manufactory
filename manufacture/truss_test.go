// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

const (
	trussTestBays     = 4    // picked: enough bays to turn a zigzag twice
	trussTestLongeron = 0.02 // picked: a mast's longeron, in metres
	trussTestRadius   = 0.2  // picked: the mast's section, in metres
	trussTestLength   = 2.0  // picked: the mast's run, in metres
	trussTestNear     = 1e-9 // picked: sums of a few lengths, to rounding
)

// testMast is a three-longeron mast lying along x, crossed or not.
func testMast(crossed bool) openTruss {
	to := maths.V(trussTestLength, 0, 0)
	return openTruss{to: to, corners: triangleSection(to, trussTestRadius),
		bays: trussTestBays, longeron: trussTestLongeron,
		batten: trussTestLongeron / 2, diagonal: trussTestLongeron / 3,
		crossed: crossed, rails: spaceStructure, braces: spaceFoil,
		joints: spaceGold}
}

// builtTruss builds a truss alone and counts its parts by what they wear.
func builtTruss(truss openTruss) (*instrumentAssembly, map[slot]int) {
	assembly := &instrumentAssembly{fine: cut{around: 12}}
	assembly.openTruss(truss)
	worn := map[slot]int{}
	for _, piece := range assembly.object.parts {
		worn[piece.of]++
	}
	return assembly, worn
}

// TestATrussHasEveryMemberItsBaysCallFor
//
//	tests: instrumentAssembly.openTruss
//	behaviour: a mast of four bays has its longerons, a batten frame and a
//	collar at all five stations, and two cables a face or one stiff tube
//	ft:id=manufacture.truss.every_member_its_bays_call_for
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATrussHasEveryMemberItsBaysCallFor(t *testing.T) {
	const corners, stations = 3, trussTestBays + 1
	for crossed, braces := range map[bool]int{
		true: 2 * corners * trussTestBays, false: corners * trussTestBays,
	} {
		assembly, worn := builtTruss(testMast(crossed))
		if assembly.trouble != nil {
			t.Fatal(assembly.trouble)
		}
		rails := corners + corners*stations
		if worn[spaceStructure] != rails || worn[spaceFoil] != braces ||
			worn[spaceGold] != corners*stations {
			t.Errorf("crossed %v: %v, want %d rails, %d braces, %d joints",
				crossed, worn, rails, braces, corners*stations)
		}
	}
}

// TestEveryMemberOfATrussEndsAtAJoint
//
//	tests: instrumentAssembly.openTruss, openTruss.station, part.skin
//	behaviour: no member stops in mid air: each end of each is within a
//	collar's reach of a station, and a point half a bay along is not
//	ft:id=manufacture.truss.every_member_ends_at_a_joint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryMemberOfATrussEndsAtAJoint(t *testing.T) {
	truss := testMast(true)
	assembly, _ := builtTruss(truss)
	reach := trussTestLongeron * math.Hypot(jointGirth, jointReach)
	nearest := func(point maths.Vec) float64 {
		best := math.Inf(1)
		for station := range trussTestBays + 1 {
			for corner := range truss.corners {
				away := point.Sub(truss.station(station, corner)).Len()
				best = math.Min(best, away)
			}
		}
		return best
	}
	for index, piece := range assembly.object.parts {
		for _, face := range piece.skin() {
			for _, point := range face {
				if away := nearest(point); away > reach+trussTestNear {
					t.Fatalf("part %d has a point %v from any joint", index,
						away)
				}
			}
		}
	}
	halfway := truss.station(0, 0).Add(maths.V(
		trussTestLength/trussTestBays/2, 0, 0))
	if nearest(halfway) <= reach {
		t.Fatal("a point half a bay along counts as a joint")
	}
}

// TestATriangleSectionStandsSquareToItsRun
//
//	tests: triangleSection
//	behaviour: the three corners are the radius from the axis, square to
//	the run whichever level way it runs, and not along it
//	ft:id=manufacture.truss.triangle_section_square_to_its_run
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATriangleSectionStandsSquareToItsRun(t *testing.T) {
	for _, run := range []maths.Vec{maths.V(-13, 0, 0), maths.V(0, 0, -2),
		maths.V(1, 1, 1)} {
		for _, corner := range triangleSection(run, trussTestRadius) {
			if math.Abs(corner.Len()-trussTestRadius) > trussTestNear ||
				math.Abs(corner.Dot(run.Unit())) > trussTestNear {
				t.Errorf("run %v: corner %v", run, corner)
			}
		}
	}
}

// TestATrussThatCannotStandIsRefused
//
//	tests: instrumentAssembly.openTruss
//	behaviour: no bay, or only two longerons, is refused with no part made
//	ft:id=manufacture.truss.a_truss_that_cannot_stand_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATrussThatCannotStandIsRefused(t *testing.T) {
	flat, bare := testMast(true), testMast(true)
	flat.corners = flat.corners[:2]
	bare.bays = 0
	for name, truss := range map[string]openTruss{
		"two longerons": flat, "no bay": bare,
	} {
		assembly, _ := builtTruss(truss)
		if !errors.Is(assembly.trouble, errGood) ||
			len(assembly.object.parts) != 0 {
			t.Errorf("%s: %d parts, %v", name, len(assembly.object.parts),
				assembly.trouble)
		}
	}
}
