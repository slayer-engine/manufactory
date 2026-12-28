// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"
)

// TestTheBookOfPeopleReads
//
//	tests: readPeople
//	behaviour: every person of the library's own book is a row that can be made
//	ft:id=manufacture.people.the_book_of_people_reads
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheBookOfPeopleReads(t *testing.T) {
	rows, err := readPeople(peopleRaw)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("the book is empty")
	}
	for name := range rows {
		if _, err := KindNamed(name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestABookWithAMistakeSaysWhere
//
//	tests: readPeople
//	behaviour: a wrong word in a person is refused by the person's name
//	anti-test of: TestTheBookOfPeopleReads
//	ft:id=manufacture.people.a_book_with_a_mistake_says_where
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABookWithAMistakeSaysWhere(t *testing.T) {
	for _, wrong := range []string{
		"from: nobody",
		"from: male\n    wears: armour",
		"from: male\n    eyes: {iris: plaid}",
		"from: male\n    eyes: {wet: 3}",
		"from: male\n    eyes: {}\n    weather: {sun: 2}",
		"from: male\n    weather: {sun: 0.5}",
		"from: female\n    freckles: {many: 1.5}",
		"from: female\n    freckles: {many: 0.5, size: 2}",
		"from: male\n    hair: {beard: 2}",
		"from: male\n    hair: {wind: -1}",
		"from: male\n    hair: {cut: bob}",
		"from: male\n    eyes: {}\n    head: {}\n    hair: {cut: bowl-of-soup}",
		"from: male\n    eyes: {}\n    head: {}\n    hair: {colour: copper}",
		"from: male\n    eyes: {}\n    head: {}\n    hair: {cut: bob, worn: twice}",
		"from: male\n    eyes: {}\n    head: {}\n    hair: {cut: bob, colour: loud}",
		"from: male\n    eyes: {}\n    head: {}\n    hair: {cut: bob, length: 9}",
		"from: male\n    temper: short",
		"from: male\n    head: {man: 1}",
		"from: male\n    eyes: {}\n    head: {man: 3}",
		"from: male\n    eyes: {}\n    head: {numbers: {horns: 1}}",
		"from: male\n    eyes: {}\n    head: {numbers: {pupils: 20}}",
		"from: male\n    eyes: {}\n    face: {actions: {smile: 1}}",
		"from: male\n    eyes: {}\n    head: {}\n    face: {actions: {sneer: 1}}",
	} {
		_, err := readPeople([]byte("people:\n  someone:\n    " + wrong + "\n"))
		if err == nil {
			t.Errorf("%q was taken", wrong)
			continue
		}
		if !strings.Contains(err.Error(), "people.yaml") {
			t.Errorf("%q: %v does not say which book", wrong, err)
		}
	}
}
