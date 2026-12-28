// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
)

// TestWhatIsStowedTouchesOnlyItsDeck
//
//	tests: StowedInto
//	behaviour: a cart on a deck, between two posts, is not named; moved so that
//	  a post stands in it, or sunk in the deck, it is, with what it is in
//	ft:id=assess.stowage.what_is_stowed_touches_only_its_deck
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestWhatIsStowedTouchesOnlyItsDeck(test *testing.T) {
	hold := assess.Placed{Name: "hold", Parts: []sassess.PartRef{
		boxed("deck", block(0, -.05, 0, 6, .1, 6)),
		boxed("post/port", block(-1.2, 1, 0, .1, 2, .1)),
		boxed("post/stbd", block(1.2, 1, 0, .1, 2, .1))}}
	for _, one := range []struct {
		name string
		x, y float64
		in   string
	}{
		{name: "as it should be"},
		{name: "through a post", x: .3, in: "post/stbd"},
		{name: "in the deck", y: -.06, in: "deck"},
	} {
		cart := assess.Placed{Name: "cart", Parts: []sassess.PartRef{
			boxed("bed", block(one.x, one.y+.5, 0, 2, 1, 4))}}
		found, err := assess.StowedInto(cart, hold)
		if err != nil {
			test.Fatal(err)
		}
		switch {
		case one.in == "" && len(found) > 0:
			test.Errorf("%s: %+v", one.name, found)
		case one.in != "" && (len(found) != 1 ||
			found[0].Code != assess.CodeStowedInto ||
			!strings.Contains(found[0].Message, one.in)):
			test.Errorf("%s: %+v, want one that names %s", one.name, found, one.in)
		}
	}
}
