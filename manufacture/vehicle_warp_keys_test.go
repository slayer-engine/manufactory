package manufacture

import (
	"os"
	"strings"
	"testing"
)

// warpKeysRecipe is a vehicle of a body and one part.
const warpKeysRecipe = `version: 1
name: keys
paint: [0.3,0.05,0.04]
trim: [0.02,0.02,0.02]
mounts:
  lamp: {at: [0.5,0.6,0]}
parts:
  - {name: tub, shape: body, sections: [[-1,0.4,0,0.6],[1,0.4,0,0.6]]PLUS}
  - PART
`

// readWarpKeys reads the recipe with more on its body, and a part.
func readWarpKeys(plus, part string) error {
	raw := strings.NewReplacer("PLUS", plus, "PART", part).Replace(warpKeysRecipe)
	_, err := ReadVehicleProfile("keys.yaml", []byte(raw))
	return err
}

// TestAKeyAShapeDoesNotReadIsRefused
//
//	tests: ReadVehicleProfile
//	behaviour: a key a shape does not read is refused, with what to do
//	ft:id=manufacture.vehicle_warp_keys.a_key_a_shape_does_not_read_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAKeyAShapeDoesNotReadIsRefused(t *testing.T) {
	good := `{name: a, shape: warp-tube, mount: lamp, start: [0,0,0], end: [0,0,0.1], start-radius: 0.05}`
	for _, one := range []struct{ plus, part, says string }{
		{`, subtract: [{start: [0,0,0], end: [0,1,0], start-radius: 0.1}]`, good, "cut a body with openings"},
		{"", `{name: a, shape: warp-sweep, start-radius: 0.05, knots: [{at: [0,0,0], tangent: [0.1,0,0]}, {at: [0.1,0,0], tangent: [0.1,0,0]}]}`, "a sweep takes radius"},
		{"", `{name: a, shape: warp-tube, start: [0,0,0], end: [0,0,0.1], start-radius: 0.05, knots: [{at: [0,0,0], tangent: [0.1,0,0]}]}`, "knots does nothing on shape warp-tube"},
		{"", `{name: a, shape: warp-tube, mount: lamp, mirror: true, start: [0,0,0], end: [0,0,0.1], start-radius: 0.05}`, "take out mount"},
	} {
		err := readWarpKeys(one.plus, one.part)
		if err == nil || !strings.Contains(err.Error(), one.says) {
			t.Errorf("part %s%s: got %v, want it to say %q", one.part, one.plus, err, one.says)
		}
	}
}

// TestAKeyAShapeReadsIsTaken
//
//	tests: ReadVehicleProfile
//	behaviour: a hollow sweep, a cut tube and a mirrored profile are read
//	ft:id=manufacture.vehicle_warp_keys.a_key_a_shape_reads_is_taken
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAKeyAShapeReadsIsTaken(t *testing.T) {
	for _, part := range []string{
		`{name: a, shape: warp-sweep, radius: 0.05, inner-start-radius: 0.04, open-ends: true, knots: [{at: [0,0,0], tangent: [0.1,0,0]}, {at: [0.1,0,0], tangent: [0.1,0,0]}]}`,
		`{name: a, shape: warp-tube, start: [0,0,0], end: [0,0,0.1], start-radius: 0.05, subtract: [{start: [0,-0.1,0.05], end: [0,0.1,0.05], start-radius: 0.01}]}`,
		`{name: a, shape: warp-profile, at: [0.5,0.6,0], mirror: true, start-profile: [0.05,0.02,0.01], knots: [{at: [0,0,0], tangent: [0.2,0,0]}, {at: [0.2,0,0], tangent: [0.2,0,0]}]}`,
	} {
		if err := readWarpKeys("", part); err != nil {
			t.Errorf("part %s: %v", part, err)
		}
	}
}

// TestTheWarpPromptsExampleReads
//
//	tests: ReadVehicleProfile
//	behaviour: the example in the warp prompt is the example file, and is read
//	ft:id=manufacture.vehicle_warp_keys.the_warp_prompts_example_reads
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheWarpPromptsExampleReads(t *testing.T) {
	raw, err := os.ReadFile("../doc/examples/warp-fittings.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ReadVehicleProfile("warp-fittings.yaml", raw); err != nil {
		t.Fatal(err)
	}
	prompt, err := os.ReadFile("../assess/fittings_guide.md")
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := strings.Cut(string(prompt), "```yaml\n")
	shown, _, _ := strings.Cut(after, "```")
	if shown == "" || !strings.HasSuffix(string(raw), shown) {
		t.Error("the prompt does not show the end of the example file")
	}
}
