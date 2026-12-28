package canids

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/walking"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// collarRow is a collar: a strap of stitched leather that lies on the coat, a
// buckle at the nape, a nameplate riveted to its right side with nothing on it,
// and a ring at the throat with a little vial on it. Lengths are in the breed's
// own, and angles degrees.
type collarRow struct {
	// On is the bone it goes with, At the middle of the neck there, and Way the
	// way through it, from the shoulders to the head: tipped forward, its front
	// hangs low.
	On      string
	At, Way place
	// Wide and Thick are the strap's, and Loose how far off the skin it lies:
	// more than the coat under it is deep.
	Wide, Thick, Loose float64
	Leather, Thread    place
	// Plate is how long the nameplate is, and Aside how far round to his right.
	Plate, Aside float64
	// Ring is how wide the ring is that the vial hangs on, and Vial how long and
	// how thick the vial.
	Ring float64
	Vial [2]float64
	// Clear is how far the vial swings on its ring before it strikes it, Reach
	// how far to his right before it strikes the plate, Damp how soon it is
	// still, and Bounce how much of its speed it keeps when it strikes.
	Clear, Reach, Damp, Bounce float64
}

// checked is why a collar cannot be worn, or nil.
func (row collarRow) checked() error {
	if !(min(row.Wide, row.Thick, row.Loose, row.Plate, row.Ring, row.Vial[0],
		row.Vial[1]) > 0) {
		return errors.New("collar: a size that is not above nought")
	}
	if vec(row.Way).Len() == 0 {
		return errors.New("collar: no way through it")
	}
	return row.charm().Checked()
}

// front is the way to the throat from the middle of the strap.
func (row collarRow) front() maths.Vec {
	return maths.ZAxis.Cross(vec(row.Way)).Neg().Unit()
}

// charm is what the walking rig is told of the vial: it hangs in front of the
// throat, from about where the strap is there.
func (row collarRow) charm() walking.Charm {
	const throat = .115 // from the middle of a dog's neck to its throat
	out := row.front()
	at := vec(row.At).Add(out.Scale(throat))
	return walking.Charm{On: row.On, At: [3]float64{at.X, at.Y, at.Z},
		Out: [3]float64{out.X, out.Y, out.Z}, Ring: row.Ring, Long: row.Vial[0],
		Clear: row.Clear, Plate: row.Reach, Damp: row.Damp, Bounce: row.Bounce}
}

// How a collar slips up the neck toward the ears as the head goes down, and off
// the breast that would come through it: how far, from what steepness of the
// neck, and by what. Chosen, by looking at dogs with their noses on the floor.
const (
	slips    = .10
	slipsAt  = -.55
	slipsAll = .25
)

// neckRound is the furthest the skin of a neck is from its middle, in times the
// middling place of it: anything past that is not neck. Chosen.
const neckRound = 1.3

// How finely a collar is made.
const (
	strapRound  = 96 // places round the neck
	strapEdge   = 14 // corners across the strap, rounded
	strapEven   = 5  // places either side its line is evened over
	neckMost    = .30
	neckSteps   = 24
	neckHalves  = 12
	stitchTurns = 74 // stitches along each edge
	wireRound   = 10 // corners round a wire
	ringTurns   = 28 // places round a ring
)

// strap is a collar's strap where it lies on a posed neck: how far its inner
// side is from the middle of the neck, all round, at its lower edge and at its
// upper.
type strap struct {
	row                      collarRow
	middle, up, front, aside maths.Vec
	inner                    [2][strapRound]float64
}

// strapOn lays the strap on a posed body: out from the middle of the neck to the
// skin, a coat's depth off it, and evened, for leather does not go into every
// dip.
func (row collarRow) strapOn(posed *muscle.Body) (*strap, error) {
	moved, err := posed.Stood.On(row.On, true)
	if err != nil {
		return nil, fmt.Errorf("collar: %w", err)
	}
	made := &strap{row: row, up: moved.Frame.Direction(vec(row.Way).Unit()),
		front: moved.Frame.Direction(row.front())}
	made.aside = moved.Frame.Direction(maths.ZAxis)
	made.middle = moved.Frame.Apply(vec(row.At)).
		Add(made.up.Scale(slips * maths.Smooth(slipsAt, slipsAll, -made.up.Y)))
	for edge := range made.inner {
		from := made.middle.Add(made.up.Scale(row.Wide * (float64(edge) - .5)))
		var skin [strapRound]float64
		for i := range skin {
			skin[i] = depth(posed, from, made.out(turnOf(i)))
		}
		// with the head down the throat is against the breast, and the strap
		// goes into the fold between them and not round the breast
		neck := neckRound * slices.Sorted(slices.Values(skin[:]))[strapRound/2]
		for i := range skin {
			skin[i] = math.Min(skin[i], neck)
		}
		for i := range skin {
			sum, most := 0., 0.
			for k := -strapEven; k <= strapEven; k++ {
				near := skin[(i+k+strapRound)%strapRound]
				sum += near / (2*strapEven + 1)
				most = math.Max(most, near)
			}
			made.inner[edge][i] = (sum+most)/2 + row.Loose
		}
	}
	return made, nil
}

