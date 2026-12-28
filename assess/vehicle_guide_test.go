// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture"
)

// presetNames are the names of the vehicle guide's presets.
func presetNames(test *testing.T) []string {
	test.Helper()
	guide, err := assess.GuideTo(assess.GuideVehicle)
	if err != nil {
		test.Fatal(err)
	}
	if err := guide.Validate(); err != nil {
		test.Fatal(err)
	}
	var names []string
	for _, preset := range guide.Presets {
		if _, err := guide.Resolve(preset.Values); err != nil {
			test.Errorf("%s: %v", preset.Name, err)
		}
		names = append(names, preset.Name)
	}
	return names
}

// TestTheVehicleGuideTeachesEveryChoice
//
//	tests: Guides
//	behaviour: the guide lists each pose and variant past the default
//	ft:id=assess.vehicle_guide.the_vehicle_guide_teaches_every_choice
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheVehicleGuideTeachesEveryChoice(test *testing.T) {
	got := presetNames(test)
	slices.Sort(got)
	want := []string{"alfa painted",
		"architeuthis-dog-lift going-down", "architeuthis-dog-lift going-up",
		"architeuthis-dog-lift ride", "architeuthis-dog-lift shut",
		"architeuthis-dog-lift supper", "architeuthis-dog-lift up",
		"architeuthis-observation-deck canopy-open",
		"architeuthis-observation-deck hatch-open",
		"architeuthis-ornithopter boarding",
		"architeuthis-ornithopter carrying",
		"architeuthis-ornithopter cutaway",
		"architeuthis-ornithopter descent",
		"architeuthis-ornithopter flight",
		"architeuthis-ornithopter take-off",
		"architeuthis-outer-hull garage-open",
		"architeuthis-outer-hull garage-roof-open",
		"b-1 r", "b-1 swept",
		"black-j sailing",
		"comanche-100 full-send", "comanche-100 reaching",
		"comanche-100 under-sail", "comanche-100 under-spinnaker",
		"endeavour-1934 bare-poles", "endeavour-1934 port-tack",
		"endeavour-1934 spinnaker", "endeavour-1934 upright", "f-14 swept",
		"ferry at-anchor", "fishing-boat at-anchor", "sampan at-anchor",
		"wolseley-hornet-special outside-spare"}
	if !slices.Equal(got, want) {
		test.Fatalf("presets %v, want %v", got, want)
	}
}

// TestTheVehicleGuideSaysWhatManufactureTakes
//
//	tests: Guides
//	behaviour: the guide's presets are manufacture's choices, all of them
//	ft:id=assess.vehicle_guide.the_vehicle_guide_says_what_manufacture_takes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-22
func TestTheVehicleGuideSaysWhatManufactureTakes(test *testing.T) {
	var want []string
	for _, name := range append(manufacture.VehicleModels(),
		manufacture.Vessels()...) {
		choices, err := manufacture.KindChoices(name)
		if err != nil {
			test.Fatal(err)
		}
		for _, names := range [][]string{choices.Poses, choices.Variants} {
			for index, choice := range names {
				if index > 0 {
					want = append(want, name+" "+choice)
				}
			}
		}
	}
	got := presetNames(test)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		test.Fatalf("presets %v, manufacture takes %v", got, want)
	}
}

// TestTheVehicleGuideOffersNothingThatIsRefused
//
//	tests: Guides
//	behaviour: a vehicle with no choice is not listed, and takes none
//	anti-test of: TestTheVehicleGuideTeachesEveryChoice
//	ft:id=assess.vehicle_guide.the_vehicle_guide_offers_nothing_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheVehicleGuideOffersNothingThatIsRefused(test *testing.T) {
	for _, name := range presetNames(test) {
		if name == "f-15 swept" {
			test.Error("the F-15 is offered swept wings")
		}
	}
	if _, err := manufacture.PosedKind("f-15", "swept", ""); err == nil {
		test.Error("the F-15 took swept wings")
	}
}
