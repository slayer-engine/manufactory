package manufacture

import (
	"fmt"
	"math"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture/larder"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Cloth that hangs with nobody in it. A hung-cloth is a towel or a jersey
// over a rail, falling in folds on both sides of it. Slack is a limb whose
// cloth has gone in: a sleeve or a leg of a suit hung up to dry.

// vehicleCloth is a piece of cloth over a rail. The part's own place is the
// middle of the rail, which runs along x.
type vehicleCloth struct {
	// Wide is along the rail, and Front and Back how far down it hangs on
	// either side, all in metres.
	Wide  float64 `yaml:"wide"`
	Front float64 `yaml:"front"`
	Back  float64 `yaml:"back"`
	// Bar is the rail's radius, and Thick how thick the cloth is.
	Bar   float64 `yaml:"bar"`
	Thick float64 `yaml:"thick"`
	// Folds is how many there are across it, and Deep how far they stand out
	// at the foot, in metres.
	Folds float64 `yaml:"folds"`
	Deep  float64 `yaml:"deep"`
	// Weave is terry, knit or canvas.
	Weave string `yaml:"weave"`
	// Stripe is a second colour, and Stripes where it is: how far from each
	// hem, and how wide.
	Stripe  [3]float64   `yaml:"stripe"`
	Stripes [][2]float64 `yaml:"stripes"`
}

// How finely a cloth is cut.
const (
	clothDown   = 90 // down each face of it, hem to hem
	clothAcross = 120
	clothSwing  = .30  // metres under the rail where folds are at their full
	clothSags   = .012 // metres its hem is uneven by, at most
)

// clothWeaves are how rough each weave is: the size and slope of its crinkle.
// Both are picked.
var clothWeaves = map[string][2]float64{
	"terry": {.0032, .42}, "knit": {.0050, .22}, "canvas": {.0014, .12},
}

// errCloth is a cloth that cannot be hung.
var errCloth = fmt.Errorf("a hung-cloth has a cloth: block: wide, front and "+
	"back up to 3 m, a bar, thick under 2 cm, folds up to 40, deep under 0.2, "+
	"and a weave of %s", strings.Join([]string{"terry", "knit", "canvas"},
	", "))

// checkCloth is the room a cloth takes, or that it cannot be hung.
func (spec vehiclePartSpec) checkCloth() (maths.Box, error) {
	const long, thick, folds, deep = 3, .02, 40, .2
	c := spec.Cloth
	if c == nil || !vehicleDims(c.Wide, c.Front, c.Back, c.Bar, c.Thick) ||
		max(c.Wide, c.Front, c.Back) > long || c.Thick > thick ||
		!(c.Folds >= 0 && c.Folds <= folds) || !(c.Deep >= 0 && c.Deep < deep) {
		return maths.Box{}, fmt.Errorf("%q: %w", spec.Name, errCloth)
	}
	if _, known := clothWeaves[c.Weave]; !known {
		return maths.Box{}, fmt.Errorf("%q: weave %q: %w", spec.Name, c.Weave,
			errCloth)
	}
	out := c.Bar + 2*c.Thick + 1.6*c.Deep
	return maths.NewBox(maths.V(-c.Wide/2-c.Thick, -max(c.Front, c.Back)-
		c.Thick-clothSags, -out),
		maths.V(c.Wide/2+c.Thick, c.Bar+2*c.Thick, out)), nil
}

// hangs is where the cloth's middle is: a share across it, and a way along it
// from over the rail, forward and down for more than nought.
func (c vehicleCloth) hangs(across, along float64, seed uint64) maths.Vec {
	const narrows = .05
	round := c.Bar + c.Thick/2
	over := math.Pi / 2 * round
	x := c.Wide * (across - .5)
	if math.Abs(along) <= over {
		sine, cosine := math.Sincos(along / round)
		return maths.V(x, round*cosine, round*sine)
	}
	side := math.Copysign(1, along)
	down := math.Abs(along) - over
	loose := maths.Smooth(0, clothSwing, down)
	of := seed + uint64(1+side)
	wander := noise.Fractal(of, 2.2*across, 1.3*down, 0, 2)
	fold := .5 + .5*math.Sin(2*math.Pi*c.Folds*across+3*wander)
	full := .55 + .9*noise.Fractal(of+3, 1.7*across, 0, 0, 2)
	out := round + c.Deep*loose*max(full, .15)*math.Pow(fold, 1.4)
	sag := clothSags * loose * noise.Fractal(of+5, 3*across, 0, 0, 2)
	return maths.V(x*(1-narrows*loose), -down+sag, side*out)
}

// face is a place on one side of the cloth, a share of its thickness out.
func (c vehicleCloth) face(across, along, out float64,
	seed uint64) maths.Vec {
	const near, blunt = 1e-3, 24
	wide := c.hangs(min(across+near, 1), along, seed).
		Sub(c.hangs(max(across-near, 0), along, seed))
	long := c.hangs(across, along-near*c.Front, seed).
		Sub(c.hangs(across, along+near*c.Front, seed))
	whole := c.Front + c.Back
	middle := (c.Front - c.Back) / 2
	// it is thinned to nothing at its edges, so that it has no open side
	hem := 1 - math.Pow(min(2*math.Abs(along-middle)/whole, 1), 2*blunt)
	side := 1 - math.Pow(math.Abs(2*across-1), blunt)
	return c.hangs(across, along, seed).Add(wide.Cross(long).Unit().
		Scale(out * c.Thick / 2 * math.Sqrt(max(hem*side, 0))))
}

// clothed is the colour of a cloth by where it is on it: across it, and along
// it from over the rail.
type clothed struct {
	colour, stripe maths.Light
	of             vehicleCloth
	seed           uint64
}

// At is the colour at a place on the cloth's own chart.
func (paint clothed) At(p maths.Vec) maths.Light {
	const loop, stitch, row = .0022, .0062, .0048
	colour := paint.colour
	hem := min(paint.of.Front-p.Y, paint.of.Back+p.Y)
	for _, one := range paint.of.Stripes {
		if math.Abs(hem-one[0]) < one[1]/2 {
			colour = paint.stripe
		}
	}
	worn := 1 + .12*noise.Fractal(paint.seed, p.X*7, p.Y*7, 0, 3)
	switch paint.of.Weave {
	case "terry":
		worn *= 1 + .22*noise.Fractal(paint.seed+1, p.X/loop, p.Y/loop, 0, 2)
	case "knit": // two leaning legs to a stitch
		leg := math.Abs(math.Mod(math.Abs(p.X)/stitch, 1) - .5)
		up := p.Y/row + 1.1*leg
		worn *= .72 + .36*math.Pow(math.Sin(math.Pi*(up-math.Floor(up))), .6)*
			math.Pow(math.Sin(2*math.Pi*leg)*.9+.1, .5)
	}
	return colour.Scale(worn)
}

// hungCloth draws one.
func (spec vehiclePartSpec) hungCloth(b *showcaseBuild) error {
	c, skin := *spec.Cloth, &larder.Skin{}
	chart := func(u, v float64) (float64, float64) {
		// down one face from the front hem to the back's, and back in it
		if v <= .5 {
			return c.Front - 2*v*(c.Front+c.Back), 1
		}
		return -c.Back + (2*v-1)*(c.Front+c.Back), -1
	}
	skin.Sheet(2*clothDown, clothAcross, func(u, v float64) maths.Vec {
		along, out := chart(u, v)
		return c.face(u, along, out, spec.Seed)
	}, func(u, v float64) maths.Vec {
		along, _ := chart(u, v)
		return maths.V(c.Wide*(u-.5), along, 0)
	})
	shape, err := skin.Mesh(larder.Round)
	if err != nil {
		return fmt.Errorf("%q: %w", spec.Name, err)
	}
	colour := maths.RGB(.60, .56, .48)
	if spec.Colour != nil {
		colour = maths.RGB(spec.Colour[0], spec.Colour[1], spec.Colour[2])
	}
	rough := clothWeaves[c.Weave]
	b.object.native = append(b.object.native, thing.Thing{Shape: shape,
		Motion: thing.Still(maths.Local()),
		Material: &thing.Material{Name: "hung " + c.Weave, Colour: colour,
			Texture: clothed{colour, maths.RGB(c.Stripe[0], c.Stripe[1],
				c.Stripe[2]), c, spec.Seed},
			Crinkle: &thing.Crinkle{Size: rough[0], Slope: rough[1],
				Seed: 31}}})
	return nil
}

// vehicleSlack is how empty the cloth of a limb is.
type vehicleSlack struct {
	// Folds is how many run along it, counted round it.
	Folds int `yaml:"folds"`
	// Deep is how far the cloth has gone in between them, as a share of the
	// limb's own thickness, and Crumple how far it is creased across.
	Deep    float64 `yaml:"deep"`
	Crumple float64 `yaml:"crumple"`
}

// check refuses slack that would turn a limb inside out.
func (slack *vehicleSlack) check() error {
	const folds, deep, crumple = 24, .7, .2
	if slack != nil && (slack.Folds < 1 || slack.Folds > folds ||
		!(slack.Deep >= 0 && slack.Deep <= deep) ||
		!(slack.Crumple >= 0 && slack.Crumple <= crumple)) {
		return fmt.Errorf("slack is 1 to %d folds, deep up to %.1f and "+
			"crumple up to %.1f", folds, deep, crumple)
	}
	return nil
}

// left is what is left of a limb's thickness, at an angle round it and a way
// along it in metres. It never goes out by more than its crumple.
func (slack *vehicleSlack) left(angle, along float64, seed uint64) float64 {
	if slack == nil {
		return 1
	}
	sine, cosine := math.Sincos(angle)
	wander := noise.Fractal(seed, .8*cosine, .8*sine, 2.6*along, 2)
	fold := .5 + .5*math.Sin(float64(slack.Folds)*angle+5*wander)
	gone := .35 + .65*maths.Smooth(-.25, .35,
		noise.Fractal(seed+1, cosine, sine, 2.1*along, 2))
	crease := noise.Fractal(seed+2, 1.6*cosine, 1.6*sine, 13*along, 3)
	return 1 - slack.Deep*gone*math.Pow(1-fold, 1.5) +
		slack.Crumple*crease
}

// proud is how much further out than its stations a limb may stand.
func (slack *vehicleSlack) proud() float64 {
	if slack == nil {
		return 0
	}
	return slack.Crumple
}
