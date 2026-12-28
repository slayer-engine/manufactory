// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestSpitzerRefusesMalformedAndUnknownCellSurfaces
//
//	tests: KindNamed, Make, good.PartCount
//	behaviour: broken yaml or an unknown cell material stops Spitzer, leaving no parts
//	ft:id=manufacture.spitzer_surfaces.spitzer_refuses_malformed_and_unknown_cell_surfaces
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestSpitzerRefusesMalformedAndUnknownCellSurfaces(t *testing.T) {
	before := spitzerSurfaceRaw
	t.Cleanup(func() { spitzerSurfaceRaw = before })
	row, err := KindNamed("spitzer")
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"material: [", "material: absent\nfinish: polished\n"} {
		spitzerSurfaceRaw = []byte(raw)
		made, err := Make(row, Sow(1))
		if err == nil || made.PartCount() != 0 {
			t.Fatal("invalid solar surface left a partial spacecraft", err)
		}
	}
}
