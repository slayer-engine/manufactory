package visage

import (
	_ "embed"
	"fmt"
	"slices"
	"sync"

	"github.com/slayer-engine/manufactory/bioforms/speech"
)

//go:embed speech.yaml
var speechFile []byte

// theSpeech is what a human face does for each shape of speech, read once.
var theSpeech = sync.OnceValues(func() (*speech.Table, error) {
	table, err := speech.ReadTable("bioforms/visage/speech.yaml", speechFile)
	if err != nil {
		return nil, err
	}
	done, err := theMuscles()
	if err != nil {
		return nil, err
	}
	for _, control := range slices.Concat(table.Mouth(), table.Living()) {
		if done.Actions[control] == nil {
			return nil, fmt.Errorf("visage: speech.yaml: no action called %s", control)
		}
	}
	return table, nil
})

// Speech is the table that speech.Speak has a human face talk by. Each of its
// controls is one of the face's Actions, so that what a take says of a moment is
// an Expression's own Actions.
func Speech() (*speech.Table, error) { return theSpeech() }

// Saying is what a face does at a moment of a take that was made by Speech.
func Saying(take *speech.Take, seconds float64) Expression {
	return Expression{Actions: take.At(seconds)}
}
