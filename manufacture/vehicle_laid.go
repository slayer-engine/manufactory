package manufacture

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A laid deck is narrow planks sprung to the edge of a hull: each one bent to
// the curve of the covering board outside it, and cut off where it runs into
// the king plank down the middle. Between them is caulking, a little lower
// than the wood, so that it is really there when the light comes across it.

// vehicleLaid is a deck laid on a hull made of rails, in metres.
type vehicleLaid struct {
	// Part is the hull, written above, and Rail its rail at the deck's edge.
	Part string `yaml:"part"`
	Rail string `yaml:"rail"`
	// Ends is where the planking starts and stops along the hull.
	Ends [2]float64 `yaml:"ends"`
	// Plank is how wide one plank is and Seam the caulking between two.
	Plank float64 `yaml:"plank"`
	Seam  float64 `yaml:"seam"`
	// Covering is how wide the board along the edge is, King the one down
	// the middle.
	Covering float64 `yaml:"covering"`
	King     float64 `yaml:"king"`
	// Camber is how much higher the middle is than the edge where the hull
	// is widest, and Lift how far the edge is above the rail.
	Camber float64 `yaml:"camber"`
	Lift   float64 `yaml:"lift"`
	// Toe is the low rail along the edge: how high and how wide.
	Toe [2]float64 `yaml:"toe,omitempty"`
	// Wells are holes in the deck, each [from, to, half its width], with a
	// margin of the covering board's wood round it.
	Wells [][3]float64 `yaml:"wells,omitempty"`
	// Wood is the planks' colour and Trim the boards' round them.
	Wood [3]float64 `yaml:"wood"`
	Trim [3]float64 `yaml:"trim"`
	// Plain is one smooth skin in place of planks, in the part's own finish,
	// its toe rail in the same.
	Plain bool `yaml:"plain,omitempty"`
}

// How a deck is laid, in metres.
const (
	laidStep   = .22  // from one ring along a plank to the next
	laidDeep   = .005 // how far the caulking is under the wood
	laidProud  = .001 // the boards round the planks stand this much over
	laidLong   = 7.2  // a plank, more or less
	laidButt   = .004 // the gap where two planks meet end to end
	laidTones  = 6
	laidMargin = .11 // the board round a well
	laidThin   = .002
	laidTar    = 14 // pieces across the caulking
)

// laidPlan is a deck ready to be asked where it is.
type laidPlan struct {
	vehicleLaid
	edge   geometry.Curve // out and up, along the hull
	most   float64        // the widest half breadth
	finish slot           // of a plain deck
}

// addLaid finds the hull a deck lies on, and lays it.
func (row *vehicleProfile) addLaid(spec vehiclePartSpec) error {
	if spec.Laid == nil || spec.Mirror || spec.Mount != "" || spec.On != nil ||
		spec.Repeat > 1 || spec.vehicleSocket != (vehicleSocket{}) {
		return fmt.Errorf("a laid deck requires laid, which says where it " +
			"is: leave out at, turn-deg, mount, on, mirror and repeat")
	}
	finish, known := vehicleMaterials[spec.Finish]
	if !known {
		return fmt.Errorf("invalid finish %q", spec.Finish)
	}
	plan := laidPlan{vehicleLaid: *spec.Laid, finish: finish}
	for _, item := range row.parts {
		if item.spec.Name != plan.Part {
			continue
		}
		for i, rail := range item.spec.Rails {
			if rail.Name != plan.Rail || i == 0 {
				continue
			}
			plan.edge = railCurves(item.spec.Rails)[i]
			if err := plan.check(rail); err != nil {
				return err
			}
			made := vehiclePart{spec: spec, finish: finish, hand: 1,
				frame: item.frame, deck: &plan}
			row.bounds = enclosing(row.bounds,
				transformed(plan.box(), item.frame))
			row.parts = append(row.parts, made)
			return nil
		}
	}
	return fmt.Errorf("laid part %q, rail %q: name a body made of rails that "+
		"is written above this part, and one of its rails but the first",
		plan.Part, plan.Rail)
}

