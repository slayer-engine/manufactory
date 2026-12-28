package briar

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// step is one ring of a band's section: how far out, how far along its
// axis, and whether the raised work covers it.
type step struct {
	out, up float64
	worked  bool
}

// band is a gold band: its section turned about its axis, with the work on
// the outside of it.
type band struct {
	section    []step
	around     int
	foot, tall float64 // where the worked belt starts and how high it is
	raise      float64 // m the work stands at its most
	art        chasing
}

// turned is the band's skin about an axis along Y, and each place's share of
// the work's height there, one where there is no work to tarnish.
func (gold band) turned() (sheet, []float64) {
	var rows [][]maths.Vec
	var shares []float64
	for _, at := range gold.section {
		places := ring(at.out, at.up, gold.around, nil)
		for k, p := range places {
			share := 1.0
			if at.worked {
				run := gold.art.girth * float64(k) / float64(gold.around)
				share = gold.art.height(run, at.up-gold.foot)
				grow := 1 + share*gold.raise/math.Hypot(p.X, p.Z)
				places[k] = maths.V(p.X*grow, p.Y, p.Z*grow)
			}
			shares = append(shares, share)
		}
		rows = append(rows, places)
	}
	return stitch(rows, true), shares
}

// hollow is the share of the work's height under which gold stays tarnished.
const hollow = .20

// tarnished says whether a face lies down in the work.
func tarnished(shares []float64) func([3]int) bool {
	return func(face [3]int) bool {
		return shares[face[0]]+shares[face[1]]+shares[face[2]] < 3*hollow
	}
}

// Fineness of the bands' meshes, and the rows of each part of a section.
const (
	rimAround   = 960
	shankAround = 480
	beltRows    = 110
	lipRows     = 10
)

// lip is a rounded bead around a band's edge: from one height to another,
// standing proud of the surface under it.
func lip(under func(float64) float64, from, to, proud float64) []step {
	steps := make([]step, lipRows+1)
	for i := range steps {
		share := float64(i) / lipRows
		up := from + (to-from)*share
		steps[i] = step{out: under(up) + proud*math.Sin(math.Pi*share), up: up}
	}
	return steps
}

// belt is the rows the work is cut into.
func belt(under func(float64) float64, from, to float64) []step {
	steps := make([]step, beltRows+1)
	for i := range steps {
		up := from + (to-from)*float64(i)/beltRows
		steps[i] = step{out: under(up), up: up, worked: true}
	}
	return steps
}

// The rim band, as shares of the bowl's height, and in metres; picked.
const (
	rimFoot     = .62   // of the bowl's height, the band's lower edge
	rimShoulder = .945  // of the bowl's height, where its top turns in
	rimLip      = .0019 // m, the height of the foot and top beads
	rimProud    = .0010 // m the band stands off the wood
	rimBelly    = .0009 // m more at its middle
	rimRaise    = .0016 // m the work stands
	rimWall     = .0006 // m the band's inner wall is let into the wood
	rimUnits    = 9
)

// rim is the deep band round the top of the bowl.
func rim(spec Spec, seed uint64) band {
	line := profile(spec)
	foot, shoulder := rimFoot*spec.BowlHeight, rimShoulder*spec.BowlHeight
	under := func(up float64) float64 {
		share := (up - foot) / (shoulder - foot)
		share = min(max(share, 0), 1)
		return widthAt(line, up) + rimProud + rimBelly*math.Sin(math.Pi*share)
	}
	section := lip(under, foot, foot+rimLip, rimProud*.7)
	section = append(section, belt(under, foot+rimLip+.0002,
		shoulder-rimLip-.0002)...)
	section = append(section, lip(under, shoulder-rimLip, shoulder, rimProud*.7)...)
	section = append(section, rimTop(spec, under(shoulder), foot, line)...)
	tall := shoulder - foot - 2*rimLip
	return band{section: section, around: rimAround, foot: foot + rimLip,
		tall: tall, raise: rimRaise, art: chasing{seed: seed, units: rimUnits,
			girth: 2 * math.Pi * under((foot+shoulder)/2), tall: tall,
			wear: spec.Wear}}
}

// rimTop is the flat lip over the wood's rim and the hidden wall back down.
func rimTop(spec Spec, edge, foot float64, line []flat) []step {
	top := spec.BowlHeight
	mouth := boreShare*spec.BowlWidth/2 + .0006
	inner := func(up float64) float64 { return widthAt(line, up) - rimWall }
	mid := foot + (woodTop*top-foot)/2
	return []step{
		{out: edge - .0008, up: top - .0012}, {out: edge - .0022, up: top},
		{out: mouth + .0012, up: top}, {out: mouth, up: top - .0006},
		{out: mouth, up: woodTop*top - .0012},
		{out: inner(woodTop*top - .002), up: woodTop*top - .002},
		{out: inner(mid), up: mid}, {out: inner(foot), up: foot + .0001},
	}
}

// The band between shank and stem, in metres along the shank; picked.
const (
	collarHalf  = .0076 // half its length
	collarProud = .0016 // m it stands off the wood
	collarBelly = .0007
	collarRaise = .0012
	collarUnits = 3
)

// collar is the band where the shank meets the stem, about its own middle.
func collar(spec Spec, seed uint64) band {
	radius := jointRadius * spec.BowlWidth
	under := func(up float64) float64 {
		share := min(max(up/(2*collarHalf)+.5, 0), 1)
		return radius + collarProud + collarBelly*math.Sin(math.Pi*share)
	}
	low, high := -collarHalf, collarHalf
	section := lip(under, low, low+rimLip, collarProud*.6)
	section = append(section, belt(under, low+rimLip+.0002,
		high-rimLip-.0002)...)
	section = append(section, lip(under, high-rimLip, high, collarProud*.6)...)
	section = append(section, step{out: radius - .0012, up: high},
		step{out: radius - .0012, up: low})
	tall := 2 * (collarHalf - rimLip)
	return band{section: section, around: shankAround, foot: low + rimLip,
		tall: tall, raise: collarRaise, art: chasing{seed: seed + 1,
			units: collarUnits, girth: 2 * math.Pi * under(0), tall: tall,
			wear: spec.Wear}}
}

// seated puts a skin turned about Y onto the shank at the joint.
func (at layout) seated(made sheet) sheet {
	side := maths.XAxis
	across := side.Cross(at.rise)
	return made.moved(func(p maths.Vec) maths.Vec {
		return at.joint.Add(side.Scale(p.X)).Add(at.rise.Scale(p.Y)).
			Add(across.Scale(p.Z)).Sub(at.button)
	})
}
