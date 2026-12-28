//ninja:vow dojo first-error preservation belongs to the private assembly
// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	_ "embed"
	"errors"
	"testing"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/scrith/maths"
)

//go:embed testdata/instrument-refusal.yaml
var instrumentRefusalRaw []byte

type instrumentRefusal struct {
	From, To    maths.Vec
	BadRadius   float64 `yaml:"bad-radius"`
	ValidRadius float64 `yaml:"valid-radius"`
}

// TestInstrumentAssemblyKeepsTheFirstRefusalAndReturnsNoSpecimen
//
//	tests: instrumentAssembly.rod, instrumentAssembly.finish
//	behaviour: after two bad rods finish gives no specimen and the first error, the bad radius
//	ft:id=manufacture.instrument_assembly.instrument_assembly_keeps_the_first_refusal_and_returns_no_specimen
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestInstrumentAssemblyKeepsTheFirstRefusalAndReturnsNoSpecimen(test *testing.T) {
	var data instrumentRefusal
	if err := yamlfile.Read("instrument-refusal.yaml", instrumentRefusalRaw, &data); err != nil {
		test.Fatal(err)
	}
	assembly := &instrumentAssembly{}
	assembly.rod(data.From, data.To, data.BadRadius, spaceStructure)
	// A second, different failure must not replace the bad-radius cause.
	assembly.rod(data.From, data.From, data.ValidRadius, spaceStructure)
	bounds := maths.SegmentBox(data.From, data.To, spaceZero)
	object, err := assembly.finish(bounds)
	if object != nil || !errors.Is(err, errTubeFoot) {
		test.Fatal("assembly exposed a specimen or lost its first cause", object, err)
	}
}

// TestInstrumentAssemblyBoxAtUsesThePoseLocalFloorCorner
//
//	tests: tiltedFrame, instrumentAssembly.boxAt
//	behaviour: a box is placed from its low corner in the tilted pose, with the given slot and cut
//	ft:id=manufacture.instrument_assembly.instrument_assembly_box_at_uses_the_pose_local_floor_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestInstrumentAssemblyBoxAtUsesThePoseLocalFloorCorner(test *testing.T) {
	assembly := &instrumentAssembly{fine: cut{around: 12}}
	pose := tiltedFrame(maths.V(3, 4, 5), 90*maths.Degree)
	corner := maths.V(1, 2, 3)
	assembly.boxAt(2, 4, 6, corner, pose, spaceStructure)
	if len(assembly.object.parts) != 1 {
		test.Fatalf("parts = %d, want 1", len(assembly.object.parts))
	}
	part := assembly.object.parts[0]
	centre := corner.Add(maths.V(1, 0, 3))
	want := maths.NewSubspace(centre, maths.Identity, spaceOne).Within(pose)
	if part.space != want {
		test.Fatalf("space = %#v, want %#v", part.space, want)
	}
	if part.of != spaceStructure || part.fine != assembly.fine {
		test.Fatalf("part material/detail = %v/%v, want %v/%v", part.of, part.fine, spaceStructure, assembly.fine)
	}
}
