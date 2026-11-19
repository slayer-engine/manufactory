package manufacture

import (
	"github.com/janearc/slayer/maths"
	"math"
	"testing"
)

func TestHatzSweepBodyMotionAndClosure(t *testing.T) {
	for i := 0; i <= 12; i++ {
		t0 := float64(i) / 4
		m, err := hatzSweepBody(t0)
		if err != nil {
			t.Fatalf("time %g: %v", t0, err)
		}
		if !m.Closed() {
			t.Fatalf("time %g not closed", t0)
		}
	}
}
func TestHatzSweepJoints(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		for i := 0; i <= 10; i++ {
			f := float64(i) / 10
			j := hatzSweepWingJoints(f, 0, side)
			for k, want := range []float64{1.35, 1.55, 2.35} {
				if got := j[k+1].Sub(j[k]).Len(); math.Abs(got-want) > 1e-9 {
					t.Fatalf("fold %g bone %d length %g", f, k, got)
				}
			}
		}
		j := hatzSweepWingJoints(1, 0, side)
		t.Logf("side %.0f hand sphere bottom y=%g m", side, j[2].Y-.105)
	}
}
func TestHatzSweepWingDiagnostics(t *testing.T) {
	for _, fold := range []float64{0, .5, 1} {
		j := hatzSweepWingJoints(fold, 0, 1)
		m, err := hatzSweepWing(j, fold, 1)
		if err != nil {
			t.Fatal(err)
		}
		if !m.Closed() {
			t.Fatalf("fold %g not closed", fold)
		}
		p, f := m.Points(), m.Faces()
		area := 0.0
		for i := 0; i < 8; i += 2 {
			a, b, c := p[f[i][0]], p[f[i][1]], p[f[i][2]]
			area += .5 * b.Sub(a).Cross(c.Sub(a)).Len()
		}
		t.Logf("fold %.1f upper area %.6f m²", fold, area)
	}
}
func TestHatzSweepInvalid(t *testing.T) {
	for _, f := range []float64{-1, 2, math.NaN()} {
		if _, err := HatzSweep(f, 0, maths.Local()); err == nil {
			t.Fatalf("accepted %g", f)
		}
	}
}
func TestHatzSweepCrossingDiagnostic(t *testing.T) {
	crosses := func(p, q, a, b, c maths.Vec) bool {
		const eps = 1e-8
		d := q.Sub(p)
		e1, e2 := b.Sub(a), c.Sub(a)
		h := d.Cross(e2)
		det := e1.Dot(h)
		if math.Abs(det) < eps {
			return false
		}
		r := 1 / det
		s := p.Sub(a)
		u := r * s.Dot(h)
		if u <= eps || u >= 1-eps {
			return false
		}
		v := r * d.Dot(s.Cross(e1))
		if v <= eps || u+v >= 1-eps {
			return false
		}
		distance := r * e2.Dot(s.Cross(e1))
		return distance > eps && distance < 1-eps
	}
	for _, fold := range []float64{0, .5, 1} {
		j := hatzSweepWingJoints(fold, 0, 1)
		m, err := hatzSweepWing(j, fold, 1)
		if err != nil {
			t.Fatal(err)
		}
		p, f := m.Points(), m.Faces()
		count := 0
		for x := 0; x < 8; x += 2 {
			a := f[x]
			for y := x + 2; y < 8; y += 2 {
				b := f[y]
				share := false
				for _, i := range a {
					for _, k := range b {
						if i == k {
							share = true
						}
					}
				}
				if share {
					continue
				}
				hit := false
				for k := 0; k < 3 && !hit; k++ {
					hit = crosses(p[a[k]], p[a[(k+1)%3]], p[b[0]], p[b[1]], p[b[2]]) || crosses(p[b[k]], p[b[(k+1)%3]], p[a[0]], p[a[1]], p[a[2]])
				}
				if hit {
					count++
				}
			}
		}
		t.Logf("fold %.1f proper nonadjacent upper-face crossings %d", fold, count)
	}
}
