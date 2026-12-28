// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// vehicleMostFaces is the most triangles one vehicle may be made of
// before someone is told: picked, the size a scene still holds easily.
const vehicleMostFaces = 2_000_000

// These ship assemblies contain whole furnished rooms or repeated machinery.
// Keep their seed 5 costs at the measured RC values. New models still have
// the ordinary vehicle limit. The library also has a separate seed 1 check.
var assemblyFaceLimits = map[string]int{
	"architeuthis-cabin":          2_368_796,
	"architeuthis-captains-berth": 2_094_732,
	"architeuthis-chart-room":     4_433_302,
	"architeuthis-dive-room":      5_759_182,
	"architeuthis-hold-stores":    16_068_663,
	libraryRoom:                   libraryFaces,
	"architeuthis-ornithopter":    8_932_112,
	"architeuthis-outer-hull":     12_042_411,
	"architeuthis-owners-cabin":   9_764_150,
	"architeuthis-passage":        4_717_868,
	"architeuthis-porcupine":      37_789_480,
	"architeuthis-preserves":      5_699_795,
	"architeuthis-saloon":         9_190_660,
	"architeuthis-sensor-bay":     10_250_366,
	"architeuthis-sick-bay":       2_207_792,
	"architeuthis-upper-passage":  5_225_666,
	"architeuthis-wireless-room":  2_662_668,
	"architeuthis-workshop":       2_466_596,
}

// notTooHeavy holds a made vehicle to its triangle budget. A mesh put down many
// times in a group, as a stitch is, counts once, as it is held once in memory. A
// cushion's cover counts whole.
func notTooHeavy(t *testing.T, name string, made good) {
	t.Helper()
	limit, ok := assemblyFaceLimits[name]
	if !ok {
		limit = vehicleMostFaces
	}
	faces := made.faces()
	t.Logf("weight %s %d", name, faces)
	if faces > limit {
		t.Errorf("%s is %d triangles, limit %d", name, faces, limit)
	}
}
