package cities

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// The roles of the small parts a yurt is drawn with at the demo level.
// What each is made of is in data.
const (
	// RolePole is a roof pole, a uni.
	RolePole Role = "pole"
	// RoleRope is a rope of hair that ties the felt down.
	RoleRope Role = "rope"
	// RoleBand is a woven band round the roof or the wall.
	RoleBand Role = "band"
	// RoleDoorFrame is the painted frame round the door.
	RoleDoorFrame Role = "doorframe"
	// RolePaint is the painted panels of the door.
	RolePaint Role = "paint"
)

// bothSides is two: the two ends of a chord, the two layers of a khana.
const bothSides = 2

// latticeSizes are the measures of the khana, the lattice wall: its slats
// and the rail round its top. Metres, but the rise, in degrees.
type latticeSizes struct {
	width, leaf, pitch, rise, railHeight, railProud float64
}

// poleSizes are the roof poles: how many, how thick, and how far each
// reaches past the wall's top.
type poleSizes struct {
	count               int
	thickness, overhang float64
}

// feltSizes are the sheets of felt up the roof: how many, how far each
// stands out of the last, and how far each laps under the next, as a
// share of the roof's height.
type feltSizes struct {
	layers         int
	thickness, lap float64
}

// tieSizes are the ropes and the woven bands that tie the felt, and the
// band round the wall. Places up the roof are shares of its height.
type tieSizes struct {
	ropes, bands                                     int
	ropeFirst, ropeGap, ropeThickness                float64
	bandFirst, bandGap, bandWidth, bandProud, atWall float64
}

// toonoSizes are the crown ring's bars and spokes, in metres.
type toonoSizes struct {
	segments, spokes                  int
	bar, spokeWidth, spokeHeight, hub float64
}

// doorSizes are the frame round the door and the panels painted on it,
// in metres.
type doorSizes struct {
	bar, depth, inset, proud float64
	panels                   int
}

// yurtFine is every measure of the demo level's small parts.
type yurtFine struct {
	lattice latticeSizes
	poles   poleSizes
	felt    feltSizes
	ties    tieSizes
	toono   toonoSizes
	door    doorSizes
}

// readYurtFine is the demo level's measures from data, or why one is not
// there.
func readYurtFine() (yurtFine, error) {
	reader := &choiceReader{}
	fine := yurtFine{
		lattice: latticeSizes{reader.of("lattice-slat-width"),
			reader.of("lattice-slat-leaf"), reader.of("lattice-slat-pitch"),
			reader.of("lattice-slat-rise"),
			reader.of("lattice-rail-height"),
			reader.of("lattice-rail-proud")},
		poles: poleSizes{reader.whole("pole-count"),
			reader.of("pole-thickness"), reader.of("pole-overhang")},
		felt: feltSizes{reader.whole("felt-layers"),
			reader.of("felt-thickness"), reader.of("felt-lap")},
		ties: readTies(reader), toono: readToono(reader),
		door: doorSizes{reader.of("door-frame-bar"),
			reader.of("door-frame-depth"), reader.of("door-panel-inset"),
			reader.of("door-panel-proud"), reader.whole("door-panels")},
	}
	return fine, reader.trouble
}

// readTies is the ropes' and bands' measures, read from data.
func readTies(reader *choiceReader) tieSizes {
	return tieSizes{ropes: reader.whole("rope-count"),
		bands:     reader.whole("band-count"),
		ropeFirst: reader.of("rope-first"), ropeGap: reader.of("rope-gap"),
		ropeThickness: reader.of("rope-thickness"),
		bandFirst:     reader.of("band-first"),
		bandGap:       reader.of("band-gap"),
		bandWidth:     reader.of("band-width"),
		bandProud:     reader.of("band-proud"),
		atWall:        reader.of("wall-band-at")}
}

