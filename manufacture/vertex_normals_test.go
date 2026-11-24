package manufacture

import (
	"testing"

	"github.com/janearc/slayer/maths"
)

// The two callers share area weighting but have different treatment of
// unused vertices and normalization. Both distinctions affect their skins.
func TestAnimalSurfaceNormalsKeepAreaAndUnusedVertexContracts(t *testing.T) {
	points := []maths.Vec{maths.V(0, 0, 0), maths.V(2, 0, 0), maths.V(0, 2, 0), maths.V(0, 0, 1), maths.V(4, 4, 4)}
	faces := [][3]int{{0, 1, 2}, {0, 3, 1}}
	seal := sealSmoothNormals(points, faces)
	orca := orcaVertexNormals(points, faces)
	want := maths.V(0, 2, 4)
	if seal[0] != want {
		t.Fatalf("seal weighted sum = %v, want %v", seal[0], want)
	}
	if orca[0] != want.Unit() {
		t.Fatalf("orca normal = %v, want %v", orca[0], want.Unit())
	}
	if seal[4] != maths.Up || orca[4] != (maths.Vec{}) {
		t.Fatalf("unused vertex: seal %v orca %v", seal[4], orca[4])
	}
}
