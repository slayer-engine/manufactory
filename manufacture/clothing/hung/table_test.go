package hung_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/hung"
)

// tabled is the pearls and the hearts of the wardrobe's chain, on a table.
func tabled(test *testing.T) (pearls, hearts hung.Part) {
	test.Helper()
	row, err := hung.Named("heart-chain")
	if err != nil {
		test.Fatal(err)
	}
	var ends [2]hung.End
	for k, sign := range [2]float64{1, -1} {
		ends[k] = hung.End{At: maths.V(sign*.070, .024, -.085), Way: maths.V(0, -.1, -1).Unit(), Thick: .0022}
	}
	for _, part := range hung.LaidParts(row.Chain, ends) {
		switch part.Name {
		case "pearl":
			pearls = part
		case "heart":
			hearts = part
		}
	}
	return pearls, hearts
}

// into is how far the deepest of some pearls is in another that is not beside
// it on the string, in metres.
func into(pearls hung.Part) float64 {
	const beside = 3
	deepest := 0.0
	for k, one := range pearls.Each {
		for _, other := range pearls.Each[min(k+beside, len(pearls.Each)):] {
			deepest = max(deepest, one.Scale+other.Scale-one.Origin.Sub(other.Origin).Len())
		}
	}
	return deepest
}

// TestAChainOnATableLiesOverItself
//
//	tests: LaidParts
//	behaviour: no pearl or heart is in the table, no pearl in another, and all but a few pearls lie on the table
//	added: 2026-12-24
func TestAChainOnATableLiesOverItself(test *testing.T) {
	const hair, few = .0003, 45
	pearls, hearts := tabled(test)
	up := 0
	for _, one := range pearls.Each {
		if one.Origin.Y < one.Scale-hair {
			test.Errorf("a pearl is %.1f mm in the table", 1000*(one.Scale-one.Origin.Y))
		}
		if one.Origin.Y > 1.3*one.Scale {
			up++
		}
	}
	if up > few || len(pearls.Each) < 100 {
		test.Errorf("%d of %d pearls are off the table", up, len(pearls.Each))
	}
	if deep := into(pearls); deep > hair {
		test.Errorf("a pearl is %.1f mm in another", 1000*deep)
	}
	for k, one := range hearts.Each {
		for _, at := range hearts.Shape.Points {
			if low := one.Origin.Add(one.Orientation.Out(at)).Y; low < -hair {
				test.Errorf("heart %d is %.1f mm in the table", k, -1000*low)
				break
			}
		}
	}
	// only the two beads beside it on the string touch a heart
	const nearHeart = .0082
	for k, one := range hearts.Each {
		near := 0
		for _, pearl := range pearls.Each {
			if one.Origin.Sub(pearl.Origin).Len() < nearHeart {
				near++
			}
		}
		if near > 2 {
			test.Errorf("heart %d has %d pearls against it", k, near)
		}
	}
	if len(hearts.Each) != 8 {
		test.Errorf("there are %d hearts, not 8", len(hearts.Each))
	}
}

// TestAChainPressedFlatGoesThroughItself
//
//	tests: LaidParts
//	behaviour: the same chain with every pearl put down on the table has one in another where it crosses
//	anti-test of: TestAChainOnATableLiesOverItself
//	added: 2026-12-24
func TestAChainPressedFlatGoesThroughItself(test *testing.T) {
	pearls, _ := tabled(test)
	for k := range pearls.Each {
		pearls.Each[k].Origin.Y = pearls.Each[k].Scale
	}
	if deep := into(pearls); deep < .001 {
		test.Errorf("the deepest is only %.1f mm in", 1000*deep)
	}
}
