// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"testing"
)

// TestAdultTorsoProducesOneClosedNativePart
//
//	tests: AdultTorso, Make, good.Things
//	behaviour: the adult torso is one closed mesh, and no seed or a zero width is refused
//	ft:id=manufacture.adult_torso.adult_torso_produces_one_closed_native_part
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-26
func TestAdultTorsoProducesOneClosedNativePart(t *testing.T) {
	spec := primates.Adult()
	kind, err := AdultTorso(spec)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Make(kind, seed{}); err == nil {
		t.Fatal("missing seed")
	}
	good, err := Make(kind, Sow(67))
	if err != nil {
		t.Fatal(err)
	}
	p, err := good.Things(maths.Local())
	if err != nil || len(p) != 1 || !p[0].Shape.(*mesh.Mesh).Closed() {
		t.Fatal(len(p), err)
	}
	spec.Left.Width = 0
	if _, err = AdultTorso(spec); err == nil {
		t.Fatal("invalid dimensions")
	}
}
