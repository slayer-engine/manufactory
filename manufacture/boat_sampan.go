package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// The sampan: a canopy of matting or tarpaulin, arched or flat, over the
// middle of a low wooden hull; an outboard motor or a sculling oar at the
// stern; tyres or rope along the sides; a lantern under the canopy; and
// crates and nets on the deck. Every proportion here is chosen.
const (
	boatCanopyAt   = 0.05  // chosen: how far aft of the middle the canopy's middle stands, as a share of the length
	boatCanopyWide = 0.85  // chosen: how much of the deck's room across the canopy takes
	boatArchSpring = 0.45  // chosen: how much of the canopy's height its arch springs from
	boatArchLap    = 1.1   // chosen: how much longer than its share of the arch a slab is, so no gap shows
	boatSlab       = 0.04  // chosen: metres a canopy's slab is thick
	boatPost       = 0.03  // chosen: metres a canopy's post is across, in radius
	boatCargoFore  = 0.38  // chosen: how far forward of the middle crates may stand, as a share of the length
	boatTyre       = 0.25  // chosen: metres across a tyre's radius
	boatTyreWide   = 0.2   // chosen: metres a tyre is wide
	boatRope       = 0.025 // chosen: metres a rope is across, in radius
	boatRopeLegs   = 6     // chosen: straight legs a rope along a side is laid in
	boatTransomGap = 0.2   // chosen: metres a stern fitting stands inside the transom
)

// boatEngine is an outboard motor's box: its width, height and length,
// chosen.
var boatEngine = maths.V(0.28, 0.45, 0.3)

// sampan builds the sampan's fittings and decides where its lights go.
func (craft *boat) sampan() {
	hull := craft.hull
	long := hull.length * craft.design.pick("canopy-length", craft.from)
	centre := hull.length * boatCanopyAt
	first, last := centre-long*spaceHalf, centre+long*spaceHalf
	wide := 2 * boatCanopyWide * hull.room(first, last)
	deck := hull.deckAt(centre)
	high := craft.design.pick("canopy-height", craft.from)
	craft.canopy(centre, long, wide, deck, high)
	craft.sampanLights(first, wide, deck, high, centre)
	craft.propulsion()
	craft.fenders()
	craft.loaded("crates", -boatCargoFore*hull.length, first-boatLoadGap,
		boatDrawCrates, maths.V(0.5, 0.3, 0.4), boatCrate)
	craft.loaded("nets", last+boatLoadGap,
		hull.length*spaceHalf-boatNetAft, boatDrawNets,
		maths.V(0.9, 0.2, 0.6), boatNet)
}

// boatLoadGap and boatNetAft are how far a load stands from the canopy
// and how far forward of the transom the nets stop. Chosen.
const (
	boatLoadGap = 0.3
	boatNetAft  = 1.4
)

// canopy is the roof over the middle, arched of slabs or flat, on posts.
func (craft *boat) canopy(centre, long, wide, deck, high float64) {
	reach := high
	if craft.design.chance("canopy-arched", craft.from) {
		craft.arch(centre, long, wide, deck, high)
		reach = boatArchSpring * high
	} else {
		craft.block(0, deck+high, centre, wide, boatSlab, long, boatCanopy)
	}
	if !craft.detailed(boatClumps) {
		return
	}
	for index := range 4 {
		across := boatSide(index) * wide * spaceHalf * boatPostInset
		along := centre + boatSide(index/2)*long*spaceHalf*boatPostInset
		craft.rod(maths.V(across, deck-boatDeckLift, along),
			maths.V(across, deck+reach, along), boatPost, boatDeck)
	}
}

// boatPostInset is how far in from the canopy's corner a post stands,
// as a share of its half width. Chosen.
const boatPostInset = 0.95

// arch is the canopy as slabs along an arc: the arc's rise is a part of
// the canopy's height, and no more than the half width it spans, so the
// arc is no more than a half circle.
func (craft *boat) arch(centre, long, wide, deck, high float64) {
	half := wide * spaceHalf
	rise := math.Min((spaceOne-boatArchSpring)*high, half*boatArchFlat)
	radius := (rise*rise + half*half) / (2 * rise)
	reach := math.Asin(half / radius)
	slabs := boatArchSlabs + 2*craft.rank
	middle := deck + high - radius
	for index := range slabs {
		turn := -reach + 2*reach*(float64(index)+spaceHalf)/float64(slabs)
		sin, cos := math.Sincos(turn)
		chord := 2 * radius * math.Sin(reach/float64(slabs)) * boatArchLap
		normal := maths.V(sin, cos, 0)
		at := maths.V(radius*sin, middle+radius*cos, centre)
		craft.assembly.add(boxShape(chord, boatSlab, long),
			maths.NewSubspace(at.Sub(normal.Scale(boatSlab)),
				maths.Orientation{X: maths.V(cos, -sin, 0), Y: normal,
					Z: maths.ZAxis}, spaceOne), boatCanopy)
	}
}

// boatArchSlabs is the fewest slabs an arch is laid in, and boatArchFlat
// the share of its half width its rise may come to. Chosen.
const (
	boatArchSlabs = 3
	boatArchFlat  = 0.9
)

