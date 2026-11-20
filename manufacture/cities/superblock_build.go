package cities

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// most is the greatest value an element ranging between two may take,
// which is how a bound that holds whatever is drawn is read from data.
func (drawing *drawer) most(name string) float64 {
	each, _ := drawing.found(name, DrawRange)
	return each.Most
}

// same is whether two coordinates are one place, to the slack of the
// arithmetic.
func same(first, second float64) bool {
	return math.Abs(first-second) <= meeting
}

// beyond is the strip of air outside one side of the rectangle, as deep
// as given, along the whole of that side.
func (box Rect) beyond(side int, proud float64) Rect {
	switch side {
	case frontSide:
		return Rect{box.X0, box.Z1, box.X1, box.Z1 + proud}
	case eastSide:
		return Rect{box.X1, box.Z0, box.X1 + proud, box.Z1}
	case backSide:
		return Rect{box.X0, box.Z0 - proud, box.X1, box.Z0}
	}
	return Rect{box.X0 - proud, box.Z0, box.X0, box.Z1}
}

// covers is whether a neighbour stands against the whole of one side of
// a lot, with no gap between.
func covers(neighbour, lot Rect, side int) bool {
	spansX := neighbour.X0 <= lot.X0+meeting && neighbour.X1 >= lot.X1-meeting
	spansZ := neighbour.Z0 <= lot.Z0+meeting && neighbour.Z1 >= lot.Z1-meeting
	switch side {
	case frontSide:
		return same(neighbour.Z0, lot.Z1) && spansX
	case eastSide:
		return same(neighbour.X0, lot.X1) && spansZ
	case backSide:
		return same(neighbour.Z1, lot.Z0) && spansX
	}
	return same(neighbour.X1, lot.X0) && spansZ
}

// wallFrame is where one wall of a lot's building stands: its own frame,
// with the origin at the foot of its left edge as the outside sees it and
// its face looking out along z, set in the parcel's; and the wall's
// length. The front and back walls run the whole width, and the side
// walls stand between them, so that no corner is drawn twice.
func wallFrame(lot Rect, side int, recess float64) (maths.Subspace, float64) {
	width, depth := lot.Width(), lot.Depth()-2*recess
	switch side {
	case frontSide:
		return standingAt(maths.V(lot.X0, 0, lot.Z1)), width
	case eastSide:
		return maths.NewSubspace(maths.V(lot.X1, 0, lot.Z1-recess),
			maths.Rotation(maths.YAxis, quarterTurn), 0), depth
	case backSide:
		return maths.NewSubspace(maths.V(lot.X1, 0, lot.Z0),
			maths.Rotation(maths.YAxis, math.Pi), 0), width
	}
	return maths.NewSubspace(maths.V(lot.X0, 0, lot.Z0+recess),
		maths.Rotation(maths.YAxis, -quarterTurn), 0), depth
}

// cornersOfBox is how many corners a box has.
const cornersOfBox = 8

// volumeOf is the box of air a box takes when it stands at a point of a
// frame, and the frame stands in the parcel: the least and greatest of
// its eight corners. The frames here are turned by whole quarters, so
// the volume is the box exactly.
func volumeOf(kind string, plot int, frame maths.Subspace, size Box,
	at maths.Vec) Volume {
	volume := Volume{Kind: kind, Plot: plot,
		Low:  [3]float64{math.Inf(1), math.Inf(1), math.Inf(1)},
		High: [3]float64{math.Inf(-1), math.Inf(-1), math.Inf(-1)}}
	for corner := range cornersOfBox {
		point := frame.Out(at.Add(maths.V(
			size.Width*float64(corner&1), size.Height*float64(corner>>1&1),
			size.Depth*float64(corner>>2&1))))
		for axis, value := range components(point) {
			volume.Low[axis] = math.Min(volume.Low[axis], value)
			volume.High[axis] = math.Max(volume.High[axis], value)
		}
	}
	return volume
}

