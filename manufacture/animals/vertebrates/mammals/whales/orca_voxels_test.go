// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package whales

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// castOrca is the orca cast at rest, 48 voxels along it, bound.
func castOrca(t *testing.T) *Voxels {
	t.Helper()
	profile, _ := Default().Get("orca")
	v, err := profile.Voxels(voxel.Casting{Across: 48})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// TestTheVoxelsStandWhereTheSkinStands checks that mid-breach, high and
// rolling, the bound voxset fills the box the skin fills, to within two
// voxels each way; and, the anti-test, that the voxset at rest does not.
//
//	tests: Voxels.Performing, Voxels.Grid, Voxels.Middle
//	behaviour: mid-breach the orca's voxels come apart and fill the skin's box to within two voxels
//	ft:id=manufacture.orca_voxels.the_voxels_stand_where_the_skin_stands
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestTheVoxelsStandWhereTheSkinStands(t *testing.T) {
	v := castOrca(t)
	set, err := v.Performing(MoveBreach)
	if err != nil {
		t.Fatal(err)
	}
	moment := orcaSeconds(orcaRunUp + orcaFlight()*.7)
	apart, ok := set.Tick(moment).(*voxel.Apart)
	if !ok {
		t.Fatal("mid-breach the voxset is not apart")
	}
	skin, _ := performed(t, MoveBreach, moment.Seconds())
	want := boxOf(t, skin)
	slack := 2 * v.Grid().Size()
	moved := apart.Bounds()
	got := maths.Box{Min: moved.Min.Add(v.Middle()), Max: moved.Max.Add(v.Middle())}
	apartFrom := func(a, b maths.Box) float64 {
		return max(math.Abs(a.Min.X-b.Min.X), math.Abs(a.Min.Y-b.Min.Y), math.Abs(a.Min.Z-b.Min.Z),
			math.Abs(a.Max.X-b.Max.X), math.Abs(a.Max.Y-b.Max.Y), math.Abs(a.Max.Z-b.Max.Z))
	}
	if off := apartFrom(got, want); off > slack {
		t.Errorf("the voxels fill %v, the skin %v: %.2f m apart, want within %.2f", got, want, off, slack)
	}
	rest := v.Grid().Bounds()
	still := maths.Box{Min: rest.Min.Add(v.Middle()), Max: rest.Max.Add(v.Middle())}
	if off := apartFrom(still, want); off < 3 {
		t.Errorf("the voxset at rest is only %.2f m from the breaching skin; the test would not tell", off)
	}
}

// TestAVoxelTurnsWithTheBody checks that at launch, the body pitched 70
// degrees up, the voxel at the body's middle points that way too.
//
//	tests: Voxels.posesAt, orcaSeconds
//	behaviour: at launch the voxel by the orca's middle points up at the launch angle
//	ft:id=manufacture.orca_voxels.a_voxel_turns_with_the_body
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestAVoxelTurnsWithTheBody(t *testing.T) {
	v := castOrca(t)
	nearest, far := 0, math.Inf(1)
	for i, p := range v.rest {
		if d := p.Sub(orcaSpyHopPivot).Len(); d < far {
			nearest, far = i, d
		}
	}
	poses := v.posesAt(MoveBreach, orcaMoves[MoveBreach], orcaSeconds(orcaRunUp))
	along := poses[nearest].Turn.Out(maths.XAxis)
	if math.Abs(along.Y-math.Sin(orcaLaunchAngle)) > .05 {
		t.Errorf("the middle voxel points along %v at launch, want %.2f up", along, math.Sin(orcaLaunchAngle))
	}
}

// Anti-test: the voxset refuses a move the orca does not know.
//
//	tests: Voxels.Performing
//	behaviour: voxels asked to perform a moonwalk refuse it
//	ft:id=manufacture.orca_voxels.the_voxels_refuse_a_move_they_do_not_know
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestTheVoxelsRefuseAMoveTheyDoNotKnow(t *testing.T) {
	if _, err := castOrca(t).Performing("moonwalk"); !errors.Is(err, errOrcaMove) {
		t.Errorf("an unknown move gave %v, want errOrcaMove", err)
	}
}
