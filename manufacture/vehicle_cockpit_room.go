package manufacture

import (
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// The tub, the hood and what the crew hold, in metres. Picked by eye from
// fighters, unless one says otherwise.
const (
	tubWall     = .010
	tubCorner   = .07 // the turn from wall to floor
	tubLevels   = 10  // places down a wall
	tubEase     = .16 // how far along a corner in the tub's plan is rounded
	railPoints  = 160 // places along one side of the sill
	hoodEase    = 6.0 // how sharply its shoulder turns to follow the glass
	hoodLip     = .012
	hoodThick   = .050
	hoodBack    = .15 // behind the panel's middle, clear of its leaning top
	consoleTop  = .21 // over the pan: where a forearm rests
	consoleDeep = .17
	consoleFrom = .03 // aft of the panel
	seatHalf    = .245
	moduleLong  = .115 // one control panel on a console
)

// furnish makes everything in the room.
func (room cockpitRoom) furnish(work *cockpitWork) error {
	room.tub(work)
	room.rail(work)
	for row := range room.says.Seats {
		room.hood(work, row)
	}
	for _, one := range room.crew {
		frame := maths.NewSubspace(maths.V(one.eye.X, 0, 0), maths.Identity, 1)
		if room.says.Seat == seatEjection {
			ejectionSeat(work, one)
		} else {
			crewSeat(work, one)
		}
		if err := room.panel(work, one); err != nil {
			return err
		}
		for side, hand := range []float64{1, -1} {
			room.console(work, frame, one, one.room[side], hand)
		}
		room.controls(work, frame, one)
		room.sight(work, frame, one)
	}
	return nil
}

// floorAt is how high the tub's floor is at a place along: the nearest
// crew's own, and clear of the belly.
func (room cockpitRoom) floorAt(z float64) float64 {
	floor := room.crew[0].floor
	for i := 1; i < len(room.crew); i++ {
		one, before := room.crew[i], room.crew[i-1]
		// a step behind the forward seat, sloped
		share := (z - before.back - .10) / .35
		floor += min(1, max(0, share)) * (one.floor - before.floor)
	}
	return max(floor, room.view.keel(z)+hullWall)
}

// footAt is how far out the wall of the tub may stand at its foot: a flat
// wall, leaning in as far as the belly makes it.
func (room cockpitRoom) footAt(z float64) float64 {
	wide, sill := room.hole.at(z)
	low := room.floorAt(z)
	turn := min(tubCorner, .4*(sill-low))
	foot := wide
	for i := 1; i <= tubLevels; i++ {
		share := float64(i) / tubLevels
		reach := room.view.within(z, sill+(low+turn-sill)*share) - hullWall
		foot = min(foot, wide+(reach-wide)/share)
	}
	// and its corner clear of the belly, which comes round under it
	return min(foot, room.view.within(z, low-tubWall)-tubWall+turn/2)
}

// eased is a measure along the room with its corners rounded off: at each
// place the mean, over tubEase either side, of the least or the most that is
// near, so that it is never past what was measured.
func (room cockpitRoom) eased(z float64, of func(float64) float64,
	pick func(a, b float64) float64) float64 {
	first, last := room.hole.z[0], room.hole.z[len(room.hole.z)-1]
	const steps = 4
	var line [4*steps + 1]float64
	for i := range line {
		at := z + tubEase*float64(i-2*steps)/steps
		line[i] = of(min(last, max(first, at)))
	}
	sum := 0.0
	for i := range 2*steps + 1 {
		near := line[i]
		for _, one := range line[i : i+2*steps+1] {
			near = pick(near, one)
		}
		sum += near
	}
	return sum / (2*steps + 1)
}

// trough is the inside of the tub at a place along, from the starboard sill
// down, across the floor, and up to port, pushed out by so much.
func (room cockpitRoom) trough(z, out float64) []maths.Vec {
	wide, sill := room.hole.at(z)
	low := room.eased(z, room.floorAt, math.Max)
	turn := min(tubCorner, .4*(sill-low))
	foot := max(.06, min(wide, room.eased(z, room.footAt, math.Min)))
	var half []maths.Vec
	for i := range tubLevels + 1 {
		share := float64(i) / tubLevels
		half = append(half, maths.V(wide+(foot-wide)*share+out,
			sill+(low+turn-sill)*share, z))
	}
	foot -= turn
	const bend = 12
	for i := 1; i <= bend; i++ {
		sine, cosine := math.Sincos(math.Pi / 2 * float64(i) / bend)
		half = append(half, maths.V(max(.01, foot+(turn+out)*cosine),
			low+turn-(turn+out)*sine, z))
	}
	whole := append([]maths.Vec{}, half...)
	for i := len(half) - 1; i >= 0; i-- {
		p := half[i]
		p.X = -p.X
		whole = append(whole, p)
	}
	return whole
}

// tub is the walls, the floor and a bulkhead at each end.
func (room cockpitRoom) tub(work *cockpitWork) {
	var inner, outer [][]maths.Vec
	for _, z := range room.hole.z {
		inner = append(inner, room.trough(z, 0))
		outer = append(outer, room.trough(z, tubWall))
	}
	var skin surface
	last, end := len(inner)-1, len(inner[0])-1
	for k := range last {
		for i := range end {
			skin = geometry.Quad(skin, inner[k][i], inner[k][i+1],
				inner[k+1][i+1], inner[k+1][i])
			skin = geometry.Quad(skin, outer[k][i+1], outer[k][i],
				outer[k+1][i], outer[k+1][i+1])
		}
		for _, i := range []int{0, end} {
			a, b, c, d := inner[k][i], inner[k+1][i], outer[k+1][i], outer[k][i]
			if i == end {
				a, b, c, d = b, a, d, c
			}
			skin = geometry.Quad(skin, a, b, c, d)
		}
	}
	for _, k := range []int{0, last} {
		for i := range end {
			a, b, c, d := inner[k][i+1], inner[k][i], outer[k][i], outer[k][i+1]
			if k == last {
				a, b, c, d = b, a, d, c
			}
			skin = geometry.Quad(skin, a, b, c, d)
		}
	}
	paint := enamel(*room.says.Colour)
	work.add("tub", paint, maths.Local(), skin.withArea())
	for _, k := range []int{0, last} {
		plate := func(z float64) []maths.Vec {
			ring := make([]maths.Vec, len(inner[k]))
			for i, p := range inner[k] {
				ring[i] = maths.V(p.X, p.Y, z)
			}
			return ring
		}
		z := room.hole.z[k]
		in := math.Copysign(tubWall, .5-float64(k))
		// a little in, so that it has no edge in common with the walls
		work.add("tub", paint, maths.Local(),
			looped(plate(z+.1*in), plate(z+in)))
	}
}

// rail is the strip the glass is held by, once round its foot, and a frame
// over the glass at each bow.
func (room cockpitRoom) rail(work *cockpitWork) {
	line := room.line
	// the very ends, where the sides are nearer than the strip is wide, are
	// left to the round
	for len(line) > 8 && line[0].X < 1.8*railWide {
		line = line[1:]
	}
	for len(line) > 8 && line[len(line)-1].X < 1.8*railWide {
		line = line[:len(line)-1]
	}
	last := line[len(line)-1]
	// round each end, where the two sides meet: a curve that leaves the line
	// the way it was going and is square across at the middle
	round := func(end, before maths.Vec) []maths.Vec {
		way := end.Sub(before)
		turn := end.Add(way.Scale(end.X / 2 / max(1e-4, -way.X)))
		tip := maths.V(0, turn.Y, turn.Z)
		const steps = 48
		curve := make([]maths.Vec, steps+1)
		for i := range curve {
			t := float64(i) / steps
			curve[i] = end.Scale((1 - t) * (1 - t)).
				Add(turn.Scale(2 * t * (1 - t))).Add(tip.Scale(t * t))
			// the skin arches up between the two sides
			if deck, found := room.view.deck(curve[i].Z, curve[i].X); found {
				curve[i].Y = max(curve[i].Y, deck)
			}
		}
		return curve
	}
	half := round(line[0], line[1]) // backward, from the nose to the tail
	slices.Reverse(half)
	half = append(half, line[1:len(line)-1]...)
	half = append(half, round(last, line[len(line)-2])...)
	// evenly spaced and eased: the sill is measured a point at a time, and a
	// strip shows any two that do not agree
	tail := half[len(half)-1]
	half = append(spaced(half, railPoints), tail)
	for range 8 {
		for i := 1; i+1 < len(half); i++ {
			half[i] = half[i-1].Add(half[i+1]).Scale(.25).Add(half[i].Scale(.5))
		}
	}
	var path []maths.Vec
	for i := len(half) - 1; i > 0; i-- {
		path = append(path, maths.V(-half[i].X, half[i].Y, half[i].Z))
	}
	path = append(path, half...)
	paint := cockpitMatter{finish: "body"}
	work.ribbon("sill", paint, maths.Local(), maths.YAxis,
		railWide, railDeep, path...)
	room.coaming(work, room.hole.z[0])
	room.coaming(work, room.hole.z[len(room.hole.z)-1])
	for _, z := range room.says.Bows {
		room.bow(work, z)
	}
}

// coaming is a strip over the raw edge of the skin at an end of the hole,
// from side to side.
func (room cockpitRoom) coaming(work *cockpitWork, end float64) {
	view := room.view
	wide, _ := room.hole.at(end)
	// as deep as the plates of the skin are, which a big hull has thick
	crown, _ := view.deck(end, 0)
	deep := max(railDeep, (plateBase+plateInner/2)*(crown-view.keel(end))/2)
	var edge []maths.Vec
	const across = 48
	for i := range across + 1 {
		x := wide * (2*float64(i)/across - 1)
		if y, found := view.deck(end, math.Abs(x)); found {
			edge = append(edge, maths.V(x, y+railDeep/2-deep/2, end))
		}
	}
	work.ribbon("coaming", cockpitMatter{finish: "body"}, maths.Local(), maths.YAxis,
		max(railWide, deep/2), deep, edge...)
}

// bow is a frame over the glass at a place along, from sill to sill.
func (room cockpitRoom) bow(work *cockpitWork, z float64) {
	view := room.view
	station, over := view.glass.station(
		view.glassFrame.In(maths.V(0, 0, z)).Z)
	foot, found := view.sill(z)
	if !over || !found {
		return
	}
	var arch []maths.Vec
	const steps = 96
	for i := range steps + 1 {
		p, _ := view.glass.skin(station,
			float64(view.glass.sides)/2*float64(i)/steps)
		if p = view.glassFrame.Out(p); p.Y >= foot.Y {
			arch = append(arch, p)
		}
	}
	work.ribbon("bow", cockpitMatter{finish: "body"}, maths.Local(), maths.ZAxis,
		.020, .060, arch...)
}

// hoodRow is one section of a hood: its place, the sill there, its foot and
// its top, and half its width.
type hoodRow struct{ z, sill, under, over, wide float64 }

// easedHood is a hood's sections with the kinks along its top and its sides
// smoothed out, its two ends left where they are.
func easedHood(rows []hoodRow) []hoodRow {
	for range 24 {
		next := slices.Clone(rows)
		for i := 1; i+1 < len(rows); i++ {
			next[i].over = (rows[i-1].over + 2*rows[i].over + rows[i+1].over) / 4
			next[i].wide = (rows[i-1].wide + 2*rows[i].wide + rows[i+1].wide) / 4
		}
		rows = next
	}
	return rows
}

// easedRings is a skin's sections with each place moved toward the mean of its
// four neighbours, a few times over.
func easedRings(rings [][]maths.Vec) [][]maths.Vec {
	for range 10 {
		next := make([][]maths.Vec, len(rings))
		for k, ring := range rings {
			next[k] = slices.Clone(ring)
			before, after := rings[max(k-1, 0)], rings[min(k+1, len(rings)-1)]
			if k == 0 || k == len(rings)-1 {
				before, after = ring, ring // a rim is eased along itself
			}
			for i := 1; i+1 < len(ring); i++ {
				next[k][i] = ring[i].Scale(.5).Add(ring[i-1].Add(ring[i+1]).
					Add(before[i]).Add(after[i]).Scale(.125))
			}
		}
		rings = next
	}
	return rings
}

// hood is the glareshield over a row's panels: matt, so that it throws no
// light on the glass, and run forward to where the skin takes over.
func (room cockpitRoom) hood(work *cockpitWork, row int) {
	var crew []cockpitCrew
	for _, one := range room.crew {
		if one.row == row {
			crew = append(crew, one)
		}
	}
	one := crew[0]
	half := math.Abs(one.eye.X) + one.wide + .025
	high := one.panel.Y + one.tall/2
	lip, face := one.panel.Z+hoodLip, one.panel.Z
	end := room.hole.z[0] - .02
	if row > 0 {
		end = max(face-.40, room.says.Seats[row-1]+.16)
	}
	const steps, sides = 72, 96
	arch := geometry.Section{Top: 2.8, Bottom: 2, Side: 2.8}.Ring(2 * sides)
	// forward it comes down to the skin at the front of the hole
	_, foot := room.hole.at(end)
	if deck, found := room.view.deck(room.hole.z[0], 0); found && row == 0 {
		foot = max(foot, deck)
	}
	var rows []hoodRow
	for k := range steps + 1 {
		z := lip + (end-lip)*float64(k)/steps
		_, sill := room.hole.at(z)
		under := high + .004
		if z < face-hoodBack {
			under = min(under, sill-.012)
		}
		gone := math.Pow(float64(k)/steps, 1.6)
		over := high + hoodThick + gone*(foot+.012+.02*half-high-hoodThick)
		if z >= face-hoodBack {
			over = max(over, under+.02)
		}
		over = min(over, room.view.top(z)-.055)
		if over < sill+.004 && row == 0 && k > 2 {
			over = sill + .004 // the skin's own height, and it is covered
		}
		wide := min(half, room.view.within(z, max(over-.03, sill))-.025)
		if out, _ := room.hole.at(z); row == 0 {
			// ahead of the panel it widens to the sill on both sides
			reach := min(max(wide, out-.004), room.view.within(z, sill+.01)-.01)
			share := min(1, 2.5*float64(k)/steps)
			wide += (reach - wide) * share * share * (3 - 2*share)
		}
		if wide < .02 || over-under < .004 {
			break
		}
		rows = append(rows, hoodRow{z: z, sill: sill, under: under, over: over,
			wide: wide})
	}
	// two solids: the lip over the panel, and the body forward of it, which
	// goes down to the sill and starts a little way under the lip
	var lipRings, rings [][]maths.Vec
	for _, row := range easedHood(rows) {
		z, sill, under, over, wide := row.z, row.sill, row.under, row.over, row.wide
		ring := make([]maths.Vec, 0, sides+1)
		for i := range sides + 1 {
			across, up := arch[i][0], arch[i][1]
			y := under + (over-under)*up
			// its shoulders follow the glass
			most := max(.01, room.view.within(z, max(y, sill+.012))-.018)
			// the lesser of the two, with the corner between them eased
			x := math.Abs(wide * across)
			x /= math.Pow(1+math.Pow(x/most, hoodEase), 1/hoodEase)
			ring = append(ring, maths.V(math.Copysign(x, across), y, z))
		}
		if z >= face-hoodBack {
			lipRings = append(lipRings, ring)
		} else {
			rings = append(rings, ring)
		}
	}
	lipRings, rings = easedRings(lipRings), easedRings(rings)
	if len(rings) > 1 && len(lipRings) > 1 {
		// the lip runs on into the body by a finger's width, inside it
		tail := slices.Clone(lipRings[len(lipRings)-1])
		for i := range tail {
			tail[i] = tail[i].Add(maths.V(0, -.001, rings[1][0].Z-tail[i].Z))
			tail[i].X *= .995
		}
		lipRings = append(lipRings, tail)
	}
	for _, solid := range [][][]maths.Vec{lipRings, rings} {
		if len(solid) > 1 {
			work.add("hood", matt(cockpitBlack), maths.Local(), looped(solid...))
		}
	}
	// a cheek at each end of the panel, shutting in what is behind it
	for _, one := range crew {
		for _, hand := range []float64{-1, 1} {
			x := one.eye.X + hand*(one.wide-.004)
			deep := .14 // as far forward as the glass has room for it
			for deep > .03 && room.view.within(face-deep-.07,
				one.panel.Y+.48*one.tall) < math.Abs(x)+.015 {
				deep -= .01
			}
			work.block("hood", matt(cockpitBlack), reclined(maths.V(
				x, one.panel.Y, face), panelLean),
				maths.V(0, .06*one.tall, -.005-deep/2),
				maths.V(.008, .84*one.tall, deep), .003)
		}
	}
}

// console is one side of a place: a long box beside the seat, with control
// panels along its top.
func (room cockpitRoom) console(work *cockpitWork, frame maths.Subspace,
	one cockpitCrew, side, hand float64) {
	from, to := one.panel.Z+consoleFrom, one.back+.02
	high := one.pan + consoleTop
	reach := side
	for i := range 5 {
		z := from + (to-from)*float64(i)/4
		out := room.view.within(z, high-consoleDeep/2) - hullWall
		reach = min(reach, out-hand*one.eye.X)
	}
	inside := math.Abs(one.eye.X)
	if room.says.Abreast == 2 && hand*one.eye.X < 0 {
		reach = inside // to the middle, where the other's begins
	}
	wide := reach - seatHalf - .004
	if wide < .06 {
		return
	}
	paint := enamel(*room.says.Colour)
	x := hand * (seatHalf + wide/2)
	work.block("consoles", paint, frame,
		maths.V(x, high-consoleDeep/2, (from+to)/2),
		maths.V(wide, consoleDeep, to-from), .012)
	plate := min(wide-.016, .16)
	count := int((to - from - .04) / moduleLong)
	busy := -1
	switch throttles := room.throttleSide(one); {
	case throttles == hand:
		busy = 1
	case room.says.Stick == stickSide && hand > 0:
		busy = 1
	}
	for i := range count {
		at := maths.V(x, high, from+.03+(float64(i)+.5)*moduleLong)
		if i == busy || i == busy+1 && busy >= 0 {
			continue
		}
		room.module(work, frame, at, plate, i+one.row*3+int(2+hand))
	}
	if busy < 0 {
		return
	}
	at := maths.V(x, high, from+.03+float64(busy+1)*moduleLong)
	if room.throttleSide(one) == hand {
		throttleBox(work, frame, at, plate, room.says.Throttles)
		return
	}
	work.turned("controls", matt(cockpitBlack),
		upended(at).Within(frame), [2]float64{.045, -.01},
		[2]float64{.040, .012}, [2]float64{.018, .022}, [2]float64{.014, .05})
	stickGrip(work, frame, at.Add(maths.V(0, .045, 0)), hand)
}

// throttleSide is which hand has the throttles: the left, and for two side
// by side the console between them, once.
func (room cockpitRoom) throttleSide(one cockpitCrew) float64 {
	switch {
	case room.says.Abreast == 1 && one.row == 0:
		return -1
	case room.says.Abreast == 2 && one.abreast == 0 && one.row == 0:
		return 1
	}
	return 0
}

// upended is a frame at a place whose z goes up, for what is turned.
func upended(at maths.Vec) maths.Subspace {
	return maths.NewSubspace(at,
		maths.Rotation(maths.XAxis, -math.Pi/2), 1)
}

// module is one control panel on a console: a black plate with a white
// edge line, and knobs, switches or buttons by turns.
func (room cockpitRoom) module(work *cockpitWork, frame maths.Subspace,
	at maths.Vec, wide float64, sort int) {
	long := moduleLong - .008
	work.block("control-panels", matt(cockpitBlack), frame, at,
		maths.V(wide, .010, long), .003)
	top := at.Add(maths.V(0, .005, 0))
	knob := func(x, z, radius float64) {
		here := upended(top.Add(maths.V(x, 0, z))).Within(frame)
		work.turned("knobs", matt(cockpitColour{.03, .03, .032}), here,
			[2]float64{radius, -.002}, [2]float64{radius, .010},
			[2]float64{radius * .72, .0102}, [2]float64{radius * .70, .021},
			[2]float64{radius * .1, .0212})
		work.block("marks", matt(cockpitWhite), frame,
			top.Add(maths.V(x, .0215, z-radius*.35)),
			maths.V(.002, .001, radius*.6), .0004)
	}
	lever := func(x, z float64) {
		here := upended(top.Add(maths.V(x, 0, z))).Within(frame)
		work.turned("switches", cockpitMatter{finish: "metal"}, here,
			[2]float64{.006, -.002}, [2]float64{.006, .004},
			[2]float64{.0022, .005}, [2]float64{.0030, .018},
			[2]float64{.0016, .020})
	}
	switch sort % 3 {
	case 0:
		for i := range 3 {
			knob((float64(i)-1)*wide*.30, -long*.20, wide*.10)
		}
		for i := range 5 {
			lever((float64(i)-2)*wide*.18, long*.24)
		}
	case 1:
		for i := range 4 {
			for j := range 2 {
				lever((float64(i)-1.5)*wide*.22, (float64(j)-.5)*long*.42)
			}
		}
	default:
		knob(-wide*.27, 0, wide*.14)
		for i := range 3 {
			for j := range 4 {
				work.block("buttons", matt(cockpitColour{.09, .09, .095}), frame,
					top.Add(maths.V(wide*(.02+.15*float64(i)), .002,
						(float64(j)-1.5)*long*.22)),
					maths.V(wide*.11, .007, long*.15), .0015)
			}
		}
	}
}

// throttleBox is a quadrant with a slotted top and a lever for each engine,
// each with a grip across it.
func throttleBox(work *cockpitWork, frame maths.Subspace, at maths.Vec,
	wide float64, levers int) {
	work.block("controls", matt(cockpitColour{.05, .05, .055}), frame,
		at.Add(maths.V(0, .012, 0)), maths.V(wide*.9, .035, .20), .014)
	each := min(.040, wide*.8/float64(levers))
	for i := range levers {
		x := (float64(i) - float64(levers-1)/2) * each
		foot := at.Add(maths.V(x, .02, .03))
		grip := foot.Add(maths.V(0, .115, -.055))
		work.ribbon("controls", cockpitMatter{finish: "metal"}, frame,
			maths.XAxis, .010, .010, foot, grip)
		work.block("grips", matt(cockpitBlack),
			reclined(grip, 20).Within(frame), maths.V(0, .012, 0),
			maths.V(each*.92, .055, .042), .016)
		work.block("buttons", matt(cockpitRed), reclined(grip, 20).Within(frame),
			maths.V(0, .030, .021), maths.V(.010, .010, .006), .002)
	}
}

// stickGrip is a fighter's grip: a waisted handle leaning forward, a hood
// for the thumb with its hat switch and button, a trigger, and a rest for
// the hand.
func stickGrip(work *cockpitWork, frame maths.Subspace, foot maths.Vec,
	hand float64) {
	black := matt(cockpitBlack)
	var sizes, lean []maths.Vec
	for _, one := range [][4]float64{ // up, half wide, half deep, forward
		{0, .020, .025, 0}, {.007, .024, .030, 0}, {.018, .018, .023, 0},
		{.045, .018, .025, .004}, {.075, .0165, .022, .010},
		{.105, .020, .025, .017}, {.125, .025, .029, .022},
		{.140, .025, .028, .026}, {.149, .019, .021, .028},
		{.151, .010, .011, .028}} {
		sizes = append(sizes, maths.V(one[0], one[1], one[2]))
		lean = append(lean, maths.V(one[3], 0, 0))
	}
	lean = through(lean)
	var rings [][]maths.Vec
	for k, one := range through(sizes) {
		ring := make([]maths.Vec, cockpitRound)
		for i := range ring {
			sine, cosine := math.Sincos(fullTurn * float64(i) / cockpitRound)
			ring[i] = maths.V(one.Y*cosine, one.X, one.Z*sine-lean[k].X)
		}
		rings = append(rings, ring)
	}
	place := maths.NewSubspace(foot, maths.Identity, 1).Within(frame)
	work.add("grips", black, place, looped(rings...))
	work.turned("switches", cockpitMatter{finish: "metal"},
		upended(maths.V(-.006*hand, .147, -.022)).Within(place),
		[2]float64{.007, 0}, [2]float64{.007, .006}, [2]float64{.004, .008},
		[2]float64{.006, .012}, [2]float64{.004, .014})
	work.block("buttons", matt(cockpitRed), place,
		maths.V(.011*hand, .150, -.014), maths.V(.009, .008, .009), .002)
	work.ribbon("switches", cockpitMatter{finish: "metal"}, place,
		maths.XAxis, .008, .008, maths.V(0, .118, -.048),
		maths.V(0, .100, -.056), maths.V(0, .084, -.046))
}

// controls are the stick or the yoke, and the pedals.
func (room cockpitRoom) controls(work *cockpitWork, frame maths.Subspace,
	one cockpitCrew) {
	metal := cockpitMatter{finish: "gunmetal"}
	foot := maths.V(0, room.floorAt(one.back-.50), one.back-.50)
	if room.says.Panel == panelMixed && one.row > 0 {
		// the second of a crew of two works the radar, and has no stick
		room.pedals(work, frame, one)
		return
	}
	switch room.says.Stick {
	case stickCentre:
		grip := maths.V(0, max(one.pan+.17, foot.Y+.12), one.back-.52)
		work.turned("controls", matt(cockpitBlack),
			upended(foot).Within(frame), [2]float64{.075, -.004},
			[2]float64{.070, .012}, [2]float64{.045, .045},
			[2]float64{.032, .060}, [2]float64{.036, .075},
			[2]float64{.018, .095})
		work.ribbon("controls", metal, frame, maths.XAxis, .026, .026,
			foot, foot.Add(maths.V(0, .10, .015)), grip)
		stickGrip(work, frame, grip, 1)
	case stickYoke:
		hub := maths.V(0, one.pan+.27, one.back-.50)
		work.ribbon("controls", metal, frame, maths.XAxis, .045, .045,
			foot.Add(maths.V(0, 0, -.10)), hub.Add(maths.V(0, -.12, -.06)),
			hub.Add(maths.V(0, 0, -.03)))
		var rim []maths.Vec
		for i := range 25 {
			// open at the top, as a pilot's is
			sine, cosine := math.Sincos((-215 + 250*float64(i)/24) *
				maths.Degree)
			rim = append(rim, hub.Add(maths.V(.17*cosine, .13*sine, 0)))
		}
		work.ribbon("grips", matt(cockpitBlack), frame, maths.ZAxis,
			.026, .026, rim...)
		work.block("controls", metal, frame, hub, maths.V(.09, .06, .035), .012)
		work.block("controls", metal, frame, hub.Add(maths.V(0, -.01, 0)),
			maths.V(.32, .020, .016), .006)
	}
	room.pedals(work, frame, one)
}

// pedals are the two under the panel, where the tub is long enough.
func (room cockpitRoom) pedals(work *cockpitWork, frame maths.Subspace,
	one cockpitCrew) {
	// a long leg away, or nearer where the nose is short
	z := max(one.back-1.02, room.hole.z[0]+.06)
	if one.back-z < .80 {
		return
	}
	floor := room.floorAt(z)
	for _, x := range []float64{-.11, .11} {
		at := maths.V(x, floor+.14, z)
		work.block("pedals", cockpitMatter{finish: "metal"},
			reclined(at, 25).Within(frame), maths.Vec{},
			maths.V(.095, .15, .012), .005)
		for i := range 4 {
			work.block("pedals", matt(cockpitBlack),
				reclined(at, 25).Within(frame),
				maths.V(0, -.05+.033*float64(i), .008),
				maths.V(.080, .012, .006), .002)
		}
		work.ribbon("pedals", cockpitMatter{finish: "gunmetal"}, frame,
			maths.XAxis, .018, .018, maths.V(x, floor, z+.05), at)
	}
}

// sight is what stands on the hood before the forward crew.
func (room cockpitRoom) sight(work *cockpitWork, frame maths.Subspace,
	one cockpitCrew) {
	if room.says.Sight == sightNone || one.row > 0 {
		return
	}
	z := one.panel.Z - .03
	foot := one.panel.Y + one.tall/2 + hoodThick - .015
	top := min(one.eye.Y+.055, room.view.top(z-.05)-.03)
	tall := top - foot
	if tall < .07 {
		return
	}
	black, clear := matt(cockpitBlack), cockpitMatter{finish: "clear-glass"}
	if room.says.Sight == sightReflector {
		work.block("sight", black, frame, maths.V(0, foot+.015, z),
			maths.V(.085, .055, .12), .012)
		work.turned("sight", cockpitMatter{finish: "gunmetal"},
			upended(maths.V(0, foot+.035, z+.01)).Within(frame),
			[2]float64{.034, 0}, [2]float64{.034, .018}, [2]float64{.028, .020})
		// leaning aft from its foot, which is in the mount
		pane := reclined(maths.V(0, foot+.02+.41*tall, z-.03+.287*tall), -35)
		work.block("sight-glass", clear, pane.Within(frame), maths.Vec{},
			maths.V(.075, tall, .005), .002)
		return
	}
	// a head-up display: the projector's box, its lens, and two panes in an
	// upright frame
	work.block("sight", black, frame, maths.V(0, foot, z-.02),
		maths.V(.17, .055, .20), .014)
	work.turned("sight", cockpitMatter{finish: "dark"},
		upended(maths.V(0, foot+.026, z+.01)).Within(frame),
		[2]float64{.052, 0}, [2]float64{.050, .006}, [2]float64{.020, .009})
	for i, wide := range []float64{.160, .150} {
		pane := reclined(maths.V(0, foot+.03+tall*.45, z-.045-.05*float64(i)), -28)
		work.block("sight-glass", clear, pane.Within(frame), maths.Vec{},
			maths.V(wide, tall*.86, .005), .002)
	}
	for _, x := range []float64{-.086, .086} {
		work.ribbon("sight", black, frame, maths.XAxis, .010, .016,
			maths.V(x, foot, z-.09), maths.V(x, foot+tall*.5, z-.085),
			maths.V(x, foot+tall*.86, z-.02))
	}
}
