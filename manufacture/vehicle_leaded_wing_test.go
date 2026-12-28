// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// exampleMade builds a guide's example, with each old line changed for a new
// one, and gives back what stopped it.
func exampleMade(t *testing.T, text string, change ...string) error {
	t.Helper()
	changed := strings.NewReplacer(change...).Replace(text)
	if len(change) > 0 && changed == text {
		t.Fatalf("the example has no %q", change[0])
	}
	spec, err := readVehicleSpec("example.yaml", []byte(changed))
	if err != nil {
		return err
	}
	row, err := spec.compile()
	if err != nil {
		return err
	}
	_, err = row.madeAt(Sow(1), "quick")
	return err
}

// TestWhatTheWingGuidesShowIsBuilt
//
//	tests: assess.LeadedWingExample, assess.CarapaceExample, vehicleSpec.compile
//	behaviour: every line a guide gives an author to copy is made as it stands
//	ft:id=manufacture.vehicle_leaded_wing.guides_build
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatTheWingGuidesShowIsBuilt(t *testing.T) {
	for name, text := range map[string]string{
		massess.GuideLeadedWing: massess.LeadedWingExample,
		massess.GuideCarapace:   massess.CarapaceExample,
		massess.GuideEmber:      massess.EmberExample,
		massess.GuideDial:       massess.DialExample,
	} {
		if err := exampleMade(t, text); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestAWrongWingShellEmberOrDialIsRefused
//
//	tests: readVehicleSpec, vehicleSpec.compile
//	behaviour: anti-test. A wing with a band and no cut for it, a shell of no
//	thickness, an ember of no width, and a dial that reads past its scale are
//	each refused, not drawn
//	ft:id=manufacture.vehicle_leaded_wing.refusals
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWrongWingShellEmberOrDialIsRefused(t *testing.T) {
	for name, one := range map[string][3]string{
		"wing":     {massess.LeadedWingExample, ",{along: 7, rows: 2}]", "]"},
		"carapace": {massess.CarapaceExample, "thick: 0.05", "thick: 0"},
		"ember":    {massess.EmberExample, "wide: 0.17", "wide: 0"},
		"dial":     {massess.DialExample, "reads: 31", "reads: 81"},
	} {
		if err := exampleMade(t, one[0], one[1], one[2]); err == nil {
			t.Errorf("%s: %q was built", name, one[2])
		}
	}
}

// TestAnEmberIsBrightestAtItsSeamAndLowDown
//
//	tests: emberSkinLight.At
//	behaviour: averaged round a ring, light at the seam is over twice the light
//	half a metre from it; and the bottom of the seam outshines its top by what
//	sinks says
//	ft:id=manufacture.vehicle_leaded_wing.ember_heat
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnEmberIsBrightestAtItsSeamAndLowDown(t *testing.T) {
	const steps = 360
	skin := emberSkinLight{vehicleEmber: vehicleEmber{Hot: [3]float64{1, .2, .01},
		Low: [3]float64{.1, .01, 0}, At: []float64{0}, Wide: .15, Grain: .3}, seed: 3}
	// arc is the mean light from one angle to another, as shares of a turn
	arc := func(z, from, to float64) (sum float64) {
		for i := range steps {
			turn := 2 * math.Pi * (from + (to-from)*(float64(i)+.5)/steps)
			sum += skin.At(maths.V(.5*math.Cos(turn), .5*math.Sin(turn), z)).Luminance()
		}
		return sum / steps
	}
	if seam, away := arc(0, 0, 1), arc(.5, 0, 1); !(seam > 2*away) {
		t.Errorf("the seam gives %.3f and half a metre off gives %.3f", seam, away)
	}
	plain := arc(0, .5, 1)
	skin.Sinks = 1
	if low := arc(0, .5, 1); !(low > 1.5*plain && low < 2*plain) {
		t.Errorf("the lower half gives %.3f, and %.3f with no sinks", low, plain)
	}
}

// TestALimbSaidWhichWayIsUpIsNotWrung
//
//	tests: vehiclePartSpec.carved
//	behaviour: a claw bent in the plane of y and z is as wide to its side as its
//	stations say when up is x. Anti-test: left unsaid, its wide way lies along z
//	and it stands thin to the side
//	ft:id=manufacture.vehicle_leaded_wing.limb_up
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALimbSaidWhichWayIsUpIsNotWrung(t *testing.T) {
	const wide, deep = .10, .02
	claw := vehiclePartSpec{Shape: "limb", Limb: [][5]float64{
		{0, 0, 0, wide, deep}, {0, .4, .3, wide, deep}, {0, .8, .7, wide, deep}, {0, 1, 1.1, wide, deep}}}
	// reach is how far the claw stands out to the side
	reach := func() (most float64) {
		for _, one := range claw.carved().surface {
			for _, at := range one {
				most = max(most, at.X)
			}
		}
		return most
	}
	unsaid := reach()
	claw.Up = [3]float64{1, 0, 0}
	if said := reach(); math.Abs(said-wide) > .01 {
		t.Errorf("told up is x, it stands %.3f out, and its stations say %.3f", said, wide)
	}
	if math.Abs(unsaid-wide) < .01 {
		t.Error("left unsaid it stands as wide: this claw does not show the fault")
	}
}

// TestTheOrnithopterTakesEveryPose
//
//	tests: readVehicleSpec, vehicleSpec.posed, vehicleSpec.compile
//	behaviour: parked, flying, carrying, boarding and taking off, she is made of
//	the same parts, and no pose asks a joint for more than it has. Anti-test: a
//	pose nobody wrote is refused
//	ft:id=manufacture.vehicle_leaded_wing.ornithopter_poses
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheOrnithopterTakesEveryPose(t *testing.T) {
	t.Parallel()
	const file = "machines/vehicles/aircraft/ornithopters/architeuthis-ornithopter/" +
		"architeuthis-ornithopter.yaml"
	text, err := vehicleProfiles.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := readVehicleSpec(file, text)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, pose := range []string{"parked", "flight", "descent", "carrying", "boarding", "take-off"} {
		posed, err := spec.posed(pose, "")
		if err != nil {
			t.Fatalf("%s: %v", pose, err)
		}
		row, err := posed.compile()
		if err != nil {
			t.Fatalf("%s: %v", pose, err)
		}
		if count == 0 {
			count = len(row.parts)
		}
		if len(row.parts) != count {
			t.Errorf("%s has %d parts, and parked %d", pose, len(row.parts), count)
		}
	}
	if _, err := PosedKind("architeuthis-ornithopter", "swimming", ""); err == nil {
		t.Error("she took a pose nobody wrote")
	}
}
