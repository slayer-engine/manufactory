package cities

import (
	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/swatches"
)

// The measures of a hub bridge, in metres, for its first look. They move
// to the bridge culture's data before the hub bridge lands.
const (
	// hubWide is the middle tower along the span and across it, and
	// hubTall its height.
	hubWide = 250.0
	hubTall = 750.0
	// hubVoid is the height of the void under the tower's body that the
	// bridge passes through, and hubLeg the side of each of the four legs
	// at its corners that carry the body over it.
	hubVoid = 220.0
	hubLeg  = 50.0
	// hubRoad is the width of each deck's roadway, both ways of traffic.
	hubRoad = 60.0
	// hubDeck is the top of the lower deck over the water, hubDecks the
	// upper deck's top over the lower's, and hubThick a deck's slab.
	hubDeck  = 62.0
	hubDecks = 16.0
	hubThick = 3.0
	// hubBody is the width of an arm's building, which hangs hubBodyDeep
	// under the lower deck.
	hubBody     = 100.0
	hubBodyDeep = 36.0
	// hubStorey is the height of one storey of an arm's building, and
	// hubBeside how many storeys stand beside each deck's roadway, on the
	// strips of the arm wider than the road: three beside the lower deck
	// fill the headroom under the upper one.
	hubStorey = 3.5
	hubBeside = 3
	// hubSill and hubGlass are the foot of a storey's ribbon of windows
	// over its floor and the ribbon's height; hubBay is the width of one
	// window along it, hubLitShare the share of windows lit, hubHeat their
	// light's colour temperature and hubGlow their glow against the
	// culture's window glow, as an office's is.
	hubSill     = 0.9
	hubGlass    = 2.0
	hubBay      = 6.0
	hubLitShare = 0.35
	hubHeat     = 3500.0
	hubGlow     = 0.3
	// hubProud is how far a window stands out of its storey's face, so it
	// is seen and not lost in the face.
	hubProud = 0.05
	// hubColumns is how far apart the columns stand that carry the upper
	// deck over the lower along an arm, and hubColumn how thick each is.
	hubColumns = 25.0
	hubColumn  = 1.5
	// hubStays is how many stays fan from each face of the tower in each
	// plane, from hubStayLow up to hubStayHigh on the tower, and
	// hubStayThick how thick each is.
	hubStays     = 8
	hubStayLow   = 420.0
	hubStayHigh  = 700.0
	hubStayThick = 1.2
)

// hubDesign is the bridge as a tower in the middle with an arm out of each
// face. The two decks run unbroken from one shore to the other and through
// the tower's void, open on all four sides, under its body on four legs.
//
// Each arm is a building hung under and beside the decks, running on
// through the void to meet the other in the middle, with columns carrying
// the upper deck over the lower, and stays fanned from high on the tower's
// face to the upper deck in the two planes of the arm's sides. Along the
// span is x, across it z, and up y.
func (bridge *Bridge) hubDesign() Design {
	looks := bridge.looks()
	half := bridge.Span / 2
	arm := half - hubWide/2
	parts := hubTower(looks)
	for _, top := range []float64{hubDeck, hubDeck + hubDecks} {
		parts = append(parts, put("deck", Box{bridge.Span, hubThick, hubRoad},
			looks.street, maths.V(-half, top-hubThick, -hubRoad/2)))
	}
	for _, side := range []float64{-1, 1} {
		parts = append(parts, hubArm(side, arm, looks)...)
		parts = append(parts, bridge.hubWindows(side, arm)...)
	}
	return Design{Name: "bridge", Elements: parts}
}

