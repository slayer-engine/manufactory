package manufacture

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A fitting is something a launcher or a spacecraft wears on a section of
// its body: engines at its foot, fins, ribbed skin, paint patterns, ducts
// down its side, windows, thruster quads, an escape tower. Every craft in
// stacks.yaml is built of the same few, so a mend to one reaches all.
//
// We leave the real thing in places. Lettering, flags and stencils are not
// drawn. Ribs and corrugations are fewer and bolder than life, so that
// they read at all from a pad's distance. A window is a patch on the skin
// and not an opening.

// The kinds of fitting stacks.yaml may name.
const (
	fitEngines   = "engines"
	fitStringers = "stringers"
	fitBand      = "band"
	fitPanels    = "panels"
	fitRaceway   = "raceway"
	fitFins      = "fins"
	fitFairings  = "fairings"
	fitSkirt     = "skirt"
	fitCluster   = "cluster"
	fitThrusters = "thrusters"
	fitWindows   = "windows"
	fitDishes    = "dishes"
	fitTower     = "tower"
)

var fitKinds = []string{fitEngines, fitStringers, fitBand, fitPanels,
	fitRaceway, fitFins, fitFairings, fitSkirt, fitCluster, fitThrusters,
	fitWindows, fitDishes, fitTower}

// stackFit is one fitting on a section. At is a height above the
// section's foot and Tall a height from there; Out is a distance from the
// axis; From and Sweep are turns about it, in degrees. What each of the
// other sizes means is said where the fitting is drawn.
type stackFit struct {
	Fit, Engine              string
	Count                    int
	At, Tall, Wide, Out, Tip float64
	From                     float64 `yaml:"from-deg"`
	Sweep                    float64 `yaml:"sweep-deg"`
	Paint, Second            string
	Material, Finish         string
	look, second             *thing.Material
	engine                   *rocketEngine
}

// Sizes the fittings are drawn with, all picked by eye.
const (
	patchProud   = 0.012 // how far paint stands off the skin, as a share of nothing: metres
	patchThick   = 0.05  // metres of a skin patch's thickness
	ribThick     = 0.09  // metres a stringer stands off the skin
	finThick     = 0.18  // metres through a fin
	coneThick    = 0.04  // metres through a fairing or skirt wall
	patchDegrees = 3.0   // degrees of arc to a patch's piece
	bowSteps     = 32    // pieces along a bowed or fitted length
)

// read checks a fitting's kind and sizes, finds its engine and makes its
// looks, so that building it afterwards has nothing left to refuse.
func (fit *stackFit) read(whose string, engines []rocketEngine) error {
	part := whose + " " + fit.Fit
	if !slices.Contains(fitKinds, fit.Fit) {
		return fmt.Errorf("manufacture: stacks: %s has a fitting %q, which "+
			"is none", whose, fit.Fit)
	}
	for _, size := range []float64{fit.Tall, fit.Wide, fit.Out, fit.Tip, fit.Sweep} {
		if !(size >= spaceZero) || math.IsInf(size, spaceOne) {
			return fmt.Errorf("manufacture: stacks: %s has a size of %v", part, size)
		}
	}
	if fit.Count < spaceZero {
		return fmt.Errorf("manufacture: stacks: %s: %d of them", part, fit.Count)
	}
	if fit.Fit == fitEngines {
		at := slices.IndexFunc(engines, func(engine rocketEngine) bool {
			return engine.Name == fit.Engine
		})
		if at < spaceZero || fit.Count == spaceZero {
			return fmt.Errorf("manufacture: stacks: %s: %d of engine %q",
				part, fit.Count, fit.Engine)
		}
		fit.engine = &engines[at]
		return nil
	}
	var err error
	if fit.look, err = fitLook(part, fit.Material, fit.Finish, fit.Paint); err != nil {
		return err
	}
	if fit.Second != "" {
		fit.second, err = fitLook(part, "", "", fit.Second)
	}
	return err
}

