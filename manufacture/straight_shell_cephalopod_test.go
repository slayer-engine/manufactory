// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// TestStraightShellCephalopodHasPaintedRigidShellAndPosedVoxelCrown
//
//	tests: straight_shell_cephalopod
//	behaviour: straight shell cephalopod has painted rigid shell and posed voxel crown
//	ft:id=manufacture.straight_shell_cephalopod.straight_shell_cephalopod_has_painted_rigid_shell_and_posed_voxel_crown
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestStraightShellCephalopodHasPaintedRigidShellAndPosedVoxelCrown(t *testing.T) {
	first, err := NewStraightShellCephalopod(9, 0, 41)
	if err != nil {
		t.Fatal(err)
	}
	next, err := NewStraightShellCephalopod(9, 1.2, 42)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 4 || first[0].Shape != next[0].Shape || first[0].At(0) != next[0].At(0) {
		t.Fatal("shell did not share its unchanged parametric mesh")
	}
	shell := first[0].Shape.(*mesh.Mesh)
	crown, moved := first[1].Shape.(*mesh.Mesh), next[1].Shape.(*mesh.Mesh)
	if !shell.Closed() || !crown.Closed() || !moved.Closed() || crown.FaceCount() != moved.FaceCount() {
		t.Fatal("shell and posed voxel crown must stay watertight")
	}
	low := first[0].At(0).Out(shell.Bounds().Min).X
	high := first[1].At(0).Out(crown.Bounds().Max).X
	if length := high - low; math.Abs(length-9) > .15 || low > -4.4 || high < 4.4 {
		t.Fatalf("shell and crown are not centred at the authored size: [%g, %g]", low, high)
	}
	if crown.Bounds() == moved.Bounds() {
		t.Fatal("phase did not move the arm crown")
	}
	a, b := first[0].Material.Texture, next[0].Material.Texture
	if a.At(maths.V(0, .055, 0)) == b.At(maths.V(0, .055, 0)) ||
		a.At(maths.V(0, .055, 0)) == a.At(maths.V(.075, .065, 0)) {
		t.Fatal("shell paint lacks seeded variation or shell bands")
	}
}
