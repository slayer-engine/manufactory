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
func TestThirdMetricsAndAttachment(t *testing.T) {
	a, e := Third(0, 0)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Third(1.2, .4)
	if e != nil {
		t.Fatal(e)
	}
	report(t, a, b)
	pa, pb := a.Points(), b.Points()
	i := len(pa) / 2
	if !ThirdLandmark(pa[i], 1.2, .4).Near(pb[i], 1e-10) {
		t.Fatal("head or skin landmark detached")
	}
}
func TestThirdComponentReport(t *testing.T) {
	m, e := Third(0, 0)
	if e != nil {
		t.Fatal(e)
	}
	p := m.Points()
	parent := make([]int, len(p))
	for i := range parent {
		parent[i] = i
	}
	var root func(int) int
	root = func(i int) int {
		if parent[i] != i {
			parent[i] = root(parent[i])
		}
		return parent[i]
	}
	for _, f := range m.Faces() {
		parent[root(f[1])] = root(f[0])
		parent[root(f[2])] = root(f[0])
	}
	type bounds struct {
		min, max maths.Vec
		n        int
	}
	out := map[int]bounds{}
	for i, v := range p {
		k := root(i)
		b := out[k]
		if b.n == 0 {
			b.min, b.max = v, v
		} else {
			b.min = maths.V(math.Min(b.min.X, v.X), math.Min(b.min.Y, v.Y), math.Min(b.min.Z, v.Z))
			b.max = maths.V(math.Max(b.max.X, v.X), math.Max(b.max.Y, v.Y), math.Max(b.max.Z, v.Z))
		}
		b.n++
		out[k] = b
	}
	for _, b := range out {
		t.Logf("points %d min %v max %v", b.n, b.min, b.max)
	}
}
func TestFourthMetricsAndAttachment(t *testing.T) {
	a, e := Fourth(0, 0)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Fourth(1.2, .4)
	if e != nil {
		t.Fatal(e)
	}
	report(t, a, b)
	pa, pb := a.Points(), b.Points()
	i := len(pa) / 2
	if !FourthLandmark(pa[i], 1.2, .4).Near(pb[i], 1e-10) {
		t.Fatal("landmark detached")
	}
}
func TestFifthMetricsAndAttachment(t *testing.T) {
	a, e := Fifth(0, 0)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Fifth(1.2, .4)
	if e != nil {
		t.Fatal(e)
	}
	report(t, a, b)
	pa, pb := a.Points(), b.Points()
	i := len(pa) / 2
	if !FifthLandmark(pa[i], 1.2, .4).Near(pb[i], 1e-10) {
		t.Fatal("landmark detached")
	}
	for _, s := range []float64{-1, 1} {
		p := FifthFaceSurface(3.2, .16, s)
		if math.Abs(fifthField(p)) > .01 {
			t.Fatalf("eye root not on skin: %v", p)
		}
	}
}
func TestFifthBoundingAndTailPlane(t *testing.T) {
	m, e := Fifth(0, 0)
	if e != nil {
		t.Fatal(e)
	}
	b := m.Bounds()
	t.Logf("rest bounds: %+v, x length %.3f m", b, b.Max.X-b.Min.X)
	low, high, zmin, zmax := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, p := range m.Points() {
		if p.X < -5.7 {
			low = math.Min(low, p.Y)
			high = math.Max(high, p.Y)
			zmin = math.Min(zmin, p.Z)
			zmax = math.Max(zmax, p.Z)
		}
	}
	if high-low < 2 || zmax-zmin > .7 {
		t.Fatalf("caudal fin not predominantly vertical: y span %.3f z span %.3f", high-low, zmax-zmin)
	}
	t.Logf("distal tail y span %.3f m, z span %.3f m", high-low, zmax-zmin)
}
