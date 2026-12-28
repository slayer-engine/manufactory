package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A spiral stair is one part: a newel, wooden treads that turn round it as they
// rise, and a brass rail outside them. It stands on y nought about its own y
// axis, and goes up the way that turns z toward x. The rail may stop where one
// steps off, and under a deck it does not go through.

// vehicleSpiral is a spiral stair by its numbers.
type vehicleSpiral struct {
	// Rise is from the floor to the floor it goes to, in Risers steps up. The
	// last of them is on to that floor, so there is one tread fewer.
	Rise   float64 `yaml:"rise"`
	Risers int     `yaml:"risers"`
	// Radius is a tread's, from the middle, and Newel the post's.
	Radius float64 `yaml:"radius"`
	Newel  float64 `yaml:"newel"`
	// FromDeg is which way the first tread lies, from z toward x, and StepDeg
	// how much further round each next one is.
	FromDeg float64 `yaml:"from-deg"`
	StepDeg float64 `yaml:"step-deg"`
	// Thick is a tread's thickness.
	Thick float64 `yaml:"thick"`
	// Rail is how high the hand rail is over a tread, and Under the highest it
	// may go, as under a deck. Nought under is no such thing.
	Rail  float64 `yaml:"rail"`
	Under float64 `yaml:"under"`
	// Landing is the tread one steps off half way, where the rail is open.
	// Nought is none.
	Landing int `yaml:"landing"`
}

// How a spiral stair is made, in metres; picked, after iron ones in ships and
// libraries.
const (
	spiralHead    = 1.95 // the least from a tread to the one over it
	spiralInner   = .040 // half a tread's width at the newel
	spiralLap     = 1.5  // degrees a tread goes past its own share each side
	spiralBevel   = .005 // the edge taken off it
	spiralArc     = 14   // flats round its outer edge
	spiralIn      = .025 // the rail is in from the treads' ends
	spiralPost    = .008 // a baluster's radius
	spiralHand    = .022 // the hand rail's
	spiralGap     = .55  // of a tread, either side of a landing, has no rail
	spiralAlong   = 16   // places on the rail to a tread
	spiralNosing  = .014 // the brass on a tread's edge
	spiralCrown   = .16  // how far the newel goes on over the last tread
	spiralCollar  = .060 // how deep a tread's collar is
	spiralKnob    = 2.55 // the newel's knob, of its radius
	spiralOutside = .030 // how far the rail and its knobs stand out
)

// spiralOak is the treads' wood, which is the bookcases'.
var spiralOak = maths.RGB(.36, .115, .034)

// treads is how many of them there are.
func (made vehicleSpiral) treads() int { return made.Risers - 1 }

// at is how high a place on the stair is and which way it lies, in radians,
// counted in treads: one is the middle of the first.
func (made vehicleSpiral) at(tread float64) (high, turn float64) {
	return made.Rise * tread / float64(made.Risers),
		(made.FromDeg + made.StepDeg*(tread-1)) * maths.Degree
}

// place is a place so far out from the newel's middle at a turn.
func (made vehicleSpiral) place(out, high, turn float64) maths.Vec {
	return maths.V(out*math.Sin(turn), high, out*math.Cos(turn))
}

// sound says whether it can be made.
func (made vehicleSpiral) sound() bool {
	return vehicleDims(made.Rise, made.Radius, made.Newel, made.Thick) &&
		made.Risers >= 3 && made.Risers <= 100 && made.Newel >= .02 &&
		made.Radius > 4*made.Newel && made.Radius < 5 &&
		made.StepDeg >= 8 && made.StepDeg <= 45 &&
		vehicleValues([]float64{made.FromDeg}, 360) &&
		made.Thick < made.Rise/float64(made.Risers) &&
		made.Rail >= 0 && made.Rail < 2 && made.Under >= 0 &&
		made.Landing >= 0 && made.Landing <= made.treads()
}

// checkSpiral refuses a stair that cannot be made, or that one would hit one's
// head on.
func (spec vehiclePartSpec) checkSpiral() (maths.Box, error) {
	if spec.Spiral == nil || !spec.Spiral.sound() {
		return maths.Box{}, fmt.Errorf("spiral-stair requires spiral: a rise, " +
			"3 to 100 risers, a radius over four times its newel's, a step-deg " +
			"of 8 to 45 and a thick less than one riser")
	}
	made := *spec.Spiral
	round := 360 / made.StepDeg
	if head := round*made.Rise/float64(made.Risers) - made.Thick; head < spiralHead &&
		float64(made.treads()) > round {
		return maths.Box{}, fmt.Errorf("one hits one's head on the spiral "+
			"stair: %.2f m from a tread to the one over it, and %.2f is the "+
			"least", head, spiralHead)
	}
	last, _ := made.at(float64(made.treads()))
	knob := spiralKnob * made.Newel
	top := last + max(made.Rail+2*spiralHand, spiralCrown+knob)
	if made.Under > 0 {
		top = max(made.Under, last+knob)
	}
	wide := made.Radius + spiralOutside
	return maths.NewBox(maths.V(-wide, 0, -wide), maths.V(wide, top, wide)), nil
}

