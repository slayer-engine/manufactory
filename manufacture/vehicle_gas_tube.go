package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A gas tube is a long glass envelope with a discharge in it, lying along x.
// The gas does not glow evenly: it gathers in bands along the tube, and there is
// a dark gap by the hot end before it starts. It fades toward its sides, as a
// round cloud does. An ember glows at the hot end, the glass is drawn off to a
// tip at the other, and a dark wire is wound round the outside to start it.
//
// A surface that glows lights nothing by itself: the room's file gives the lamps
// that carry the tube's light.
//
// With a radius the tube is bent, its ends down, as a glassblower bends one to
// lie along a hull's rib. Its length is then measured along the bend. One tube
// may go the whole way over a room.

// Bent glass, in metres and shares.
const (
	gasBendMost  = 5.2  // radii of length: any longer and its ends meet
	gasBendTight = 8.   // of its own radii: any tighter and it kinks
	gasBendStep  = .024 // the longest straight run of glass in a bend
)

// bent is a place on the straight tube carried onto its bend: the middle stays
// where it is, and the bend's own middle is a radius under it.
func (spec vehiclePartSpec) bent(at maths.Vec) maths.Vec {
	if spec.Radius == 0 {
		return at
	}
	sin, cos := math.Sincos(at.X / spec.Radius)
	out := spec.Radius + at.Y
	return maths.V(out*sin, out*cos-spec.Radius, at.Z)
}

// bend carries a whole pile of corners onto the tube's bend.
func (spec vehiclePartSpec) bend(pile *glassPile) {
	for i, at := range pile.corners {
		pile.corners[i] = spec.bent(at)
	}
}

// finely puts stations in a long straight run, so that it can be bent.
func finely(stations [][2]float64) [][2]float64 {
	made := [][2]float64{stations[0]}
	for i := 1; i < len(stations); i++ {
		from, to := stations[i-1], stations[i]
		cuts := int(math.Ceil(math.Abs(to[0]-from[0]) / gasBendStep))
		for k := 1; k < cuts; k++ {
			share := float64(k) / float64(cuts)
			made = append(made, [2]float64{from[0] + (to[0]-from[0])*share,
				from[1] + (to[1]-from[1])*share})
		}
		made = append(made, to)
	}
	return made
}

type vehicleGas struct {
	// Edge is the gas's colour between the bands and Heart its colour in them,
	// as linear light. Glow, on the part, is how brightly the heart shines.
	Edge  [3]float64 `yaml:"edge"`
	Heart [3]float64 `yaml:"heart"`
	// Ember is the hot end's colour and how brightly it glows.
	Ember [3]float64 `yaml:"ember"`
	// Band is how far it is from one bright band to the next.
	Band float64 `yaml:"band"`
	// Turns are how many times the wire goes round.
	Turns int `yaml:"turns"`
	// Wash is a face over the tube that its light falls on.
	Wash *vehicleGasWash `yaml:"wash,omitempty"`
}

const (
	gasRound  = 36   // sides to the glass and to the gas
	gasFill   = .74  // how much of the bore the gas fills
	gasWall   = .06  // the glass's thickness, of its radius
	gasFine   = 44   // slices to a band
	gasLevels = 84   // brightnesses the gas is sorted into
	gasDim    = .13  // how bright it is between bands, of the heart
	gasFades  = .97  // how nearly dark it is at its sides
	gasGap    = 1.9  // the dark gap by the hot end, in radii
	gasDome   = 1.0  // how long each end's dome is, in radii
	gasWire   = .030 // the wire's thickness, of the glass's radius
	gasSlices = 6000 // the most a tube may be cut into
)

// checkGasTube reads size as the tube's length and its radius.
func (spec vehiclePartSpec) checkGasTube() (maths.Box, error) {
	long, r, g := spec.Size[0], spec.Size[1], spec.Gas
	if g == nil || !vehicleDims(long, r) || long < 8*r {
		return maths.Box{}, fmt.Errorf("gas tube requires its gas and size [length, radius, 0], the length eight radii or more")
	}
	if !vehicleDims(g.Band) || g.Turns < 0 || g.Turns > 400 || !(spec.Glow >= 0) || spec.Glow > 100 {
		return maths.Box{}, fmt.Errorf("gas tube wants a band's length, 0 to 400 turns of wire and a glow from 0 to 100")
	}
	if long/g.Band*gasFine > gasSlices {
		return maths.Box{}, fmt.Errorf("gas tube of %.0f bands is too finely banded: lengthen the band", long/g.Band)
	}
	for _, colour := range [][3]float64{g.Edge, g.Heart, g.Ember} {
		for _, share := range colour {
			if !(share >= 0) || share > 100 {
				return maths.Box{}, fmt.Errorf("gas tube colour %v is not linear light", colour)
			}
		}
	}
	least := max(long/gasBendMost, gasBendTight*r)
	if spec.Radius != 0 && !(spec.Radius >= least) {
		return maths.Box{}, fmt.Errorf("gas tube's radius is nought for a "+
			"straight one, or %.2f m or more", least)
	}
	high, aside := r*1.1, r*1.1
	if g.Wash != nil {
		if !g.Wash.sound(r) {
			return maths.Box{}, fmt.Errorf("a gas tube's wash is a face over " +
				"the tube: over is more than its radius, wide under a metre, " +
				"and its colour a share of light")
		}
		high, aside = max(high, g.Wash.Over), max(aside, g.Wash.Wide)
	}
	low := spec.bent(maths.V(long/2, 0, 0)).Y
	return maths.NewBox(maths.V(-long/2-r*.1, low-r*1.1, -aside),
		maths.V(long/2+r*.1, high, aside)), nil
}

