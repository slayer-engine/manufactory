package clothing

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The scarf: how high it wraps the neck, and how thick the knit is.
const (
	wrapHeight = 1.437
	knitThick  = .004
)

// chest is how far ahead the skin of the trunk comes near a place.
func (made *tailor) chest(x, y float64) float64 {
	ahead := -1.0
	for _, at := range made.body.trunk {
		if math.Abs(at.X-x) < .014 && math.Abs(at.Y-y) < .014 {
			ahead = max(ahead, at.Z)
		}
	}
	return ahead
}

// The scarf's and the jersey's colours; picked by eye.
var (
	madder   = maths.RGB(.165, .030, .020)
	charcoal = maths.RGB(.022, .022, .024)
)

// knitted is a knit material of one colour.
func (made *tailor) knitted(name string, colour maths.Light, seed uint64) *thing.Material {
	return &thing.Material{Name: name, Colour: colour, Satin: .9,
		Texture: Knit{Base: colour, Seed: made.coat.Seed + seed}}
}

// scarf is a knitted scarf wrapped once inside the collar, its ends crossed
// on the chest and tucked into the coat, over a dark jersey that fills the
// throat.
func (made *tailor) scarf() error {
	red := made.knitted(ScarfName, madder, 9)
	for _, piece := range []struct {
		cloth     sheet
		thickness float64
		material  *thing.Material
	}{
		{made.bib(), knitThick * .75, made.knitted(JerseyName, charcoal, 19)},
		{made.wrap(), knitThick, red},
		{made.tail(1, .024), knitThick * 1.6, red},
		{made.tail(-1, .011), knitThick * 1.6, red},
	} {
		one, err := piece.cloth.thick(piece.thickness, piece.material)
		if err != nil {
			return err
		}
		made.made = append(made.made, one)
	}
	return nil
}

// wrap is the roll of scarf round the neck.
func (made *tailor) wrap() sheet {
	need := support(made.body.trunk, made.coat.Clearance+knitThick)
	neck := func(angle, y float64) float64 {
		level := min(int(math.Round((min(y, neckline)-hemHeight)/step)), levels-1)
		return need.radius[level][int(math.Round(angle/(2*math.Pi)*round))%round]
	}
	return tube(32, 160, true, func(u, v float64) maths.Vec {
		angle := 2 * math.Pi * u
		around := 2 * math.Pi * v
		wander := noise.Fractal(made.coat.Seed+40, 3*math.Cos(angle), 3*math.Sin(angle), 2*math.Cos(around), 3)
		height := wrapHeight - .016*math.Cos(angle) + .006*wander
		sine, cosine := math.Sincos(around)
		twist := math.Sin(2*around + 9*angle + 4*wander)
		tall, deep := .029+.003*twist, .011+.002*wander+.0038*twist
		y := height + tall*sine
		// at the throat it rides out over its own ends
		radius := max(neck(angle, y), .055) + .012 + deep*cosine + .009*max(0, math.Cos(angle))
		s, c := math.Sincos(angle)
		return maths.V(radius*s, y, middleZ+radius*c)
	})
}

// bib is the front of the jersey, as much of it as the coat lets show.
func (made *tailor) bib() sheet {
	return draw(57, 65, func(u, v float64) maths.Vec {
		y := 1.165 + (1.425-1.165)*v
		half := .040 + .075*ease(1.16, 1.34, y) - .045*ease(1.37, 1.42, y)
		x := (u - .5) * 2 * half
		return maths.V(x, y, made.chest(x, y)+made.coat.Clearance*.5+.002)
	})
}

// tail is one end of the scarf, from the wrap down across the other.
func (made *tailor) tail(sign, proud float64) sheet {
	return draw(49, 21, func(u, v float64) maths.Vec {
		y := 1.175 + (1.432-1.175)*v
		middle := sign * (.050*v - .020*(1-v))
		half := .015 + .006*math.Sin(math.Pi*v*.8)
		x := middle + (u-.5)*2*half
		crease := .005 * math.Sin(u*3*math.Pi) * math.Sin(u*3*math.Pi)
		lift := made.coat.Clearance + knitThick + proud*math.Sin(math.Pi*v*.9)
		return maths.V(x, y, made.chest(x, y)+lift+crease+.004)
	})
}
