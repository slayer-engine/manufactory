// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// nosed is a round body a metre and a half long whose skin starts at along
// -1, open in the middle as at a mouth, and goes out ring by ring: each ring
// is how far along and how far out.
func nosed(rings ...[2]float64) assess.LookPart {
	const sides = 48
	at := func(ring [2]float64, side int) maths.Vec {
		sine, cosine := math.Sincos(2 * math.Pi * float64(side) / sides)
		return maths.V(ring[1]*cosine, ring[1]*sine, ring[0])
	}
	part := assess.LookPart{Glossy: true}
	line := assess.SkinLine{Name: "waist"}
	for k, ring := range rings {
		line.Points = append(line.Points, maths.V(ring[1], 0, ring[0]))
		if k == 0 {
			continue
		}
		for i := range sides {
			a, b := at(rings[k-1], i), at(rings[k-1], i+1)
			c, d := at(ring, i+1), at(ring, i)
			part.Faces = append(part.Faces, [3]maths.Vec{a, b, c},
				[3]maths.Vec{a, c, d})
		}
	}
	// the first ring is the mouth's own edge, and no point of the rail
	line.Points = line.Points[1:]
	middle := assess.SkinLine{Name: "top"}
	for _, p := range line.Points {
		middle.Points = append(middle.Points, maths.V(0, p.X, p.Z))
	}
	part.Lines = []assess.SkinLine{middle, line}
	return part
}

// TestAFlatNoseIsNamed
//
//	tests: NoseCriterion
//	behaviour: a flat plate of a nose is reported with its flat share and points for the waist rail
//	ft:id=assess.nose.a_flat_nose_is_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFlatNoseIsNamed(test *testing.T) {
	part := nosed([2]float64{-1, .3}, [2]float64{-1, .6},
		[2]float64{-.75, .8}, [2]float64{.5, .8})
	found := only(test, assess.CodeNoseFlat, lookedAt(test,
		assess.NoseCriterion, sassess.PartRef{Path: "body/shell#0",
			Value: part}))
	const want, near = .27 * math.Pi / 2.56, .005 // the plate over the square
	if got := found.Measurement.Measured; math.Abs(got-want) > near {
		test.Errorf("%.3f of the front is flat, want %.3f", got, want)
	}
	for _, words := range []string{"rail waist", "[-0.980, 0.644, 0.000]",
		"[-0.950, 0.676, 0.000]"} {
		if !strings.Contains(found.Hint, words) {
			test.Errorf("does not say %q: %s", words, found.Hint)
		}
	}
}

// TestABoardIsNamedAndABluntNoseIsNot
//
//	tests: NoseCriterion
//	behaviour: a wide nose passes with its edge turned over and is reported when the edge is square
//	anti-test of: TestAFlatNoseIsNamed
//	ft:id=assess.nose.a_board_is_named_and_a_blunt_nose_is_not
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABoardIsNamedAndABluntNoseIsNot(test *testing.T) {
	blunt := nosed([2]float64{-1, .3}, [2]float64{-1, .735},
		[2]float64{-.99, .768}, [2]float64{-.968, .791},
		[2]float64{-.935, .8}, [2]float64{.5, .8})
	if found := lookedAt(test, assess.NoseCriterion, sassess.PartRef{
		Path: "body/shell#0", Value: blunt}); len(found) > 0 {
		test.Errorf("a blunt nose: %+v", found)
	}
	board := nosed([2]float64{-1, .3}, [2]float64{-1, .79},
		[2]float64{-.99, .8}, [2]float64{.5, .8})
	only(test, assess.CodeNoseFlat, lookedAt(test, assess.NoseCriterion,
		sassess.PartRef{Path: "body/shell#0", Value: board}))
}

// TestARoundedOrUnpaintedNoseIsLeft
//
//	tests: NoseCriterion
//	behaviour: a well rounded nose and an unpainted flat one raise no nose finding
//	anti-test of: TestAFlatNoseIsNamed
//	ft:id=assess.nose.a_rounded_or_unpainted_nose_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARoundedOrUnpaintedNoseIsLeft(test *testing.T) {
	round := nosed([2]float64{-1, .3}, [2]float64{-1, .33},
		[2]float64{-.98, .39}, [2]float64{-.95, .45}, [2]float64{-.88, .57},
		[2]float64{-.7, .75}, [2]float64{.5, .8})
	if found := lookedAt(test, assess.NoseCriterion, sassess.PartRef{
		Path: "body/shell#0", Value: round}); len(found) > 0 {
		test.Errorf("a round nose: %+v", found)
	}
	bare := nosed([2]float64{-1, .3}, [2]float64{-1, .6},
		[2]float64{-.75, .8}, [2]float64{.5, .8})
	bare.Glossy = false
	if found := lookedAt(test, assess.NoseCriterion, sassess.PartRef{
		Path: "body/shell#0", Value: bare}); len(found) > 0 {
		test.Errorf("not painted: %+v", found)
	}
}
