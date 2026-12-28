package bovids

import (
	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/scrith/maths"
)

// vec is a row's place as a vector.
func vec(at place) maths.Vec { return maths.V(at[0], at[1], at[2]) }

// light is a row's colour as light.
func light(at place) maths.Light { return maths.RGB(at[0], at[1], at[2]) }

// across is a place on the other side of the animal.
func across(at maths.Vec) maths.Vec { return muscle.Across(at) }

// motion is a bone's motion that can also be undone.
type motion = muscle.Motion
