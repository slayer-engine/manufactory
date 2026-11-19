package mosasaurus

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"math"
	"testing"
)

func report(t *testing.T, rest, bent *mesh.Mesh) {
	t.Helper()
	a, b := rest.Points(), bent.Points()
	faces := rest.Faces()
	if len(a) != len(b) {
		t.Fatal("changed topology")
	}
	vol := func(p []maths.Vec) float64 {
		v := 0.
		for _, f := range faces {
			v += p[f[0]].Dot(p[f[1]].Cross(p[f[2]])) / 6
		}
		return v
	}
	lo, hi := math.Inf(1), 0.
	for _, f := range faces {
		for i := 0; i < 3; i++ {
			x, y := f[i], f[(i+1)%3]
			q := b[x].Sub(b[y]).Len() / a[x].Sub(a[y]).Len()
			lo = math.Min(lo, q)
			hi = math.Max(hi, q)
		}
	}
	t.Logf("%d points %d faces; volume %.5f / %.5f ratio %.5f; edge ratio %.3f..%.3f", len(a), len(faces), vol(a), vol(b), vol(b)/vol(a), lo, hi)
}
func TestFirstMetrics(t *testing.T) {
	a, e := First(0)
	if e != nil {
		t.Fatal(e)
	}
	b, e := First(.4)
	if e != nil {
		t.Fatal(e)
	}
	report(t, a, b)
}
func TestSecondMetrics(t *testing.T) {
	a, e := Second(0)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Second(.4)
	if e != nil {
		t.Fatal(e)
	}
	report(t, a, b)
}
func requireConnected(t *testing.T, m *mesh.Mesh) {
	t.Helper()
	p := m.Points()
	parent := make([]int, len(p))
	for i := range parent {
		parent[i] = i
	}
	var root func(int) int
	root = func(x int) int {
		if parent[x] != x {
			parent[x] = root(parent[x])
		}
		return parent[x]
	}
	for _, f := range m.Faces() {
		parent[root(f[1])] = root(f[0])
		parent[root(f[2])] = root(f[0])
	}
	roots := map[int]bool{}
	for _, f := range m.Faces() {
		roots[root(f[0])] = true
	}
	if len(roots) != 1 {
		t.Fatalf("skin has %d connected components", len(roots))
	}
}
func TestFirstAndSecondAreConnected(t *testing.T) {
	a, e := First(0)
	if e != nil {
		t.Fatal(e)
	}
	requireConnected(t, a)
	b, e := Second(0)
	if e != nil {
		t.Fatal(e)
	}
	requireConnected(t, b)
}
