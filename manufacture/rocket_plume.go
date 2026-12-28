package manufacture

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/medium"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A rocket's plume is glowing gas and no mesh: this file is the one
// constructor of it, for a launcher, a stage, a rocket aircraft or an
// engine on a stand. It is told where the nozzles' exits are, what they
// burn and how high they are.
//
// The looks are by eye from what photographs of each propellant show,
// recalled and unchecked. None is a measurement or a flow solution.
// Where a picture leaves the real thing on purpose, a comment says so.

// NozzleExit is the mouth of one nozzle: the middle of the exit plane,
// the way the gas leaves it, and the exit's radius, in metres.
type NozzleExit struct {
	At, Aft maths.Vec
	Radius  float64
}

// Thrust is how a set of engines is burning: what they burn, how high
// they are in metres above the sea, how hard from nought, out, to one,
// and the seed their gas moves by.
type Thrust struct {
	Propellant string
	Altitude   float64
	Throttle   float64
	Seed       uint64
}

// check refuses a thrust that cannot be drawn: a propellant with no
// look, a throttle not from nought to one, or a height below the sea or
// without end.
func (thrust Thrust) check() error {
	if _, known := plumeLooks[thrust.Propellant]; !known {
		return fmt.Errorf("%w: no propellant %q", errRocketPlume,
			thrust.Propellant)
	}
	if !(thrust.Throttle >= 0 && thrust.Throttle <= 1) {
		return fmt.Errorf("%w: throttle %v is not from nought to one",
			errRocketPlume, thrust.Throttle)
	}
	if !(thrust.Altitude >= 0) || math.IsInf(thrust.Altitude, 1) {
		return fmt.Errorf("%w: altitude %v", errRocketPlume,
			thrust.Altitude)
	}
	return nil
}

// plumeLook is what one propellant's plume looks like at the pad.
// Lengths are in exit diameters, widths in exit radii, and colours are
// the light a thick path through the gas shows.
type plumeLook struct {
	// reach is the length, and spread how much the radius grows for
	// each diameter aft. neck is the radius at the exit.
	reach, spread, neck float64
	// thick is the optical depth across the jet at the exit, roughly,
	// and fade the power the gas thins by along the length.
	thick, fade float64
	// flat is the power of the radial edge: two is soft, more is a
	// flat-topped opaque column.
	flat float64
	// cell is the spacing of the shock diamonds in diameters, and
	// shock their strength, nought for none that show.
	cell, shock float64
	// churn is how deep the turbulence cuts.
	churn float64
	// soot is how much the churn also darkens and brightens the light,
	// as rolls of soot do across a flame too thick to see through.
	soot float64
	// collar is how many diameters of dark, unburnt gas sheathe the
	// flame as it leaves the nozzle.
	collar float64
	// bloom is how many radii wider the plume swells in a vacuum.
	bloom float64
	// mouth, body and tail colour the gas along its length, and disc
	// the shock diamonds.
	mouth, body, tail, disc maths.Light
}

