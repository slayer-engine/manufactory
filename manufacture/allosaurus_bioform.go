package manufacture

import (
	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/thing"
	"github.com/janearc/slayer/manufactory/manufacture/animals/vertebrates/dinosaurs/theropods"
)

// AllosaurusStudy makes the embedded walking reconstruction.
func AllosaurusStudy(seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	return theropods.DefaultStudy(seconds, at)
}
