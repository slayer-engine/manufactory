// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	massess "github.com/slayer-engine/manufactory/assess"
	"gopkg.in/yaml.v3"
)

// endeavourName is the yacht of 1934, by its name in the registry.
const endeavourName = "endeavour-1934"

// endeavourFile is the text of her recipe.
func endeavourFile(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("machines", "vehicles",
		"watercraft", "yachts", endeavourName, endeavourName+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// TestTheSchemaKnowsAYachtAndHerSails
//
//	tests: jsonschema.Schema.Validate, assess.SpinnakerExample, assess.SailExample
//	behaviour: the schema takes the yacht and both sail guides' examples, and
//	refuses a spinnaker with no area, one with a draft, and a deck on a mount
//	ft:id=manufacture.vehicle_endeavour.the_schema_knows_a_yacht
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheSchemaKnowsAYachtAndHerSails(t *testing.T) {
	schema, err := jsonschema.NewCompiler().Compile(
		filepath.Join("vehicles", "vehicle.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	yacht, kite := endeavourFile(t), massess.SpinnakerExample
	bare := strings.Replace(kite, ", area: 42", "", 1)
	drafted := strings.Replace(kite, "lee: ahead",
		"lee: ahead\n      draft: [0.1,0.1,0.1]", 1)
	hung := strings.Replace(yacht, "    shape: laid-deck",
		"    shape: laid-deck\n    mount: boom", 1)
	for text, right := range map[string]bool{yacht: true, kite: true,
		massess.SailExample: true, bare: false, drafted: false, hung: false} {
		var doc any
		if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(doc); (err == nil) != right {
			t.Errorf("want it taken %v: %v", right, err)
		}
	}
}

// TestEndeavourSetsHerSailsClear
//
//	tests: PosedKind, AssessVehicle
//	behaviour: close hauled and under her spinnaker nothing goes through a
//	sail and nothing floats, and every pose with either variant is built
//	inside its bounds
//	ft:id=manufacture.vehicle_endeavour.she_sets_her_sails_clear
//	ft:role=correctness
//	ft:inputs=seeded-rng:1
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEndeavourSetsHerSailsClear(t *testing.T) {
	t.Parallel()
	for _, pose := range []string{"sailing", "spinnaker", "upright"} {
		for _, variant := range []string{"full-sail", "bare-poles"} {
			builtInside(t, endeavourName, pose, variant)
		}
	}
	for _, pose := range []string{"sailing", "spinnaker"} {
		row, err := PosedKind(endeavourName, pose, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, one := range found(t, row, massess.CodeSailThrough,
			massess.CodeSailFull, massess.CodePartFloating) {
			t.Errorf("%s: %s", pose, one.Message)
		}
	}
}

// TestHerOldJibGoesThroughHerShrouds
//
//	tests: assess.SailCriterion, ReadVehicleProfile
//	behaviour: with the jib's clew where it was first drawn, too near the
//	mast, a shroud goes through it and is named
//	anti-test of: TestEndeavourSetsHerSailsClear
//	ft:id=manufacture.vehicle_endeavour.her_old_jib_goes_through_her_shrouds
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestHerOldJibGoesThroughHerShrouds(t *testing.T) {
	t.Parallel()
	text := strings.NewReplacer(
		"clew: [-2.95,2.75,-3.7]", "clew: [-2.05,2.75,-1.6]",
		"peak: [-3.45,8.9,-1.9]", "peak: [-2.15,8.9,0.3]",
	).Replace(endeavourFile(t))
	row, err := ReadVehicleProfile("endeavour.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	said := ""
	for _, one := range found(t, row, massess.CodeSailThrough) {
		said += one.Message + "\n"
	}
	if !strings.Contains(said, "shroud") ||
		!strings.Contains(said, "goes through sail/quadrilateral") {
		t.Errorf("a shroud through a jib is not told:\n%s", said)
	}
}