// plumeLooks are the propellants a plume can be asked for by name.
var plumeLooks = map[string]plumeLook{
	// Liquid oxygen and kerosene, the F-1, H-1 and Merlin: an opaque
	// yellow-white torch full of glowing soot, orange and then brown
	// with smoke aft. The dark collar is the F-1's: turbine exhaust
	// dumped as a cool film round the flame.
	"kerosene": {reach: 34, spread: .15, neck: .92, thick: 2.8, fade: .8,
		flat: 2, cell: 1.6, shock: .2, churn: .85, soot: .75, collar: 3.8, bloom: 10,
		mouth: maths.RGB(3, 1.2, .24), body: maths.RGB(1.7, .5, .06),
		tail: maths.RGB(.42, .12, .03), disc: maths.RGB(9, 7, 3.4)},
	// Liquid oxygen and hydrogen, the RS-25 and J-2: steam, nearly
	// invisible, a faint blue with bright diamonds at the pad.
	// Deliberately brighter than by day, where a camera barely finds
	// it, so that the picture has it at all.
	"hydrogen": {reach: 13, spread: .035, neck: .88, thick: .5, fade: 1.3,
		flat: 2, cell: 1.15, shock: 1, churn: .25, bloom: 6,
		mouth: maths.RGB(.75, .95, 2.3), body: maths.RGB(.3, .5, 1.5),
		tail: maths.RGB(.2, .25, .6), disc: maths.RGB(7, 4.2, 3.2)},
	// A solid booster: aluminium oxide at white heat, blinding and
	// opaque, turning to thick pale smoke. The smoke here glows a dull
	// grey of its own, as if lit by the flame, rather than being lit by
	// the world's lamps: deliberate, and cheap.
	"solid": {reach: 30, spread: .11, neck: .95, thick: 3.4, fade: .55,
		flat: 3, churn: .9, soot: .35, bloom: 8,
		mouth: maths.RGB(14, 11.5, 8), body: maths.RGB(6.5, 3.8, 1.7),
		tail: maths.RGB(.34, .29, .26)},
	// Alcohol and liquid oxygen, the XLR11 and the V-2: a clear pale
	// orange flame with sharp diamonds.
	"alcohol": {reach: 15, spread: .05, neck: .88, thick: .7, fade: 1.2,
		flat: 3, cell: 1.35, shock: 1, churn: .15, bloom: 6,
		mouth: maths.RGB(1.7, .85, .42), body: maths.RGB(1.3, .46, .18),
		tail: maths.RGB(.5, .16, .14), disc: maths.RGB(9, 6.5, 4.5)},
	// Ammonia and liquid oxygen, the XLR99 of the X-15: a clean, pale
	// violet-white flame with no soot.
	"ammonia": {reach: 17, spread: .055, neck: .9, thick: .65, fade: 1.2,
		flat: 3, cell: 1.45, shock: .9, churn: .15, bloom: 6,
		mouth: maths.RGB(1.3, 1.05, 2.3), body: maths.RGB(.75, .52, 1.5),
		tail: maths.RGB(.4, .25, .6), disc: maths.RGB(8, 6.5, 7.5)},
	// Hypergolics, the Apollo service module's engine: in its vacuum
	// it was all but unseen. Deliberately shown, faintly.
	"hypergolic": {reach: 12, spread: .06, neck: .9, thick: .45, fade: 1.4,
		flat: 2, cell: 1.3, shock: .4, churn: .2, bloom: 5,
		mouth: maths.RGB(2.4, 1.5, 1.6), body: maths.RGB(1, .5, .6),
		tail: maths.RGB(.3, .16, .25), disc: maths.RGB(4, 2.8, 2.6)},
}

const (
	// plumeScaleHeight is the height over which the air's pressure
	// falls by a factor of e, metres: an isothermal atmosphere's,
	// recalled.
	plumeScaleHeight = 8400.0
	// plumeNear is how many of the widest exit's diameters are the near
	// part of a plume, which has a fine grid of its own so that the
	// shock diamonds are not blurred away. Picked by eye.
	plumeNear = 9.0
	// plumeWidest is how many local radii from its axis a jet is cut.
	plumeWidest = 1.9
	// plumeMostNozzles is the most exits one plume takes: every point
	// asks each of them.
	plumeMostNozzles = 64
)

var errRocketPlume = errors.New("manufacture: a rocket plume that " +
	"cannot be drawn")

// jet is one nozzle's stream in the plume's own frame, where +Y is aft.
type jet struct {
	at     maths.Vec
	radius float64
	length float64
	seed   uint64
}

// rocketGas is the plume of a cluster, or the part of it between from
// and upto metres aft of the frame's origin. One medium holds every
// jet, so that neighbours merge into one stream aft as they widen and
// do not double their brightness where they cross.
type rocketGas struct {
	look       plumeLook
	jets       []jet
	pressure   float64
	throttle   float64
	from, upto float64
	seconds    float64
}

