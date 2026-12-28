package manufacture

import "slices"

// pinnipedProfileForms are the forms a pinniped profile can name, each
// built as a seal kind: the lofts for seals, and the walrus rig.
var pinnipedProfileForms = []string{"harbor-loft", "monk-loft", "walrus"}

// Species lists the species of the book's family in order, as that
// family's own book says them. A book with none returns none.
func (book *AnimalBook) Species() []string {
	if book == nil {
		return nil
	}
	switch book.family {
	case "fish":
		return book.fish.book.Species()
	case "bird":
		return book.bird.book.Species()
	case "pinniped":
		return book.pinniped.book.Species()
	case "theropod":
		return book.theropod.book.Species()
	case "squid":
		return book.squid.book.Species()
	case "whale":
		return book.whale.book.Species()
	case "reptile":
		return book.reptile.book.Species()
	case "snake":
		return book.snake.book.Species()
	case "sauropod":
		return book.sauropod.book.Species()
	case "bovid":
		return book.bovid.book.Species()
	case "canid":
		return book.canid.book.Species()
	}
	return nil
}

// Owner is the import path of the package that builds the kind a species
// of the book is, said by the kind's own row, and whether the book makes
// the species at its defaults. A pinniped is not built to say so: its
// rig is the costly part, and its profile already says it is a seal kind.
func (book *AnimalBook) Owner(species string) (string, bool) {
	if book != nil && book.family == "pinniped" {
		profile, err := book.pinniped.profile(species)
		if err == nil && slices.Contains(pinnipedProfileForms, profile.Form) {
			return sealKind{}.owner(), true
		}
	}
	row, err := book.New(AnimalOptions{Species: species})
	if err != nil {
		return "", false
	}
	return row.Owner(), true
}
