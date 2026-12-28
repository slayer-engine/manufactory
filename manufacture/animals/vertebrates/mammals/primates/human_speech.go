package primates

import (
	"time"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/speech"
	"github.com/slayer-engine/manufactory/bioforms/visage"
)

// SpokenKeys are a take of the human face as the keys of a pose clip, so many
// seconds apart, for an adult who has a visage. Body is how the rest of them
// stands at a moment, and may be nil. The take was made by visage.Speech, and its
// Breath and Stress are there for a body to go by.
func SpokenKeys(take *speech.Take, every float64, body func(seconds float64) skeleton.Pose) (
	[]skeleton.PoseKey, error,
) {
	keys, err := take.Keys(every)
	if err != nil {
		return nil, err
	}
	made := make([]skeleton.PoseKey, 0, len(keys))
	for _, key := range keys {
		var pose skeleton.Pose
		if body != nil {
			pose = body(key.At)
		}
		if pose, err = WithFace(pose, visage.Expression{Actions: key.Moves}); err != nil {
			return nil, err
		}
		made = append(made, skeleton.PoseKey{
			At: time.Duration(key.At * float64(time.Second)), Pose: pose})
	}
	return made, nil
}
