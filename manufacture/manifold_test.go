// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// threeIntoOne is a manifold of three ports into one mouth, the shape the
// tests cut.
func threeIntoOne() mechanismSolid {
	return mechanismSolid{Kind: solidManifold, Finish: "hot", Radius: .013,
		TrunkM: .023, MouthM: .016, Gather: true, Leave: [3]float64{1, 0, 0},
		Ports: [][3]float64{{0, 0, -.1}, {0, 0, 0}, {0, 0, .1}},
		Path:  [][3]float64{{.06, -.02, 0}, {.06, -.07, 0}}}
}

// skinShape counts the edges a skin does not share between exactly one
// face each way, and the pieces it falls into.
func skinShape(skin surface) (torn, pieces int) {
	edges := map[[2]maths.Vec]int{}
	of := map[maths.Vec]maths.Vec{}
	var root func(maths.Vec) maths.Vec
	root = func(p maths.Vec) maths.Vec {
		next, known := of[p]
		if !known || next == p {
			of[p] = p
			return p
		}
		of[p] = root(next)
		return of[p]
	}
	for _, f := range skin {
		for k := range f {
			edges[[2]maths.Vec{f[k], f[(k+1)%3]}]++
			of[root(f[k])] = root(f[(k+1)%3])
		}
	}
	for edge, n := range edges {
		if n != 1 || edges[[2]maths.Vec{edge[1], edge[0]}] != 1 {
			torn++
		}
	}
	roots := map[maths.Vec]bool{}
	for p := range of {
		roots[root(p)] = true
	}
	return torn, len(roots)
}

// reaches is whether a skin has a corner within a distance of a place.
func reaches(skin surface, place maths.Vec, within float64) bool {
	for _, f := range skin {
		for _, p := range f {
			if p.Sub(place).Len() <= within {
				return true
			}
		}
	}
	return false
}

// TestManifoldIsOneSkin cuts a gathered manifold, and the same ports into
// the side of a plenum with a second bank mirrored, and finds each one
// closed piece, faced out, inside its bounds, reaching every port and the
// mouth, which is open in its middle.
//
//	tests: mechanismSolid.skin, mechanismSolid.validate, manifoldShape.bounds
//	behaviour: manifold is one skin from its ports to its mouth
//	ft:id=manufacture.manifold.manifold_is_one_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestManifoldIsOneSkin(t *testing.T) {
	plenum := mechanismSolid{Kind: solidManifold, Finish: "fin",
		Radius: .014, TrunkM: .03, MouthM: .025, Mirror: true,
		Leave: [3]float64{-.7, .7, 0},
		Ports: [][3]float64{{.08, 0, -.1}, {.08, 0, .1}, {-.08, 0, -.05},
			{-.08, 0, .12}},
		Path: [][3]float64{{0, .08, .14}, {0, .08, -.14}, {0, .08, -.2}}}
	for name, solid := range map[string]mechanismSolid{
		"gathered": threeIntoOne(), "plenum": plenum} {
		t.Run(name, func(t *testing.T) {
			if err := solid.validate(); err != nil {
				t.Fatal(err)
			}
			skin := solid.skin(cut{around: drawnSides})
			if torn, pieces := skinShape(skin); torn != 0 || pieces != 1 {
				t.Fatalf("%d torn edges, %d pieces", torn, pieces)
			}
			if geometry.Volume(skin) <= 0 {
				t.Fatal("the skin does not face out")
			}
			box := solid.manifold().bounds()
			for _, f := range skin {
				for _, p := range f {
					if !insideMechanismBound(box, p) {
						t.Fatalf("%v is outside %v", p, box)
					}
				}
			}
			for _, port := range solid.Ports {
				if !reaches(skin, mechanismVec(port), 1.6*solid.Radius) {
					t.Errorf("no skin at port %v", port)
				}
			}
			mouth := mechanismVec(solid.Path[len(solid.Path)-1])
			if !reaches(skin, mouth, 1.4*solid.MouthM) {
				t.Error("no skin at the mouth")
			}
			if reaches(skin, mouth, .6*solid.MouthM) {
				t.Error("the mouth is stopped up")
			}
			if _, err := skin.shaded(solid.shading(skin)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// anti-test of TestManifoldIsOneSkin
//
//	tests: mechanismSolid.skin
//	behaviour: skin checks reject a tear, two pieces and an unreached port
//	ft:id=manufacture.manifold.skin_checks_reject_a_broken_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestManifoldSkinChecksRejectABrokenSkin(t *testing.T) {
	solid := threeIntoOne()
	skin := solid.skin(cut{around: drawnSides})
	if torn, _ := skinShape(skin[1:]); torn == 0 {
		t.Error("a skin with a face gone was not called torn")
	}
	apart := append(surface{}, skin...)
	for _, f := range skin {
		for k := range f {
			f[k] = f[k].Add(maths.V(1, 0, 0))
		}
		apart = append(apart, f)
	}
	if _, pieces := skinShape(apart); pieces != 2 {
		t.Errorf("two manifolds apart counted as %d pieces", pieces)
	}
	if reaches(skin, maths.V(0, 0, .3), 1.6*solid.Radius) {
		t.Error("a place with no port was called reached")
	}
}

// TestManifoldRefusesWhatItCannotBe refuses one port, no way out, no
// trunk, no mouth, and a manifold's fields on another solid.
//
//	tests: mechanismSolid.validate
//	behaviour: a manifold with one port, no leave, a one-point trunk, no mouth, a length or kind tube is refused
//	ft:id=manufacture.gadget_mechanism_manifold.manifold_refuses
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestManifoldRefusesWhatItCannotBe(t *testing.T) {
	for name, spoil := range map[string]func(*mechanismSolid){
		"one port":  func(s *mechanismSolid) { s.Ports = s.Ports[:1] },
		"no leave":  func(s *mechanismSolid) { s.Leave = [3]float64{} },
		"no trunk":  func(s *mechanismSolid) { s.Path = s.Path[:1] },
		"no mouth":  func(s *mechanismSolid) { s.MouthM = 0 },
		"a length":  func(s *mechanismSolid) { s.Length = 1 },
		"on a tube": func(s *mechanismSolid) { s.Kind = "tube" },
	} {
		solid := threeIntoOne()
		spoil(&solid)
		if solid.validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// anti-test of TestManifoldRefusesWhatItCannotBe
//
//	tests: mechanismSolid.validate
//	behaviour: a whole manifold is not refused
//	ft:id=manufacture.gadget_mechanism_manifold.whole_manifold_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestWholeManifoldIsAccepted(t *testing.T) {
	if err := threeIntoOne().validate(); err != nil {
		t.Fatal(err)
	}
}