// RocketPlume is the volumes of the plume of a set of nozzles burning
// together. The exits must all face one way. A Throttle of nought is no
// plume at all. Each volume carries its own placement: add them to the
// made thing that has the nozzles, and they stand on them.
//
// The plume is long, opaque or clear, by its propellant; as the air
// thins with altitude it swells into a wide faint bell, grows longer and
// loses its shock diamonds.
func RocketPlume(exits []NozzleExit, thrust Thrust) ([]thing.Volume, error) {
	if err := thrust.check(); err != nil {
		return nil, err
	}
	look := plumeLooks[thrust.Propellant]
	switch {
	case len(exits) == 0 || len(exits) > plumeMostNozzles:
		return nil, fmt.Errorf("%w: %d nozzles", errRocketPlume, len(exits))
	}
	aft := exits[0].Aft.Unit()
	var middle maths.Vec
	for _, exit := range exits {
		if !(exit.Radius > 0) || math.IsInf(exit.Radius, 1) ||
			!burnFinite(exit.At.Len()) || !(exit.Aft.Unit().Dot(aft) > .999) {
			return nil, fmt.Errorf("%w: a nozzle of radius %v at %v facing %v",
				errRocketPlume, exit.Radius, exit.At, exit.Aft)
		}
		middle = middle.Add(exit.At.Scale(1 / float64(len(exits))))
	}
	if thrust.Throttle == 0 {
		return nil, nil
	}
	frame := maths.NewSubspace(middle, aftFrom(aft), 1)
	gas := rocketGas{look: look, throttle: thrust.Throttle,
		pressure: math.Exp(-thrust.Altitude / plumeScaleHeight)}
	widest, longest, first := 0.0, 0.0, math.Inf(1)
	for index, exit := range exits {
		local := frame.In(exit.At)
		one := jet{at: local, radius: exit.Radius,
			seed: thrust.Seed + uint64(index)*noise.Golden}
		// thin air lets the gas run on further before it is slowed
		one.length = look.reach * 2 * exit.Radius *
			(1 + .8*(1-gas.pressure)) * (.4 + .6*thrust.Throttle)
		gas.jets = append(gas.jets, one)
		widest = math.Max(widest, exit.Radius)
		longest = math.Max(longest, local.Y+one.length)
		first = math.Min(first, local.Y)
	}
	// a plume not much longer than its near part is one volume: the
	// join of two would show and buy nothing
	split := first + plumeNear*2*widest
	if longest < first+2.5*plumeNear*2*widest {
		split = longest
	}
	var volumes []thing.Volume
	for _, span := range [][2]float64{{first, split}, {split, longest}} {
		if !(span[1] > span[0]) {
			continue
		}
		part := gas
		part.from, part.upto = span[0], span[1]
		volume := thing.NewVolume(part, &thing.Material{Name: "rocket plume",
			Shine: rocketShine{part}})
		volume.Motion = thing.Still(frame)
		volumes = append(volumes, volume)
	}
	return volumes, nil
}

// aftFrom turns local +Y to face aft.
func aftFrom(aft maths.Vec) maths.Orientation {
	axis := maths.YAxis.Cross(aft)
	angle := math.Acos(math.Max(-1, math.Min(1, maths.YAxis.Dot(aft))))
	if axis.Len() < 1e-9 {
		axis = maths.XAxis
	}
	return maths.Rotation(axis.Unit(), angle)
}

// width is a jet's local radius s metres aft of its exit.
func (gas rocketGas) width(one jet, s float64) float64 {
	diameters := s / (2 * one.radius)
	swell := gas.look.bloom * (1 - gas.pressure) *
		(1 - math.Exp(-diameters/3))
	return one.radius * (gas.look.neck + gas.look.spread*diameters + swell)
}

// Bounds encloses every jet's part between from and upto.
func (gas rocketGas) Bounds() maths.Box {
	box := maths.EmptyBounds()
	for _, one := range gas.jets {
		low := math.Max(gas.from, one.at.Y)
		high := math.Min(gas.upto, one.at.Y+one.length)
		if !(high > low) {
			continue
		}
		out := plumeWidest * gas.width(one, high-one.at.Y)
		box = enclosing(box, maths.NewBox(
			maths.V(one.at.X-out, low, one.at.Z-out),
			maths.V(one.at.X+out, high, one.at.Z+out)))
	}
	return box
}

// Finest asks for a grid of cells a third of the narrowest exit's
// radius, as far as the renderer will give one.
func (gas rocketGas) Finest() float64 {
	finest := math.Inf(1)
	for _, one := range gas.jets {
		finest = math.Min(finest, one.radius*.6)
	}
	return finest
}

// Tick is the plume at a time.
func (gas rocketGas) Tick(at time.Duration) medium.Medium {
	gas.seconds = at.Seconds()
	return gas
}

// Density is how thick the gas is at a place.
func (gas rocketGas) Density(point maths.Vec) float64 {
	thick, _ := gas.at(point)
	return thick
}

// rocketShine is the light of the gas, asked place by place.
type rocketShine struct{ gas rocketGas }

