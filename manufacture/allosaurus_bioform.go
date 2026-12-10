package manufacture

import (
	"github.com/janearc/slayer/manufactory/manufacture/animals/vertebrates/dinosaurs/theropods"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// AllosaurusStudy makes the embedded walking reconstruction.
func AllosaurusStudy(seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	return theropods.DefaultStudy(seconds, at)
}