// meets is whether the insides of two volumes meet: faces that only
// touch do not.
func (volume Volume) meets(other Volume) bool {
	for axis := range volume.Low {
		if math.Min(volume.High[axis], other.High[axis])-
			math.Max(volume.Low[axis], other.Low[axis]) <= meeting {
			return false
		}
	}
	return true
}

// clear is whether a volume stands inside the parcel, over the ground,
// and where nothing else is solid.
func (growing *accretion) clear(volume Volume) bool {
	parcel := growing.out.Parcel
	if volume.Low[0] < parcel.X0-meeting || volume.High[0] > parcel.X1+meeting ||
		volume.Low[2] < parcel.Z0-meeting || volume.High[2] > parcel.Z1+meeting ||
		volume.Low[1] < -meeting {
		return false
	}
	for _, solid := range growing.solids {
		if volume.meets(solid) {
			return false
		}
	}
	return true
}

// settle makes a volume solid and keeps it as a fixture, if it is clear,
// and says whether it did.
func (growing *accretion) settle(volume Volume) bool {
	if !growing.clear(volume) {
		return false
	}
	growing.solids = append(growing.solids, volume)
	growing.out.Fixtures = append(growing.out.Fixtures, volume)
	return true
}

// storeysOf is how many storeys the building of a plot has: near the
// ceiling or just under it by the culture's chance, and otherwise a
// share of it, and never fewer than the least or more than the ceiling.
func (growing *accretion) storeysOf(at Place) int {
	drawing := growing.drawing
	ceiling := float64(growing.ask.Ceiling)
	storeys := ceiling * drawing.number("short-fraction", at)
	if drawing.chance("near-ceiling", at) {
		storeys = ceiling - float64(drawing.count("near-drop", at))
	}
	least := float64(drawing.count("least-storeys", Place{}))
	return int(max(min(least, ceiling), math.Floor(storeys)))
}

// raise draws each plot's storeys, height and wall, and makes each
// building's ground solid, which every later thing keeps clear of.
func (growing *accretion) raise() {
	drawing := growing.drawing
	growing.out.Ceiling = float64(growing.ask.Ceiling) *
		drawing.most("storey-height")
	growing.out.Allowance = drawing.fixed("clutter-allowance")
	palette, cladding := drawing.options("palette"),
		drawing.options("cladding")
	for index := range growing.out.Plots {
		at := Place{Bay: index}
		plot := &growing.out.Plots[index]
		plot.Storeys = growing.storeysOf(at)
		plot.Height = float64(plot.Storeys) *
			drawing.number("storey-height", at)
		growing.walls = append(growing.walls, wall(
			drawing.pick("palette", palette, at),
			drawing.pick("cladding", cladding, at)))
		growing.solids = append(growing.solids, Volume{Kind: "building",
			Plot: index, Low: [3]float64{plot.Lot.X0, 0, plot.Lot.Z0},
			High: [3]float64{plot.Lot.X1, plot.Height, plot.Lot.Z1}})
	}
}

// build draws every building, then lets each carry out a jetty in the
// order the seed gives, a later one yielding to whatever is there.
func (growing *accretion) build() {
	order := growing.order.Perm(len(growing.out.Plots))
	for rank, index := range order {
		growing.out.Plots[index].Order = rank
	}
	for index := range growing.out.Plots {
		growing.house(index)
	}
	for _, index := range order {
		growing.jetty(index)
	}
}

// house is one building drawn: a body set in from its lot by the recess
// all round, a facade on each wall that is not buried against a taller
// neighbour, and a flat roof.
func (growing *accretion) house(index int) {
	drawing := growing.drawing
	plot, wall := growing.out.Plots[index], growing.walls[index]
	lot, recess := plot.Lot, drawing.fixed("recess")
	body := put("wall", Box{lot.Width() - 2*recess, plot.Height,
		lot.Depth() - 2*recess}, wall,
		maths.V(lot.X0+recess, 0, lot.Z0+recess))
	growing.parts = append(growing.parts, body)
	for side := range sidesAround {
		growing.face(index, side)
	}
	shape := massShape{width: lot.Width(), depth: lot.Depth()}
	roof, err := drawing.roof(Place{Bay: index}, shape, wall).Parts()
	drawing.fail(err)
	growing.parts = append(growing.parts, within(roof, standingAt(
		maths.V(lot.X0, plot.Height, lot.Z0)))...)
}

