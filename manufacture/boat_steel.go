package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// The steel boats: an inshore fishing boat, with its wheelhouse aft of
// the middle, a mast with booms, floodlights and tyres along its sides;
// and a passenger ferry, with a long low cabin and a row of lit windows.
// Their houses are alike, a box under a roof, and are made alike.
// Every proportion here is chosen.
const (
	boatEaves      = 0.3  // chosen: metres a roof stands out past its house, in length and width
	boatRoofThick  = 0.08 // chosen: metres a roof is thick
	boatHouseReach = 0.9  // chosen: how much of the deck's room across a house may take
	boatGlassDepth = 0.05 // chosen: metres a window is thick, half of it proud of the wall
	boatWindowLow  = 0.45 // chosen: how high up a house a window's foot stands, as a share of the house
	boatWindowTall = 0.35 // chosen: how tall a window is, as a share of the house
	boatWindowFill = 0.62 // chosen: how much of its pitch a ferry's window takes
	boatWindowRun  = 0.92 // chosen: how much of a house's length its windows run along
	boatFunnelBack = 0.4  // chosen: metres aft of a wheelhouse its funnel stands
	boatFunnelWide = 0.25 // chosen: metres across a funnel's radius
	boatFunnelCap  = 0.12 // chosen: metres a funnel's rust cap is deep
)

// house is the deckhouse: a box on the deck, no wider than the room the
// deck has along its length, under a roof. It stands on the lower of the
// deck's heights at its two ends and is sunk a little into it. It gives
// its base and the top of its roof.
func (craft *boat) house(centre, long, wide, high float64) (base, roof float64) {
	hull := craft.hull
	front, back := centre-long*spaceHalf, centre+long*spaceHalf
	wide = math.Min(wide, 2*boatHouseReach*hull.room(front, back))
	base = math.Min(hull.deckAt(front), hull.deckAt(back)) - boatDeckLift
	return base, craft.storey(centre, long, wide, base, high)
}

// storey is a box of a house, standing on a base, with a roof: it gives
// the top of its roof, and puts its windows where its design has them.
func (craft *boat) storey(centre, long, wide, base, high float64) float64 {
	craft.block(0, base, centre, wide, high, long, boatHouse)
	craft.block(0, base+high, centre, wide+boatEaves, boatRoofThick,
		long+boatEaves, boatSteel)
	craft.windows(centre, long, wide, base, high)
	return base + high + boatRoofThick
}

// window is one window of a wall: a thin box standing a little proud of
// it, lit or dark.
func (craft *boat) window(across, up, along, wide, tall, long float64,
	lit bool) {
	material := boatGlass
	if lit {
		material = boatWindow
	}
	craft.block(across, up, along, wide, tall, long, material)
}

// glowing is whether a window, by its stream, is lit: by a draw of its
// own, below the design's share of windows lit.
func (craft *boat) glowing(stream int) bool {
	return craft.from.draw(housing, boatDrawWindows+stream, 0) <
		craft.design.pick("lit-windows", craft.from)
}

// windows are the windows of a storey: a window at the front and, on
// each side, a row of them at the ferry's spacing or a single long one
// where the design gives no spacing or the detail is low.
func (craft *boat) windows(centre, long, wide, base, high float64) {
	level, tall := base+boatWindowLow*high, boatWindowTall*high
	craft.window(0, level, centre-long*spaceHalf, wide*boatWindowRun, tall,
		boatGlassDepth, craft.glowing(0))
	pitch := craft.design.pick("window-spacing", craft.from)
	count := int(long * boatWindowRun / math.Max(pitch, spaceOne))
	if pitch == 0 || !craft.detailed(boatQuick) {
		count, pitch = 1, long*boatWindowRun
	}
	for index := range 2 * count {
		turn := boatSide(index)
		along := centre + (float64(index/2)-float64(count-1)*spaceHalf)*pitch
		craft.window(turn*wide*spaceHalf, level, along, boatGlassDepth, tall,
			pitch*boatWindowFill, craft.glowing(index+1))
	}
}

