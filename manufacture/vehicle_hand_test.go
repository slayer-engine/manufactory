// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"
)

// The board's joints: the one a hand drifts on, if it has two, and its own.
const (
	driftMount = "drift/"
	handMount  = "hand/"
)

// handRig is the ornithopter in a pose, and what moves her.
func handRig(t *testing.T, pose string) (vehicleSpec, vehicleRig) {
	t.Helper()
	spec, err := builtinSpec("architeuthis-ornithopter")
	if err != nil {
		t.Fatal(err)
	}
	if spec, err = spec.posed(pose, ""); err != nil {
		t.Fatal(err)
	}
	clip := spec.Clips[spec.Clip]
	return spec, vehicleRig{mounts: spec.Mounts, stance: spec.vehicleStance,
		clip: &clip, root: spec.Root}
}

// TestEachHandRestsWhereItsDialReads
//
//	tests: vehicleJoint.reach, jointPath.span, vehicleRig.path
//	behaviour: a dial that is bare has a hand on a joint of the board, at rest
//	where the dial's own hand would be, and trembling there in flight by under
//	eight degrees. Anti-test: not one of them is still
//	ft:id=manufacture.vehicle_dial.hands
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEachHandRestsWhereItsDialReads(t *testing.T) {
	spec, rig := handRig(t, "flight")
	count := 0
	for _, part := range spec.Parts {
		if part.Dial == nil || !part.Dial.Bare {
			continue
		}
		count++
		d, name := part.Dial, strings.TrimPrefix(part.Name, "dial/")
		want := dialStart + dialSweep*(d.Reads.value-d.Least)/(d.Most-d.Least)
		rests := handMount + name
		if _, drifts := spec.Mounts[driftMount+name]; drifts {
			rests = driftMount + name
		}
		joint := spec.Mounts[rests].Joint
		if joint == nil || math.Abs(joint.reach(jointTurns).Rest-want) > .2 {
			t.Errorf("%s does not rest at %.1f", rests, want)
			continue
		}
		low, high := rig.path(handMount+name, jointTurns, false).span()
		if high-low < .5 || high-low > 14 {
			t.Errorf("%s trembles by %.1f", name, high-low)
		}
	}
	if count != 13 {
		t.Errorf("%d dials have a hand on a joint", count)
	}
}

// TestHeightFallsAndHomewardCreepsUp
//
//	tests: vehicleRig.path, jointPath.at
//	behaviour: coming down, height's hand goes back and homeward's goes on, all
//	the way, and both end inside their scales. Anti-test: in flight neither
//	drifts
//	ft:id=manufacture.vehicle_dial.descent
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestHeightFallsAndHomewardCreepsUp(t *testing.T) {
	_, down := handRig(t, "descent")
	_, level := handRig(t, "flight")
	for name, way := range map[string]float64{"height": -1, "homeward": 1} {
		path := down.path(driftMount+name, jointTurns, false)
		still := level.path(driftMount+name, jointTurns, false)
		for second := range 24 {
			from, to := path.at(float64(second)), path.at(float64(second+1))
			if way*(to-from) <= 0 || math.Abs(to) > -dialStart {
				t.Fatalf("%s goes from %.1f to %.1f", name, from, to)
			}
			if still.at(float64(second)) != still.at(0) {
				t.Fatalf("%s drifts in level flight", name)
			}
		}
	}
}
