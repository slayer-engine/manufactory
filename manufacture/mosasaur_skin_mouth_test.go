package manufacture

import (
	"testing"

	"github.com/janearc/slayer/kernel/maths"
)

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
