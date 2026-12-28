// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package hair

import (
	"math"
	"runtime"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// wavySkin is a sheet of skin of cells by cells squares, a tenth of a metre across,
// raised in waves so that no two cuts of its tree are alike.
func wavySkin(cells int) ([]maths.Vec, [][3]int) {
	var points []maths.Vec
	var faces [][3]int
	const wide, high = .1, .012
	for row := range cells + 1 {
		for column := range cells + 1 {
			x, z := wide*float64(column)/float64(cells), wide*float64(row)/float64(cells)
			points = append(points, maths.V(x, high*math.Sin(90*x)*math.Cos(130*z), z))
		}
	}
	for row := range cells {
		for column := range cells {
			low := row*(cells+1) + column
			faces = append(faces, [3]int{low, low + cells + 1, low + 1},
				[3]int{low + 1, low + cells + 1, low + cells + 2})
		}
	}
	return points, faces
}

// bentSkin is the sheet rolled part of the way into a tube, and stretched.
func bentSkin(points []maths.Vec) []maths.Vec {
	const round, longer = .06, 1.1
	bent := make([]maths.Vec, len(points))
	for i, point := range points {
		turn, out := point.X/round, round-point.Y
		bent[i] = maths.V(out*math.Sin(turn), round-out*math.Cos(turn), longer*point.Z)
	}
	return bent
}

// groomOn is a groom that has a skin to move, and no hair.
func groomOn(points []maths.Vec, faces [][3]int) *Groom {
	return &Groom{pointCount: len(points), faces: faces,
		skin: func() (*mesh.Mesh, error) { return mesh.New(points, faces, nil, false) }}
}

// sameNearest fails the test unless two skins give the same nearest place, to the
// bit, for places on a grid through and around them.
func sameNearest(t *testing.T, one, other *mesh.Mesh) {
	t.Helper()
	const across, step = 24, .006
	for i := range across * across * across {
		asked := maths.V(step*float64(i%across)-.0201, step*float64(i/across%across)-.0302,
			step*float64(i/across/across)-.0103)
		place, found := one.SurfaceNear(asked)
		otherPlace, otherFound := other.SurfaceNear(asked)
		if !found || !otherFound || place != otherPlace {
			t.Fatalf("nearest %v is %v (%t) on one and %v (%t) on the other",
				asked, place, found, otherPlace, otherFound)
		}
	}
}

// TestABentSkinHasTheNearestPlacesOfOneMadeThere
//
//	tests: Groom.clearanceSkin, Groom.movedSkin
//	behaviour: a skin moved from the one the hair grew on has the nearest places of
//	a skin made afresh in the pose, on however many processors, and keeps the first
//	one's order of faces, which is what saves the time
//	added: 2026-12-27
func TestABentSkinHasTheNearestPlacesOfOneMadeThere(t *testing.T) {
	points, faces := wavySkin(120)
	first, err := mesh.New(points, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	groom := groomOn(points, faces)
	groom.skin = func() (*mesh.Mesh, error) { return first, nil }
	bent := bentSkin(points)
	afresh, err := mesh.New(bent, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(0))
	for _, processors := range []int{1, 2, 16} {
		runtime.GOMAXPROCS(processors)
		skin, err := groom.clearanceSkin(bent)
		if err != nil {
			t.Fatal(err)
		}
		if !skin.SharesOrder(first) {
			t.Fatal("the posed skin grew a tree of its own")
		}
		sameNearest(t, afresh, skin)
	}
}

// TestASkinWhoseSeamPartsIsStillFitted
//
//	tests: Groom.clearanceSkin
//	behaviour: two corners in one place at rest, and apart in the pose, are no reason
//	to refuse the pose: its skin is made afresh
//	added: 2026-12-27
func TestASkinWhoseSeamPartsIsStillFitted(t *testing.T) {
	points := []maths.Vec{maths.V(0, 0, 0), maths.V(0, 0, .1), maths.V(.1, 0, 0),
		maths.V(.1, 0, 0), maths.V(0, 0, .1), maths.V(.1, 0, .1)}
	faces := [][3]int{{0, 1, 2}, {3, 4, 5}}
	groom := groomOn(points, faces)
	parted := append([]maths.Vec(nil), points...)
	for i := 3; i < len(parted); i++ {
		parted[i].X += .02
	}
	if _, err := groom.movedSkin(parted); err == nil {
		t.Fatal("the seam did not part, so this shows nothing")
	}
	afresh, err := mesh.New(parted, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	skin, err := groom.clearanceSkin(parted)
	if err != nil {
		t.Fatal(err)
	}
	sameNearest(t, afresh, skin)
}

// TestTheClearanceSkinRefusesAFaceWithNoSuchCorner
//
//	tests: Groom.clearanceSkin
//	behaviour: a skin that is no mesh is refused before any tree is grown
//	anti-test of: TestABentSkinHasTheNearestPlacesOfOneMadeThere
//	added: 2026-12-24
func TestTheClearanceSkinRefusesAFaceWithNoSuchCorner(t *testing.T) {
	points, _ := wavySkin(1)
	if _, err := groomOn(points, [][3]int{{0, 1, len(points)}}).clearanceSkin(points); err == nil {
		t.Fatal("it took a face with a corner that is not there")
	}
}
