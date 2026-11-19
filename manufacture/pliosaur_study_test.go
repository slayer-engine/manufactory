package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"math"
	"testing"
)

func TestPliosaurBaseline(t *testing.T) {
	place := maths.NewSubspace(maths.Vec{}, maths.Identity, 1)
	a, e := PliosaurStudy(0, place)
	if e != nil {
		t.Fatal(e)
	}
	b, e := PliosaurStudy(math.Pi/2, place)
	if e != nil {
		t.Fatal(e)
	}
	c, e := PliosaurStudy(2*math.Pi, place)
	if e != nil {
		t.Fatal(e)
	}
	if len(a) != 55 {
		t.Fatalf("got %d pieces", len(a))
	}
	maxmove, loop := 0., 0.
	for j := 0; j < 5; j++ {
		m, ok := a[j].Shape.(*mesh.Mesh)
		if !ok || !m.Closed() {
			t.Fatalf("piece %d not closed mesh", j)
		}
		n := b[j].Shape.(*mesh.Mesh)
		z := c[j].Shape.(*mesh.Mesh)
		pa, pb, pc := m.Points(), n.Points(), z.Points()
		for i := range pa {
			maxmove = math.Max(maxmove, pb[i].Sub(pa[i]).Len())
			loop = math.Max(loop, pc[i].Sub(pa[i]).Len())
		}
	}
	if maxmove < .05 || loop > 1e-8 {
		t.Fatalf("movement %g loop %g", maxmove, loop)
	}
	t.Logf("five separate closed skin components; max stroke displacement %.3f m; loop error %.3g m", maxmove, loop)
}
