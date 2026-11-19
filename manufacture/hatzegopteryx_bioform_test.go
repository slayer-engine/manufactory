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
func TestHatzWingMembraneClosedOverFold(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		for i := 0; i <= 10; i++ {
			f := float64(i) / 10
			s, e, w, tip, inner := hatzWingControls(f, 0, side)
			m, err := hatzWingSurface(s, e, w, tip, inner, f, side)
			if err != nil {
				t.Fatalf("side %g fold %g: %v", side, f, err)
			}
			if !m.Closed() {
				t.Fatalf("side %g fold %g not closed", side, f)
			}
		}
	}
}
func TestHatzMembraneAreaDiagnostic(t *testing.T) {
	for _, fold := range []float64{0, .5, 1} {
		s, e, w, tip, inner := hatzWingControls(fold, 0, 1)
		m, err := hatzWingSurface(s, e, w, tip, inner, fold, 1)
		if err != nil {
			t.Fatal(err)
		}
		p := m.Points()
		area := 0.0
		for i := 0; i < hatzSpan; i++ {
			for j := 0; j < hatzChord; j++ {
				a := p[i*(hatzChord+1)+j]
				b := p[(i+1)*(hatzChord+1)+j]
				c := p[(i+1)*(hatzChord+1)+j+1]
				d := p[i*(hatzChord+1)+j+1]
				area += .5*b.Sub(a).Cross(c.Sub(a)).Len() + .5*c.Sub(a).Cross(d.Sub(a)).Len()
			}
		}
		t.Logf("fold %.1f single-side tessellated area %.6f m²", fold, area)
	}
}
