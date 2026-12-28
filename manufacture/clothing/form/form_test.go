package form_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
)

// taken is a form's chest, waist, hip and neck, by the tape.
func taken(test *testing.T, name string) [4]float64 {
	test.Helper()
	body, err := form.New(name, form.Standing)
	if err != nil {
		test.Fatal(err)
	}
	made, err := body.Take()
	if err != nil {
		test.Fatal(err)
	}
	return [4]float64{made["chest"], made["waist"], made["hip"], made["neck"]}
}

// asked is the same four out of a form's table.
func asked(name string) [4]float64 {
	build := form.Builds[name]
	return [4]float64{build.Chest, build.Waist, build.Hip, build.Neck}
}

// TestATapeGivesAFormItsTableBack
//
//	tests: New, measure.Body.Take
//	behaviour: a tape round each form finds the girths it was made to, within four in a hundred
//	added: 2026-12-23
func TestATapeGivesAFormItsTableBack(test *testing.T) {
	for name := range form.Builds {
		found, want := taken(test, name), asked(name)
		for k, one := range [4]string{"chest", "waist", "hip", "neck"} {
			if math.Abs(found[k]/want[k]-1) > .04 {
				test.Errorf("%s: %s is %.3f m, and was asked for at %.3f", name, one, found[k], want[k])
			}
		}
	}
}

// TestATapeTellsTwoFormsApart
//
//	tests: New, measure.Body.Take
//	behaviour: the slight form does not measure as the round one was asked for
//	anti-test of: TestATapeGivesAFormItsTableBack
//	added: 2026-12-23
func TestATapeTellsTwoFormsApart(test *testing.T) {
	found, want := taken(test, "slight"), asked("round")
	for k := range found {
		if math.Abs(found[k]/want[k]-1) <= .04 {
			test.Errorf("measure %d is %.3f on the slight form and %.3f on the round", k, found[k], want[k])
		}
	}
}
