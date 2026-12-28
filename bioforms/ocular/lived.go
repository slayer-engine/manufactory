package ocular

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// LivedSpec is an eye that has been used: what age, wind and salt do to the
// white of it. Each share runs from zero to one, and zero does nothing.
type LivedSpec struct {
	// Globe is the globe's radius in chart units.
	Globe float64
	// Yellow is how far the white has gone to ivory. Red is how much blood
	// shows in it, thickest at the corners. Ring darkens the limbal ring.
	Yellow, Red, Ring float64
	// Arcus is the pale ring that comes inside the iris's edge with age.
	Arcus float64
	Seed  uint64
}

// Lived is an eye's texture with its age laid over it. It is immutable, and
// may be sampled by many at once.
type Lived struct {
	eye  *Surface
	spec LivedSpec
	net  veinNet
}

// NewLived lays age over an eye's texture.
func NewLived(eye *Surface, spec LivedSpec) (*Lived, error) {
	if eye == nil || !finite(spec.Globe) || !(spec.Globe > eye.spec.Radius) {
		return nil, fmt.Errorf(
			"ocular: a lived eye needs a texture and a globe wider than its iris")
	}
	for _, share := range [...]float64{spec.Yellow, spec.Red, spec.Ring, spec.Arcus} {
		if !unit(share) {
			return nil, fmt.Errorf("ocular: a lived eye's shares lie in [0, 1]")
		}
	}
	return &Lived{eye: eye, spec: spec, net: growVeins(spec)}, nil
}

// The colours age mixes in, as linear reflectance. Picked by eye.
var (
	ivory     = maths.RGB(1, .915, .755)
	flush     = maths.RGB(.985, .72, .64)
	vesselRed = maths.RGB(.80, .27, .22)
	arcusPale = maths.RGB(.40, .41, .41)
	ringShade = maths.RGB(.26, .29, .33)
)

// At gives the eye's reflectance at a point in the chart.
func (lived *Lived) At(point maths.Vec) maths.Light {
	return lived.Within(point, 0)
}

// Within is the eye's reflectance under a pixel footprint.
func (lived *Lived) Within(point maths.Vec, footprint float64) maths.Light {
	colour := lived.eye.Within(point, footprint)
	if !(point.Z > 0) {
		return colour
	}
	spec, limbus := lived.spec, lived.eye.spec.Radius
	reach := math.Hypot(point.X, point.Y)
	rho := reach / limbus
	white := maths.Smooth(.985, 1.06, rho)
	arcus := spec.Arcus * bump((rho-.890)/.045)
	colour = mix(colour, arcusPale, .55*arcus)
	// the ring is dark where the iris goes under the white, and fades out over
	// a millimetre of it, blue gray, since the white is thin there
	ring := spec.Ring * bump((rho-.975)/.055)
	if rho > .975 {
		ring = spec.Ring * bump((rho-.975)/.120)
	}
	colour = colour.Times(mix(maths.RGB(1, 1, 1), ringShade, ring))
	if white == 0 {
		return colour
	}
	polar := math.Asin(min(1, reach/spec.Globe))
	return lived.white(colour, point, polar, white, footprint)
}

// white is the white of the eye at a polar angle from the gaze: ivory, more
// so either side of the iris, pinker as it goes under the lids, and veined.
func (lived *Lived) white(colour maths.Light, point maths.Vec,
	polar, share, footprint float64,
) maths.Light {
	spec := lived.spec
	level := math.Abs(math.Atan2(point.Y, math.Abs(point.X)))
	beside := bump(level/.42) * bump((polar-.66)/.15)
	cloud := noise.Fractal(spec.Seed+5, point.X*420, point.Y*420, point.Z*420, 3)
	age := share * spec.Yellow * (.62 + .55*beside + .30*cloud)
	colour = colour.Times(mix(maths.RGB(1, 1, 1), ivory, min(1, max(0, age))))
	corner := maths.Smooth(.55, 1.15, polar) * (.45 + .55*bump(level/.60))
	blood := share * spec.Red * (.10 + .80*corner + .22*cloud)
	colour = colour.Times(mix(maths.RGB(1, 1, 1), flush, min(1, max(0, blood))))
	vein := share * lived.net.cover(point, polar, footprint)
	return colour.Times(mix(maths.RGB(1, 1, 1), vesselRed, min(1, vein)))
}

// bump is a smooth hump, one at nought and nearly none past two.
func bump(x float64) float64 { return math.Exp(-x * x) }

// A vein net is held flat: the way round the gaze is kept, and the way out
// from it is the polar angle, so that a vein is as wide wherever it runs.
const (
	veinCell   = .05 // of the grid, in radians of the flat map
	veinTrunks = 34  // trunks at full redness
	veinSteps  = 26  // steps a trunk takes
)

