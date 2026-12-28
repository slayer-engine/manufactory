package manufacture

import (
	"errors"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/assembly"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A ship's screw: broad blades cut from a helix about the shaft, on a boss.
//
// Every blade lies on the surface a line sweeps as it turns about local +Z
// and moves along it, one pitch to a turn. So a section near the boss stands
// steep and one near the tip lies almost flat, which is what makes a screw a
// screw and not a ring of paddles.

// vehicleScrewSpec is a screw's shape beyond its size and count of blades.
// Its size is the tip's radius, the boss's radius and the boss's length.
type vehicleScrewSpec struct {
	Pitch float64 `yaml:"pitch-ratio"` // the advance in one turn, in diameters
	Area  float64 `yaml:"area-ratio"`  // the blades' area over the disc's
	Skew  float64 `yaml:"skew-deg"`    // how far the tip trails the root
	Wear  float64 `yaml:"wear"`        // nought is new, one is half a century
}

// screwStation is a section of a blade: its place out from the shaft as a
// share of the tip's radius, its chord as a share of what the area asks, and
// its thickness as a share of the diameter.
type screwStation struct{ at, chord, thick float64 }

// screwBlade is picked, after the broad round blades of merchant screws. No
// drawing was read.
var screwBlade = []screwStation{
	{.10, 1.42, .0480},
	{.20, 1.66, .0366},
	{.30, 1.88, .0324},
	{.40, 2.05, .0282},
	{.50, 2.15, .0240},
	{screwRound, screwBroad, .0190},
	{1.0, 0, .0034},
}

// The blade's grid and its small shapes; picked.
const (
	screwOut    = 72 // sections from root to tip
	screwAcross = 44 // places along one face of a section
	screwCamber = .030
	screwRound  = .62  // where the outline turns in to the tip
	screwBroad  = 2.19 // its chord there, the widest
	screwRoot   = .88  // where a blade begins, inside the boss, of its radius
	screwFillet = .07  // how far out the root's flare runs, of the tip's radius
	screwNicks  = 5    // the notches in a worn blade's leading edge
)

var errScrew = errors.New("a screw needs 2 to 9 blades, a boss inside its " +
	"tips, a pitch of .3 to 2.5 diameters, an area of .2 to 1.2, a skew of " +
	"0 to 90 degrees, and wear of 0 to 1")

// screwBounds checks a screw and gives the box its blades turn in.
func screwBounds(spec vehiclePartSpec) (maths.Box, error) {
	radius, boss, length := spec.Size[0], spec.Size[1], spec.Size[2]
	screw := spec.Screw
	if screw == nil || !vehicleDims(radius, boss, length) ||
		!vehicleValues([]float64{screw.Pitch, screw.Area, screw.Skew,
			screw.Wear}, 90) ||
		boss > radius/2 || spec.Count < 2 || spec.Count > 9 ||
		screw.Pitch < .3 || screw.Pitch > 2.5 || screw.Area < .2 ||
		screw.Area > 1.2 || screw.Skew < 0 || screw.Wear < 0 ||
		screw.Wear > 1 {
		return maths.Box{}, errScrew
	}
	box := vehicleCentred(radius, radius, length/2)
	for blade := range spec.Count {
		points, _ := screwPoints(spec, blade)
		box = geometry.GrowBox(box, points)
	}
	// it spins, so the box holds the whole disc
	return maths.NewBox(maths.V(-radius*math.Sqrt2, -radius*math.Sqrt2,
		box.Min.Z), maths.V(radius*math.Sqrt2, radius*math.Sqrt2,
		box.Max.Z)), nil
}

// screwSection is the blade's chord and thickness, in metres, at a share of
// the radius: eased between stations, and rounded off to nothing at the tip.
func screwSection(spec vehiclePartSpec, at float64) (float64, float64) {
	last := len(screwBlade) - 1
	i := 1
	for i < last && screwBlade[i].at < at {
		i++
	}
	a, b := screwBlade[i-1], screwBlade[i]
	t := (at - a.at) / (b.at - a.at)
	chord := a.chord + (b.chord-a.chord)*t
	if at > screwRound {
		// one curve to the tip, so the outline has no corner in it
		far := math.Min((at-screwRound)/(1-screwRound), 1)
		chord = screwBroad * math.Sqrt(1-math.Pow(far, 2.6))
	}
	wide := 2 * spec.Size[0]
	boss := spec.Size[1] / spec.Size[0]
	flare := math.Max(0, 1-(at-boss)/screwFillet)
	thick := (a.thick + (b.thick-a.thick)*t) * (1 + 1.1*flare*flare)
	return chord * (1 + .10*flare*flare) * spec.Screw.Area /
		float64(spec.Count) * wide, thick * wide
}

// screwWear is what the years have done to a blade at a share of the radius:
// how much of the leading edge is gone, a share of the chord, and how far the
// blade is bent along the shaft, a share of the radius.
func screwWear(spec vehiclePartSpec, blade int, at float64) (gone,
	bent float64) {
	wear := spec.Screw.Wear
	if wear == 0 {
		return 0, 0
	}
	draw := func(use int) float64 {
		return noise.Hash3(spec.Seed, int64(blade), int64(use), 0)
	}
	for nick := range screwNicks {
		deep := draw(3*nick) * draw(3*nick)
		place := .45 + .55*draw(3*nick+1)
		wide := .010 + .030*draw(3*nick+2)
		away := (at - place) / wide
		gone += .34 * deep * math.Exp(-away*away*away*away)
	}
	gone += .012 * math.Abs(noise.Gradient(spec.Seed+uint64(blade), at*38, 0, 0))
	curl := math.Max(0, at-.72) / .28
	return math.Min(wear*gone, .6),
		wear * curl * curl * .16 * (draw(40) - .5)
}

// screwPoints is one blade's skin: closed rings from root to tip, each going
// out along the driving face and home along the back.
func screwPoints(spec vehiclePartSpec, blade int) ([]maths.Vec, [][3]int) {
	radius, boss := spec.Size[0], spec.Size[1]
	turn := spec.Screw.Pitch * 2 * radius / fullTurn // metres to a radian
	first := boss * screwRoot / radius
	rings := make([][]maths.Vec, screwOut+1)
	for i := range rings {
		// sections crowd toward the tip, where the outline turns fastest
		at := first + (.9985-first)*math.Sin(math.Pi/2*float64(i)/screwOut)
		out := at * radius
		chord, thick := screwSection(spec, at)
		gone, bent := screwWear(spec, blade, at)
		slope := math.Atan(turn / out)
		run := math.Max(0, (at-boss/radius)/(1-boss/radius))
		trail := spec.Screw.Skew * math.Pi / 180 * math.Pow(run, 1.7)
		middle := fullTurn*float64(blade)/float64(spec.Count) - trail
		place := func(u, side float64) maths.Vec {
			u = gone + (1-gone)*u // u is nought at the leading edge
			along := (.5 - u) * chord
			// a round nose and a thin tail, on a gently bowed middle line
			half := thick * 5 * (.2969*math.Sqrt(u) - .1260*u - .3516*u*u +
				.2843*u*u*u - .1016*u*u*u*u)
			if gone > .004 { // broken metal ends blunt
				half = math.Max(half, 0)
			}
			lift := chord*screwCamber*4*u*(1-u) + side*half
			angle := middle + (along*math.Cos(slope)-
				lift*math.Sin(slope))/out
			sine, cosine := math.Sincos(angle)
			return maths.V(out*cosine, out*sine,
				turn*(along*math.Cos(slope)/out-trail)+
					lift*math.Cos(slope)+bent*radius)
		}
		ring := make([]maths.Vec, 0, 2*screwAcross)
		for k := range screwAcross {
			ring = append(ring, place(screwSpread(k), 1))
		}
		for k := screwAcross; k > 0; k-- {
			ring = append(ring, place(screwSpread(k), -1))
		}
		rings[i] = ring
	}
	return screwSkin(rings)
}

// screwSpread is place k along a chord, crowded toward both edges.
func screwSpread(k int) float64 {
	return .5 - .5*math.Cos(math.Pi*float64(k)/screwAcross)
}

// screwSkin joins rings into a closed skin, facing outward.
func screwSkin(rings [][]maths.Vec) ([]maths.Vec, [][3]int) {
	n := len(rings[0])
	points, faces := []maths.Vec{}, [][3]int{}
	for r, ring := range rings {
		points = append(points, ring...)
		for k := 0; k < n && r+1 < len(rings); k++ {
			a, b := r*n+k, r*n+(k+1)%n
			faces = append(faces, [3]int{a, a + n, b}, [3]int{b, a + n, b + n})
		}
	}
	for _, end := range []int{0, len(rings) - 1} {
		middle := maths.Vec{}
		for _, p := range rings[end] {
			middle = middle.Add(p.Scale(1 / float64(n)))
		}
		points = append(points, middle)
		for k := range n {
			a, b := end*n+k, end*n+(k+1)%n
			if end > 0 {
				a, b = b, a
			}
			faces = append(faces, [3]int{len(points) - 1, a, b})
		}
	}
	volume := 0.0
	for _, f := range faces {
		volume += points[f[0]].Dot(points[f[1]].Cross(points[f[2]]))
	}
	if volume < 0 {
		for i, f := range faces {
			faces[i] = [3]int{f[0], f[2], f[1]}
		}
	}
	return points, faces
}

// screwBoss is the boss the blades stand on: swelling a little at its middle
// and drawn in at both ends.
func screwBoss(spec vehiclePartSpec) ([]maths.Vec, [][3]int) {
	const along, around = 28, 96
	rings := make([][]maths.Vec, along+1)
	for i := range rings {
		t := 2*float64(i)/along - 1
		out := spec.Size[1] * (1.04 - .10*t*t - .06*math.Pow(t, 8))
		rings[i] = make([]maths.Vec, around)
		for k := range rings[i] {
			sine, cosine := math.Sincos(fullTurn * float64(k) / around)
			rings[i][k] = maths.V(out*cosine, out*sine, t*spec.Size[2]/2)
		}
	}
	return screwSkin(rings)
}

// screw draws the boss and its blades, turning together about local +Z.
func (b *showcaseBuild) screw(role slot, spec vehiclePartSpec, rate float64) {
	motion := thing.PlaceMotion(assembly.Spin{Drive: assembly.Drive{
		Hertz: rate}, Ratio: 1}, maths.Local())
	add := func(points []maths.Vec, faces [][3]int) {
		skin, err := mesh.New(points, faces,
			geometry.UnitNormals(points, faces), true)
		if err != nil {
			b.trouble = err
			return
		}
		b.object.native = append(b.object.native, thing.Thing{Shape: skin,
			Material: b.object.dressed[role], Motion: motion})
	}
	add(screwBoss(spec))
	for blade := range spec.Count {
		add(screwPoints(spec, blade))
	}
}