// funnel is a funnel standing on a roof, its height from the design's
// figures, with a cap of rust.
func (craft *boat) funnel(across, along, roof float64) {
	top := roof + craft.design.pick("funnel-height", craft.from)
	craft.rod(maths.V(across, roof-boatDeckLift, along),
		maths.V(across, top, along), boatFunnelWide, boatSteel)
	craft.rod(maths.V(across, top-boatFunnelCap, along),
		maths.V(across, top, along), boatFunnelWide*boatFunnelFlare,
		boatRust)
}

// boatFunnelFlare is how much wider than its funnel a cap is. Chosen.
const boatFunnelFlare = 1.1

// fishing builds the fishing boat's fittings and decides where its
// lights go.
func (craft *boat) fishing() {
	hull, design := craft.hull, craft.design
	at := design.pick("house-position", craft.from)
	long := hull.length * design.pick("house-length", craft.from)
	wide := hull.beam * design.pick("house-width", craft.from)
	centre := hull.z(at)
	base, roof := craft.house(centre, long,
		wide, design.pick("house-height", craft.from))
	craft.funnel(wide*boatFunnelAside, centre+long*spaceHalf+boatFunnelBack,
		roof)
	craft.rigging(at, centre, long, roof)
	craft.floods(centre, long, wide, roof)
	craft.fishingLights(centre, long, wide, base, roof)
	craft.tyres()
	craft.deckGear(at, centre, long)
}

// boatFunnelAside is how far off the centreline a fishing boat's funnel
// stands, as a share of the house's width. Chosen.
const boatFunnelAside = 0.25

// deckGear is what lies on the fishing boat's deck: a hatch forward of
// the wheelhouse, a winch aft of it, crates aft and nets forward.
func (craft *boat) deckGear(at, centre, long float64) {
	hull := craft.hull
	if craft.detailed(boatClumps) {
		hatch := hull.z(at - boatHatchGap)
		craft.block(0, hull.deckAt(hatch)-boatDeckLift, hatch, boatHatch.X,
			boatHatch.Y, boatHatch.Z, boatSteel)
		winch := centre + long*spaceHalf + boatWinchGap
		craft.block(0, hull.deckAt(winch)-boatDeckLift, winch, boatWinch.X,
			boatWinch.Y, boatWinch.Z, boatRust)
	}
	aft := centre + long*spaceHalf + boatWinchGap + boatWinch.Z
	craft.loaded("crates", aft, hull.length*spaceHalf-boatNetAft,
		boatDrawCrates, maths.V(0.5, 0.3, 0.4), boatCrate)
	craft.loaded("nets", hull.z(boatNetFore), hull.z(at-boatMastFore*2),
		boatDrawNets, maths.V(0.9, 0.2, 0.6), boatNet)
}

// What lies on a fishing boat's deck: the hatch's and the winch's
// sizes, width, height and length; how far forward of the wheelhouse the
// hatch stands, as a share of the length; how far aft of it the winch
// stands, in metres; and where the nets begin, as a share of the length
// from the bow. All chosen.
var (
	boatHatch = maths.V(1.6, 0.35, 1.3)
	boatWinch = maths.V(0.7, 0.5, 0.6)
)

const (
	boatHatchGap = 0.1
	boatWinchGap = 0.7
	boatNetFore  = 0.1
)