// check refuses a deck with no room for a plank, or off its hull.
func (plan *laidPlan) check(rail vehicleRail) error {
	first, last := rail.Points[0][0], rail.Points[len(rail.Points)-1][0]
	for _, p := range rail.Points {
		plan.most = max(plan.most, p[1])
	}
	switch {
	case plan.Plain && (plan.Plank != 0 || plan.Seam != 0 ||
		plan.Covering != 0 || plan.King != 0 ||
		plan.Wood != [3]float64{} || plan.Trim != [3]float64{}):
		return fmt.Errorf("a plain deck has no plank, seam, covering, king, " +
			"wood or trim: it is in the part's own finish")
	case plan.Plain:
	case !vehicleDims(plan.Plank, plan.Seam, plan.Covering, plan.King):
		return fmt.Errorf("a laid deck needs plank, seam, covering and king")
	case plan.Seam > plan.Plank/2 ||
		plan.Covering+plan.King/2+plan.Plank > plan.most:
		return fmt.Errorf("a deck %.2f m from middle to edge has no room for "+
			"its planks between the king plank and the covering board",
			plan.most)
	}
	return plan.checkPlace(first, last)
}

// checkPlace refuses a deck off its hull, and a well off its deck.
func (plan *laidPlan) checkPlace(first, last float64) error {
	switch {
	case !(plan.Ends[0] >= first && plan.Ends[1] <= last &&
		plan.Ends[1]-plan.Ends[0] > laidStep):
		return fmt.Errorf("a laid deck's ends are on its hull, %g to %g",
			first, last)
	case !vehicleValues([]float64{plan.Camber, plan.Lift, plan.Toe[0],
		plan.Toe[1]}, 10000) || min(plan.Camber, plan.Toe[0], plan.Toe[1]) < 0:
		return fmt.Errorf("camber and toe are metres, not under nought")
	}
	for _, well := range plan.Wells {
		if !(well[0] > plan.Ends[0] && well[1] > well[0] &&
			well[1] < plan.Ends[1] && well[2] > plan.King/2) {
			return fmt.Errorf("a well is [from, to, half its width], within " +
				"the deck and wider than the king plank")
		}
	}
	return nil
}

// box is the deck's bounds.
func (plan laidPlan) box() maths.Box {
	low, high := math.Inf(1), math.Inf(-1)
	for _, z := range plan.places(plan.Ends[0], plan.Ends[1]) {
		up := plan.edge.At(z).Values[1]
		low, high = min(low, up), max(high, up)
	}
	return maths.NewBox(maths.V(-plan.most, low+plan.Lift-.05, plan.Ends[0]),
		maths.V(plan.most, high+plan.Lift+plan.Camber+plan.Toe[0]+.01,
			plan.Ends[1]))
}

// places are where rings go between two places along.
func (plan laidPlan) places(from, to float64) []float64 {
	many := max(1, int(math.Ceil((to-from)/laidStep)))
	all := make([]float64, many+1)
	for i := range all {
		all[i] = from + (to-from)*float64(i)/float64(many)
	}
	return all
}

// out is the deck's half breadth.
func (plan laidPlan) out(z float64) float64 {
	return max(0, plan.edge.At(z).Values[0])
}

// at is a place on the deck, so far from the middle and so far off the wood.
func (plan laidPlan) at(x, z, off float64) maths.Vec {
	wide := max(plan.out(z), 1e-3)
	crown := plan.Camber * wide * wide / (plan.most * plan.most)
	return maths.V(x, plan.edge.At(z).Values[1]+plan.Lift+
		crown*(1-x*x/(wide*wide))+off, z)
}

// line is how far out the outer edge of a plank is, the first being against
// the covering board. A width is measured square to the edge, so it takes
// more room across the hull where the edge runs in.
func (plan laidPlan) line(plank int, z float64) float64 {
	const step = .01
	slope := (plan.out(min(z+step, plan.Ends[1])) -
		plan.out(max(z-step, plan.Ends[0]))) / (2 * step)
	return plan.out(z) - (plan.Covering+float64(plank)*plan.Plank)*
		math.Hypot(1, slope)
}

// inner is how near the middle a plank may come: to the king plank, or to
// the board round a well.
func (plan laidPlan) inner(from, to float64) float64 {
	least := plan.King / 2
	for _, well := range plan.Wells {
		if to > well[0]-laidMargin+1e-6 && from < well[1]+laidMargin-1e-6 {
			least = max(least, well[2]+laidMargin)
		}
	}
	return least + plan.Seam
}