// turnOf is how far round the neck one of the strap's places is, from the
// throat to the animal's right.
func turnOf(i int) float64 { return 2 * math.Pi * float64(i) / strapRound }

// depth is how far the skin is from a place in the flesh, one way.
func depth(posed *muscle.Body, from, way maths.Vec) float64 {
	low, high := 0., neckMost
	for i := 1; i <= neckSteps; i++ {
		at := neckMost * float64(i) / neckSteps
		if posed.Field(from.Add(way.Scale(at))) > 0 {
			high = at
			break
		}
		low = at
	}
	for range neckHalves {
		middle := (low + high) / 2
		if posed.Field(from.Add(way.Scale(middle))) > 0 {
			high = middle
		} else {
			low = middle
		}
	}
	return high
}

// out is the way out from the neck at a turn.
func (on *strap) out(turn float64) maths.Vec {
	return on.front.Scale(math.Cos(turn)).Add(on.aside.Scale(math.Sin(turn)))
}

// at is a place on the strap: how far round, how far across from its lower edge
// at minus one to its upper at one, and how far off its inner side.
func (on *strap) at(turn, across, off float64) maths.Vec {
	place := math.Mod(turn/(2*math.Pi)+2, 1) * strapRound
	i := int(place) % strapRound
	share := place - math.Floor(place)
	next := (i + 1) % strapRound
	edge := func(which int) float64 {
		return on.inner[which][i]*(1-share) + on.inner[which][next]*share
	}
	wide := (across + 1) / 2
	far := edge(0)*(1-wide) + edge(1)*wide + off
	return on.middle.Add(on.up.Scale(across * on.row.Wide / 2)).
		Add(on.out(turn).Scale(far))
}

// solid gathers shapes into one mesh.
type solid struct {
	corners []maths.Vec
	faces   [][3]int
}

// loft adds a skin over rings of corners, one after another, round again to the
// first or shut at each end, its right side out whichever way the rings go.
func (made *solid) loft(rings [][]maths.Vec, again bool) {
	first, around, had := len(made.corners), len(rings[0]), len(made.faces)
	defer func() {
		if geometry.SignedVolume6(made.corners, made.faces[had:]) < 0 {
			geometry.ReverseFaces(made.faces[had:])
		}
	}()
	for _, ring := range rings {
		made.corners = append(made.corners, ring...)
	}
	count := len(rings)
	spans := count - 1
	if again {
		spans = count
	}
	for i := range spans {
		for k := range around {
			a, b := first+i*around+k, first+i*around+(k+1)%around
			c, d := first+(i+1)%count*around+k, first+(i+1)%count*around+(k+1)%around
			made.faces = append(made.faces, [3]int{a, b, c}, [3]int{b, d, c})
		}
	}
	if again {
		return
	}
	end := first + (count-1)*around
	for k := 1; k+1 < around; k++ {
		made.faces = append(made.faces, [3]int{first, first + k + 1, first + k},
			[3]int{end, end + k, end + k + 1})
	}
}

// band is a strip that lies on the strap from one turn to another: how wide it
// is of the strap, from how far off it goes to how far. Its edges are rounded.
func (on *strap) band(from, to float64, steps int, wide, low, high float64, again bool) [][]maths.Vec {
	const square = 3.2 // over two, the sides of an oval go flat
	var rings [][]maths.Vec
	for i := range steps {
		share := float64(i) / float64(steps-1)
		if again {
			share = float64(i) / float64(steps)
		}
		ring := make([]maths.Vec, strapEdge)
		for k := range ring {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / strapEdge)
			flat := math.Pow(math.Pow(math.Abs(sin), square)+
				math.Pow(math.Abs(cos), square), -1/square)
			ring[k] = on.at(from+(to-from)*share, wide*cos*flat,
				(low+high)/2+(high-low)/2*sin*flat)
		}
		rings = append(rings, ring)
	}
	return rings
}

