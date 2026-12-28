package manufacture

import (
	"fmt"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Bare carbon: woven cloth, near black, under a clear coat that is polished. The
// weave is seen close up and is gone a few metres off.

// carbonName is what every carbon material's name begins with.
const carbonName = "clear-coated carbon"

// carbonTow is how wide a tow of the cloth is, in metres: a common 12K twill.
const carbonTow = .004

// carbonFinish is the clear coat over the cloth. A mirror this dark shows the sky
// more than itself, and that is what makes it look deep. Picked by eye.
func carbonFinish() *thing.Material {
	return &thing.Material{Name: carbonName, Colour: maths.RGB(.013, .0135, .0155),
		Gloss: .92, Index: 1.5, Satin: .10}
}

// woven gives a carbon part's pieces their cloth, cut with the piece. index tells
// one part's cloth from another's.
func (item vehiclePart) woven(pieces []thing.Thing, index int) {
	along, across := item.grain()
	round := item.spec.Shape != "box"
	for i := range pieces {
		if pieces[i].Material == nil || pieces[i].Material.Name != carbonName {
			continue
		}
		cut := *pieces[i].Material
		cut.Name = fmt.Sprintf("%s, piece %d.%d", carbonName, index, i)
		if item.spec.Gloss != nil {
			cut.Gloss = min(max(*item.spec.Gloss, 0), 1)
		}
		cut.Texture = weathering.Carbon{Base: cut.Colour, Along: along,
			Across: across, Round: round, Tow: carbonTow}
		pieces[i].Material = &cut
	}
}
