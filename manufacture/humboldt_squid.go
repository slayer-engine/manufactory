package manufacture

import "github.com/janearc/slayer/kernel/scene/thing"

// NewHumboldtSquid selects the authored Humboldt profile.
func NewHumboldtSquid(phase float64) ([]thing.Thing, error) {
	return NewSquid("humboldt-squid", phase)
}

// NewSquid constructs a named species from the default checked profile book.
func NewSquid(species string, phase float64) ([]thing.Thing, error) {
	return defaultSquidProfiles.NewSquid(species, phase)
}

// NewHumboldtSquidWithOptions builds a reusable posed Humboldt specimen.
func NewHumboldtSquidWithOptions(phase float64, options SquidOptions) ([]thing.Thing, error) {
	profile, _ := defaultSquidProfiles.book.Get("humboldt-squid")
	return profile.BuildWithOptions(phase, options)
}