// wire adds a round wire along a line, or round a ring where it comes again.
func (made *solid) wire(line []maths.Vec, thick float64, again bool) {
	var rings [][]maths.Vec
	last := len(line) - 1
	side := maths.V(.31, .2, .93)
	for i, at := range line {
		before, after := line[max(i-1, 0)], line[min(i+1, last)]
		if again {
			before, after = line[(i+last)%(last+1)], line[(i+1)%(last+1)]
		}
		way := after.Sub(before).Unit()
		side = side.Sub(way.Scale(side.Dot(way))).Unit()
		up := way.Cross(side)
		ring := make([]maths.Vec, wireRound)
		for k := range ring {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / wireRound)
			ring[k] = at.Add(side.Scale(thick * cos)).Add(up.Scale(thick * sin))
		}
		rings = append(rings, ring)
	}
	made.loft(rings, again)
}

// hoop adds a ring of wire about a middle, in the plane of two ways.
func (made *solid) hoop(middle, one, other maths.Vec, wide, thick float64) {
	line := make([]maths.Vec, ringTurns)
	for i := range line {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / ringTurns)
		line[i] = middle.Add(one.Scale(wide * cos)).Add(other.Scale(wide * sin))
	}
	made.wire(line, thick, true)
}

// turned adds a shape turned about a line: how thick it is at each place along
// it, both in lengths.
func (made *solid) turned(from, way maths.Vec, shape [][2]float64) {
	side := way.Cross(maths.V(.31, .2, .93)).Unit()
	up := way.Cross(side)
	var rings [][]maths.Vec
	for _, each := range shape {
		ring := make([]maths.Vec, ringTurns)
		for k := range ring {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / ringTurns)
			ring[k] = from.Add(way.Scale(each[0])).
				Add(side.Scale(each[1] * cos)).Add(up.Scale(each[1] * sin))
		}
		rings = append(rings, ring)
	}
	made.loft(rings, false)
}

// part is the shape as a part of a material.
func (made solid) part(of *thing.Material) (thing.Thing, error) {
	shape, err := mesh.New(made.corners, made.faces,
		geometry.AreaNormals(made.corners, made.faces), true)
	if err != nil {
		return thing.Thing{}, fmt.Errorf("%s: %w", of.Name, err)
	}
	return thing.Thing{Shape: shape, Material: of}, nil
}

// The collar's metals. The brass is 70 parts copper to 30 of zinc: n and k at
// 610, 550 and 470 nm, from M. R. Querry, CRDC-CR-85034 (1985). A stainless
// steel is what its skin is, chromium: P. B. Johnson and R. W. Christy, Phys.
// Rev. B 9, 5056 (1974), at 617, 549 and 471 nm. How polished is by eye.
func collarMetals() (steel, brass *thing.Material) {
	steel = &thing.Material{Name: "collar steel", Colour: maths.RGB(.3, .3, .31),
		Metal: &thing.Metal{N: [3]float64{3.17, 3.18, 2.51},
			K: [3]float64{3.30, 3.33, 3.24}}, Gloss: .95, Satin: .22}
	brass = &thing.Material{Name: "collar brass", Colour: maths.RGB(.30, .19, .06),
		Metal: &thing.Metal{N: [3]float64{.452, .527, .900},
			K: [3]float64{3.345, 2.765, 1.957}}, Gloss: .92, Satin: .26}
	return steel, brass
}