// shines is how bright the gas is at a place along the tube, nought to one.
func (g vehicleGas) shines(x, long, r float64, seed uint64) float64 {
	from, to := -long/2+r*(gasDome+gasGap), long/2-r*gasDome
	if x <= from || x >= to {
		return 0
	}
	// no two bands are the same length or as bright, and they drift
	drift := .35 * math.Sin(2*math.Pi*(x/(g.Band*7.3)+noise.Hash2(seed, 1, 1)))
	along := (x-from)/g.Band + drift
	band := int64(math.Floor(along))
	near := .5 - .5*math.Cos(2*math.Pi*(along-math.Floor(along)))
	bright := 1 - .3*noise.Hash2(seed, band, 2)
	fade := func(gone float64) float64 {
		t := min(max(gone, 0), 1)
		return t * t * (3 - 2*t)
	}
	return (gasDim + (1-gasDim)*near*near*bright) * fade((x-from)/(1.6*r)) * fade((to-x)/(1.2*r))
}

// spun is a skin turned round x through stations of place and radius, and then
// bent as the tube is.
func (spec vehiclePartSpec) spun(stations [][2]float64) (*mesh.Mesh, error) {
	if spec.Radius != 0 {
		stations = finely(stations)
	}
	var pile glassPile
	for _, at := range stations {
		pile.ring(at[0], at[1])
	}
	for j := range len(stations) - 1 {
		pile.join(j)
	}
	spec.bend(&pile)
	return mesh.New(pile.corners, pile.faces, nil, true)
}

// ring adds a ring of corners round x, at a place along it.
func (pile *glassPile) ring(x, r float64) {
	for i := range gasRound {
		s, c := math.Sincos(2 * math.Pi * float64(i) / gasRound)
		pile.corners = append(pile.corners, maths.V(x, r*c, r*s))
	}
}

// join faces ring j and the next outward, where x rises from one to the other.
func (pile *glassPile) join(j int) {
	for i := range gasRound {
		a, b := j*gasRound+i, j*gasRound+(i+1)%gasRound
		c, d := a+gasRound, b+gasRound
		pile.faces = append(pile.faces, [3]int{a, b, c}, [3]int{b, d, c})
	}
}

// envelope is the glass's section: along the outside from the hot end to the
// drawn tip, and back along the inside.
func envelope(long, r float64) [][2]float64 {
	const steps = 12
	side := func(r, end float64, tip bool) [][2]float64 {
		var at [][2]float64
		for i := range steps + 1 {
			s, c := math.Sincos(math.Pi / 2 * float64(i) / steps)
			at = append(at, [2]float64{-end + r*(1-c), max(r*s, 1e-5)})
		}
		for i := range steps + 1 {
			s, c := math.Sincos(math.Pi / 2 * float64(i) / steps)
			// the glass is pulled out to a stub before it is sealed
			narrow, reach := r*c, end-r+.62*r*s
			if tip && narrow < .20*r {
				break
			}
			at = append(at, [2]float64{reach, max(narrow, 1e-5)})
		}
		if tip {
			for i := range steps + 1 {
				s, c := math.Sincos(math.Pi / 2 * float64(i) / steps)
				at = append(at, [2]float64{end - .17*r + .17*r*s, max(.17*r*c, 1e-5)})
			}
		}
		return at
	}
	section := side(r, long/2, true)
	inside := side(r*(1-gasWall), long/2-r*gasWall, false)
	for i := len(inside) - 1; i >= 0; i-- {
		section = append(section, inside[i])
	}
	return section
}

