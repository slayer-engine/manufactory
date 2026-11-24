package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles/hatzegopteryx"
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// HatzCage is an authored reconstruction built around a subdivided skin cage
// and numerical endpoint-constrained control chains, not fossil motion data.
func HatzCage(fold, seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	profile, _ := defaultReptileProfiles.book.Get("hatzegopteryx")
	return hatzCage(profile, fold, seconds, at)
}

func hatzCage(profile reptiles.Profile, fold, seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	if fold < 0 || fold > 1 || math.IsNaN(fold) || math.IsInf(fold, 0) || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil, fmt.Errorf("hatz cage: invalid pose")
	}
	hide := &thing.Material{Name: "invented hide", Colour: maths.RGB(.28, .26, .19), Satin: .45}
	cloth := &thing.Material{Name: "inferred membrane", Colour: maths.RGB(.30, .19, .13), Satin: .48}
	dark := &thing.Material{Name: "invented claws and eyes", Colour: maths.RGB(.07, .05, .035), Satin: .3}
	body, e := hatzegopteryx.CageBody(profile, seconds)
	if e != nil {
		return nil, e
	}
	pieces := []thing.Thing{{Shape: body, Material: hide, Motion: thing.Still(at)}}
	bone := func(a, b maths.Vec, r float64, mat *thing.Material) error {
		axis := b.Sub(a)
		u := axis.Cross(maths.V(0, 0, 1))
		if u.Len() < 1e-8 {
			u = axis.Cross(maths.Up)
		}
		u = u.Unit().Scale(r)
		v := axis.Cross(u).Unit().Scale(r)
		piece, err := geometry.LoftPiece([][]maths.Vec{geometry.Ring(a, u, v, func(p maths.Vec) maths.Vec { return p }), geometry.Ring(b, u.Scale(.6), v.Scale(.6), func(p maths.Vec) maths.Vec { return p })}, mat, at)
		if err != nil {
			return err
		}
		pieces = append(pieces, piece)
		return nil
	}
	for _, side := range []float64{-1, 1} {
		wing := hatzegopteryx.CageWingRig(profile, fold, seconds, side)
		for i := 0; i < len(wing)-1; i++ {
			if err := bone(wing[i], wing[i+1], .10-.015*float64(i), hide); err != nil {
				return nil, err
			}
		}
		membrane, err := hatzegopteryx.CageMembrane(wing, side)
		if err != nil {
			return nil, err
		}
		pieces = append(pieces, thing.Thing{Shape: membrane, Material: cloth, Motion: thing.Still(at)})
		leg := hatzegopteryx.CageLegRig(profile, fold, side)
		for i := 0; i < len(leg)-1; i++ {
			if err := bone(leg[i], leg[i+1], .12-.035*float64(i), hide); err != nil {
				return nil, err
			}
		}
		for digit := -1; digit <= 1; digit++ {
			a := leg[len(leg)-1].Add(maths.V(0, 0, .09*float64(digit)))
			b := a.Add(maths.V(.25, 0, .03*float64(digit)))
			if err := bone(a, b, .06, dark); err != nil {
				return nil, err
			}
		}
		if fold > .999 {
			pieces = append(pieces, thing.Thing{Shape: shape.Sphere{Radius: .12}, Material: hide, Motion: thing.Still(maths.NewSubspace(wing[2], maths.Identity, 1).Within(at))})
		}
		eye := hatzegopteryx.CageDeform(maths.V(1.88, 4.0, side*.23), seconds)
		pieces = append(pieces, thing.Thing{Shape: shape.Sphere{Radius: .045}, Material: dark, Motion: thing.Still(maths.NewSubspace(eye, maths.Identity, 1).Within(at))})
	}
	return pieces, nil
}
