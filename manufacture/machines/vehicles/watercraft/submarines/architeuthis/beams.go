package architeuthis

import (
	_ "embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

//go:embed beams.yaml
var beamsYAML []byte

// Beam is the light of one of the ship's outside lamps, in her own metres.
type Beam struct {
	Name string     `yaml:"name"`
	At   [3]float64 `yaml:"at"`
	Aim  [3]float64 `yaml:"aim"`
	// Arc is how many degrees it is across, and Soft how far past that it fades.
	Arc  float64 `yaml:"arc"`
	Soft float64 `yaml:"soft"`
	// Kelvin is its filament's heat, and Strength its luminance at a metre.
	Kelvin   float64 `yaml:"kelvin"`
	Strength float64 `yaml:"strength"`
}

// Beams are what her outside lamps throw.
func Beams() ([]Beam, error) {
	var beams []Beam
	if err := yaml.Unmarshal(beamsYAML, &beams); err != nil {
		return nil, fmt.Errorf("the ship's beams: %w", err)
	}
	return beams, nil
}
