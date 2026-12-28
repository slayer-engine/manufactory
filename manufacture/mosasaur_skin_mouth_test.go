// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestMosasaurMouthLiningVariesAndKeepsItsOwnPaint
//
//	tests: paintedMosasaurMaterial
//	behaviour: the mouth lining differs from place to place and individual skin paint leaves it unchanged
//	ft:id=manufacture.mosasaur_skin_mouth.mosasaur_mouth_lining_varies_and_keeps_its_own_paint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurMouthLiningVariesAndKeepsItsOwnPaint(t *testing.T) {
	first := maths.V(4.35, -.03, 0)
	second := maths.V(4.68, -.039, .033)
	base := skinSkullMaterial.Texture
	painted := paintedMosasaurMaterial(skinSkullMaterial, 41).Texture
	if low, high := base.At(first), base.At(second); low == high {
		t.Errorf("two mouth samples have the same paint: %v", low)
	}
	if got, want := painted.At(first), base.At(first); got != want {
		t.Errorf("individual skin paint altered the mouth: %v want %v", got, want)
	}
}

// TestMosasaurEnamelShadesVaryAlongTheUpperRow
//
//	tests: skinEnamel.At
//	behaviour: two points on upper crowns have different enamel tones
//	ft:id=manufacture.mosasaur_skin_mouth.mosasaur_enamel_shades_vary_along_the_upper_row
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurEnamelShadesVaryAlongTheUpperRow(t *testing.T) {
	texture := skinToothMaterial.Texture
	if texture == nil {
		t.Fatal("enamel needs a rest-space texture")
	}
	first, second := maths.V(4.44, -.075, .130), maths.V(4.77, -.067, .102)
	if a, b := texture.At(first), texture.At(second); a == b {
		t.Errorf("two crown samples have the same tone: %v", a)
	}
}