// fitLook is a fitting's look: what it says, painted where it names a
// paint, and white paint where it says nothing at all.
func fitLook(part, material, finish, paint string) (*thing.Material, error) {
	each := stackSection{Part: "fitting", Material: material, Finish: finish, Paint: paint}
	if material == "" {
		each.Material = "aluminium"
	}
	if finish == "" {
		each.Finish = painted
		if paint == "" {
			each.Paint = "chalk"
		}
	}
	return each.look(part)
}

// radiusAt is a section's radius at a height above its foot: straight
// from its bottom to its top, and, where it bows, swelling out between.
func (section stackSection) radiusAt(height float64) float64 {
	share := math.Min(math.Max(height/section.Length, spaceZero), spaceOne)
	width := section.Bottom + (section.Top-section.Bottom)*share
	return width*spaceHalf + section.Bow*math.Sin(math.Pi*share)
}

// reachOf is how far from the axis a section and its fittings go.
func (section stackSection) reachOf() float64 {
	out := math.Max(section.Bottom, section.Top)*spaceHalf + section.Bow
	for _, fit := range section.Fittings {
		radius := section.radiusAt(fit.At)
		switch fit.Fit {
		case fitEngines:
			out = math.Max(out, fit.Out+fit.engine.Exit*spaceHalf)
		case fitFins:
			out = math.Max(out, fit.Out+fit.Wide)
		case fitFairings:
			out = math.Max(out, fit.Out+fit.Wide*spaceHalf)
		case fitSkirt:
			out = math.Max(out, fit.Wide*spaceHalf)
		case fitCluster:
			out = math.Max(out, fit.Out+fit.Wide*spaceHalf)
		case fitThrusters:
			out = math.Max(out, radius+thrusterSize*3)
		case fitDishes:
			out = math.Max(out, fit.Out+fit.Wide)
		case fitStringers, fitBand, fitPanels, fitWindows:
			out = math.Max(out, radius+ribThick+patchProud)
		case fitRaceway:
			out = math.Max(out, radius+fit.Wide)
		}
	}
	return out
}

// panelAt is the painted panel of a section that covers a turn at a
// height, or nil.
func (section stackSection) panelAt(turn, height float64) *stackFit {
	for at, fit := range section.Fittings {
		if fit.Fit != fitPanels || height < fit.At || height > fit.At+fit.Tall {
			continue
		}
		for one := range fit.Count {
			past := math.Mod(turn-fit.turn(one), fullTurn)
			if past < spaceZero {
				past += fullTurn
			}
			if past < degrees(fit.Sweep) {
				return &section.Fittings[at]
			}
		}
	}
	return nil
}

// skinPatch is a piece of a section's skin: between two heights and two
// turns, standing from inner to outer metres off the section's own
// surface. It is what paint patterns, ribs, ducts and windows are made of.
type skinPatch struct {
	section      stackSection
	foot         float64
	low, high    float64
	from, sweep  float64
	inner, outer float64
}

// pieces is how many pieces a patch is cut into round.
func (patch skinPatch) pieces() int {
	return max(spaceOne, int(math.Ceil(patch.sweep/(patchDegrees*math.Pi/180))))
}

// skin is the patch as a closed shell.
func (patch skinPatch) skin(cut) surface {
	around, along := patch.pieces(), spaceOne
	if patch.section.Bow != spaceZero {
		along = bowSteps
	}
	point := func(step, side int, out float64) maths.Vec {
		height := patch.low + (patch.high-patch.low)*float64(step)/float64(along)
		radius := patch.section.radiusAt(height) + out
		turn := patch.from + patch.sweep*float64(side)/float64(around)
		return maths.V(radius*math.Cos(turn), patch.foot+height, -radius*math.Sin(turn))
	}
	var skin surface
	in, out := patch.inner, patch.outer
	for step := range along {
		for side := range around {
			skin = quad(skin, point(step, side, out), point(step, side+1, out),
				point(step+1, side+1, out), point(step+1, side, out))
			skin = quad(skin, point(step, side, in), point(step+1, side, in),
				point(step+1, side+1, in), point(step, side+1, in))
		}
		skin = quad(skin, point(step, spaceZero, out), point(step+1, spaceZero, out),
			point(step+1, spaceZero, in), point(step, spaceZero, in))
		skin = quad(skin, point(step, around, out), point(step, around, in),
			point(step+1, around, in), point(step+1, around, out))
	}
	for side := range around {
		skin = quad(skin, point(spaceZero, side, in), point(spaceZero, side+1, in),
			point(spaceZero, side+1, out), point(spaceZero, side, out))
		skin = quad(skin, point(along, side, out), point(along, side+1, out),
			point(along, side+1, in), point(along, side, in))
	}
	return skin
}