// collar is the parts of a dog's collar on a posed body, the vial as it hangs,
// or none where it wears none.
func (dog Dog) collar(posed *muscle.Body, hangs walking.Hanging) ([]thing.Thing, error) {
	if dog.Collar == nil {
		return nil, nil
	}
	row := *dog.Collar
	on, err := row.strapOn(posed)
	if err != nil {
		return nil, err
	}
	var leather, thread, steel, brass solid
	leather.loft(on.band(0, 2*math.Pi, strapRound, 1, 0, row.Thick, true), true)
	on.stitch(&thread)
	on.plate(&brass)
	on.buckle(&steel, &leather)
	on.vial(&steel, hangs)
	silver, gold := collarMetals()
	var parts []thing.Thing
	for _, each := range []struct {
		shape solid
		of    *thing.Material
	}{{leather, &thing.Material{Name: "collar leather",
		Colour: light(row.Leather), Gloss: .7, Index: 1.45, Satin: .40,
		Crinkle: &thing.Crinkle{Size: .007, Slope: .10, Seed: 8}}},
		{thread, &thing.Material{Name: "collar thread",
			Colour: light(row.Thread), Gloss: .3, Index: 1.45, Satin: .55}},
		{steel, silver}, {brass, gold}} {
		part, err := each.shape.part(each.of)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	return parts, nil
}

// stitch sews a line of thread along each edge of the strap.
func (on *strap) stitch(made *solid) {
	const in, thick, long = .74, .0016, .62 // of the strap, lengths, of a stitch
	for _, across := range []float64{-in, in} {
		for i := range stitchTurns {
			from := 2 * math.Pi * float64(i) / stitchTurns
			to := from + 2*math.Pi*long/stitchTurns
			off := on.row.Thick
			made.wire([]maths.Vec{on.at(from, across, off-thick),
				on.at(from*.8+to*.2, across, off+thick*.4),
				on.at(from*.2+to*.8, across, off+thick*.4),
				on.at(to, across, off-thick)}, thick, false)
		}
	}
}

// plate rivets the nameplate to the strap, with nothing written on it.
func (on *strap) plate(made *solid) {
	const wide, thick, steps = .60, .0036, 18
	row := on.row
	middle := row.Aside * maths.Degree
	far := on.at(middle, 0, row.Thick).Sub(on.middle).Len()
	half := row.Plate / 2 / far
	made.loft(on.band(middle-half, middle+half, steps, wide, row.Thick-.001,
		row.Thick+thick, false), false)
	const head, tall, in = .0085, .0045, .82 // of a rivet; in, of the plate
	for _, turn := range []float64{middle - in*half, middle + in*half} {
		made.turned(on.at(turn, 0, row.Thick+thick-.001), on.out(turn),
			[][2]float64{{0, head}, {.3 * tall, head}, {.7 * tall, .8 * head},
				{.95 * tall, .45 * head}, {tall, .1 * head}})
	}
}

// buckle shuts the strap at the nape: a frame, its tongue, and a loop of the
// same leather to keep the end down.
func (on *strap) buckle(steel, leather *solid) {
	const thick, half, over = .0052, .17, 1.22
	off := on.row.Thick + thick*.6
	var frame []maths.Vec
	for i := range ringTurns {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / ringTurns)
		flat := math.Pow(math.Pow(math.Abs(sin), 5)+math.Pow(math.Abs(cos), 5), -.2)
		frame = append(frame, on.at(math.Pi+half*cos*flat, over*sin*flat, off))
	}
	steel.wire(frame, thick, true)
	steel.wire([]maths.Vec{on.at(math.Pi-half, 0, off), on.at(math.Pi, 0, off+thick),
		on.at(math.Pi+half*1.05, 0, off+thick)}, thick*.8, false)
	const keeper, long, deep = .42, .075, .004
	leather.loft(on.band(math.Pi+keeper, math.Pi+keeper+long, 4, 1.08, -.001,
		on.row.Thick+deep, false), false)
}

// vial hangs the vial on its ring, from a loop of wire at the throat.
func (on *strap) vial(made *solid, hangs walking.Hanging) {
	const wire, loop = .0040, .016 // of the loop, how thick and how wide
	row := on.row
	root := on.at(0, -.2, row.Thick)
	drop := on.front.Scale(.55).Add(hangs.Ring.Scale(.85)).Unit()
	var bow []maths.Vec
	for i := range ringTurns/2 + 1 {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / ringTurns)
		bow = append(bow, root.Add(on.aside.Scale(loop*cos)).
			Add(drop.Scale(1.15*loop*sin)))
	}
	made.wire(bow, wire, false)
	low := root.Add(drop.Scale(1.15 * loop))
	round := row.Ring / 2
	middle := low.Add(hangs.Ring.Scale(round - wire))
	made.hoop(middle, hangs.Ring, on.aside.Cross(hangs.Ring).Unit(), round, wire*.62)
	// the vial: an eye, a neck, a cap and a round bottom
	long, thick := row.Vial[0], row.Vial[1]
	top := middle.Add(hangs.Ring.Scale(round))
	eye := .55 * thick
	made.hoop(top.Add(hangs.Thing.Scale(eye*.6)), hangs.Thing,
		hangs.Thing.Cross(hangs.Ring.Cross(on.aside)).Unit(), eye, wire*.5)
	made.turned(top.Add(hangs.Thing.Scale(1.5*eye)), hangs.Thing, [][2]float64{
		{0, .2 * thick}, {.02 * long, .75 * thick}, {.05 * long, .86 * thick},
		{.24 * long, .86 * thick}, {.26 * long, .70 * thick},
		{.29 * long, .70 * thick}, {.31 * long, .96 * thick}, {.34 * long, thick},
		{.80 * long, thick}, {.88 * long, .93 * thick}, {.95 * long, .70 * thick},
		{.985 * long, .40 * thick}, {long, .08 * thick}})
}
