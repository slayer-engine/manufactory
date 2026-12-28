// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// TestADogCanVisitTheReactor
//
//	tests: VehicleNamed, assess.NewWaysNet, assess.WaysNet.Said
//	behaviour: no small dog can fall in the well or put a foot between the deck
//	  and the hull; without the grille on the curb, or the boards along the
//	  hull, it is said
//	ft:id=manufacture.architeuthis_reactor.a_dog_can_visit
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogCanVisitTheReactor(t *testing.T) {
	t.Parallel()
	row, err := VehicleNamed("architeuthis-reactor")
	if err != nil {
		t.Fatal(err)
	}
	// The hull's own plate is wider forward.
	floors := []massess.WaysFloor{
		{Name: "deck", Area: maths.Box{
			Min: maths.V(-4.55, -.2, -4.18), Max: maths.V(4.55, .2, 4.1)}},
		{Name: "fore", Area: maths.Box{
			Min: maths.V(-4.85, -.2, -4.18), Max: maths.V(4.85, .2, -2)}},
	}
	cases := pawScenarios(floors, "grille/", "deck/margin")
	if err := EachWaysPart(row, maths.Local(), func(ref sassess.PartRef) {
		layScenarios(cases, ref)
	}); err != nil {
		t.Fatal(err)
	}
	for _, one := range cases {
		var findings []sassess.Finding
		for _, net := range one.nets {
			findings = append(findings, net.Said()...)
		}
		if one.without == "" {
			for _, finding := range findings {
				t.Errorf("%s: %s", finding.Code, finding.Message)
			}
		} else if len(findings) == 0 {
			t.Errorf("without %s nothing was said", one.without)
		}
	}
}