// hubWindows are the windows of one arm's storeys: on every storey, a
// ribbon of dark glass along each face that looks out, the two long sides
// of the arm and, beside a deck, the faces onto its roadway; and in front
// of a share of its bays, a window lit from within.
func (bridge *Bridge) hubWindows(side, arm float64) []placedElement {
	glass, err := material(roleGlazing)
	if err != nil {
		bridge.drawing.fail(err)
		return nil
	}
	lit := *glass
	lit.Name = "cities lit window of a hub bridge"
	lit.Glow = swatches.Light(swatch.Planckian(hubHeat)).Scale(
		bridge.drawing.fixed("window-glow") * hubGlow)
	long := arm + hubWide/2
	start := min(0, side*long)
	half, road := hubBody/2, hubRoad/2
	under := hubDeck - hubThick
	// a face is where it stands across the arm, and which way it looks
	type face struct{ z, out float64 }
	var rows []struct {
		floor float64
		faces []face
	}
	for floor := under - hubBodyDeep; floor+hubStorey <= under+1e-9; floor += hubStorey {
		rows = append(rows, struct {
			floor float64
			faces []face
		}{floor, []face{{-half, -1}, {half, 1}}})
	}
	for _, top := range []float64{hubDeck, hubDeck + hubDecks} {
		for storey := range hubBeside {
			rows = append(rows, struct {
				floor float64
				faces []face
			}{top + float64(storey)*hubStorey, []face{{-half, -1},
				{half, 1}, {-road, 1}, {road, -1}}})
		}
	}
	bays := int(long / hubBay)
	var parts []placedElement
	for storey, row := range rows {
		up := row.floor + hubSill
		for which, each := range row.faces {
			z := each.z + each.out*hubProud/2 - hubProud/2
			parts = append(parts, put("window", Box{long, hubGlass, hubProud},
				glass, maths.V(start, up, z)))
			for bay := range bays {
				if hubSpot(uint64(bridge.seed), side, storey, which,
					bay) >= hubLitShare {
					continue
				}
				x := start + float64(bay)*hubBay + hubBay*0.1
				parts = append(parts, put("lit window", Box{hubBay * 0.8,
					hubGlass, hubProud}, &lit, maths.V(x, up,
					z+each.out*hubProud)))
			}
		}
	}
	return parts
}

// hubSpot is a draw from nought to one for one window of a hub bridge,
// the same for the same seed and window every time.
func hubSpot(seed uint64, side float64, storey, face, bay int) float64 {
	mixed := seed ^ uint64(storey)<<40 ^ uint64(face)<<32 ^ uint64(bay)
	if side > 0 {
		mixed ^= 1 << 63
	}
	mixed += 0x9e3779b97f4a7c15
	mixed = (mixed ^ mixed>>30) * 0xbf58476d1ce4e5b9
	mixed = (mixed ^ mixed>>27) * 0x94d049bb133111eb
	mixed ^= mixed >> 31
	return float64(mixed>>11) / float64(uint64(1)<<53)
}

// hubTower is the middle tower as a gate: four legs at its corners from
// the water up to hubVoid, and its body over them to its full height, so
// that the bridge, every storey of it, passes through a void open on all
// four sides, with the sky beyond it whichever way it is seen.
func hubTower(looks deckLooks) []placedElement {
	half := hubWide / 2
	parts := []placedElement{put("tower", Box{hubWide, hubTall - hubVoid,
		hubWide}, looks.deck, maths.V(-half, hubVoid, -half))}
	for _, x := range []float64{-half, half - hubLeg} {
		for _, z := range []float64{-half, half - hubLeg} {
			parts = append(parts, put("tower leg", Box{hubLeg, hubVoid,
				hubLeg}, looks.deck, maths.V(x, 0, z)))
		}
	}
	return parts
}

// hubArm is one arm, on the side of the tower a sign gives, as long as
// given from the tower's face: its building under the decks, the columns
// between the decks, and the stays.
func hubArm(side, arm float64, looks deckLooks) []placedElement {
	face := side * hubWide / 2
	// the building runs on through the tower's void to its middle, where
	// the other arm's meets it
	long := arm + hubWide/2
	start := min(0, side*long)
	under := hubDeck - hubThick
	var parts []placedElement
	for floor := under - hubBodyDeep; floor+hubStorey <= under+1e-9; floor += hubStorey {
		parts = append(parts, put("arm storey", Box{long, hubStorey, hubBody},
			looks.deck, maths.V(start, floor, -hubBody/2)))
	}
	strip := (hubBody - hubRoad) / 2
	for _, top := range []float64{hubDeck, hubDeck + hubDecks} {
		for storey := range hubBeside {
			floor := top + float64(storey)*hubStorey
			for _, z := range []float64{-hubBody / 2, hubRoad / 2} {
				parts = append(parts, put("arm storey", Box{long, hubStorey,
					strip}, looks.deck, maths.V(start, floor, z)))
			}
		}
	}
	edge := hubRoad/2 + hubColumn
	between := hubDecks - hubThick
	for along := hubColumns; along < long; along += hubColumns {
		x := side*along - hubColumn/2
		for _, z := range []float64{-edge, edge - hubColumn} {
			parts = append(parts, put("column", Box{hubColumn, between,
				hubColumn}, looks.steel, maths.V(x, hubDeck, z)))
		}
	}
	for stay := range hubStays {
		share := float64(stay) / float64(hubStays-1)
		height := hubStayLow + (hubStayHigh-hubStayLow)*share
		reach := arm * float64(stay+1) / float64(hubStays)
		for _, z := range []float64{-hubBody / 2, hubBody / 2} {
			parts = append(parts, chord("stay", maths.V(face, height, z),
				maths.V(face+side*reach, hubDeck+hubDecks, z), hubStayThick,
				looks.steel))
		}
	}
	return parts
}
