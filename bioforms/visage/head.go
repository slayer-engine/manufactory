package visage

import (
	"fmt"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/geometry/cage"
	"github.com/slayer-engine/scrith/maths"
)

// How finely a head may be made. Coarse is for a solver, and Fine for a
// picture; Finest is for one eye or one ear filling the frame.
const (
	Coarse = 1
	Fine   = 3
	Finest = 4
)

// Skin is a head's surface: where its points are, in millimetres, and the
// triangles between them, counterclockwise from outside.
type Skin struct {
	Points []maths.Vec
	Faces  [][3]int
}

// skins are the head's net divided each number of times, kept once made.
var skins [Finest + 1]struct {
	once sync.Once
	made *cage.Skin
	err  error
}

// skinOf is the head's net divided some number of times.
func skinOf(levels int) (*cage.Skin, error) {
	if levels < Coarse || levels > Finest {
		return nil, fmt.Errorf("visage: a head is made %d to %d fine, not %d",
			Coarse, Finest, levels)
	}
	kept := &skins[levels]
	kept.once.Do(func() {
		usual, err := theMould()
		if err != nil {
			kept.err = err
			return
		}
		kept.made, kept.err = usual.frame.net.Divide(levels)
	})
	return kept.made, kept.err
}