// sampanLights decides where the sampan's lights stand: the side lights
// on the canopy's front corners, a lantern under it, a lamp on a pole at
// the stern, and a mast pole over the canopy for the top light.
func (craft *boat) sampanLights(first, wide, deck, high, centre float64) {
	reach := wide*spaceHalf + boatSideLamp
	level := deck + boatSideHeight*high
	craft.mounts.port = maths.V(-reach, level, first+boatSideLamp)
	craft.mounts.starboard = maths.V(reach, level, first+boatSideLamp)
	craft.mounts.working = []boatWorking{{lamp: "lantern", lens: boatWarmLens,
		at: maths.V(0, deck+boatLanternHeight*high, centre), toward: maths.Up}}
	stern := craft.hull.length*spaceHalf - boatTransomGap
	level = craft.hull.deckAt(stern)
	craft.mounts.stern = maths.V(boatSternPost, level+boatPostHigh, stern)
	craft.rod(maths.V(boatSternPost, level-boatDeckLift, stern),
		maths.V(boatSternPost, level+boatPostHigh, stern), boatPost, boatSteel)
	pole := maths.V(0, deck+high-boatDeckLift, first+boatPoleBack)
	craft.mounts.top = pole.Add(maths.V(0, craft.design.pick("mast-height",
		craft.from), 0))
	craft.rod(pole, craft.mounts.top, boatPost, boatDeck)
}

// Where the sampan's lights stand: the side lights' distance off the
// canopy and their height as a share of the canopy's, the lantern's
// height as a share of it, the stern lamp's post off the centreline and
// its height, and how far aft of the canopy's front the pole stands.
// All chosen.
const (
	boatSideLamp      = 0.05
	boatSideHeight    = 0.55
	boatLanternHeight = 0.7
	boatSternPost     = 0.3
	boatPostHigh      = 0.7
	boatPoleBack      = 0.25
)

// propulsion is an outboard motor on the transom, which makes the
// sampan a power vessel, or else a sculling oar over the stern.
func (craft *boat) propulsion() {
	stern := craft.hull.length*spaceHalf - boatTransomGap
	deck := craft.hull.deckAt(stern)
	if craft.design.chance("outboard", craft.from) {
		craft.mounts.power = true
		craft.block(0, deck, stern, boatEngine.X, boatEngine.Y, boatEngine.Z,
			boatSteel)
		leg := stern + boatTransomGap
		craft.rod(maths.V(0, deck+boatEngine.Y*spaceHalf, leg),
			maths.V(0, -boatLeg, leg), boatPost, boatSteel)
		return
	}
	craft.rod(maths.V(boatOarPin, deck+boatOarUp, stern-boatOarIn),
		maths.V(boatOarPin+boatOarAside, -boatOarDeep, stern+boatOarOut),
		boatPost, boatDeck)
}

// The motor's leg and the oar: how far the leg reaches under the water,
// and the oar's pin off the centreline, its rise over the deck, its
// distance inside the stern, how far it goes out aft, aside and down.
// All chosen.
const (
	boatLeg      = 0.35
	boatOarPin   = 0.1
	boatOarUp    = 0.4
	boatOarIn    = 0.1
	boatOarOut   = 2.0
	boatOarAside = 0.25
	boatOarDeep  = 0.5
)

// fenders hang along the sides: tyres, or else a rope in straight legs.
func (craft *boat) fenders() {
	if !craft.detailed(boatQuick) {
		return
	}
	if craft.design.chance("tyre-fenders", craft.from) {
		craft.tyres()
		return
	}
	for index := range 2 {
		craft.rope(boatSide(index))
	}
}

// tyres hangs the design's tyres along both sides, a pair of them at
// each of its places, a tyre's axle across the boat.
func (craft *boat) tyres() {
	hull := craft.hull
	count := craft.design.count("tyres", craft.from)
	pairs := (count + 1) / 2
	for index := range count {
		place := (float64(index/2) + spaceHalf) / float64(pairs)
		along := hull.length * (boatTyreFore + boatTyreSpan*place)
		turn := boatSide(index)
		inner := turn * (hull.halfAt(along) - boatTyreSink)
		up := hull.deckAt(along) - hull.camber - boatTyre
		craft.assembly.rodAlong(maths.V(inner, up, along),
			maths.V(turn*boatTyreWide, 0, 0), boatTyre, boatRubber)
	}
}

// Where tyres hang: the first place's distance from the middle as a
// share of the length, forward, the span of them, and how far a tyre's
// inner face is sunk into the hull's side. Chosen.
const (
	boatTyreFore = -0.38
	boatTyreSpan = 0.76
	boatTyreSink = 0.02
)

// rope is a rope along one side, in straight legs that follow the
// deck's edge a little below it.
func (craft *boat) rope(side float64) {
	hull := craft.hull
	point := func(leg int) maths.Vec {
		along := hull.length * (boatTyreFore + boatTyreSpan*float64(leg)/
			boatRopeLegs)
		return maths.V(side*(hull.halfAt(along)+boatRope), hull.deckAt(along)-
			hull.camber-boatRopeDrop, along)
	}
	for leg := range boatRopeLegs {
		craft.rod(point(leg), point(leg+1), boatRope, boatNet)
	}
}

// boatRopeDrop is how far below the deck a rope hangs, in metres.
// Chosen.
const boatRopeDrop = 0.15