// spiral draws the stair.
func (spec vehiclePartSpec) spiral(b *showcaseBuild) error {
	made := *spec.Spiral
	if err := spec.spiralTreads(b); err != nil {
		return err
	}
	made.newel(b)
	made.balusters(b)
	made.hands(b)
	return nil
}

// spiralTreads draws one tread as often as there are treads, each of its own
// plank, with a brass nosing and a collar on the newel.
func (spec vehiclePartSpec) spiralTreads(b *showcaseBuild) error {
	made := *spec.Spiral
	corners, faces := made.tread()
	one, err := mesh.New(corners, faces, nil, true)
	if err != nil {
		return fmt.Errorf("a spiral stair's tread: %w", err)
	}
	nosing := made.nosing()
	r := made.Newel
	collar := vehiclePartSpec{Outline: [][2]float64{{r - .002, 0},
		{r + .024, 0}, {r + .028, .006}, {r + .028, spiralCollar - .006},
		{r + .024, spiralCollar}, {r - .002, spiralCollar}}}.turned()
	for k := 1; k <= made.treads(); k++ {
		high, turn := made.at(float64(k))
		frame := maths.NewSubspace(maths.V(0, high, 0),
			maths.Rotation(maths.YAxis, turn), 1)
		b.object.native = append(b.object.native, thing.Thing{Shape: one,
			Motion: thing.Still(frame), Material: &thing.Material{
				Name:   fmt.Sprintf("tread %d of a stair, %d", k, spec.Seed),
				Colour: spiralOak, Gloss: .55, Index: 1.5, Satin: .30,
				Texture: weathering.Timber{Base: spiralOak, Along: maths.ZAxis,
					Across: maths.XAxis, Seed: spec.Seed*131 + uint64(k)}}})
		b.add(boxShape(spiralNosing, .005, made.edge()), nosing.Within(frame),
			showcasePolishedBrass)
		b.add(collar, maths.NewSubspace(maths.V(0,
			high-made.Thick-.010, 0), maths.Identity, 1), showcaseAgedBrass)
	}
	return nil
}

// half is half a tread's turn, with its lap.
func (made vehicleSpiral) half() float64 {
	return (made.StepDeg/2 + spiralLap) * maths.Degree
}

// edge is how long the brass on a tread's leading edge is.
func (made vehicleSpiral) edge() float64 {
	return (made.Radius - made.Newel) * .92
}

// nosing is where the brass goes on a tread, in the tread's own space: just in
// from the edge one meets going up.
func (made vehicleSpiral) nosing() maths.Subspace {
	near := maths.V(-spiralInner, 0, made.Newel)
	far := maths.V(-made.Radius*math.Sin(made.half()), 0,
		made.Radius*math.Cos(made.half()))
	way := far.Sub(near).Unit()
	in := maths.V(way.Z, 0, -way.X).Scale(spiralBevel + spiralNosing/2)
	at := near.Add(far).Scale(.5).Add(in)
	return maths.NewSubspace(maths.V(at.X, -.0035, at.Z),
		maths.Rotation(maths.YAxis, math.Atan2(way.X, way.Z)), 1)
}

// outline is a tread from over it, once round: narrow at the newel and round at
// its outer edge.
func (made vehicleSpiral) outline() []maths.Vec {
	half := made.half()
	line := []maths.Vec{maths.V(-spiralInner, 0, made.Newel*.6)}
	for i := range spiralArc + 1 {
		turn := half * (2*float64(i)/spiralArc - 1)
		line = append(line, made.place(made.Radius, 0, turn))
	}
	return append(line, maths.V(spiralInner, 0, made.Newel*.6))
}

// tread is a tread's corners and faces: its top is at nought, and its edges are
// taken off over and under.
func (made vehicleSpiral) tread() (corners []maths.Vec, faces [][3]int) {
	line := made.outline()
	middle := maths.V(0, 0, made.Radius*.62)
	n := len(line)
	for _, layer := range [4][2]float64{{0, spiralBevel}, {-spiralBevel, 0},
		{-made.Thick + spiralBevel, 0}, {-made.Thick, spiralBevel}} {
		for _, at := range line {
			at = at.Add(middle.Sub(at).Unit().Scale(layer[1]))
			corners = append(corners, maths.V(at.X, layer[0], at.Z))
		}
	}
	corners = append(corners, middle, maths.V(0, -made.Thick, middle.Z))
	for i := range n {
		next := (i + 1) % n
		faces = append(faces, [3]int{4 * n, i, next},
			[3]int{4*n + 1, 3*n + next, 3*n + i})
		for layer := range 3 {
			up, down := layer*n, (layer+1)*n
			faces = append(faces, [3]int{up + i, down + i, up + next},
				[3]int{up + next, down + i, down + next})
		}
	}
	return corners, faces
}