// readToono is the crown ring's measures, read from data.
func readToono(reader *choiceReader) toonoSizes {
	return toonoSizes{segments: reader.whole("toono-segments"),
		spokes: reader.whole("toono-spokes"), bar: reader.of("toono-bar"),
		spokeWidth:  reader.of("toono-spoke-width"),
		spokeHeight: reader.of("toono-spoke-height"),
		hub:         reader.of("toono-hub-radius")}
}

// roofRadius is the radius of the roof's cone at a height above the
// ground, between the wall's top and the crown.
func (sizes yurtSizes) roofRadius(height float64) float64 {
	rise := (height - sizes.wallHeight) / (sizes.roofTop - sizes.wallHeight)
	return sizes.wallRadius + rise*(sizes.crownRadius-sizes.crownLap-
		sizes.wallRadius)
}

// yurtDress is a yurt's sizes, its small parts' sizes and the materials
// it reads, for drawing it part by part.
type yurtDress struct {
	sizes   yurtSizes
	fine    yurtFine
	clothes *wardrobe
}

// YurtAt is the yurt drawn for a detail level. Below the demo level it is
// the yurt as it was, whole. At the demo level the wall is a lattice of
// crossed slats, the roof is poles under sheets of felt tied with ropes
// and bands, the crown is a ring with spokes, and the door has a frame
// and painted panels.
func YurtAt(level Detail) (Design, error) {
	design, err := Yurt()
	if err != nil || level != demoLevel {
		return design, err
	}
	sizes, err := readSizes()
	if err != nil {
		return Design{}, err
	}
	fine, err := readYurtFine()
	if err != nil {
		return Design{}, err
	}
	dress := yurtDress{sizes: sizes, fine: fine, clothes: &wardrobe{}}
	parts := dress.parts()
	if dress.clothes.trouble != nil {
		return Design{}, dress.clothes.trouble
	}
	design.Massing = dress.masses()
	design.Elements = append(design.Elements, parts...)
	return design, nil
}

// parts is everything placed on the yurt at the demo level, besides its
// door.
func (dress yurtDress) parts() []Placed {
	parts := dress.lattice()
	for _, more := range [][]Placed{dress.rail(), dress.poles(),
		dress.ties(), dress.toono(), dress.doorway()} {
		parts = append(parts, more...)
	}
	return parts
}

// masses are the demo yurt's closed volumes: the felt lining the khana,
// the roof's under-felt, and the sheets laid up it.
func (dress yurtDress) masses() []Mass {
	sizes := dress.sizes
	lined := Circle{Radius: sizes.wallRadius - dress.fine.lattice.leaf/half}
	wall := Circle{Radius: sizes.wallRadius}
	roofEnd := Circle{Radius: sizes.crownRadius - sizes.crownLap}
	return append([]Mass{
		{Name: "lining", Role: RoleCover, Place: maths.Local(),
			Form: Prism{Bottom: lined, Top: lined, Height: sizes.wallHeight}},
		{Name: "roof", Role: RoleCover, Place: lifted(sizes.wallHeight),
			Form: Prism{Bottom: wall, Top: roofEnd,
				Height: sizes.roofTop - sizes.wallHeight}},
	}, dress.sheets()...)
}

// sheets are the felt laid up the roof in layers. Each stands out of the
// one below and begins where that one's share ends, and reaches up a lap
// under the next, so the foot of each is a lip.
func (dress yurtDress) sheets() []Mass {
	sizes, felt := dress.sizes, dress.fine.felt
	roof := sizes.roofTop - sizes.wallHeight
	step := roof / float64(felt.layers)
	var sheets []Mass
	for index := range felt.layers {
		low := sizes.wallHeight + float64(index)*step
		high := math.Min(sizes.roofTop, low+step+felt.lap*roof)
		out := float64(index+1) * felt.thickness
		sheets = append(sheets, Mass{Name: "felt", Role: RoleCover,
			Place: lifted(low), Form: Prism{
				Bottom: Circle{Radius: sizes.roofRadius(low) + out},
				Top:    Circle{Radius: sizes.roofRadius(high) + out},
				Height: high - low}})
	}
	return sheets
}

