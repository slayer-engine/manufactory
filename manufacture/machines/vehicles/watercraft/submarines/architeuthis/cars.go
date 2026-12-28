package architeuthis

import (
	_ "embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

//go:embed cars.yaml
var carsYAML []byte

// Car is a car in the ship's garage and where its nought is in her, in metres.
type Car struct {
	Kind string     `yaml:"car"`
	At   [3]float64 `yaml:"at"`
	// High says it is on an upper tray, and leaves by the roof.
	High bool `yaml:"high"`
}

// Cars are the cars she carries.
func Cars() ([]Car, error) {
	var cars []Car
	if err := yaml.Unmarshal(carsYAML, &cars); err != nil {
		return nil, fmt.Errorf("the ship's cars: %w", err)
	}
	return cars, nil
}