// veinLine is one short straight piece of a vein, its half width and how
// strongly it shows.
type veinLine struct {
	ax, ay, bx, by, half, strength float64
}

// veinNet is an eye's veins, and which of them pass near each cell.
type veinNet struct {
	lines []veinLine
	cells map[[2]int][]int32
}

// growVeins grows trunks from both corners toward the iris. They wander,
// fork, thin, and stop short of it.
func growVeins(spec LivedSpec) veinNet {
	net := veinNet{cells: map[[2]int][]int32{}}
	count := int(math.Round(veinTrunks * spec.Red))
	for trunk := range count {
		draw := func(k int64) float64 { return noise.Hash2(spec.Seed+31, int64(trunk), k) }
		side := math.Pi * float64(trunk%2)
		start := veinTip{
			angle: side + 1.5*(draw(0)-.5)*(.35+.65*draw(1)), polar: 1.45,
			half: .0036 + .0058*draw(2)*draw(2), strength: .28 + .62*draw(3),
			left: veinSteps - int(9*draw(4)), seed: spec.Seed + uint64(trunk)*97, forks: 2,
		}
		net.grow(start)
	}
	return net
}

// veinTip is the growing end of a vein.
type veinTip struct {
	angle, polar, half, strength float64
	left, forks                  int
	seed                         uint64
}

// grow runs one vein on from its tip, and its forks.
func (net *veinNet) grow(tip veinTip) {
	const inward, limit = .036, .57 // radians a step, and how near the iris
	for step := range tip.left {
		if tip.polar < limit {
			return
		}
		draw := func(k int64) float64 { return noise.Hash2(tip.seed, int64(step), k) }
		sway := noise.Gradient(tip.seed+3, .55*float64(step), .5, .5)
		next := tip
		next.polar -= inward * (.45 + .9*draw(1))
		next.angle += (.17*sway + .10*(draw(2)-.5)) / max(.4, tip.polar)
		next.half *= .962
		next.strength *= .975
		net.add(tip, next)
		if tip.forks > 0 && draw(3) < .13 {
			branch := next
			branch.angle += .05 * math.Copysign(1, draw(4)-.5)
			branch.half, branch.forks = .62*next.half, tip.forks-1
			branch.left, branch.seed = tip.left-step, tip.seed+uint64(step)*13+7
			net.grow(branch)
		}
		tip = next
	}
}

// add keeps one piece of vein, in every cell it may show in.
func (net *veinNet) add(from, to veinTip) {
	ax, ay := from.polar*math.Cos(from.angle), from.polar*math.Sin(from.angle)
	bx, by := to.polar*math.Cos(to.angle), to.polar*math.Sin(to.angle)
	index := int32(len(net.lines))
	net.lines = append(net.lines, veinLine{ax: ax, ay: ay, bx: bx, by: by,
		half: from.half, strength: from.strength})
	room := 3 * from.half
	for x := cellOf(min(ax, bx) - room); x <= cellOf(max(ax, bx)+room); x++ {
		for y := cellOf(min(ay, by) - room); y <= cellOf(max(ay, by)+room); y++ {
			net.cells[[2]int{x, y}] = append(net.cells[[2]int{x, y}], index)
		}
	}
}

// cellOf is the grid cell a flat coordinate falls in.
func cellOf(at float64) int { return int(math.Floor(at / veinCell)) }

// cover is how much of a vein is at a point, its edges soft. One narrower
// than the pixel is fainter by as much.
func (net *veinNet) cover(point maths.Vec, polar, footprint float64) float64 {
	flat := math.Hypot(point.X, point.Y)
	if flat == 0 {
		return 0
	}
	x, y := polar*point.X/flat, polar*point.Y/flat
	pixel := .5 * footprint / flat * math.Sin(polar)
	var most float64
	for _, index := range net.cells[[2]int{cellOf(x), cellOf(y)}] {
		line := net.lines[index]
		half := math.Hypot(line.half, pixel)
		away := line.away(x, y) / half
		most = max(most, line.strength*line.half/half*(1-maths.Smooth(.35, 1.9, away)))
	}
	return most
}

// away is how far a flat place is from the piece of vein.
func (line veinLine) away(x, y float64) float64 {
	dx, dy := line.bx-line.ax, line.by-line.ay
	along := 0.0
	if long := dx*dx + dy*dy; long > 0 {
		along = min(1, max(0, ((x-line.ax)*dx+(y-line.ay)*dy)/long))
	}
	return math.Hypot(x-line.ax-along*dx, y-line.ay-along*dy)
}