// lattice is the khana: at stations round the wall, two slats cross, one
// leaning each way, the second in front of the first. Each climbs the
// wall's height, less its own width.
func (dress yurtDress) lattice() []Placed {
	sizes, slat := dress.sizes, dress.fine.lattice
	rise := slat.rise * math.Pi / halfTurn
	count := int(math.Round(fullTurn * sizes.wallRadius / slat.pitch))
	size := Box{slat.width, (sizes.wallHeight - slat.width) / math.Sin(rise),
		slat.leaf}
	wood := dress.clothes.of(RoleFrame)
	var slats []Placed
	for index := range count {
		heading := fullTurn * float64(index) / float64(count)
		for layer, lean := range []float64{quarterTurn - rise,
			rise - quarterTurn} {
			frame := radial(heading, sizes.wallRadius+float64(layer)*slat.leaf,
				sizes.wallHeight/half)
			slats = append(slats, part("slat", size, wood,
				mounted(size, maths.Rotation(maths.ZAxis, lean), frame)))
		}
	}
	return slats
}

// rail is the ring round the top of the khana, where the poles seat.
func (dress yurtDress) rail() []Placed {
	sizes, lattice := dress.sizes, dress.fine.lattice
	round := Circle{Radius: sizes.wallRadius + lattice.railProud}
	return []Placed{part("rail", Prism{Bottom: round, Top: round,
		Height: lattice.railHeight}, dress.clothes.of(RoleFrame),
		lifted(sizes.wallHeight-lattice.railHeight))}
}

// poles are the uni: each runs from the khana's top to the crown ring,
// and a little past the top outside it, where its end shows under the
// felt's foot.
func (dress yurtDress) poles() []Placed {
	sizes, fine := dress.sizes, dress.fine.poles
	foot := maths.V(0, sizes.wallHeight, sizes.wallRadius)
	head := maths.V(0, sizes.roofTop, sizes.crownRadius-sizes.crownLap)
	start := foot.Sub(head.Sub(foot).Unit().Scale(fine.overhang))
	pole := []Placed{rod("pole", start, head, fine.thickness,
		dress.clothes.of(RolePole))}
	var poles []Placed
	for index := range fine.count {
		poles = append(poles,
			spun(pole, fullTurn*float64(index)/float64(fine.count))...)
	}
	return poles
}

// hoop is a ring that follows the roof's slope, of a width up the roof,
// standing off the roof by a distance, from a share of the roof's height.
func (dress yurtDress) hoop(name string, material *thing.Material,
	share, width, standoff float64) Placed {
	sizes := dress.sizes
	low := sizes.wallHeight + share*(sizes.roofTop-sizes.wallHeight)
	return part(name, Prism{
		Bottom: Circle{Radius: sizes.roofRadius(low) + standoff},
		Top:    Circle{Radius: sizes.roofRadius(low+width) + standoff},
		Height: width}, material, lifted(low))
}

// ties are the ropes and the woven bands that hold the felt down, and the
// band round the khana.
func (dress yurtDress) ties() []Placed {
	fine := dress.fine
	laid := float64(fine.felt.layers) * fine.felt.thickness
	rope, band := dress.clothes.of(RoleRope), dress.clothes.of(RoleBand)
	var ties []Placed
	for index := range fine.ties.ropes {
		share := fine.ties.ropeFirst + float64(index)*fine.ties.ropeGap
		ties = append(ties, dress.hoop("rope", rope, share,
			fine.ties.ropeThickness, laid+fine.ties.ropeThickness))
	}
	for index := range fine.ties.bands {
		share := fine.ties.bandFirst + float64(index)*fine.ties.bandGap
		ties = append(ties, dress.hoop("band", band, share,
			fine.ties.bandWidth, laid+fine.ties.bandProud))
	}
	return append(ties, dress.wallBand(band))
}

