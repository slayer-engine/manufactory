package coach

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// glassChecks counts the panes of a closed car that has begun to have any.
func glassChecks(seen view) []thing {
	if seen.draft.stage() < glass || seen.draft.body() == nil ||
		!seen.closed() {
		return nil
	}
	front, rear, side := seen.panes()
	var found []thing
	add := func(code, here string, names ...string) {
		found = append(found, thing{code: code, here: here,
			mend: func(draft *Draft) { draft.glaze(seen.doors(), names...) }})
	}
	if front == 0 {
		add("screen-none", "No glass faces the road ahead.", "glass/screen")
	}
	if rear == 0 {
		add("rear-glass-none", "No glass looks back.", "glass/rear")
	}
	if want := seen.doors() / 2; side < want {
		add("side-glass-few", fmt.Sprintf("The car has %d doors, and %d %s "+
			"of side glass. It needs %d.", seen.doors(), side,
			choose(side == 1, "pane", "panes"), want), "glass/side-front",
			"glass/side-rear")
	}
	return found
}

// closed is whether the car has a roof: by its kind, or where no facts tell
// it, by there being no cockpit cut in the body from above behind its middle.
func (seen view) closed() bool {
	if seen.kind != nil {
		return seen.kind.Closed
	}
	return !slices.ContainsFunc(seen.draft.body().Openings,
		func(one Opening) bool {
			return one.View == "top" && slices.ContainsFunc(one.Outline,
				func(p [2]float64) bool { return p[1] > 0 })
		})
}

// doors is how many side doors the facts give, two where they give none.
func (seen view) doors() int {
	const least = 2
	if seen.draft.Facts == nil {
		return least
	}
	return max(least, seen.draft.Facts.Doors)
}

// panes counts the glass that looks ahead, back, and to one side. A pane that
// lies across the middle looks ahead or back, by which side of the roof's
// highest place it is on.
func (seen view) panes() (front, rear, side int) {
	const across = .1 // metres either side of the middle
	peak := seen.draft.body().peakAt()
	for _, part := range seen.draft.Parts {
		box, built := seen.made.Boxes[part.Name]
		if !part.isWindow() || !built {
			continue
		}
		spans := part.Trace == nil || part.Trace.View != "side"
		switch {
		case !spans || box.Min.X > -across || box.Max.X < across:
			side++
		case (box.Min.Z+box.Max.Z)/2 < peak:
			front++
		default:
			rear++
		}
	}
	return front, rear, side
}

// peakAt is how far along the middle of a body's highest stretch is.
func (part Part) peakAt() float64 {
	const near, step = .99, .01 // a share of the height; metres
	sum, count := 0.0, 0.0
	limit := near * part.peak()
	for z := part.nose(); z < part.tail(); z += step {
		if part.top(z) >= limit {
			sum, count = sum+z, count+1
		}
	}
	return sum / max(1, count)
}

// glaze takes away the side glass there is, if it is to be made again, and
// adds the panes named, each worked out from the body's rails.
func (draft *Draft) glaze(doors int, names ...string) {
	panes := draft.body().panes(doors)
	for _, name := range names {
		for _, pane := range panes {
			if pane.Name == name {
				draft.put(pane)
			}
		}
	}
}

// pane is one piece of glass laid on a body.
func (part Part) pane(name, view string, outline [][2]float64) Part {
	const round, out, deep, beyond = .2, .002, .01, .4 // metres
	made := Part{Name: name, Shape: "trace", Finish: "window-glass",
		Trace: &Trace{Part: part.Name, Out: out, Deep: deep,
			Opening: Opening{View: view, Outline: outline, Round: round}}}
	if view == "side" {
		made.Mirror, made.Trace.Beyond = true, fine(beyond*part.wide(0))
	}
	return made
}

