package manufacture

import (
	"github.com/janearc/slayer/maths"
	"math"
	"testing"
)

func TestHatzCleanCorePhaseDiagnostics(t *testing.T) {
	for i := 0; i <= 12; i++ {
		x := float64(i) / 4
		m, e := hatzCleanCore(x)
		if e != nil {
			t.Logf("t=%.2f: FAIL %v", x, e)
		} else {
			t.Logf("t=%.2f: built, closed=%t", x, m.Closed())
		}
	}
}
func TestHatzCleanWingJointLengths(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		for i := 0; i <= 10; i++ {
			f := float64(i) / 10
			j := hatzCleanJoints(f, 0, side)
			for k, want := range []float64{1.4, 1.5, 2.3} {
				d := j[k+1].Sub(j[k]).Len()
				if math.Abs(d-want) > 1e-9 {
					t.Fatalf("fold %.2f joint %d length %.9f", f, k, d)
				}
			}
		}
	}
}
func TestHatzCleanWingClosed(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		for i := 0; i <= 10; i++ {
			fold := float64(i) / 10
			m, err := hatzCleanWing(fold, 0, side)
			if err != nil {
				t.Fatalf("fold %g side %g: %v", fold, side, err)
			}
			if !m.Closed() {
				t.Fatalf("fold %g side %g not closed", fold, side)
			}
		}
	}
}
func TestHatzCleanInvalid(t *testing.T) {
	for _, f := range []float64{-1, 2, math.NaN()} {
		if _, e := HatzClean(f, 0, maths.Local()); e == nil {
			t.Fatalf("accepted %g", f)
		}
	}
}
func TestHatzCleanWingAreaDiagnostic(t *testing.T) {
	for _, fold := range []float64{0, .5, 1} {
		m, err := hatzCleanWing(fold, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		p := m.Points()
		area := 0.0
		for i := 0; i < 24; i++ {
			for j := 0; j < 14; j++ {
				a, b, c, d := p[i*15+j], p[(i+1)*15+j], p[(i+1)*15+j+1], p[i*15+j+1]
				area += .5*b.Sub(a).Cross(c.Sub(a)).Len() + .5*c.Sub(a).Cross(d.Sub(a)).Len()
			}
		}
		t.Logf("fold %.1f upper area %.6f m²", fold, area)
	}
}
func TestHatzCleanWingCrossingDiagnostic(t *testing.T) {
	cross := func(p, q, a, b, c maths.Vec) bool {
		const eps = 1e-8
		v := q.Sub(p)
		e1, e2 := b.Sub(a), c.Sub(a)
		h := v.Cross(e2)
		det := e1.Dot(h)
		if math.Abs(det) < eps {
			return false
		}
		inv := 1 / det
		s := p.Sub(a)
		u := inv * s.Dot(h)
		if u <= eps || u >= 1-eps {
			return false
		}
		w := inv * v.Dot(s.Cross(e1))
		if w <= eps || u+w >= 1-eps {
			return false
		}
		d := inv * e2.Dot(s.Cross(e1))
		return d > eps && d < 1-eps
	}
	for _, fold := range []float64{0, .5, 1} {
		m, err := hatzCleanWing(fold, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		p, f := m.Points(), m.Faces()
		hits := 0
		for i := 0; i < 24*14*4; i++ {
			if i%4 >= 2 {
				continue
			}
			a := f[i]
			for j := i + 1; j < 24*14*4; j++ {
				if j%4 >= 2 {
					continue
				}
				b := f[j]
				shared := false
				for _, x := range a {
					for _, y := range b {
						if x == y {
							shared = true
						}
					}
				}
				if shared {
					continue
				}
				hit := false
				for k := 0; k < 3 && !hit; k++ {
					hit = cross(p[a[k]], p[a[(k+1)%3]], p[b[0]], p[b[1]], p[b[2]]) || cross(p[b[k]], p[b[(k+1)%3]], p[a[0]], p[a[1]], p[a[2]])
				}
				if hit {
					hits++
				}
			}
		}
		t.Logf("fold %.1f non-adjacent proper crossings: %d", fold, hits)
	}
}