// finPlate is a flat plate standing out from the axis, as a fin is: its
// outline in distance from the axis and height, its middle plane turned
// about the axis, and its thickness.
type finPlate struct {
	outline [][2]float64
	turn    float64
	thick   float64
}

// skin is the plate as a closed solid. Its outline must be convex and go
// round from the root's foot outward.
func (plate finPlate) skin(cut) surface {
	away := maths.V(math.Cos(plate.turn), spaceZero, -math.Sin(plate.turn))
	side := maths.V(-away.Z, spaceZero, away.X).Scale(plate.thick * spaceHalf)
	point := func(index int, sign float64) maths.Vec {
		at := plate.outline[index%len(plate.outline)]
		return away.Scale(at[0]).Add(maths.V(spaceZero, at[1], spaceZero)).
			Add(side.Scale(sign))
	}
	var skin surface
	for index := spaceOne; index+spaceOne < len(plate.outline); index++ {
		skin = quad(skin, point(spaceZero, 1), point(index, 1), point(index+1, 1), point(spaceZero, 1))
		skin = quad(skin, point(spaceZero, -1), point(index+1, -1), point(index, -1), point(spaceZero, -1))
	}
	for index := range plate.outline {
		skin = quad(skin, point(index, 1), point(index, -1), point(index+1, -1), point(index+1, 1))
	}
	return skin
}

// flare is a thin open wall turned about an upright axis: a fairing over
// an engine, or a skirt flaring at a booster's foot.
func flare(foot, head, low, high float64) roundProfile {
	return roundProfile{turnedProfile{points: [][2]float64{
		{low, foot}, {high, head}, {math.Max(high-coneThick, spaceZero), head},
		{low - coneThick, foot}}}}
}

// degrees is a turn given in degrees, in radians.
func degrees(turn float64) float64 { return turn * math.Pi / 180 }

// around is the turn of one of a fitting's copies.
func (fit stackFit) turn(one int) float64 {
	return degrees(fit.From) + fullTurn*float64(one)/float64(max(fit.Count, spaceOne))
}

// thrusterSize is a reaction thruster block's half width, in metres.
const thrusterSize = 0.14 // picked