// rigging is the mast, forward of the wheelhouse, with a boom to each
// side and stays down to the bow and the roof.
func (craft *boat) rigging(at, centre, long, roof float64) {
	hull := craft.hull
	along := hull.z(at - boatMastFore)
	deck := hull.deckAt(along) - boatDeckLift
	top := maths.V(0, deck+craft.design.pick("mast-height", craft.from),
		along)
	craft.mounts.top = top
	craft.rod(maths.V(0, deck, along), top, boatMastRadius, boatSteel)
	if !craft.detailed(boatClumps) {
		return
	}
	boom := craft.design.pick("boom-length", craft.from)
	for index := range 2 {
		tip := maths.V(boatSide(index)*boom*boatBoomOut,
			deck+boatBoomFoot+boom*boatBoomUp, along-boom*boatBoomFore)
		craft.rod(maths.V(0, deck+boatBoomFoot, along), tip, boatBoomRadius,
			boatSteel)
	}
	bow := hull.z(boatStayBow)
	craft.rod(top, maths.V(0, hull.deckAt(bow), bow), boatStay, boatSteel)
	craft.rod(top, maths.V(0, roof, centre+long*spaceHalf), boatStay,
		boatSteel)
}

// The mast, its booms and its stays: how far forward of the wheelhouse
// the mast stands, as a share of the length; its radius; how far out,
// up and forward a boom reaches as shares of its length, how high above
// the deck its foot is and its radius; where the forestay lands, as a
// share of the length from the bow; and the stays' radius. All chosen.
const (
	boatMastFore   = 0.22
	boatMastRadius = 0.09
	boatBoomOut    = 0.8
	boatBoomUp     = 0.45
	boatBoomFore   = 0.2
	boatBoomFoot   = 0.8
	boatBoomRadius = 0.05
	boatStayBow    = 0.04
	boatStay       = 0.012
)

// floods are the floodlights: a pair at the front of the wheelhouse roof
// looking forward and down, and, if the design has more, a pair on the
// mast looking aft and down. Each is a housing with a lens, and a lamp.
func (craft *boat) floods(centre, long, wide, roof float64) {
	count := craft.design.count("floods", craft.from)
	for index := range count {
		turn := boatSide(index)
		at := maths.V(turn*wide*boatFloodAside, roof+boatFloodUp,
			centre-long*spaceHalf)
		toward := maths.V(turn*boatFloodOut, -boatFloodDown, -spaceOne)
		if index >= 2 {
			mast := craft.mounts.top
			at = maths.V(turn*boatFloodMast, mast.Y*boatFloodHeight, mast.Z)
			toward = maths.V(turn*boatFloodOut, -boatFloodDown, spaceOne)
		}
		craft.block(at.X, at.Y-boatFloodBox/2, at.Z, boatFloodBox,
			boatFloodBox, boatFloodBox, boatSteel)
		craft.mounts.working = append(craft.mounts.working, boatWorking{
			lamp: "flood", lens: boatWhiteLens, toward: toward.Unit(),
			at: at.Add(toward.Unit().Scale(boatFloodBox))})
	}
}

// Where the floodlights stand and look: how far off the centreline a
// roof light is, as a share of the wheelhouse's width; how high over the
// roof; how far a mast light is off the mast and how high up it as a
// share of the mast's height; how far outward and how far down each
// looks; and the housing's size in metres. All chosen.
const (
	boatFloodAside  = 0.4
	boatFloodUp     = 0.2
	boatFloodMast   = 0.2
	boatFloodHeight = 0.6
	boatFloodOut    = 0.35
	boatFloodDown   = 0.45
	boatFloodBox    = 0.22
)

// fishingLights decides where the side lights, the stern lamp and the
// top light stand: the side lights at the wheelhouse's front corners, the
// stern lamp on a post at the transom, the top light on the mast.
func (craft *boat) fishingLights(centre, long, wide, base, roof float64) {
	front := centre - long*spaceHalf
	reach := wide*spaceHalf + boatSideLamp + boatWallLamp
	level := base + boatSideHeight*(roof-base)
	craft.mounts.port = maths.V(-reach, level, front)
	craft.mounts.starboard = maths.V(reach, level, front)
	craft.sternPost()
	craft.mounts.power = true
}

// boatWallLamp is how much further off a wall than a canopy's a house's
// side lights stand, in metres. Chosen.
const boatWallLamp = 0.05

