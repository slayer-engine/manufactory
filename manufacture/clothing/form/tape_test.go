package form_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
)

// TestAFormsHeightsAreInOrder
//
//	tests: New, measure.Body.Take
//	behaviour: on each form the fork, hip, waist, chest, shoulder and neck come in that order going up
//	added: 2026-12-23
func TestAFormsHeightsAreInOrder(test *testing.T) {
	for name := range form.Builds {
		body, err := form.New(name, form.Standing)
		if err != nil {
			test.Fatal(err)
		}
		made, err := body.Take()
		if err != nil {
			test.Fatal(err)
		}
		up := []float64{-made["body-rise"], -made["hip-down"], 0, made["chest-up"], made["shoulder-up"], made["neck-up"]}
		if !slices.IsSorted(up) || made["chest-up"] < .045*form.Builds[name].Stature {
			test.Errorf("%s: %.3f", name, up)
			for _, one := range slices.Sorted(maps.Keys(made)) {
				test.Logf("%s %.3f", one, made[one])
			}
		}
	}
}