// panes are a closed body's screen, rear glass and side glass, worked out
// from its rails: the screen where the top rail climbs to the roof, the rear
// glass where it falls from it, and the sides between belt and roof.
func (part Part) panes(doors int) []Part {
	foot, head := part.climb(-1)
	made := []Part{part.pane("glass/screen", "front",
		part.facing(foot, head))}
	top, end := part.climb(1)
	if part.steep(top, end) {
		made = append(made, part.pane("glass/rear", "rear",
			part.facing(end, top)))
	} else {
		const back = .82 // a share of the height, where such a pane ends
		for part.top(end) < back*part.peak() {
			end -= .01
		}
		made = append(made, part.pane("glass/rear", "top",
			part.above(top, end)))
	}
	return append(made, part.sideGlass(doors)...)
}

// climb is where the glass before the roof begins and ends, for a hand of -1,
// or the glass behind it, for 1: from just off the roof down to where the
// body is seven tenths of the way back to the bonnet or the boot.
func (part Part) climb(hand float64) (first, last float64) {
	const near, step = .955, .01 // a share of the height; metres
	steepest := .28              // the least fall, metres up to a metre along
	if hand > 0 {
		steepest = .1 // a fastback's glass lies nearly flat
	}
	middle, high := part.peakAt(), part.peak()
	edge := middle
	for part.top(edge+hand*step) > near*high {
		edge += hand * step
	}
	foot := edge
	for part.top(foot)-part.top(foot+hand*step) > steepest*step &&
		part.top(foot) > .72*high {
		foot += hand * step
	}
	if hand < 0 {
		return foot, edge
	}
	return edge, foot
}

// steep is whether a stretch falls so fast that it is best drawn from behind
// and not from above.
func (part Part) steep(from, to float64) bool {
	const least = .4 // metres up to a metre along
	return math.Abs(part.top(from)-part.top(to)) >
		least*math.Abs(to-from)
}

// corner is where the roof turns to the side at a place along: the rail that
// is highest among those over three fifths of the way out to the roof's edge.
func (part Part) corner(along float64) (out, up float64) {
	const fall = .06 // metres under the middle: past it is the side glass
	_, high := part.Rails[0].at(along)
	for _, rail := range part.Rails {
		o, u := rail.at(along)
		if high-u > fall {
			break
		}
		out, up = o, u
	}
	return out, up
}

// facing is the outline of a screen on the front or rear view, from its foot
// at one place along to its head at another.
func (part Part) facing(foot, head float64) [][2]float64 {
	const in, clear, rows = .03, .015, 4 // metres; places up each side
	low := part.top(foot) + clear
	var right [][2]float64
	for i := range rows + 1 {
		along := foot + (head-foot)*float64(i)/rows
		out, up := part.corner(along)
		right = append(right, [2]float64{out - in, max(low, up-clear)})
	}
	return mirrored(right, part.top(head)-clear)
}

// mirrored is a closed outline from its starboard side, foot to head, with
// three points across the top and a level foot.
func mirrored(right [][2]float64, crown float64) [][2]float64 {
	var made [][2]float64
	last := right[len(right)-1]
	for _, p := range right {
		made = append(made, [2]float64{fine(p[0]), fine(p[1])})
	}
	for _, share := range []float64{.5, 0, -.5} {
		made = append(made, [2]float64{fine(share * last[0]),
			fine(crown - share*share*(crown-last[1]))})
	}
	for i := len(right) - 1; i >= 0; i-- {
		made = append(made, [2]float64{fine(-right[i][0]), fine(right[i][1])})
	}
	return append(made, [2]float64{0, fine(right[0][1])})
}

// above is the outline of a sloping rear glass, on the top view.
func (part Part) above(from, to float64) [][2]float64 {
	const in, rows = .03, 4 // metres; places along each side
	var made [][2]float64
	for i := range rows + 1 {
		along := from + (to-from)*float64(i)/rows
		out, _ := part.corner(along)
		made = append(made, [2]float64{fine(out - in), fine(along)})
	}
	made = append(made, [2]float64{0, fine(to)})
	for i := rows; i >= 0; i-- {
		made = append(made, [2]float64{-made[i][0], made[i][1]})
	}
	return append(made, [2]float64{0, fine(from)})
}