// fitted draws one fitting of a section whose foot is at a height on a
// craft standing at a place.
func (craft *stackCraft) fitted(section stackSection, at maths.Vec,
	foot float64, fit stackFit,
) {
	assembly := craft.assembly
	full := assembly.fine.around >= spacecraftSides
	here := maths.NewSubspace(at, maths.Identity, spaceOne)
	if fit.Fit == fitEngines {
		of := craft.engineSlots(fit.engine)
		for one := range fit.Count {
			turn := fit.turn(one)
			exit := at.Add(maths.V(fit.Out*math.Cos(turn),
				foot+fit.At, -fit.Out*math.Sin(turn)))
			of.nozzle = craft.nozzleSlot(fit.engine)
			room := fit.engine.Length - fit.engine.Bell
			hidden := !section.Bare && section.Open < fit.At+fit.engine.Bell+room*spaceHalf
			assembly.rocketEngine(fit.engine, exit, turn, hidden, of)
		}
		return
	}
	small := fit.Fit == fitStringers || fit.Fit == fitWindows || fit.Fit == fitThrusters ||
		fit.Fit == fitDishes
	if small && !full {
		return
	}
	name := section.Part + " " + fit.Fit
	of := craft.matter(name, fit.look)
	low, high := fit.At, fit.At+fit.Tall
	add := func(shape form, into slot) { assembly.add(shape, here, into) }
	patch := func(from, sweep, low, high, inner, outer float64) skinPatch {
		return skinPatch{section: section, foot: foot, low: low, high: high,
			from: from, sweep: sweep, inner: inner, outer: outer}
	}
	switch fit.Fit {
	case fitStringers:
		// Count ribs round the Sweep from From, each Wide of its share
		// of the arc: corrugation, or an intertank's ribs.
		sweep := degrees(fit.Sweep)
		if fit.Sweep == spaceZero {
			sweep = fullTurn
		}
		share := sweep / float64(max(fit.Count, spaceOne))
		for one := range fit.Count {
			turn := degrees(fit.From) + share*float64(one)
			into := of
			// a rib standing on a painted panel wears the panel's paint
			if panel := section.panelAt(turn+share*fit.Wide*spaceHalf, (low+high)*spaceHalf); panel != nil {
				into = craft.matter(name+" painted", panel.look)
			}
			add(patch(turn, share*fit.Wide, low, high, -patchThick, ribThick), into)
		}
	case fitBand:
		// a ring round the section, standing Wide metres off it
		add(patch(spaceZero, fullTurn, low, high, -patchThick, math.Max(fit.Wide, patchProud)), of)
	case fitPanels, fitWindows:
		// Count patches, each Sweep wide, evenly round from From. A
		// window wears a pale frame.
		for one := range fit.Count {
			turn := fit.turn(one)
			if fit.Fit == fitWindows {
				frame := craft.matter(name+" frames", fit.second)
				rim := 0.05 / math.Max(section.radiusAt(fit.At), 0.3)
				// a window stands out past any ribs round it
				add(patch(turn-rim, degrees(fit.Sweep)+2*rim, low-0.05, high+0.05,
					-patchThick, ribThick+patchProud), frame)
				add(patch(turn, degrees(fit.Sweep), low, high, -patchThick, ribThick+patchProud*3), of)
				continue
			}
			add(patch(turn, degrees(fit.Sweep), low, high, -patchThick, patchProud+fit.Wide), of)
		}
	case fitRaceway:
		// Count ducts running up the side, each Wide across
		for one := range fit.Count {
			turn := fit.turn(one)
			radius := section.radiusAt(fit.At) + fit.Wide*spaceHalf
			top := section.radiusAt(high) + fit.Wide*spaceHalf
			point := func(radius, height float64) maths.Vec {
				return at.Add(maths.V(radius*math.Cos(turn), foot+height, -radius*math.Sin(turn)))
			}
			assembly.pipe(fit.Wide*spaceHalf, of, point(radius, low), point(top, high))
		}
	case fitFins:
		// Count fins from From, their root Out from the axis and Tall
		// along it, reaching Wide further with a tip Tip long
		for one := range fit.Count {
			root, bottom := fit.Out, foot+low
			add(finPlate{turn: fit.turn(one), thick: finThick, outline: [][2]float64{
				{root, bottom}, {root + fit.Wide, bottom},
				{root + fit.Wide, bottom + fit.Tip}, {root, bottom + fit.Tall}}}, of)
		}
	case fitFairings:
		// Count cones over the outer engines, their axes Out from the
		// craft's, Wide across at the foot and closing into the skin
		for one := range fit.Count {
			turn := fit.turn(one)
			centre := at.Add(maths.V(fit.Out*math.Cos(turn), spaceZero, -fit.Out*math.Sin(turn)))
			assembly.add(flare(foot+low, foot+high, fit.Wide*spaceHalf, fit.Wide*0.12),
				maths.NewSubspace(centre, maths.Identity, spaceOne), of)
		}
	case fitSkirt:
		// a flare from Wide across at At to the section's width at its top
		add(flare(foot+low, foot+high, fit.Wide*spaceHalf,
			section.radiusAt(high)+patchThick), of)
	case fitCluster:
		craft.cluster(section, here, foot, fit, of)
	case fitThrusters:
		for one := range fit.Count {
			craft.thrusterQuad(section, at, foot+fit.At, fit.turn(one),
				section.radiusAt(fit.At), of)
		}
	case fitDishes:
		craft.dishes(at, foot+fit.At, fit, of)
	case fitTower:
		craft.tower(at, foot+fit.At, fit, of)
	}
}