// lengths are where a plank is cut: at its butts, no two beside each other in
// line, and at each side of a well.
func (plan laidPlan) lengths(plank int, seed uint64) []float64 {
	cuts := []float64{plan.Ends[0]}
	at := plan.Ends[0] + laidLong*(.25+.75*noise.Hash2(seed, int64(plank), 1))
	for step := int64(2); at < plan.Ends[1]-1; step++ {
		cuts = append(cuts, at)
		at += laidLong * (.75 + .5*noise.Hash2(seed, int64(plank), step))
	}
	for _, well := range plan.Wells {
		cuts = append(cuts, well[0]-laidMargin, well[1]+laidMargin)
	}
	slices.Sort(cuts)
	return append(cuts, plan.Ends[1])
}

// strip adds wood along the hull between an inner and an outer line, where
// there is any width between them: its face, and its two sides to a depth.
func (plan laidPlan) strip(pile *sailPile, hand, from, to, off, deep float64,
	inner, outer func(z float64) float64) {
	var kept []float64
	for _, z := range append(plan.places(from, to), math.Inf(1)) {
		if !math.IsInf(z, 1) && outer(z)-inner(z) > 1e-6 {
			kept = append(kept, z)
			continue
		}
		if len(kept) > 1 {
			plan.run(pile, hand, kept, off, deep, inner, outer)
		}
		kept = nil
	}
}

// run is a strip at places that all have some width.
func (plan laidPlan) run(pile *sailPile, hand float64, zs []float64, off,
	deep float64, inner, outer func(z float64) float64) {
	run := func(sides [2]func(z float64) maths.Vec, out maths.Vec) {
		first := len(pile.corners)
		for _, z := range zs {
			for _, side := range sides {
				pile.corners = append(pile.corners, side(z))
				pile.normals = append(pile.normals, out)
			}
		}
		pile.grid(first, len(zs)-1, 1)
	}
	edge := func(line func(z float64) float64, off float64) func(float64) maths.Vec {
		return func(z float64) maths.Vec { return plan.at(hand*line(z), z, off) }
	}
	run([2]func(float64) maths.Vec{edge(inner, off), edge(outer, off)},
		maths.V(0, 1, 0))
	run([2]func(float64) maths.Vec{edge(outer, off), edge(outer, off-deep)},
		maths.V(hand, 0, 0))
	run([2]func(float64) maths.Vec{edge(inner, off-deep), edge(inner, off)},
		maths.V(-hand, 0, 0))
}

// planks lays every plank on both sides, each in one of a few tones.
func (plan laidPlan) planks(seed uint64) []sailPile {
	tones := make([]sailPile, laidTones)
	many := int((plan.most - plan.Covering) / plan.Plank)
	for _, hand := range []float64{1, -1} {
		for plank := range many + 1 {
			key := plank
			if hand < 0 {
				key += 1000
			}
			cuts := plan.lengths(key, seed)
			for i := 1; i < len(cuts); i++ {
				from, to := cuts[i-1]+laidButt/2, cuts[i]-laidButt/2
				if to-from < 2*laidButt {
					continue
				}
				least := plan.inner(from, to)
				outer := func(z float64) float64 {
					return max(least, plan.line(plank, z)-plan.Seam)
				}
				// a hair of its own, so that no two planks share a corner
				hair := 1e-6 * float64(plank+1)
				inner := func(z float64) float64 {
					return max(least, plan.line(plank+1, z)) + hair
				}
				tone := int(noise.Hash2(seed+5, int64(key), int64(i)) * laidTones)
				plan.strip(&tones[tone], hand, from, to, 0, laidDeep, inner, outer)
			}
		}
	}
	return tones
}

// boards are what goes round the planks: the covering boards, the king plank
// and a margin round each well.
func (plan laidPlan) boards(pile *sailPile) {
	const deep = .02
	covering := func(z float64) float64 {
		return max(plan.line(0, z), plan.King/2+plan.Seam)
	}
	fixed := func(x float64) func(float64) float64 {
		return func(float64) float64 { return x }
	}
	for _, hand := range []float64{1, -1} {
		plan.strip(pile, hand, plan.Ends[0], plan.Ends[1], laidProud, deep,
			covering, plan.out)
		for _, well := range plan.Wells {
			plan.strip(pile, hand, well[0], well[1], laidProud, deep,
				fixed(well[2]), fixed(well[2]+laidMargin))
		}
	}
	// a board across the middle, from one side to the other
	across := func(from, to, half float64) {
		plan.strip(pile, 1, from, to, laidProud, deep,
			func(z float64) float64 { return -min(half, plan.out(z)) },
			func(z float64) float64 { return min(half, plan.out(z)) })
	}
	from := plan.Ends[0]
	for _, well := range plan.Wells {
		across(from, well[0]-laidMargin, plan.King/2)
		across(well[0]-laidMargin, well[0], well[2]+laidMargin)
		across(well[1], well[1]+laidMargin, well[2]+laidMargin)
		from = well[1] + laidMargin
	}
	across(from, plan.Ends[1], plan.King/2)
}

