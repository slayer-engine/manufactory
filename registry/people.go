package registry

import (
	"errors"

	"github.com/slayer-engine/manufactory/manufacture"
)

// Why a person cannot say what a profile can, and how we know they live now.
const (
	reasonNobody  = "a person of the book is nobody, from nowhere"
	reasonStature = "the book gives no stature"
	byPeopleBook  = "registry: the people of the book are living adults"
)

// errPersonOption is the refusal of an option a person does not take.
var errPersonOption = errors.New("registry: a person takes no options; " +
	"write them in people.yaml, or pose them with a clip")

// peopleEntries are the entry makers of the people, by kind. The book is the
// constructor's own, read once.
func peopleEntries() (map[string]entryMaker, error) {
	makers := map[string]entryMaker{}
	for _, name := range manufacture.PeopleNames() {
		makers[name] = func(row nameRow) *Entry {
			return newEntry(row, Attributes{
				Range:  UnknownAnswer[Range](reasonNobody),
				Era:    extant(byPeopleBook),
				Size:   UnknownAnswer[Size](reasonStature),
				Season: SeasonUnsourced,
				Powers: NotApplicableAnswer[[]string](),
			}, personMaker(name))
		}
	}
	return makers, nil
}

// personMaker is the constructor of one person.
func personMaker(name string) Maker {
	return func(options Options) (manufacture.Kind, error) {
		if options != (Options{}) {
			return manufacture.Kind{}, errPersonOption
		}
		return manufacture.KindNamed(name)
	}
}
