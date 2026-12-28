package sailing

import (
	"bytes"
	_ "embed"
	"fmt"
	"sync"

	"gopkg.in/yaml.v3"
)

// wingsFile is the numbers of a wing sail as they are written.
//
//go:embed wings.yaml
var wingsFile []byte

// The numbers a wing may be given, as a file names them.
const (
	WingHeight = "height"
	WingArea   = "area"
	WingTaper  = "taper"
	WingFlap   = "flap"
	WingSlot   = "slot"
	WingThick  = "thick"
	WingCamber = "camber"
	WingTwist  = "twist"
	WingTrim   = "trim"
)

// WingOrder is the numbers of a wing in the order to think of them.
func WingOrder() []string {
	return []string{WingHeight, WingArea, WingTaper, WingFlap, WingCamber,
		WingTwist, WingSlot, WingThick, WingTrim}
}

// Wing is the numbers a wing may be given, by name.
func Wing() (map[string]Number, error) { return wingOnce() }

// wingOnce reads the embedded file the first time it is asked for.
var wingOnce = sync.OnceValues(func() (map[string]Number, error) {
	return readWing(wingsFile)
})

// readWing reads a file of a wing's numbers, refusing a word it does not know, a
// number that is not there and one whose usual is not in its own range.
func readWing(raw []byte) (map[string]Number, error) {
	reader := yaml.NewDecoder(bytes.NewReader(raw))
	reader.KnownFields(true)
	var file struct {
		Wing map[string]Number `yaml:"wing"`
	}
	if err := reader.Decode(&file); err != nil {
		return nil, fmt.Errorf("sailing: wings.yaml: %w", err)
	}
	for _, name := range WingOrder() {
		number, known := file.Wing[name]
		if !known {
			return nil, fmt.Errorf("sailing: a wing's %s has no row", name)
		}
		if err := number.Allows(name, number.Usual); err != nil {
			return nil, fmt.Errorf("sailing: a wing's usual %w", err)
		}
	}
	return file.Wing, nil
}
