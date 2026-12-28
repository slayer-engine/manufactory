// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
)

// rooted is a place on the front of the face for a strand, in the chart.
func rooted(x, y float64) hair.Site {
	at := maths.V(x, y, .09)
	return hair.Site{Point: at, Normal: maths.ZAxis, Chart: at, ChartNormal: maths.ZAxis,
		Weights: [3]float64{.2, .3, .5}}
}

// spreadOf is the least and the greatest share of white over a cheek.
func spreadOf(beard Beard) (least, most float64) {
	least, most = 1, 0
	for i := range 40 {
		for j := range 40 {
			at := maths.V(.030+.0006*float64(i), 1.490+.0008*float64(j), .06)
			white := beard.whiteness(at)
			least, most = min(least, white), max(most, white)
		}
	}
	return least, most
}

// TestWhiteComesInUnevenly
//
//	tests: Beard.drifted
//	behaviour: a patchy beard has places nearly all white and places with
//	  hardly any, and an even one has not
//	ft:id=manufacture.primates.beard.white_comes_in_unevenly
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhiteComesInUnevenly(t *testing.T) {
	least, most := spreadOf(Beard{Seed: 3, Grey: .45, Unkempt: Unkempt{Patchy: 1}})
	if least > .25 || most < .70 {
		t.Errorf("white runs from %.2f to %.2f", least, most)
	}
	least, most = spreadOf(Beard{Seed: 3, Grey: .45})
	if most-least > .30 {
		t.Errorf("an even beard runs from %.2f to %.2f", least, most)
	}
}

// TestTheEdgeOfABeardThins
//
//	tests: Beard.tousled, Beard.stubble
//	behaviour: just inside its edge a thinned beard has fewer and shorter hairs
//	  than in its middle, and past its edge there is stubble
//	ft:id=manufacture.primates.beard.the_edge_of_a_beard_thins
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheEdgeOfABeardThins(t *testing.T) {
	beard := Beard{Seed: 3, Unkempt: Unkempt{Thin: 1}}
	whole := hair.Strand{Coverage: 1, Length: 1, Radius: 1}
	var edge, middle, past float64
	for i := range 30 {
		x := .024 + .0004*float64(i)
		edge += beard.tousled(whole, rooted(x, cheekLine(x)-.002)).Coverage
		middle += beard.tousled(whole, rooted(x, cheekLine(x)-.026)).Length
		past += beard.stubble(rooted(x, cheekLine(x)+.003)).Coverage
	}
	if edge > .5*30 || middle < .95*30 || past == 0 {
		t.Errorf("of 30, %.1f at the edge, %.1f in the middle, %.1f past it",
			edge, middle, past)
	}
}

// TestACombedBeardIsLeftAlone
//
//	tests: Beard.led, Grooming.Validate
//	behaviour: a beard not asked to be unkempt is led nowhere, and grooming out of range is refused
//	anti-test: a beard nobody asked to be unkempt sets out as it did, to the
//	  bit, and a share past one is refused
//	ft:id=manufacture.primates.beard.a_combed_beard_is_left_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACombedBeardIsLeftAlone(t *testing.T) {
	for _, x := range []float64{-.03, -.001, 0, .02} {
		if led := (Beard{Seed: 3}).led(maths.V(x, 1.52, .09)); led != (maths.Vec{}) {
			t.Errorf("at %.3f it is led by %v", x, led)
		}
	}
	for _, wrong := range []Grooming{{Wind: 1.5}, {Beard: 1}, {Thin: -.1}} {
		if wrong.Validate() == nil {
			t.Errorf("%+v was taken", wrong)
		}
	}
}
