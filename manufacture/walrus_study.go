package manufacture

import (
	"github.com/janearc/slayer/kernel/scene/thing"
	"github.com/janearc/slayer/manufactory/manufacture/animals/vertebrates/mammals/pinnipeds"
)

// WalrusStudy builds the default walrus in an animated lying pose.
func WalrusStudy(yaw, phase float64) ([]thing.Thing, error) { return pinnipeds.WalrusStudy(yaw, phase) }