// At is the light a thick path of the gas at a place shows.
func (shine rocketShine) At(point maths.Vec) maths.Light {
	_, light := shine.gas.at(point)
	return light
}

// Tick is the light at a time.
func (shine rocketShine) Tick(at time.Duration) texture.Texture {
	shine.gas.seconds = at.Seconds()
	return shine
}

// at is the thickness and the light of the gas at a place: the sum of
// the jets' thicknesses, and their lights weighed by them.
func (gas rocketGas) at(point maths.Vec) (float64, maths.Light) {
	if point.Y < gas.from || point.Y > gas.upto {
		return 0, maths.Light{}
	}
	total := 0.0
	var light maths.Light
	for _, one := range gas.jets {
		thick, colour := gas.stream(one, point)
		if thick <= 0 {
			continue
		}
		total += thick
		light = light.Add(colour.Scale(thick))
	}
	if total <= 0 {
		return 0, maths.Light{}
	}
	return total, light.Scale(1 / total)
}

// jetPoint is one place as one jet sees it.
type jetPoint struct {
	one  jet
	from maths.Vec // from the middle of the exit, in the plume's frame
	// s is the way aft of the exit in metres, diameters the same in
	// exit diameters, u its share of the length, and off the way from
	// the axis in local radii, roughened by lump, the churn there.
	s, diameters, u, off, lump, deep float64
}

// noiseAt is the gas's own noise at a place, its lumps across and along
// so many exit radii, carried aft at so many radii a second.
func (gas rocketGas) noiseAt(at jetPoint, which uint64, across, along,
	speed float64, octaves int) float64 {
	wide := across * at.one.radius
	return noise.Fractal(at.one.seed+which, at.from.X/wide,
		(at.s-speed*at.one.radius*gas.seconds)/(along*at.one.radius),
		at.from.Z/wide, octaves)
}

// stream is one jet's thickness and light at a place.
func (gas rocketGas) stream(one jet, point maths.Vec) (float64,
	maths.Light) {
	at := jetPoint{one: one, from: point.Sub(one.at), s: point.Y - one.at.Y}
	if at.s < 0 || at.s >= one.length {
		return 0, maths.Light{}
	}
	width := gas.width(one, at.s)
	at.off = math.Hypot(at.from.X, at.from.Z) / width
	if at.off >= plumeWidest {
		return 0, maths.Light{}
	}
	at.u, at.diameters = at.s/one.length, at.s/(2*one.radius)
	// lumps a nozzle radius across, drawn out along the flow and
	// deeper the further they have come; thin air carries the gas off
	// smooth, having little for it to tumble in
	at.lump = math.Max(-1, math.Min(1,
		2.2*gas.noiseAt(at, 0, 1.1, 2.6, 40, 3)))
	at.deep = gas.look.churn * math.Min(1, .15+2*at.u) *
		(.3 + .7*gas.pressure)
	at.off *= 1 - .4*at.deep*at.lump

	edge := math.Exp(-math.Pow(at.off, 2*gas.look.flat))
	thick := gas.body(at, width) * edge
	colour := gas.flame(at)
	thick, colour = gas.collar(at, thick, colour)
	colour = gas.sooted(at, colour)
	thick, colour = gas.diamonds(at, edge, thick, colour)
	return gas.aired(at, thick, colour)
}

// body is how thick the jet's middle is: thinner as it widens and
// toward its end.
func (gas rocketGas) body(at jetPoint, width float64) float64 {
	look := gas.look
	// the end is torn and not a dome: great slow rolls, a few widths
	// across, carry one side further than another
	tear := gas.noiseAt(at, 2, 3.5, 6, 18, 3)
	worn := math.Max(0, math.Min(.999,
		at.u*(1+look.churn*at.u*1.4*tear)))
	dilute := math.Pow(at.one.radius/math.Max(width, at.one.radius), .9)
	return look.thick / (2 * at.one.radius) * dilute *
		math.Pow(1-worn, look.fade) * math.Max(0, 1+.7*at.deep*at.lump)
}

// flame is the gas's own light: by how far it has come, and cooler at
// the rim than in the heart.
func (gas rocketGas) flame(at jetPoint) maths.Light {
	look := gas.look
	colour := blend(look.mouth, look.body, plumeRise(at.u/.22))
	colour = blend(colour, look.tail, plumeRise((at.u-.18)/.6))
	return blend(colour, look.tail, .65*plumeRise((at.off-.45)/.8))
}

