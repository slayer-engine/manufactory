// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package sailing

import (
	"strings"
	"testing"
)

// TestEveryNumberOfAWingIsWrittenDown
//
//	tests: Wing, WingOrder
//	behaviour: each number a wing takes has a row that says what it is, where
//	it is from, and how far it goes, and there is no row that is not taken
//	ft:id=sailing.wings.every_number_is_written_down
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryNumberOfAWingIsWrittenDown(t *testing.T) {
	numbers, err := Wing()
	if err != nil {
		t.Fatal(err)
	}
	if len(numbers) != len(WingOrder()) {
		t.Errorf("%d rows for %d numbers", len(numbers), len(WingOrder()))
	}
	for name, number := range numbers {
		if number.Says == "" || number.From == "" || number.Unit == "" {
			t.Errorf("%s does not say what it is or where it is from", name)
		}
	}
}

// TestAWingsFileThatIsWrongIsRefused
//
//	tests: readWing
//	behaviour: a missing row, a word there is not and a usual out of its own
//	range are each refused by name
//	anti-test of: TestEveryNumberOfAWingIsWrittenDown
//	ft:id=sailing.wings.a_wrong_file_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWingsFileThatIsWrongIsRefused(t *testing.T) {
	whole := string(wingsFile)
	for want, spoilt := range map[string]string{
		"taper": strings.Replace(whole, "  taper:", "  tapir:", 1),
		"mast":  strings.Replace(whole, "    usual: 46", "    mast: 46", 1),
		"height": strings.Replace(whole, "    usual: 46", "    usual: 99",
			1)} {
		if _, err := readWing([]byte(spoilt)); err == nil ||
			!strings.Contains(err.Error(), want) {
			t.Errorf("want a refusal of %q: %v", want, err)
		}
	}
}