// sternPost is a lamp on a post at the transom, on the centreline.
func (craft *boat) sternPost() {
	stern := craft.hull.length*spaceHalf - boatTransomGap
	deck := craft.hull.deckAt(stern)
	craft.mounts.stern = maths.V(0, deck+boatPostHigh, stern)
	craft.rod(maths.V(0, deck-boatDeckLift, stern), craft.mounts.stern,
		boatPost, boatSteel)
}

// ferry builds the ferry's fittings and decides where its lights go:
// the long cabin, an upper storey over its front where the seed gives
// one, a funnel aft of that, a mast on the top and cabin lamps under the
// eaves.
func (craft *boat) ferry() {
	hull, design := craft.hull, craft.design
	long := hull.length * design.pick("house-length", craft.from)
	wide := hull.beam * design.pick("house-width", craft.from)
	centre := hull.z(design.pick("house-position", craft.from))
	base, roof := craft.house(centre, long, wide,
		design.pick("house-height", craft.from))
	top, front, across := roof, centre-long*spaceHalf, wide
	if design.chance("upper-deck", craft.from) {
		middle := centre - long*boatUpperFore
		across = wide * boatUpperWide
		top = craft.storey(middle, long*boatUpperLong, across, roof,
			boatUpperHigh*(roof-base))
		front = middle - long*boatUpperLong*spaceHalf
	}
	craft.funnel(0, centre+long*boatFunnelAft, roof)
	craft.ferryMast(centre-long*boatUpperFore, top)
	craft.ferryLights(front, across, top)
	craft.cabinLamps(centre, long, wide, base, roof)
	craft.tyres()
}

// The ferry's upper storey: how far forward of the cabin's middle it
// stands, how long and how wide it is as shares of the cabin's, how tall
// as a share of the cabin's height; and how far aft of the cabin's
// middle its funnel stands as a share of the cabin's length. All chosen.
const (
	boatUpperFore = 0.2
	boatUpperLong = 0.4
	boatUpperWide = 0.72
	boatUpperHigh = 0.85
	boatFunnelAft = 0.22
)

// ferryMast is the mast on the ferry's top roof, its top the top light.
func (craft *boat) ferryMast(along, roof float64) {
	craft.mounts.top = maths.V(0, roof+craft.design.pick("mast-height",
		craft.from), along)
	craft.rod(maths.V(0, roof-boatDeckLift, along), craft.mounts.top,
		boatMastRadius, boatSteel)
	craft.mounts.power = true
}

// ferryLights decides where the side lights and the stern lamp stand:
// the side lights at the front corners of the top roof, the stern lamp
// on a post at the transom.
func (craft *boat) ferryLights(front, across, roof float64) {
	reach := across*spaceHalf + boatEaves*spaceHalf + boatSideLamp
	craft.mounts.port = maths.V(-reach, roof+boatSideLamp, front)
	craft.mounts.starboard = maths.V(reach, roof+boatSideLamp, front)
	craft.sternPost()
}

// cabinLamps are the lamps under the cabin's eaves, which light the
// deck outside its windows: one at each end of each side.
func (craft *boat) cabinLamps(centre, long, wide, base, roof float64) {
	for index := range boatCabinLamps {
		turn := boatSide(index)
		along := centre + boatSide(index/2)*long*boatCabinAt
		craft.mounts.working = append(craft.mounts.working, boatWorking{
			lamp: "cabin", lens: boatWarmLens,
			at: maths.V(turn*(wide*spaceHalf+boatCabinOut), roof-
				(roof-base)*boatCabinDown, along),
			toward: maths.V(turn*boatFloodOut, -spaceOne, 0).Unit()})
	}
}

// The ferry's cabin lamps: how many, how far along the cabin as a share
// of its length, how far off its wall, and how far below its roof as a
// share of its height. All chosen.
const (
	boatCabinLamps = 4
	boatCabinAt    = 0.3
	boatCabinOut   = 0.3
	boatCabinDown  = 0.1
)
