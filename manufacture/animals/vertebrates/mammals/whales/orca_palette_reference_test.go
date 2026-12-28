//go:build darwin && arm64

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package whales

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// Captured on Darwin/arm64 with Go 1.27.3 from the unchanged 51aa4df1
// material and texture, before the palette moved into the whale profile.
// Taken again 2026-12-08 at 33fc88797: the mouth closed over its teeth
// (ddf12ab99) and the lips became a black seam (38c3f5fc3), by design.
//
//	tests: Book.Get, Default, Profile.Swim, orcaModel.orcaRest
//	behaviour: the swimming orca's material and sampled texture hash to the recorded value
//	ft:id=manufacture.orca_palette_reference.orca_palette_keeps_historical_material_and_texture
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestOrcaPaletteKeepsHistoricalMaterialAndTexture(t *testing.T) {
	profile, ok := Default().Get("orca")
	if !ok {
		t.Fatal("missing orca")
	}
	parts, err := profile.Swim(0, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	material := parts[0].Material
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00", material.Name)
	for _, v := range []float64{material.Colour.R, material.Colour.G, material.Colour.B, material.Gloss, material.Index, material.Satin} {
		_ = binary.Write(h, binary.LittleEndian, math.Float64bits(v))
	}
	sample := func(p maths.Vec) {
		c := material.Texture.At(p)
		for _, v := range []float64{c.R, c.G, c.B} {
			_ = binary.Write(h, binary.LittleEndian, math.Float64bits(v))
		}
	}
	for x := -15; x <= 15; x++ {
		for y := -4; y <= 4; y++ {
			for z := -4; z <= 4; z++ {
				sample(maths.V(float64(x)*.2, float64(y)*.15, float64(z)*.15))
			}
		}
	}
	points := profile.model.orcaRest().points
	for i := 0; i < len(points); i += max(1, len(points)/512) {
		sample(points[i])
	}
	const want = "b51df6c379aeb2b33254a7b477df8f693ca70c58cf533a64c09b3fb52c0d04b2"
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != want {
		t.Fatalf("material and texture %s, want %s", got, want)
	}
}
