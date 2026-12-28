package architeuthis

import (
	_ "embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

//go:embed rooms.yaml
var roomsYAML []byte

// Room is a room of the ship's and where its nought sits in her, in metres: x
// to starboard, y up from the middle of the hull, z aft from amidships.
type Room struct {
	Kind string     `yaml:"room"`
	At   [3]float64 `yaml:"at"`
	// TurnDeg is how far it is turned about y, from z toward x, in degrees.
	TurnDeg float64 `yaml:"turn-deg"`
	// Fittings are the gadget assemblies that stand at the room's nought.
	Fittings []string `yaml:"fittings"`
	// Machinery are the machines that stand at the room's nought: the file of
	// each under machines, and the component of it to ask for.
	Machinery []Machine `yaml:"machinery"`
}

// Machine is a machine of the ship's own, and how it is asked for: `aboard` is
// one that leaves behind the walls it is shown in alone.
type Machine struct {
	File      string `yaml:"file"`
	Component string `yaml:"component"`
}

// Rooms are where the ship's rooms are, one place for each, and what stands in
// them more than once, a place for every one.
func Rooms() ([]Room, error) {
	var rooms []Room
	if err := yaml.Unmarshal(roomsYAML, &rooms); err != nil {
		return nil, fmt.Errorf("the ship's rooms: %w", err)
	}
	return rooms, nil
}