// newel is the post, its foot and the knob on its head.
func (made vehicleSpiral) newel(b *showcaseBuild) {
	last, _ := made.at(float64(made.treads()))
	r, top := made.Newel, last+spiralCrown
	if made.Under > 0 {
		top = max(min(top, made.Under-spiralKnob*r-spiralBevel), last)
	}
	b.add(vehiclePartSpec{Outline: [][2]float64{{0, 0}, {r, 0}, {r, top},
		{0, top}}}.turned(), maths.Local(), showcaseAgedBrass)
	b.add(vehiclePartSpec{Outline: [][2]float64{{r - .002, 0}, {r + .085, 0},
		{r + .085, .014}, {r + .075, .021}, {r + .018, .026}, {r + .013, .070},
		{r - .002, .070}}}.turned(), maths.Local(), showcaseAgedBrass)
	b.add(vehiclePartSpec{Outline: [][2]float64{{0, 0}, {1.18 * r, 0},
		{1.24 * r, .10 * r}, {1.18 * r, .30 * r}, {.62 * r, .52 * r},
		{.98 * r, 1.05 * r}, {1.10 * r, 1.55 * r}, {.92 * r, 2.10 * r},
		{.48 * r, 2.45 * r}, {0, spiralKnob * r}}}.turned(),
		maths.NewSubspace(maths.V(0, top, 0), maths.Identity, 1),
		showcasePolishedBrass)
}

// railed says whether there is a rail at a place on the stair, counted in
// treads, and how high it is there.
func (made vehicleSpiral) railed(tread float64) (high float64, has bool) {
	high, _ = made.at(tread)
	high += made.Rail
	open := made.Landing > 0 &&
		math.Abs(tread-float64(made.Landing)) < spiralGap
	return high, made.Rail > 0 && !open &&
		(made.Under == 0 || high <= made.Under-2*spiralHand)
}

// balusters are two to a tread, with a knop on each.
func (made vehicleSpiral) balusters(b *showcaseBuild) {
	r := spiralPost
	knop := vehiclePartSpec{Outline: [][2]float64{{r - .001, 0}, {r + .006, .006},
		{r + .011, .022}, {r + .006, .038}, {r - .001, .044}}}.turned()
	out := made.Radius - spiralIn
	for k := range 2 * made.treads() {
		tread := float64(k/2+1) + .5*float64(k%2) - .25
		high, has := made.railed(tread)
		if !has {
			continue
		}
		_, turn := made.at(tread)
		foot, _ := made.at(float64(k/2 + 1))
		b.beam(showcaseAgedBrass, r, made.place(out, foot-.01, turn),
			made.place(out, high, turn))
		b.add(knop, maths.NewSubspace(made.place(out, foot+.55*made.Rail, turn),
			maths.Identity, 1), showcasePolishedBrass)
	}
}

// hands are the lengths of hand rail: one, or two with a landing between them.
func (made vehicleSpiral) hands(b *showcaseBuild) {
	var line []maths.Vec
	end := func() {
		if len(line) > 1 {
			b.handRail(line)
		}
		line = nil
	}
	for i := range made.treads()*spiralAlong + 1 {
		tread := .5 + float64(i)/spiralAlong
		high, has := made.railed(tread)
		if !has {
			end()
			continue
		}
		_, turn := made.at(tread)
		line = append(line, made.place(made.Radius-spiralIn, high, turn))
	}
	end()
}

// handRail is one smooth length of wooden rail with a brass knob on each end.
func (b *showcaseBuild) handRail(line []maths.Vec) {
	const sides = 20
	rings, normals := make([][sides]maths.Vec, len(line)),
		make([][sides]maths.Vec, len(line))
	for i, at := range line {
		way := line[min(i+1, len(line)-1)].Sub(line[max(i-1, 0)]).Unit()
		side := maths.YAxis.Cross(way).Unit()
		up := way.Cross(side)
		for k := range sides {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / sides)
			normals[i][k] = side.Scale(cos).Add(up.Scale(sin))
			rings[i][k] = at.Add(normals[i][k].Scale(spiralHand))
		}
	}
	var skin shell
	for i := range len(line) - 1 {
		for k := range sides {
			next := (k + 1) % sides
			skin.quad([4]maths.Vec{rings[i][k], rings[i+1][k],
				rings[i+1][next], rings[i][next]},
				[4]maths.Vec{normals[i][k], normals[i+1][k],
					normals[i+1][next], normals[i][next]})
		}
	}
	for k := range sides {
		next, last := (k+1)%sides, len(line)-1
		skin.flat(line[0], rings[0][k], rings[0][next], line[0])
		skin.flat(line[last], rings[last][next], rings[last][k], line[last])
	}
	b.add(skin.form(), maths.Local(), showcaseVarnish)
	r := 1.25 * spiralHand
	knob := vehiclePartSpec{Outline: [][2]float64{{0, -r}, {.5 * r, -.87 * r},
		{.87 * r, -.5 * r}, {r, 0}, {.87 * r, .5 * r}, {.5 * r, .87 * r},
		{0, r}}}.turned()
	for _, at := range []maths.Vec{line[0], line[len(line)-1]} {
		b.add(knob, maths.NewSubspace(at, maths.Identity, 1),
			showcasePolishedBrass)
	}
}
