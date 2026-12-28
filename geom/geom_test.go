// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package geom

import (
	"math"
	"testing"
)

// TestVec3Add
//
//	tests: Vec3.Add
//	behaviour: (1, 2, 3) plus (4, 5, 6) gives (5, 7, 9)
//	ft:id=geom.geom.vec3_add
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestVec3Add(t *testing.T) {
	a := Vec3{1, 2, 3}
	b := Vec3{4, 5, 6}
	got := a.Add(b)
	want := Vec3{5, 7, 9}
	if got != want {
		t.Errorf("Add(%v, %v) = %v, want %v", a, b, got, want)
	}
}

// TestVec3Sub
//
//	tests: Vec3.Sub
//	behaviour: (5, 7, 9) minus (1, 2, 3) leaves (4, 5, 6)
//	ft:id=geom.geom.vec3_sub
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestVec3Sub(t *testing.T) {
	a := Vec3{5, 7, 9}
	b := Vec3{1, 2, 3}
	got := a.Sub(b)
	want := Vec3{4, 5, 6}
	if got != want {
		t.Errorf("Sub(%v, %v) = %v, want %v", a, b, got, want)
	}
}

// TestVec3Scale
//
//	tests: Vec3.Scale
//	behaviour: doubling (1, 2, 3) gives (2, 4, 6)
//	ft:id=geom.geom.vec3_scale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestVec3Scale(t *testing.T) {
	v := Vec3{1, 2, 3}
	got := v.Scale(2)
	want := Vec3{2, 4, 6}
	if got != want {
		t.Errorf("Scale(%v, 2) = %v, want %v", v, got, want)
	}
}

// TestVec3Dot
//
//	tests: Vec3.Dot
//	behaviour: (1, 2, 3) dotted with (4, 5, 6) comes to 32
//	ft:id=geom.geom.vec3_dot
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestVec3Dot(t *testing.T) {
	a := Vec3{1, 2, 3}
	b := Vec3{4, 5, 6}
	got := a.Dot(b)
	want := 1.0*4 + 2.0*5 + 3.0*6
	if got != want {
		t.Errorf("Dot(%v, %v) = %v, want %v", a, b, got, want)
	}
}

// TestVec3Cross
//
//	tests: Vec3.Cross
//	behaviour: x crossed with y is z
//	ft:id=geom.geom.vec3_cross
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestVec3Cross(t *testing.T) {
	a := Vec3{1, 0, 0}
	b := Vec3{0, 1, 0}
	got := a.Cross(b)
	want := Vec3{0, 0, 1}
	if got != want {
		t.Errorf("Cross(%v, %v) = %v, want %v", a, b, got, want)
	}
}

// TestVec3Length
//
//	tests: Vec3.length
//	behaviour: a 3 by 4 leg pair in x and y measures 5
//	ft:id=geom.geom.vec3_length
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestVec3Length(t *testing.T) {
	v := Vec3{3, 4, 0}
	got := v.length()
	want := 5.0
	if !(math.Abs(got-want) <= 1e-9) {
		t.Errorf("Length(%v) = %v, want %v", v, got, want)
	}
}

// TestVec3Normalize
//
//	tests: Vec3.Normalize, Vec3.length
//	behaviour: (3, 4, 0) becomes (0.6, 0.8, 0), one unit long
//	ft:id=geom.geom.vec3_normalize
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestVec3Normalize(t *testing.T) {
	v := Vec3{3, 4, 0}
	got := v.Normalize()
	len := got.length()
	if !(math.Abs(len-1.0) <= 1e-9) {
		t.Errorf("Normalize(%v) has length %v, want 1", v, len)
	}
	wantX, wantY := 0.6, 0.8
	if !(math.Abs(got[0]-wantX) <= 1e-9) || !(math.Abs(got[1]-wantY) <= 1e-9) {
		t.Errorf("Normalize(%v) = %v, want ~[0.6 0.8 0]", v, got)
	}
}

// TestBoundsOfTriangles
//
//	tests: BoundsOfTriangles
//	behaviour: two separate triangles are boxed from (0, 0, 0) to (3, 3, 2)
//	ft:id=geom.geom.bounds_of_triangles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestBoundsOfTriangles(t *testing.T) {
	triangles := []Triangle{
		{V: [3]Vec3{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}}},
		{V: [3]Vec3{{2, 2, 2}, {3, 2, 2}, {2, 3, 2}}},
	}
	got := BoundsOfTriangles(triangles)
	if got.Min != (Vec3{0, 0, 0}) || got.Max != (Vec3{3, 3, 2}) {
		t.Errorf("BoundsOfTriangles() = [%v, %v], want [[0 0 0], [3 3 2]]",
			got.Min, got.Max)
	}
}

// TestBoundsSize
//
//	tests: Box.Size
//	behaviour: a box from the origin to (2, 3, 4) has size (2, 3, 4)
//	ft:id=geom.geom.bounds_size
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestBoundsSize(t *testing.T) {
	b := Box{Min: Vec3{0, 0, 0}, Max: Vec3{2, 3, 4}}
	got := b.Size()
	want := Vec3{2, 3, 4}
	if got != want {
		t.Errorf("Box.Size() = %v, want %v", got, want)
	}
}

// TestEmptyBox
//
//	tests: EmptyBox, Box.Fit
//	behaviour: an empty box fitted to one point has that point as both its corners
//	ft:id=geom.geom.empty_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestEmptyBox(t *testing.T) {
	b := EmptyBox()
	p := Vec3{1, 2, 3}
	b = b.Fit(p)
	if b.Min != p || b.Max != p {
		t.Errorf("EmptyBox.Fit() = [%v, %v], want [[1 2 3], [1 2 3]]",
			b.Min, b.Max)
	}
}
