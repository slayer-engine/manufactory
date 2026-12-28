// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"os"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/scene/thing"
)

// TestStillsWearMeasuredCopper makes the wash still and finds its pot and
// its neck in measured copper, scene/thing's, cited: the pot dulled, the
// neck polished and mirroring more. The anti-test: the old copper
// finish, still in the book for windings, is no metal.
//
//	tests: ReadGadgetAssembly, gadgetAssemblyView, mechanismView.madeAt, gadgetFinishes, dressCopper
//	behaviour: a still's pot and neck are cited measured copper, the pot less glossy than the neck
//	ft:id=manufacture.gadget_mechanism_copper.stills_wear_measured_copper
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-02
func TestStillsWearMeasuredCopper(t *testing.T) {
	const file = "testdata/distillery/wash-still.yaml"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	row, err := ReadGadgetAssembly(file, raw, "")
	if err != nil {
		t.Fatal(err)
	}
	view, _, err := gadgetAssemblyView(row)
	if err != nil {
		t.Fatal(err)
	}
	made, err := view.madeAt(sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	worn := map[string]*thing.Material{}
	for index, part := range view.parts {
		worn[part.path] = made.native[index].Material
	}
	pot, neck := worn["still/pot"], worn["still/neck"]
	copper := thing.Copper()
	parts := map[string]*thing.Material{"pot": pot, "neck": neck}
	for name, look := range parts {
		if look == nil || look.Metal == nil || *look.Metal != *copper ||
			!strings.Contains(look.Source, "Johnson") {
			t.Fatalf("the %s wears %+v, not cited measured copper", name, look)
		}
	}
	if !(pot.Gloss < neck.Gloss) {
		t.Errorf("the pot's gloss %v is not under the neck's %v", pot.Gloss,
			neck.Gloss)
	}
	finishes := gadgetFinishes()
	if err := dressCopper(finishes); err != nil {
		t.Fatal(err)
	}
	if finishes[mechanismCopper] != nil &&
		finishes[mechanismCopper].Metal != nil {
		t.Error("the winding copper became a metal")
	}
}