// cluster stands a ring of Count tanks, each Wide across and Out from the
// axis, with one more down the middle: a stage made of tanks lashed
// together. Alternate tanks take the second paint.
func (craft *stackCraft) cluster(section stackSection, here maths.Subspace,
	foot float64, fit stackFit, first slot,
) {
	second := first
	if fit.second != nil {
		second = craft.matter(section.Part+" tanks", fit.second)
	}
	radius := fit.Wide * spaceHalf
	low, high := foot+fit.At, foot+fit.At+fit.Tall
	// the thrust plate the tanks stand on, as wide as the section
	wide := section.radiusAt(fit.At)
	craft.assembly.add(roundProfile{turnedProfile{points: [][2]float64{
		{spaceZero, low}, {wide - patchThick, low}, {wide - patchThick, low + radius*0.3},
		{spaceZero, low + radius*0.3}}}}, here, craft.matter(section.Part+" thrust plate", craft.iron))
	tank := func(x, z, radius float64, of slot) {
		space := maths.NewSubspace(here.Origin.Add(maths.V(x, spaceZero, z)), maths.Identity, spaceOne)
		craft.assembly.add(domed(radius*spaceHalf, radius, low, low+radius*3), space, of)
		craft.assembly.add(domed(radius, radius, low+radius, high), space, of)
	}
	for one := range fit.Count {
		turn, of := fit.turn(one), first
		if one%2 == 1 {
			of = second
		}
		tank(fit.Out*math.Cos(turn), -fit.Out*math.Sin(turn), radius, of)
	}
	// the middle tank is the wider one
	tank(spaceZero, spaceZero, fit.Out-radius, first)
}

// thrusterQuad is a block on the skin with four little bells on it,
// firing up, down and to either side.
func (craft *stackCraft) thrusterQuad(section stackSection, at maths.Vec,
	height, turn, radius float64, of slot,
) {
	away := maths.V(math.Cos(turn), spaceZero, -math.Sin(turn))
	side := maths.V(-away.Z, spaceZero, away.X)
	up := maths.V(spaceZero, spaceOne, spaceZero)
	middle := at.Add(away.Scale(radius + thrusterSize*0.7)).Add(up.Scale(height))
	craft.assembly.rod(middle.Sub(away.Scale(thrusterSize*1.4)), middle.Add(away.Scale(thrusterSize*0.6)),
		thrusterSize, of)
	dark := craft.matter(section.Part+" thruster bells", craft.dark)
	for _, way := range []maths.Vec{up, up.Scale(-1), side, side.Scale(-1)} {
		throat := middle.Add(way.Scale(thrusterSize * 0.8))
		lip := throat.Add(way.Scale(thrusterSize * 1.6))
		space, err := spaceAlong(lip, throat.Sub(lip))
		if err != nil {
			craft.assembly.trouble = err
			return
		}
		craft.assembly.add(roundProfile{turnedProfile{points: bellProfile(
			thrusterSize*0.65, thrusterSize*0.25, thrusterSize*1.6, thrusterSize*0.1)}}, space, dark)
	}
}