// wallBand is the woven band round the khana, over both layers of slats.
func (dress yurtDress) wallBand(band *thing.Material) Placed {
	sizes, fine := dress.sizes, dress.fine
	round := Circle{Radius: sizes.wallRadius +
		bothSides*fine.lattice.leaf + fine.ties.bandProud}
	return part("band", Prism{Bottom: round, Top: round,
		Height: fine.ties.bandWidth}, band,
		lifted(sizes.wallHeight*fine.ties.atWall))
}

// toono is the crown ring: straight bars set end to end round the ring's
// radius, with the spokes across it.
func (dress yurtDress) toono() []Placed {
	sizes, fine := dress.sizes, dress.fine.toono
	dark := dress.clothes.of(RoleCrown)
	chord := bothSides * sizes.crownRadius * math.Tan(math.Pi/float64(
		fine.segments))
	bar := Box{chord, sizes.crownSeat + sizes.crownRise, fine.bar}
	var ring []Placed
	for index := range fine.segments {
		heading := fullTurn * float64(index) / float64(fine.segments)
		ring = append(ring, part("toono", bar, dark, seated(bar,
			radial(heading, sizes.crownRadius-fine.bar/half,
				sizes.roofTop-sizes.crownSeat))))
	}
	return append(ring, dress.spokes(dark)...)
}

// spokes are the bars across the crown ring from its hub to its bars,
// with their tops level with the ring's.
func (dress yurtDress) spokes(dark *thing.Material) []Placed {
	sizes, fine := dress.sizes, dress.fine.toono
	outer := sizes.crownRadius - fine.bar
	size := Box{fine.spokeWidth, fine.spokeHeight, outer - fine.hub}
	level := sizes.roofTop + sizes.crownRise - fine.spokeHeight
	round := Circle{Radius: fine.hub}
	spokes := []Placed{part("hub", Prism{Bottom: round, Top: round,
		Height: fine.spokeHeight}, dark, lifted(level))}
	for index := range fine.spokes {
		heading := fullTurn * float64(index) / float64(fine.spokes)
		spokes = append(spokes, part("spoke", size, dark, seated(size,
			radial(heading, (fine.hub+outer)/half, level))))
	}
	return spokes
}

// doorway is the frame round the door, two jambs and a lintel, and the
// panels painted on it, as they stand in the door's own place.
func (dress yurtDress) doorway() []Placed {
	sizes, fine := dress.sizes, dress.fine.door
	across, back := sizes.doorWidth, -fine.depth/half
	jamb := Box{fine.bar, sizes.doorHeight + fine.bar, fine.depth}
	lintel := Box{across, fine.bar, fine.depth}
	frame := dress.clothes.of(RoleDoorFrame)
	parts := []Placed{
		part("jamb", jamb, frame,
			standingAt(maths.V(-across/half-fine.bar, 0, back))),
		part("jamb", jamb, frame, standingAt(maths.V(across/half, 0, back))),
		part("lintel", lintel, frame,
			standingAt(maths.V(-across/half, sizes.doorHeight, back)))}
	return within(append(parts, dress.panels()...), sizes.doorPlace())
}

// panels are the painted panels up the door, inset from its edges and
// from each other, standing out of its face.
func (dress yurtDress) panels() []Placed {
	sizes, fine := dress.sizes, dress.fine.door
	each := (sizes.doorHeight - float64(fine.panels+1)*fine.inset) /
		float64(fine.panels)
	size := Box{sizes.doorWidth - bothSides*fine.inset, each, fine.proud}
	paint := dress.clothes.of(RolePaint)
	var panels []Placed
	for index := range fine.panels {
		foot := fine.inset + float64(index)*(each+fine.inset)
		panels = append(panels, part("panel", size, paint, standingAt(
			maths.V(-size.Width/half, foot, sizes.doorThickness/half))))
	}
	return panels
}