// sideGlass is one pane a side for each pair of doors, from the belt to the
// roof's edge, with a pillar between two.
func (part Part) sideGlass(doors int) []Part {
	const pillar, step = .08, .02 // metres
	belt, roof := part.beltAndRoof()
	first, last := math.Inf(1), math.Inf(-1)
	for z := part.nose(); z < part.tail(); z += step {
		if part.lit(belt, roof, z) {
			first, last = min(first, z), max(last, z)
		}
	}
	if last-first < 2*pillar {
		return nil
	}
	if doors <= 2 {
		return []Part{part.pane("glass/side-front", "side",
			part.between(belt, roof, first, last))}
	}
	middle := (first + last) / 2
	return []Part{part.pane("glass/side-front", "side",
		part.between(belt, roof, first, middle-pillar/2)),
		part.pane("glass/side-rear", "side",
			part.between(belt, roof, middle+pillar/2, last))}
}

// beltAndRoof are the rails the side glass runs between: the pair with the
// greatest height between them where the roof is highest.
func (part Part) beltAndRoof() (belt, roof int) {
	along, most := part.peakAt(), 0.0
	for i := 1; i <= part.waist(); i++ {
		_, over := part.Rails[i-1].at(along)
		_, under := part.Rails[i].at(along)
		if over-under > most {
			most, belt, roof = over-under, i, i-1
		}
	}
	return belt, roof
}

// paneLow and paneHigh are how far the glass keeps from its two rails, in
// metres, and paneLeast is the least it is high.
const (
	paneLow   = .03
	paneHigh  = .01
	paneLeast = .06
)

// lit is whether there is room for glass at a place along.
func (part Part) lit(belt, roof int, along float64) bool {
	_, over := part.Rails[roof].at(along)
	_, under := part.Rails[belt].at(along)
	return over-under > paneLow+paneHigh+paneLeast
}

// between is an outline on the side view between two rails.
func (part Part) between(belt, roof int, from, to float64) [][2]float64 {
	const apart = .09 // metres between points
	count := int(math.Ceil((to - from) / apart))
	var made, over [][2]float64
	for i := range count + 1 {
		along := from + (to-from)*float64(i)/float64(count)
		_, high := part.Rails[roof].at(along)
		over = append(over, [2]float64{fine(along), fine(high - paneHigh)})
	}
	for _, share := range []float64{0, .33, .67, 1} {
		along := from + (to-from)*share
		_, low := part.Rails[belt].at(along)
		made = append(made, [2]float64{fine(along), fine(low + paneLow)})
	}
	for i := len(over) - 1; i >= 0; i-- {
		made = append(made, over[i])
	}
	return made
}

// astrayChecks finds a part of the front that hangs on one side.
func astrayChecks(seen view) []thing {
	const aside = .1 // metres its middle may be off the car's
	body := seen.draft.body()
	if body == nil {
		return nil
	}
	for _, part := range seen.draft.Parts {
		box, built := seen.made.Boxes[part.Name]
		middle := (box.Min.X + box.Max.X) / 2
		if !built || part.Mirror || part.Trace != nil ||
			!part.named("grille", "radiator", "mouth", "plate") ||
			math.Abs(middle) < aside {
			continue
		}
		front := box.Max.Z < body.peakAt()
		mended := part
		mended.onEnd(*body, front)
		return []thing{{code: "part-astray", here: fmt.Sprintf("%s sits %.0f "+
			"cm to one side of the middle, on the side of the body.",
			part.Name, 100*math.Abs(middle)),
			mend: func(draft *Draft) { draft.put(mended) }}}
	}
	return nil
}

// onEnd draws a part on the middle of a body's front or rear instead.
func (part *Part) onEnd(body Part, front bool) {
	const share, high = .33, .5 // of the body's width; of its own width
	wide := part.Size[0] / 2
	if wide <= 0 {
		wide = share * body.wide(0)
	}
	end, view := body.nose(), "front"
	if !front {
		end, view = body.tail(), "rear"
	}
	top, low := body.top(end), body.skin(end, 0, true)
	tall := min(high*wide, (top-low)/3)
	middle := (top + low) / 2
	*part = Part{Name: part.Name, Shape: "trace", Finish: part.Finish,
		Trace: &Trace{Part: body.Name, Out: .002, Deep: .01,
			Opening: Opening{View: view, Round: .02, Outline: [][2]float64{
				{fine(-wide), fine(middle - tall)},
				{fine(wide), fine(middle - tall)},
				{fine(wide), fine(middle + tall)},
				{fine(-wide), fine(middle + tall)}}}}}
}

