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
//	tests: groundValue
//	behaviour: asking for a ground choice that isn't there fails naming that choice
//	ft:id=manufacture.ground_choices.ground_observatory_unknown_choice_keeps_its_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestGroundObservatoryUnknownChoiceKeepsItsName(test *testing.T) {
	name := "absent-ground-choice"
	defer assertGroundRefusal(test, name)
	groundValue(name)
}

// TestGroundObservatoryChoicesRefuseMalformedData
//
//	tests: readGroundChoices
//	behaviour: broken ground choice data fails naming the choices file
//	ft:id=manufacture.ground_choices.ground_observatory_choices_refuse_malformed_data
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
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
