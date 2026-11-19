package manufacture

import (
	"github.com/janearc/slayer/maths"
	"math"
	"testing"
)

func TestHatzWingSegmentLengths(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		for i := 0; i <= 10; i++ {
			f := float64(i) / 10
			s, e, w, tip, _ := hatzWingControls(f, 0, side)
			for j, p := range []struct {
				a, b maths.Vec
				want float64
			}{{s, e, 1.35}, {e, w, 1.45}, {w, tip, 2.85}} {
				if got := p.a.Sub(p.b).Len(); math.Abs(got-p.want) > 1e-9 {
					t.Fatalf("side %.0f fold %.1f segment %d length %.9f want %.2f", side, f, j, got, p.want)
				}
			}
		}
	}
}
func TestHatzGroundContactAndInvalidPose(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		_, _, w, _, _ := hatzWingControls(1, 0, side)
		if math.Abs(w.Y-.10) > 1e-9 {
			t.Fatalf("wrist y %g", w.Y)
		}
	}
	for _, bad := range []float64{math.NaN(), math.Inf(1), -.01, 1.01} {
		if _, err := HatzegopteryxStudy(bad, 0, maths.Local()); err == nil {
			t.Fatalf("accepted %g", bad)
		}
	}
}