// buried is whether a wall has a neighbour as tall standing against all
// of it, so that it is never seen.
func (growing *accretion) buried(index, side int) bool {
	plot := growing.out.Plots[index]
	for other, neighbour := range growing.out.Plots {
		if other != index && neighbour.Height >= plot.Height &&
			covers(neighbour.Lot, plot.Lot, side) {
			return true
		}
	}
	return false
}

// face is the facade of one wall of a building, as the facade code
// draws it from its rows of windows, set in the wall's frame.
func (growing *accretion) face(index, side int) {
	if growing.buried(index, side) {
		return
	}
	drawing := growing.drawing
	plot := growing.out.Plots[index]
	frame, width := wallFrame(plot.Lot, side, drawing.fixed("recess"))
	front := Facade{Width: width, Height: plot.Height,
		Recess:           drawing.fixed("recess"),
		FrameWidth:       drawing.fixed("frame-width"),
		GlassThickness:   drawing.fixed("glass-thickness"),
		ShutterThickness: drawing.fixed("shutter-thickness"),
		Wall:             growing.walls[index],
		Storeys:          growing.rows(index, side, width)}
	parts, err := front.Parts()
	drawing.fail(err)
	growing.parts = append(growing.parts, within(parts, frame)...)
}

// rows are the windows of each storey of one wall, from the ground up.
func (growing *accretion) rows(index, side int, width float64) [][]Opening {
	rows := make([][]Opening, growing.out.Plots[index].Storeys)
	for storey := range rows {
		rows[storey] = growing.row(Place{Row: side, Bay: index,
			Storey: storey}, width)
	}
	return rows
}

// row is the windows of one storey of a wall: as many as the wall has
// room for at the culture's pitch, all one size, set at the same gap
// from each other and from the wall's ends.
func (growing *accretion) row(at Place, width float64) []Opening {
	drawing := growing.drawing
	edge := drawing.fixed("window-edge")
	count := int((width - 2*edge) / drawing.fixed("window-pitch"))
	windows := make([]Opening, count)
	widths := make([]float64, count)
	for index := range windows {
		at.Opening = index
		windows[index] = drawing.window(at)
		widths[index] = windows[index].span()
	}
	lefts, _ := spread(edge, width-edge, widths)
	for index := range windows {
		windows[index].Left = lefts[index]
	}
	return windows
}

// jetty carries the top storeys of a building out over the air beside
// one wall, if the draw says so and nothing is there. The side is drawn
// whether or not the building has a jetty, so that the order's stream
// does not depend on the chances.
func (growing *accretion) jetty(index int) {
	drawing := growing.drawing
	at := Place{Bay: index}
	plot := growing.out.Plots[index]
	side := growing.order.IntN(sidesAround)
	if !drawing.chance("jetty-chance", at) || plot.Storeys < 2 {
		return
	}
	carried := min(drawing.count("jetty-storeys", at), plot.Storeys-1)
	strip := plot.Lot.beyond(side, drawing.number("jetty-proud", at))
	low := plot.Height * (1 - float64(carried)/float64(plot.Storeys))
	volume := Volume{Kind: "jetty", Plot: index,
		Low:  [3]float64{strip.X0, low, strip.Z0},
		High: [3]float64{strip.X1, plot.Height, strip.Z1}}
	if growing.settle(volume) {
		growing.parts = append(growing.parts, put("jetty", Box{
			strip.Width(), plot.Height - low, strip.Depth()},
			growing.walls[index], maths.V(strip.X0, low, strip.Z0)))
	}
}