// gasTube draws the tube: its glass, its gas in bands, its hot end and the wire
// round it, all on the tube's bend.
func (spec vehiclePartSpec) gasTube(b *showcaseBuild) error {
	long, r, g := spec.Size[0], spec.Size[1], *spec.Gas
	put := func(shape *mesh.Mesh, of thing.Material) {
		b.object.native = append(b.object.native, thing.Thing{Shape: shape,
			Motion: thing.Still(maths.Local()), Material: &of})
	}
	glass, err := spec.spun(envelope(long, r))
	if err != nil {
		return fmt.Errorf("gas tube's glass: %w", err)
	}
	put(glass, thing.Material{Name: "discharge tube glass", Colour: maths.RGB(.92, .95, 1),
		Gloss: 1, Index: 1.47, Through: .98})

	// the gas, sorted by brightness so that a tube is a few lit skins
	slices := int(math.Ceil(long / g.Band * gasFine))
	piles := make([]glassPile, gasLevels+1)
	for k := range slices {
		x, next := -long/2+long*float64(k)/float64(slices), -long/2+long*float64(k+1)/float64(slices)
		level := int(math.Round(math.Sqrt(g.shines((x+next)/2, long, r, spec.Seed)) * gasLevels))
		if level == 0 {
			continue
		}
		pile := &piles[level]
		pile.ring(x, r*gasFill)
		pile.ring(next, r*gasFill)
		pile.join(len(pile.corners)/gasRound - 2)
	}
	for level, pile := range piles {
		if len(pile.faces) == 0 {
			continue
		}
		spec.bend(&pile)
		skin, err := mesh.New(pile.corners, pile.faces, nil, true)
		if err != nil {
			return fmt.Errorf("gas tube's gas: %w", err)
		}
		share := float64(level) / gasLevels
		share *= share
		mix := func(i int) float64 { return (g.Edge[i]*(1-share) + g.Heart[i]*share) * share * spec.Glow }
		light := maths.RGB(mix(0), mix(1), mix(2))
		put(skin, thing.Material{Name: fmt.Sprintf("glowing gas, %.4f %.4f %.4f", light.R, light.G, light.B),
			Colour: maths.RGB(.004, .004, .006), Glow: light, Limb: gasFades})
	}

	// the hot end: a little cup on a stem, and the drawn end's plain one
	cup, err := spec.spun([][2]float64{{-long/2 + .5*r, 1e-5}, {-long/2 + .5*r, .10 * r}, {-long/2 + 1.1*r, .10 * r},
		{-long/2 + 1.15*r, .42 * r}, {-long/2 + 1.9*r, .46 * r}, {-long/2 + 1.9*r, .38 * r}, {-long/2 + 1.5*r, .30 * r},
		{-long/2 + 1.5*r, 1e-5}})
	if err != nil {
		return fmt.Errorf("gas tube's hot end: %w", err)
	}
	ember := maths.RGB(g.Ember[0], g.Ember[1], g.Ember[2])
	put(cup, thing.Material{Name: fmt.Sprintf("ember, %.4f %.4f %.4f", ember.R, ember.G, ember.B),
		Colour: maths.RGB(.05, .03, .02), Glow: ember, Limb: .5})
	if g.Wash != nil {
		if err := spec.wash(b); err != nil {
			return err
		}
	}
	if g.Turns == 0 {
		return nil
	}

	// the wire hugs the glass, and no two turns are quite the same width apart
	const around, about = 28, 6
	thin := gasWire * r
	var wire glassPile
	steps := g.Turns * around
	run := long - 2*r*(gasDome+.4)
	for k := range steps + 1 {
		t := float64(k) / float64(steps)
		slack := .22 * run / float64(g.Turns) * math.Sin(2*math.Pi*(t*float64(g.Turns)/3.7+noise.Hash2(spec.Seed, 3, 3)))
		s, c := math.Sincos(2 * math.Pi * float64(k) / around)
		out := maths.V(0, c, s)
		at := out.Scale(r + thin*.9).Add(maths.V(-run/2+t*run+slack*4*t*(1-t), 0, 0))
		for i := range about {
			ws, wc := math.Sincos(2 * math.Pi * float64(i) / about)
			wire.corners = append(wire.corners, at.Add(out.Scale(thin*wc)).Add(maths.V(thin*ws, 0, 0)))
		}
		if k == 0 {
			continue
		}
		for i := range about {
			a, d := (k-1)*about+i, (k-1)*about+(i+1)%about
			wire.faces = append(wire.faces, [3]int{a, d, a + about}, [3]int{d, d + about, a + about})
		}
	}
	spec.bend(&wire)
	coil, err := mesh.New(wire.corners, wire.faces, nil, true)
	if err != nil {
		return fmt.Errorf("gas tube's wire: %w", err)
	}
	put(coil, thing.Material{Name: "dark starting wire", Colour: maths.RGB(.020, .016, .014),
		Gloss: .5, Index: 1.5, Satin: .4})
	return nil
}