// tar is the caulking: one skin a little under the wood, seen between the
// planks and nowhere else. It stops at the wells.
func (plan laidPlan) tar(pile *sailPile) {
	cuts := []float64{plan.Ends[0]}
	for _, well := range plan.Wells {
		cuts = append(cuts, well[0], well[1])
	}
	cuts = append(cuts, plan.Ends[1])
	for i := 1; i < len(cuts); i++ {
		middle := (cuts[i-1] + cuts[i]) / 2
		least := 0.0
		for _, well := range plan.Wells {
			if middle > well[0] && middle < well[1] {
				least = well[2]
			}
		}
		zs := plan.places(cuts[i-1], cuts[i])
		for _, hand := range []float64{1, -1} {
			first := len(pile.corners)
			for _, z := range zs {
				wide := max(least, plan.out(z)-laidThin)
				for step := range laidTar + 1 {
					x := least + (wide-least)*float64(step)/laidTar
					pile.corners = append(pile.corners,
						plan.at(hand*x, z, -laidDeep+laidProud))
					pile.normals = append(pile.normals, maths.V(0, 1, 0))
				}
			}
			pile.grid(first, len(zs)-1, laidTar)
		}
	}
}

// toe is the low rail along each edge, rounded on top, and across the stern.
func (plan laidPlan) toe(pile *sailPile) {
	wide := plan.Toe[1]
	side := func(hand float64) []maths.Vec {
		var line []maths.Vec
		for _, z := range plan.places(plan.Ends[0], plan.Ends[1]) {
			line = append(line,
				plan.at(hand*max(plan.out(z)-wide/2, wide/2), z, 0))
		}
		return line
	}
	plan.railed(pile, side(1), maths.V(1, 0, 0))
	plan.railed(pile, side(-1), maths.V(1, 0, 0))
	stern := plan.Ends[1]
	if out := plan.out(stern); out > 2*wide {
		const pieces = 12
		var line []maths.Vec
		for i := range pieces + 1 {
			x := out * (2*float64(i)/pieces - 1)
			line = append(line, plan.at(x, stern-wide/2, .001))
		}
		plan.railed(pile, line, maths.V(0, 0, 1))
	}
}

// railed is a rail through places, across being the way of its width: upright
// sides, a top that is half an oval, and both ends closed.
func (plan laidPlan) railed(pile *sailPile, line []maths.Vec, across maths.Vec) {
	high, wide := plan.Toe[0], plan.Toe[1]
	const round = 10
	first := len(pile.corners)
	for _, place := range line {
		for step := range round + 1 {
			sine, cosine := math.Sincos(math.Pi * float64(step) / round)
			up := high - wide*.4*(1-sine)
			if step == 0 || step == round {
				up = -.02
			}
			pile.corners = append(pile.corners, place.
				Add(across.Scale(cosine*wide/2)).Add(maths.V(0, up, 0)))
			pile.normals = append(pile.normals,
				across.Scale(cosine).Add(maths.V(0, sine+.05, 0)).Unit())
		}
	}
	pile.grid(first, len(line)-1, round)
	for _, end := range []int{0, len(line) - 1} {
		from := first + end*(round+1)
		way := line[0].Sub(line[1]).Unit()
		if end > 0 {
			way = way.Neg()
		}
		closed := len(pile.corners)
		// a fan drawn as two rows, the first all in one place
		for step := range 2 * (round + 1) {
			place := pile.corners[from]
			if step > round {
				place = pile.corners[from+step-round-1]
			}
			pile.corners = append(pile.corners, place)
			pile.normals = append(pile.normals, way)
		}
		pile.grid(closed, 1, round)
	}
}

