package cities

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// condominiumCulture is the culture a condominium is drawn from: the
// one that says how tall its buildings are and how they stand about
// their court.
const condominiumCulture = "condominium"

// half is how many times a distance across is its distance from the
// middle: a court's sides stand half its width from its centre.
const half = 2

// court is the ground the buildings of a condominium share: its size,
// and the buildings drawn for it.
type court struct {
	width, depth float64
	colours      []option
	cladding     []option
	ground       Terrain
}

// Condominium is two to four buildings of stacked flats, four or five
// storeys each, drawn together around one court. The buildings stand on
// its sides, north first, then south, east and west, each with its front
// turned to the court. Each has a stair core, a vertical mass standing
// a little proud of its front, with the entrance in its foot and a
// slit of window at each landing.
//
// The court is paved and shared: no building has ground of its own. The
// north and south buildings are as long as the court is wide, and the
// east and west buildings as long as it is deep, so that the four make a
// block with the court at its middle.
func Condominium(seed Seed) (Design, error) {
	return CondominiumOn(seed, nil)
}

// CondominiumOn is a condominium on a slope: the court and each building
// stood on the ground under its own footprint, so that they step down a
// hillside. The ground is in the condominium's frame, its court's middle
// at the origin. With no ground it is the condominium on flat ground.
func CondominiumOn(seed Seed, ground Terrain) (Design, error) {
	return CondominiumAt(seed, ground, "")
}

// CondominiumAt is a condominium on a slope with its faces drawn at a
// detail level, as TerraceAt draws a terrace's.
func CondominiumAt(seed Seed, ground Terrain, level Detail) (Design, error) {
	drawing, err := newDrawer(condominiumCulture, seed)
	if err != nil {
		return Design{}, err
	}
	drawing.level = level
	drawing.homes = level == demoLevel
	at := Place{}
	shared := court{width: drawing.number("court-width", at),
		depth: drawing.number("court-depth", at), ground: ground}
	count := drawing.count("buildings", at)
	shared.colours = drawing.colours(count)
	shared.cladding = drawing.options("cladding")
	parts := shared.paving(drawing)
	for index := range count {
		building := shared.building(drawing, index)
		parts = append(parts, building...)
	}
	if drawing.trouble != nil {
		return Design{}, drawing.trouble
	}
	return Design{Name: "condominium", Elements: parts}, nil
}

// paving is the court's floor: a thin slab, in the paving's colour.
func (shared court) paving(drawing *drawer) []Placed {
	slab := drawing.options("paving-colour")
	look := paint("paving", drawing.pick("paving-colour", slab, Place{}))
	form := Box{shared.width, drawing.fixed("paving-thickness"),
		shared.depth}
	paved := []Placed{put("court", form, look,
		maths.V(-shared.width/half, 0, -shared.depth/half))}
	if drawing.homes {
		paved = append(paved, shared.furnish(drawing)...)
	}
	parts, err := plant(paved, Rect{-shared.width / half,
		-shared.depth / half, shared.width / half, shared.depth / half},
		shared.ground)
	drawing.fail(err)
	return parts
}

// building is the index'th building of the court: drawn in its own
// frame, with its front to positive z, and then stood on its side of the
// court, turned to face it.
func (shared court) building(drawing *drawer, index int) []Placed {
	at := Place{Bay: index}
	length, turn := shared.width, 0.0
	if index >= 2 {
		length = shared.depth
	}
	depth := drawing.number("building-depth", at)
	shape := massShape{width: length, depth: depth,
		storeys: drawing.count("storeys", at), door: doorNone}
	core := drawing.fixed("core-width")
	shape.from = drawing.fixed("core-offset") + core +
		drawing.fixed("min-gap")
	wall := wall(shared.colours[index], drawing.pick("cladding",
		shared.cladding, at))
	house := drawing.house(at, shape, wall)
	parts, err := house.Parts()
	drawing.fail(err)
	parts = append(parts, shared.stair(drawing, at, shape, wall)...)
	if drawing.homes {
		parts = append(parts, shared.topAndBase(drawing, at, shape, house)...)
	}
	origin := shared.corner(index, depth)
	if index > 0 {
		turn = []float64{0, math.Pi, -quarterTurn, quarterTurn}[index]
	}
	space := maths.NewSubspace(origin, maths.Rotation(maths.YAxis, turn), 0)
	standing, err := plant(within(parts, space), footprintOf(space, length,
		depth+drawing.fixed("core-proud")), shared.ground)
	drawing.fail(err)
	return standing
}

// corner is where the back left corner of a building stands on the
// ground: the building's depth out from its side of the court. The turns
// of the west and east buildings make their lengths run along z.
func (shared court) corner(index int, depth float64) maths.Vec {
	across, along := shared.width/half, shared.depth/half
	switch index {
	case 0:
		return maths.V(-across, 0, -along-depth)
	case 1:
		return maths.V(across, 0, along+depth)
	case 2:
		return maths.V(across+depth, 0, -along)
	}
	return maths.V(-across-depth, 0, along)
}

// stair is a building's stair core: a box standing out of the front by
// the culture's proud, one storey taller than the building, with the
// entrance in the lowest storey and a narrow window in each of the rest
// but the top, the stair head. It is drawn as a house of its own.
func (shared court) stair(drawing *drawer, at Place, shape massShape,
	wall *thing.Material) []Placed {
	width := drawing.fixed("core-width")
	proud := drawing.fixed("core-proud")
	sunk := drawing.fixed("core-sunk")
	narrow := massShape{width: width, depth: proud + sunk,
		storeys: shape.storeys + 1, door: doorNone}
	core := drawing.house(at, narrow, wall)
	core.Facade.Storeys = shared.landings(drawing, at, narrow)
	parts, err := core.Parts()
	drawing.fail(err)
	place := maths.V(drawing.fixed("core-offset"), 0, shape.depth-sunk)
	standing := within(parts, standingAt(place))
	if drawing.homes {
		standing = append(standing, drawing.canopy(shape.depth+proud,
			drawing.fixed("core-offset"))...)
	}
	return standing
}

// landings are the openings of a stair core's front: the entrance, then
// a narrow window for each landing, and none in the stair head.
func (shared court) landings(drawing *drawer, at Place,
	shape massShape) [][]Opening {
	storeys := make([][]Opening, shape.storeys)
	door := drawing.door(at)
	door.Left = (shape.width - door.Width) / half
	door.Extra.Portal = true
	storeys[0] = []Opening{door}
	for index := 1; index < shape.storeys-1; index++ {
		here := at
		here.Storey = index
		slit := drawing.window(here)
		slit.Width = drawing.fixed("landing-window-width")
		slit.Left = (shape.width - slit.Width) / half
		slit.Extra = Extra{Under: guardUnder}
		storeys[index] = []Opening{slit}
	}
	return storeys
}
