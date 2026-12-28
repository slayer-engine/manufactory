package manufacture

import (
	_ "embed"
	"sync"

	"github.com/slayer-engine/manufactory/bioforms/speech"
)

//go:embed mosasaur-speech.yaml
var mosasaurSpeechFile []byte

// theMosasaurSpeech is the animal's own table, read once.
var theMosasaurSpeech = sync.OnceValues(func() (*speech.Table, error) {
	return speech.ReadTable("mosasaur-speech.yaml", mosasaurSpeechFile)
})

// MosasaurSpeech is the table that speech.Speak has a mosasaur talk by.
func MosasaurSpeech() (*speech.Table, error) { return theMosasaurSpeech() }

// Saying puts a moment of a take that was made by MosasaurSpeech into the pose.
// The rest of the pose is as it was.
func (pose MosasaurSkinPose) Saying(take *speech.Take, seconds float64) MosasaurSkinPose {
	moves := take.At(seconds)
	pose.Gape = moves["gape"]
	pose.FixedLipMargins = true
	pose.Speech = MosasaurSpeechPose{TongueReach: moves["tongue-reach"],
		TongueLift: moves["tongue-lift"]}
	pose.EyeBlink = moves["eye-blink"]
	return pose
}
