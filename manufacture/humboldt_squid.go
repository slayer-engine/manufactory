package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/scene/thing"
)

// NewHumboldtSquid is the authored Humboldt squid with an 0.8 m mantle.
func NewHumboldtSquid(phase float64) ([]thing.Thing, error) {
	return defaultSquidProfiles.NewHumboldtSquid(phase)
}

// NewSquid builds the same authored squid in metres, with its anatomy scaled
// uniformly to the given mantle length. Proportions and motion are illustrative,
// not a model of every squid species. Phase is in radians.
func NewSquid(mantleLength, phase float64) ([]thing.Thing, error) {
	if !validSquidLength(mantleLength) {
		return nil, fmt.Errorf("squid: invalid mantle length")
	}
	profile := defaultSquidProfiles.profiles["humboldt-squid"]
	profile.Mantle = mantleLength
	return profile.newSquid(phase)
}
