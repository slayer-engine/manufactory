// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package facesculpt

import (
	"io"
	"testing"
)

// TestSculptRefusesAnUnknownPortrait checks a name that is not one of the
// three portraits is an error and builds nothing.
//
//	tests: Sculpt
//	behaviour: sculpting a narwhal, a portrait it has none of, gives an error and no parts
//	ft:id=bioforms.facesculpt.sculpt.sculpt_refuses_an_unknown_portrait
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestSculptRefusesAnUnknownPortrait(t *testing.T) {
	_, parts, err := Sculpt("narwhal", io.Discard)
	if err == nil {
		t.Fatal("an unknown portrait was sculpted")
	}
	if len(parts) != 0 {
		t.Errorf("an unknown portrait built %d parts", len(parts))
	}
}

// TestSculptWalrusHasPartsAndACamera checks the walrus comes with parts and
// a camera that stands in front of it and looks at it.
//
//	tests: Sculpt
//	behaviour: sculpting the walrus gives parts and a camera with a width and an eye away from its aim
//	ft:id=bioforms.facesculpt.sculpt.sculpt_walrus_has_parts_and_a_camera
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestSculptWalrusHasPartsAndACamera(t *testing.T) {
	camera, parts, err := Sculpt("walrus", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) == 0 {
		t.Fatal("the walrus has no parts")
	}
	if camera.Wide <= 0 || camera.Eye == camera.Aim {
		t.Errorf("the walrus camera is %+v", camera)
	}
}
