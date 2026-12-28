// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/submarines/architeuthis"
	"github.com/slayer-engine/scrith/maths"
)

// TestEveryBeamOutsideIsOneOfHerLamps
//
//	tests: architeuthis.Beams, VehicleNamed, assess.BeamsBegin
//	behaviour: every beam begins at the glass of a lamp she has, gets away from
//	  its housing and from her, and aims far enough down for the sea to scatter
//	  it; each lamp has a beam; and the two that were drawn before her pods, at
//	  no lamp, are named
//	ft:id=manufacture.architeuthis_beams.every_beam_is_one_of_her_lamps
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestEveryBeamOutsideIsOneOfHerLamps(t *testing.T) {
	t.Parallel()
	rows, err := architeuthis.Beams()
	if err != nil {
		t.Fatal(err)
	}
	var beams []massess.Beam
	for _, row := range rows {
		aim := vehicleVec(row.Aim).Unit()
		beams = append(beams, massess.Beam{Name: row.Name, At: vehicleVec(row.At),
			Aim: aim, Arc: row.Arc})
		// the whole cone is under the level, or the sea refuses the lamp
		if down := math.Acos(-aim.Y) / maths.Degree; down+row.Arc/2 > 90 {
			t.Errorf("%s aims %.1f degrees from straight down, too near the "+
				"level for its cone", row.Name, down)
		}
	}
	kind, err := VehicleNamed("architeuthis-outer-hull")
	if err != nil {
		t.Fatal(err)
	}
	row, err := vehicleProfileOf(kind)
	if err != nil {
		t.Fatal(err)
	}
	lenses, round := massess.Placed{Name: "lenses"}, massess.Placed{Name: "ship"}
	for _, item := range row.parts {
		value, err := row.solidPart(item, nil)
		if err != nil {
			t.Fatal(err)
		}
		if item.spec.Finish == "lamp" {
			lenses.Parts = appendSolid(lenses.Parts, item.spec.Name, value)
			continue
		}
		round.Parts = appendSolid(round.Parts, item.spec.Name, value)
	}
	if len(lenses.Parts) != len(beams) {
		t.Errorf("%d lamps and %d beams", len(lenses.Parts), len(beams))
	}
	found, err := massess.BeamsBegin(beams, lenses, round)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found {
		t.Errorf("%s: %s", one.Code, one.Message)
	}

	found, err = massess.BeamsBegin([]massess.Beam{
		{Name: "search-stbd", At: maths.V(8.8, -4.6, -40.6), Aim: maths.V(.16, -.62, -.8), Arc: 26},
		{Name: "search-port", At: maths.V(-8.8, -4.6, -40.6), Aim: maths.V(-.22, -.62, -.8), Arc: 26},
	}, lenses, round)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 2 || found[0].Code != massess.CodeBeamAdrift {
		t.Errorf("the old beams were not named: %+v", found)
	}
}