// outsideChecks finds parts that make a car wider than its facts.
func outsideChecks(seen view) []thing {
	const least = .02 // metres
	if seen.kind == nil {
		return nil
	}
	half := seen.draft.Facts.Width / 2
	var said []string
	for _, part := range seen.draft.Parts {
		box, built := seen.made.Boxes[part.Name]
		if !built || len(part.Rails) > 0 || part.isWheel() ||
			part.named("mirror") {
			continue
		}
		if over := max(box.Max.X, -box.Min.X) - half; over > least {
			said = append(said, fmt.Sprintf("%s reaches %.0f cm past the "+
				"car's published side", part.Name, 100*over))
		}
	}
	if len(said) == 0 {
		return nil
	}
	return []thing{{code: "part-outside", here: strings.Join(said, "; ") + ".",
		write: fmt.Sprintf("Bring each of them in by as much as is said, so "+
			"that nothing but a mirror is more than %s m from the middle.",
			number(half))}}
}

// lampChecks asks for lamps at both ends once other parts are on.
func lampChecks(seen view) []thing {
	body := seen.draft.body()
	if body == nil || seen.draft.stage() < parts {
		return nil
	}
	front, rear := seen.draft.lamps()
	if front && rear {
		return nil
	}
	missing := "at the front or behind"
	switch {
	case front:
		missing = "behind"
	case rear:
		missing = "at the front"
	}
	return []thing{{code: "lamps-none", here: "No part called lamp is " +
		missing + ".", mend: func(draft *Draft) {
		if !front {
			draft.addLamps("front")
		}
		if !rear {
			draft.addLamps("rear")
		}
	}}}
}

// lamps is whether a draft has lamps at the front, and behind.
func (draft *Draft) lamps() (front, rear bool) {
	for _, part := range draft.Parts {
		if !part.named("lamp", "light") {
			continue
		}
		along := part.At[2]
		if part.Trace != nil {
			along = map[string]float64{"front": -1, "rear": 1}[part.Trace.View]
		}
		behind := part.named("tail", "rear", "brake", "turn", "stop")
		front = front || along < 0 && !behind
		rear = rear || along > 0 || behind
	}
	return front, rear
}

// addLamps draws a lamp each side of one end: a bowl set in, and a cover
// flush with the paint.
func (draft *Draft) addLamps(view string) {
	const radius, back = .075, .2 // metres; back: where the end is wide
	body := draft.body()
	along, name, lens := body.nose()+back, "lamp/head", "clear-glass"
	if view == "rear" {
		along, name, lens = body.tail()-back, "lamp/tail", "ruby"
	}
	out := fine(.72 * body.wide(along))
	up := fine((body.skin(along, out, false) + body.skin(along, out, true)) / 2)
	for _, one := range []struct {
		name, finish string
		out          float64
	}{{name + "-bowl", "plate", .001}, {name + "-cover", lens, .006}} {
		draft.put(Part{Name: one.name, Shape: "trace", Finish: one.finish,
			Mirror: true, Trace: &Trace{Part: body.Name, Out: one.out,
				Deep: .004, Opening: Opening{View: view,
					Oval: &[4]float64{out, up, radius, radius}}}})
	}
}

// paintChecks finds wheels that take the paint of the car.
func paintChecks(seen view) []thing {
	var names []string
	for _, hub := range seen.draft.wheels() {
		if hub.Finish == "" || hub.Finish == "body" || hub.Finish == "lacquer" {
			names = append(names, hub.Name)
		}
	}
	if len(names) == 0 {
		return nil
	}
	return []thing{{code: "wheel-painted", here: strings.Join(names, " and ") +
		choose(len(names) > 1, " have", " has") + " no finish but the paint.",
		mend: func(draft *Draft) {
			for _, name := range names {
				draft.part(name).Finish = "gunmetal"
			}
		}}}
}