// skin is a plain deck: one smooth cambered skin from edge to edge, open at the
// wells, and turned down into them.
func (plan laidPlan) skin(pile *sailPile) {
	const across, deep, small = 24, .06, .01
	lift := func(x, z float64) maths.Vec { return plan.at(x, z, 0) }
	out := func(x, z float64) maths.Vec {
		aside := lift(x+small, z).Sub(lift(x-small, z))
		return lift(x, z+small).Sub(lift(x, z-small)).Cross(aside).Unit()
	}
	cuts := []float64{plan.Ends[0]}
	for _, well := range plan.Wells {
		cuts = append(cuts, well[0], well[1])
	}
	cuts = append(cuts, plan.Ends[1])
	for i := 1; i < len(cuts); i++ {
		least := 0.0
		if i%2 == 0 {
			least = plan.Wells[i/2-1][2]
		}
		zs := plan.places(cuts[i-1], cuts[i])
		for _, hand := range []float64{1, -1} {
			first := len(pile.corners)
			for _, z := range zs {
				for step := range across + 1 {
					x := hand * mixedShare(least, max(least, plan.out(z)),
						float64(step)/across)
					pile.corners = append(pile.corners, lift(x, z))
					pile.normals = append(pile.normals, out(x, z))
				}
			}
			pile.grid(first, len(zs)-1, across)
			if least > 0 {
				plan.wall(pile, hand*least, zs, deep)
			}
		}
	}
}

// wall is the side of a well: from the deck down, so far out, facing the middle.
func (plan laidPlan) wall(pile *sailPile, out float64, zs []float64,
	deep float64) {
	first := len(pile.corners)
	for _, z := range zs {
		for _, off := range []float64{0, -deep} {
			pile.corners = append(pile.corners, plan.at(out, z, off))
			pile.normals = append(pile.normals,
				maths.V(-math.Copysign(1, out), 0, 0))
		}
	}
	pile.grid(first, len(zs)-1, 1)
}

// mixedShare is a value a share of the way from one to another.
func mixedShare(from, to, share float64) float64 {
	return from + (to-from)*share
}

// drawPlain draws a plain deck and its toe rail in the part's finish.
func (plan laidPlan) drawPlain(b *showcaseBuild) {
	var skin, toe sailPile
	plan.skin(&skin)
	if plan.Toe[0] > 0 && plan.Toe[1] > 0 {
		plan.toe(&toe)
	}
	for _, pile := range []sailPile{skin, toe} {
		if len(pile.faces) == 0 {
			continue
		}
		shape, err := mesh.New(pile.corners, pile.faces, pile.normals, true)
		if err != nil {
			b.trouble = fmt.Errorf("a plain deck: %w", err)
			return
		}
		b.object.native = append(b.object.native, thing.Thing{Shape: shape,
			Motion:   thing.Still(maths.Local()),
			Material: b.object.dressed[plan.finish]})
	}
}

// draw lays the deck.
func (plan laidPlan) draw(b *showcaseBuild, seed uint64) {
	if plan.Plain {
		plan.drawPlain(b)
		return
	}
	put := func(pile sailPile, of thing.Material) {
		if b.trouble != nil || len(pile.faces) == 0 {
			return
		}
		shape, err := mesh.New(pile.corners, pile.faces, pile.normals, true)
		if err != nil {
			b.trouble = fmt.Errorf("a laid deck's %s: %w", of.Name, err)
			return
		}
		b.object.native = append(b.object.native, thing.Thing{Shape: shape,
			Motion: thing.Still(maths.Local()), Material: &of})
	}
	wood := func(what string, c [3]float64, tone int, gloss float64) thing.Material {
		light := .90 + .20*float64(tone)/laidTones
		colour := maths.RGB(min(1, c[0]*light), min(1, c[1]*light),
			min(1, c[2]*light))
		return thing.Material{Name: fmt.Sprintf("%s, %.4f %.4f %.4f, %d", what,
			colour.R, colour.G, colour.B, tone), Colour: colour, Gloss: gloss,
			Index: 1.5, Satin: .4, Texture: weathering.Timber{Base: colour,
				Along: maths.V(0, 0, 1), Across: maths.V(1, 0, 0),
				Seed: seed + uint64(tone)*17}}
	}
	for tone, pile := range plan.planks(seed) {
		put(pile, wood("deck plank", plan.Wood, tone, .15))
	}
	var boards, tar, toe sailPile
	plan.boards(&boards)
	put(boards, wood("covering board", plan.Trim, laidTones/2, .35))
	plan.tar(&tar)
	put(tar, thing.Material{Name: "deck caulking",
		Colour: maths.RGB(.012, .012, .013), Gloss: .2, Index: 1.5, Satin: .6})
	if plan.Toe[0] > 0 && plan.Toe[1] > 0 {
		plan.toe(&toe)
		put(toe, wood("toe rail", plan.Trim, laidTones/2+1, .8))
	}
}
