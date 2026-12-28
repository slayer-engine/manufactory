package architeuthis

import (
	_ "embed"
	"fmt"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"
)

//go:embed ways.yaml
var waysYAML []byte

// space is a space as ways.yaml has it.
type space struct {
	Name  string     `yaml:"name"`
	Sole  float64    `yaml:"sole"`
	Tall  float64    `yaml:"tall"`
	X     [2]float64 `yaml:"x"`
	Z     [2]float64 `yaml:"z"`
	Built bool       `yaml:"built"`
}

// way is a way through as ways.yaml has it.
type way struct {
	Name    string      `yaml:"name"`
	At      [3]float64  `yaml:"at"`
	Through [3]float64  `yaml:"through"`
	Top     *[3]float64 `yaml:"top"`
	Sill    float64     `yaml:"sill"`
	Wide    float64     `yaml:"wide"`
	Tall    float64     `yaml:"tall"`
	Between [2]string   `yaml:"between"`
	Leaf    []string    `yaml:"leaf"`
}

// Ways are the ship's spaces and the ways between them, in her own metres.
func Ways() ([]assess.Space, []assess.Way, error) {
	var table struct {
		Spaces []space `yaml:"spaces"`
		Ways   []way   `yaml:"ways"`
	}
	if err := yaml.Unmarshal(waysYAML, &table); err != nil {
		return nil, nil, fmt.Errorf("the ship's ways: %w", err)
	}
	spaces := make([]assess.Space, len(table.Spaces))
	for i, one := range table.Spaces {
		spaces[i] = assess.Space{Name: one.Name, Built: one.Built,
			Inside: maths.NewBox(maths.V(one.X[0], one.Sole, one.Z[0]),
				maths.V(one.X[1], one.Sole+one.Tall, one.Z[1]))}
	}
	ways := make([]assess.Way, len(table.Ways))
	for i, one := range table.Ways {
		ways[i] = assess.Way{Name: one.Name, At: vec(one.At),
			Through: vec(one.Through), Sill: one.Sill, Wide: one.Wide, Tall: one.Tall,
			Between: one.Between, Leaf: one.Leaf}
		if one.Top != nil {
			top := vec(*one.Top)
			ways[i].Top = &top
		}
	}
	return spaces, ways, nil
}

// vec is a place as the table has it, as a vector.
func vec(at [3]float64) maths.Vec { return maths.V(at[0], at[1], at[2]) }
