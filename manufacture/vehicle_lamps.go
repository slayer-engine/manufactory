package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
)

// vehicleLamp is a light a vehicle or a room carries, so that it is lit
// wherever it is put. The glass it seems to come from is a part of its own.
type vehicleLamp struct {
	Name string     `yaml:"name"`
	At   [3]float64 `yaml:"at"`
	Aim  [3]float64 `yaml:"aim"`
	// Mount is the mount it hangs on: at and aim are then in its frame.
	Mount string `yaml:"mount,omitempty"`
	// Arc is how many degrees it shines across, and Soft how far past that
	// it fades. Left out, it shines every way.
	Arc  float64 `yaml:"arc"`
	Soft float64 `yaml:"soft"`
	// Kelvin is a filament's heat. Tint is a colour in its place, for a
	// light no hot thing gives.
	Kelvin float64    `yaml:"kelvin"`
	Tint   [3]float64 `yaml:"tint"`
	// Strength is its luminance at a metre in the kit's relative light.
	Strength float64 `yaml:"strength"`
	// Follows is a reading, which is how many times that strength it is.
	Follows string `yaml:"follows,omitempty"`
	// Beyond is how far out its light starts, past its own housing.
	Beyond float64 `yaml:"beyond"`
	// Across is how wide the lamp is, in metres, square to its aim. A lamp
	// with no width throws a shadow as sharp as a knife; a shade or a globe
	// has width, and its shadows go soft away from what casts them. The
	// strength is the whole lamp's, however wide.
	Across float64 `yaml:"across"`
	// moves is what carries it from where at has it at nought, or nil for
	// one that stays there.
	moves *vehicleSwing
	// level is the reading it follows through time, or nil for a steady one.
	level *vehicleLevel
}

// lampPoints is how many points stand for a lamp that has width. Nine is
// where the steps in a shadow's edge stop being seen across a room.
const lampPoints = 9

// points are where the lamp's light leaves it: one place, or places spread
// evenly over its width, each a golden angle round from the last.
func (lamp vehicleLamp) points() []maths.Vec {
	centre := vehicleVec(lamp.At)
	if lamp.Across == 0 {
		return []maths.Vec{centre}
	}
	aim := maths.Up
	if lamp.Aim != [3]float64{} {
		aim = vehicleVec(lamp.Aim).Unit()
	}
	side := aim.Cross(maths.Vec{X: 1})
	if math.Abs(aim.X) > 0.9 {
		side = aim.Cross(maths.Vec{Z: 1})
	}
	side = side.Unit()
	other := aim.Cross(side)
	golden := math.Pi * (3 - math.Sqrt(5))
	points := make([]maths.Vec, lampPoints)
	for which := range points {
		out := lamp.Across / 2 * math.Sqrt((float64(which)+0.5)/lampPoints)
		sin, cos := math.Sincos(golden * float64(which))
		points[which] = centre.Add(side.Scale(out * cos)).Add(other.Scale(out * sin))
	}
	return points
}

// light is the lamp's light, checked.
func (lamp vehicleLamp) light() (light, error) {
	tinted := lamp.Tint != [3]float64{}
	if !vehicleName(lamp.Name) || !vehicleValues(lamp.At[:], 10000) ||
		!vehicleValues(lamp.Aim[:], 10000) || !vehicleDims(lamp.Strength) ||
		lamp.Beyond < 0 || !(lamp.Across >= 0 && lamp.Across <= 100) ||
		tinted == (lamp.Kelvin > 0) {
		return light{}, fmt.Errorf("lamp %q requires a place, a strength, and "+
			"one of kelvin and tint", lamp.Name)
	}
	if lamp.Arc > 0 && vehicleVec(lamp.Aim).Len() < 1e-9 {
		return light{}, fmt.Errorf("lamp %q has an arc and no aim", lamp.Name)
	}
	data := boatLamp{Kelvin: lamp.Kelvin}
	if tinted {
		data.Tint = lamp.Tint[:]
	}
	colour, scale, err := data.spectrum()
	if err != nil {
		return light{}, fmt.Errorf("lamp %q: %w", lamp.Name, err)
	}
	var over spread = everyway{}
	if lamp.Arc > 0 {
		over, err = newCone(measure.Degrees(lamp.Arc/2), measure.Degrees(lamp.Soft))
		if err != nil {
			return light{}, fmt.Errorf("lamp %q: %w", lamp.Name, err)
		}
	}
	made, err := newLight(colour, measure.Watts(lamp.Strength*scale), over)
	made.luminance, made.level = lamp.Strength, lamp.level
	return made, err
}

// lampsLit is the thing with its lamps.
func (row vehicleProfile) lampsLit(made good) (good, error) {
	for _, lamp := range row.lamps {
		points := lamp.points()
		whole := lamp.Strength
		lamp.Strength = whole / float64(len(points))
		shining, err := lamp.light()
		if err != nil {
			return good{}, err
		}
		toward := maths.Up
		if lamp.Arc > 0 {
			toward = vehicleVec(lamp.Aim)
		}
		for which, at := range points {
			name := lamp.Name
			if which > 0 {
				name = fmt.Sprintf("%s-%d", lamp.Name, which)
			}
			made = made.litAs(name, shining, at, toward,
				measure.Metres(lamp.Beyond))
			if lamp.moves != nil {
				last := &made.lights[len(made.lights)-1]
				*last = last.carried(lamp.moves)
			}
		}
	}
	return made, nil
}
