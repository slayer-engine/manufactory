// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"github.com/slayer-engine/scrith/maths"
	"runtime"
	"testing"
)

// TestScavengedClusterSeed11ProducesSceneMeshes
//
//	tests: scavengedRow.madeAt, sow, good.Things
//	behaviour: the seed 11 cluster builds at three details, matching reference digests on macOS arm64
//	ft:id=manufacture.scavenged_seed11_diagnostic.scavenged_cluster_seed11_produces_scene_meshes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestScavengedClusterSeed11ProducesSceneMeshes(t *testing.T) {
	t.Parallel()
	for _, detail := range []string{"hull", "quick", "demo"} {
		t.Run(detail, func(t *testing.T) {
			made, err := (scavengedRow{}).madeAt(sow(11), detail)
			if err != nil {
				t.Fatal(err)
			}
			if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
				// RC captures include the revised finishes and local placement fallback.
				want := map[string]string{
					"hull":  "cf3d986fb9d80aabf8302704199aa1d37bd85cdd8b8d61a2c44ea2d9ff41e8b4",
					"quick": "2934bd0405e403d40ace83fb86d976602c34866ff67704420087e19e2ae0c809",
					"demo":  "9bc69b6e184119894a066899bc67d7ec3632eb11fd1985879df6850c4263b2c0",
				}
				if got := referenceDigest(t, made); got != want[detail] {
					t.Fatalf("got %s, want RC %s", got, want[detail])
				}
			} else if _, err := made.Things(maths.Subspace{}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
