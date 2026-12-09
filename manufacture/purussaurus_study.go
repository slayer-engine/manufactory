package manufacture

import (
	"github.com/janearc/slayer/kernel/scene/thing"
	"github.com/janearc/slayer/manufactory/manufacture/animals/vertebrates/reptiles"
	"github.com/janearc/slayer/manufactory/manufacture/animals/vertebrates/reptiles/crocodylians"
)

// PurussaurusStudy constructs the named study from its embedded profile.
func PurussaurusStudy(phase, yaw, posture float64) ([]thing.Thing, error) {
	profile, _ := defaultReptileProfiles.book.Get("purussaurus")
	return purussaurusStudy(profile, phase, yaw, posture)
}

// purussaurusStudy builds the Purussaurus surface at the supplied phase and pose settings.
func purussaurusStudy(profile reptiles.Profile, phase, yaw, posture float64) ([]thing.Thing, error) {
	return crocodylians.NewCrocodylian(profile, phase, yaw, posture)
}