// collar lays the dark unburnt gas round the flame by the mouth, ragged
// and in streaks drawn out along the flow.
func (gas rocketGas) collar(at jetPoint, thick float64,
	colour maths.Light) (float64, maths.Light) {
	if !(gas.look.collar > 0) {
		return thick, colour
	}
	dark := (1 - plumeRise(at.diameters/gas.look.collar)) *
		plumeRise((at.off-.3)/.45)
	dark *= math.Max(0, math.Min(1,
		1+2.5*gas.noiseAt(at, 3, .35, 3, 30, 2)))
	return thick * (1 + 5*dark),
		blend(colour, maths.RGB(.1, .045, .02), .92*dark)
}

// sooted mottles a flame too thick to see through: fine streaks near the
// mouth, and aft great rolls of soot, bright and dark.
func (gas rocketGas) sooted(at jetPoint, colour maths.Light) maths.Light {
	soot := gas.look.soot
	if !(soot > 0) {
		return colour
	}
	streak := gas.noiseAt(at, 4, .45, 6, 40, 2)
	colour = colour.Scale(math.Max(.3, 1+1.4*soot*(1-at.u)*streak))
	depth := soot * plumeRise(.1+at.u/.3)
	patch := math.Max(-1, math.Min(1,
		3*gas.noiseAt(at, 1, 1.76, 2.86, 25, 4)))
	colour = blend(colour, gas.look.tail, .7*depth*math.Max(0, -patch))
	return colour.Scale(1 + .5*depth*patch)
}

// diamonds are the shock cells: the jet leaves at the wrong pressure and
// rings, a bright disc in each cell and a crossing of bright shocks
// between. They fade down the plume and are gone in thin air.
func (gas rocketGas) diamonds(at jetPoint, edge, thick float64,
	colour maths.Light) (float64, maths.Light) {
	strength := gas.look.shock * gas.pressure * gas.pressure
	if !(strength > 0) {
		return thick, colour
	}
	cell := gas.look.cell * 2 * at.one.radius
	along := at.s/cell + .15
	ring := math.Floor(along)
	strength *= math.Exp(-ring/2.4) * plumeRise(at.s/(.3*cell))
	// each cell is softer than the one before, as the mixing eats into
	// the jet
	soft := 1 + .35*ring
	from := math.Abs(along - ring - .5)
	round := at.off / gas.look.neck
	disc := math.Exp(-from*from/(.11*.11*soft*soft)) *
		math.Exp(-round*round/(.42*.42))
	cross := round*(1+.25*at.lump) - 1.5*from
	cross = math.Exp(-cross * cross / (.17 * .17 * soft * soft))
	lit := strength * math.Min(1, disc+.4*cross)
	colour = blend(colour, gas.look.disc, lit)
	// the gas between the discs is dimmer, so that they read apart
	colour = colour.Scale(1 - .45*strength*plumeRise((from-.2)/.3))
	return thick + 2*gas.look.thick/(2*at.one.radius)*lit*edge, colour
}

// aired is what the height does to the thickness and the light. With no
// air to go on burning in, the flame is short and the rest a thin grey
// veil, pale blue at the mouth where only the hot gas glows.
func (gas rocketGas) aired(at jetPoint, thick float64,
	colour maths.Light) (float64, maths.Light) {
	thin := 1 - gas.pressure
	thick *= math.Pow(1-at.u, 1.8*thin) / (1 + thin*at.diameters/3)
	colour = blend(colour, maths.RGB(.55, .5, .62),
		.8*thin*plumeRise(at.u/.45))
	colour = blend(colour, maths.RGB(1.3, 1.5, 2.2),
		.55*thin*(1-plumeRise(at.diameters/6)))
	bright := (.4 + .6*gas.pressure) * (.35 + .65*gas.throttle)
	return thick * (.22 + .78*gas.pressure), colour.Scale(bright)
}

// blend is the light the share of the way from first to last.
func blend(first, last maths.Light, share float64) maths.Light {
	return first.Scale(1 - share).Add(last.Scale(share))
}

// plumeRise goes smoothly from nought to one as share does.
func plumeRise(share float64) float64 {
	share = math.Max(0, math.Min(1, share))
	return share * share * (3 - 2*share)
}
