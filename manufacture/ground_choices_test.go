//ninja:vow dojo unknown private choice names must be refused
// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"strings"
	"testing"
)

// TestGroundObservatoryUnknownChoiceKeepsItsName
//
//	tests: ground_choices
//	behaviour: ground observatory unknown choice keeps its name
//	ft:id=manufacture.ground_choices.ground_observatory_unknown_choice_keeps_its_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestGroundObservatoryUnknownChoiceKeepsItsName(test *testing.T) {
	name := "absent-ground-choice"
	defer assertGroundRefusal(test, name)
	groundValue(name)
}

// TestGroundObservatoryChoicesRefuseMalformedData
//
//	tests: ground_choices
//	behaviour: ground observatory choices refuse malformed data
//	ft:id=manufacture.ground_choices.ground_observatory_choices_refuse_malformed_data
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestGroundObservatoryChoicesRefuseMalformedData(test *testing.T) {
	defer assertGroundRefusal(test, "ground-choices.yaml")
	readGroundChoices([]byte("numbers: ["))
}

func assertGroundRefusal(test *testing.T, context string) {
	failure := recover()
	test.Helper()
	if failure == nil || !strings.Contains(fmt.Sprint(failure), context) {
		test.Fatal("choice refusal lost its context", context, failure)
	}
}
