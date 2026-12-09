package manufacture

import (
	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/thing"
	"github.com/janearc/slayer/manufactory/manufacture/animals/vertebrates/reptiles"
	"github.com/janearc/slayer/manufactory/manufacture/animals/vertebrates/reptiles/pterosaurs"
)

// HatzDensityStudy makes the authored pterosaur density sculpture.
func HatzDensityStudy(phase float64, at maths.Subspace) ([]thing.Thing, error) {
	return hatzDensityStudy(phase, true, at)
}

// hatzDensityStudy builds the reference pterosaur density study at the selected phase.
func hatzDensityStudy(phase float64, animated bool, at maths.Subspace) ([]thing.Thing, error) {
	profile, _ := defaultReptileProfiles.book.Get("hatzegopteryx")
	return hatzDensity(profile, phase, animated, at)
}

// hatzDensity constructs the study from its checked species profile and placement.
func hatzDensity(profile reptiles.Profile, phase float64, animated bool, at maths.Subspace) ([]thing.Thing, error) {
	return pterosaurs.NewDensity(profile, phase, animated, at)
}
