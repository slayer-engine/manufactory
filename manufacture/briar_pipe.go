package manufacture

import (
	"github.com/slayer-engine/manufactory/manufacture/briar"
	"github.com/slayer-engine/scrith/maths"
)

// BriarPipeKind is a bent briar pipe with two gold bands, half smoked, at
// real size. Its nought is the middle of the button, where the teeth close;
// the bowl stands forward along -Z and up is +Y. A seed changes the grain,
// the wear and how far it is smoked, never the shape.
const BriarPipeKind = "briar-pipe"

// briarPipe is the kind's row. The package briar builds the pipe.
type briarPipe struct{}

// extent is the pipe's box, said from its recipe.
func (briarPipe) extent(from seed) (maths.Box, error) {
	if !from.made() {
		return maths.Box{}, errGood
	}
	return briar.Bounds(briar.Photograph(from.number)), nil
}

// made is the pipe of a seed.
func (briarPipe) made(from seed) (good, error) {
	things, err := briar.Make(briar.Photograph(from.number), from.number)
	if err != nil {
		return good{}, err
	}
	return good{native: things}, nil
}