// dishes is a steerable antenna of four shallow dishes on a boom, each
// Wide across, the cluster Out from the axis and facing outward.
func (craft *stackCraft) dishes(at maths.Vec, height float64, fit stackFit, of slot) {
	turn := degrees(fit.From)
	away := maths.V(math.Cos(turn), spaceZero, -math.Sin(turn))
	side := maths.V(-away.Z, spaceZero, away.X)
	up := maths.V(spaceZero, spaceOne, spaceZero)
	hub := at.Add(away.Scale(fit.Out)).Add(up.Scale(height))
	craft.assembly.rod(at.Add(away.Scale(fit.Out-fit.Wide*2)).Add(up.Scale(height+fit.Wide)),
		hub, fit.Wide*0.08, of)
	half := fit.Wide * spaceHalf
	for _, corner := range [][2]float64{{1, 1}, {1, -1}, {-1, -1}, {-1, 1}} {
		middle := hub.Add(side.Scale(corner[0] * half)).Add(up.Scale(corner[1] * half))
		craft.assembly.rod(hub, middle, fit.Wide*0.04, of)
		space, err := spaceAlong(middle, away)
		if err != nil {
			craft.assembly.trouble = err
			return
		}
		craft.assembly.add(roundProfile{turnedProfile{points: [][2]float64{
			{spaceZero, spaceZero}, {half * 0.5, half * 0.05}, {half * 0.95, half * 0.28},
			{half * 0.9, half * 0.3}, {half * 0.45, half * 0.1}, {spaceZero, half * 0.06}}}}, space, of)
	}
}

// tower is a launch escape tower: an open truss Tall high and Wide
// across carrying a motor, its nozzles, a narrower forward motor, two
// little canards and a pointed cap, up to Tip above the truss's foot.
func (craft *stackCraft) tower(at maths.Vec, foot float64, fit stackFit, of slot) {
	assembly := craft.assembly
	half := fit.Wide * spaceHalf
	up := func(height float64) maths.Vec { return at.Add(maths.V(spaceZero, height, spaceZero)) }
	legs := craft.matter("escape tower truss", craft.truss)
	assembly.openTruss(openTruss{from: up(foot), to: up(foot + fit.Tall),
		corners: []maths.Vec{maths.V(half, spaceZero, half), maths.V(-half, spaceZero, half),
			maths.V(-half, spaceZero, -half), maths.V(half, spaceZero, -half)},
		bays: 3, longeron: fit.Wide * 0.045, batten: fit.Wide * 0.028,
		diagonal: fit.Wide * 0.022, rails: legs, braces: legs, joints: legs})
	base, motor := foot+fit.Tall, half*0.55
	rest := fit.Tip - fit.Tall
	assembly.add(roundProfile{turnedProfile{points: [][2]float64{
		{spaceZero, base}, {half * 1.05, base}, {motor, base + rest*0.1},
		{motor, base + rest*0.64}, {motor * 0.72, base + rest*0.72},
		{motor * 0.72, base + rest*0.88}, {motor * 0.1, base + rest},
		{spaceZero, base + rest}}}}, maths.NewSubspace(at, maths.Identity, spaceOne), of)
	dark := craft.matter("escape tower dark", craft.dark)
	for quarter := range 4 {
		turn := fullTurn * (float64(quarter) + spaceHalf) / 4
		away := maths.V(math.Cos(turn), spaceZero, -math.Sin(turn))
		lip := up(base + rest*0.04).Add(away.Scale(half * 1.25))
		throat := up(base + rest*0.14).Add(away.Scale(motor * 0.8))
		space, err := spaceAlong(lip, throat.Sub(lip))
		if err != nil {
			assembly.trouble = err
			return
		}
		assembly.add(roundProfile{turnedProfile{points: bellProfile(half*0.28,
			half*0.11, throat.Sub(lip).Len(), half*0.04)}}, space, dark)
	}
	for _, turn := range []float64{spaceZero, math.Pi} {
		assembly.add(finPlate{turn: turn, thick: coneThick, outline: [][2]float64{
			{motor * 0.6, base + rest*0.74}, {motor * 2.1, base + rest*0.74},
			{motor * 2.1, base + rest*0.77}, {motor * 0.6, base + rest*0.85}}},
			maths.NewSubspace(at, maths.Identity, spaceOne), of)
	}
}
