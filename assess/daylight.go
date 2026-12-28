package assess

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeDaylight is a place where the eye goes in at one side of a body and
// out at the other, through its openings: sky over a tyre, in the arch.
const CodeDaylight = "daylight"

const (
	// daylightPitch is how far apart the lines of sight are, in metres.
	daylightPitch = .01
	// daylightEdge is how far within a body's outline a line of sight must
	// be, in metres, since the outline is read from its rails and not its
	// skin.
	daylightEdge = .015
	// daylightLeast is the least of a hole that is told of, in square
	// metres: under it the hole is a pixel or two in a whole view of a car.
	daylightLeast = 4e-4
	// daylightOver is how far past the hole what shuts it should reach, in
	// metres.
	daylightOver = .03
	// daylightStep is the least a line of sight is walked at a time beside
	// a solid with no triangles, in metres.
	daylightStep = .002
)

// daylightHole is a hole seen from the side: along, then up.
type daylightHole struct {
	low, high [2]float64
	area      float64
	tops      map[int]float64 // how high it reaches in each column of sight
	under     float64         // how high the body's underside is there
}

// sight is what stands in the way of a line of sight.
type sight struct {
	solid, glass *tree
	fields       []Field
}

// DaylightCriterion asks of every body made of rails whether the eye goes
// right through it from the side. A window is glass and may be seen through,
// and an open cockpit may be seen across.
func DaylightCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.daylight",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			view := sightOf(subject, "")
			var found []sassess.Finding
			for _, ref := range subject.Parts() {
				part, known := ref.Value.(LookPart)
				if !known || part.Clear || len(part.Lines) < 2 {
					continue
				}
				if through := view.swallowed(part.Lines, ref,
					subject); through != nil {
					found = append(found, *through)
					continue
				}
				holes := view.holes(part.Lines)
				found = append(found,
					view.leaks(holes, part.Lines, ref, subject.Parts())...)
			}
			return found, nil
		})
}

// leaks are the findings of a body's holes: one for all the holes that one
// wall leaves open, so that its size need be changed only once.
func (view sight) leaks(holes []daylightHole, lines []SkinLine,
	body sassess.PartRef, parts []sassess.PartRef) []sassess.Finding {
	var found []sassess.Finding
	told := map[string]bool{}
	var bare []daylightHole
	for _, hole := range holes {
		wall := hole.wall(body, parts)
		if wall == nil {
			bare = append(bare, hole)
			continue
		}
		if told[plain(wall.Path)] {
			continue
		}
		told[plain(wall.Path)] = true
		worst, all, count := hole, hole, 0
		for _, other := range holes {
			beside := other.wall(body, parts)
			if beside == nil || plain(beside.Path) != plain(wall.Path) {
				continue
			}
			count++
			if other.area > worst.area {
				worst = other
			}
			for axis := range all.low {
				all.low[axis] = min(all.low[axis], other.low[axis])
				all.high[axis] = max(all.high[axis], other.high[axis])
			}
		}
		found = append(found, worst.finding(body, all, wall, count))
	}
	if len(bare) > 0 {
		worst := slices.MaxFunc(bare, func(a, b daylightHole) int {
			return cmp.Compare(a.area, b.area)
		})
		one := worst.finding(body, worst, nil, len(bare))
		one.Hint = bareHint + view.archWalls(bare, lines)
		found = append(found, one)
	}
	return found
}

// sightOf gathers what a subject's parts put in the way, but for one that is
// left out by name, both its hands.
func sightOf(subject sassess.Subject, without string) sight {
	var solid, glass [][3]maths.Vec
	var made sight
	for _, ref := range subject.Parts() {
		part, known := ref.Value.(LookPart)
		switch {
		case !known || plain(ref.Path) == without:
		case part.Clear:
			glass = append(glass, part.Faces...)
		default:
			solid = append(solid, part.Faces...)
			made.fields = append(made.fields, part.Fields...)
		}
	}
	made.solid, made.glass = grow(solid), grow(glass)
	return made
}

// through is whether nothing at all is met at a place in the side view.
func (view sight) through(along, up float64) bool {
	const outside = 100 // metres out, past the side of any vehicle
	from := maths.V(-outside, up, along)
	for _, one := range []*tree{view.solid, view.glass} {
		if one == nil {
			continue
		}
		// the count is nought for a ray that goes in and comes out again
		if _, last := one.crossings(from, maths.XAxis); last > 0 {
			return false
		}
	}
	for _, field := range view.fields {
		if field.stops(along, up) {
			return false
		}
	}
	return true
}

// stops is whether a line of sight from the side meets the solid.
func (field Field) stops(along, up float64) bool {
	box := field.box()
	if along < box.Min.Z || along > box.Max.Z ||
		up < box.Min.Y || up > box.Max.Y {
		return false
	}
	for x := box.Min.X; x <= box.Max.X; {
		far := field.distance(maths.V(x, up, along))
		if far <= 0 {
			return true
		}
		x += max(daylightStep, far)
	}
	return false
}

// holes are the places within a body's side outline that can be seen
// through, each gathered with those that touch it.
func (view sight) holes(lines []SkinLine) []daylightHole {
	points := lines[0].Points
	nose, tail := points[0].Z, points[len(points)-1].Z
	open := map[[2]int]bool{}
	var order [][2]int
	for i := 0; nose+float64(i)*daylightPitch < tail; i++ {
		along := nose + (float64(i)+.5)*daylightPitch
		low, high := outlined(lines, along)
		first := int(math.Ceil((low + daylightEdge) / daylightPitch))
		last := int(math.Floor((high - daylightEdge) / daylightPitch))
		for j := first; j <= last; j++ {
			if view.through(along, float64(j)*daylightPitch) {
				open[[2]int{i, j}] = true
				order = append(order, [2]int{i, j})
			}
		}
	}
	var made []daylightHole
	for _, start := range order {
		hole := gathered(open, start, nose)
		if hole.area < daylightLeast || view.roofless(hole.middle()) {
			continue
		}
		hole.under, _ = outlined(lines, hole.middle()[0])
		made = append(made, hole)
	}
	return made
}

// roofless is whether the sky is over a place in the body, near its middle
// or at a seat's distance to either side of it, where a steering wheel is
// not in the way: an open cockpit is seen across, and rightly.
func (view sight) roofless(at [2]float64) bool {
	// metres out: the first is off the middle, where two halves may meet
	for _, out := range []float64{.01, .2, -.2, .35, -.35} {
		from, shut := maths.V(out, at[1], at[0]), false
		for _, one := range []*tree{view.solid, view.glass} {
			if one == nil {
				continue
			}
			_, last := one.crossings(from, maths.YAxis)
			shut = shut || last > 0
		}
		if !shut {
			return true
		}
	}
	return false
}

// outlined is how low and how high a body's side outline is at a place
// along.
func outlined(lines []SkinLine, along float64) (low, high float64) {
	low, high = math.Inf(1), math.Inf(-1)
	for _, line := range lines {
		up := lineAt(line, along).Y
		low, high = min(low, up), max(high, up)
	}
	return low, high
}

// gathered is the hole one open place is in. It takes the places it uses
// out of the map, so that no hole is told twice.
func gathered(open map[[2]int]bool, start [2]int,
	nose float64) daylightHole {
	hole := daylightHole{tops: map[int]float64{},
		low:  [2]float64{math.Inf(1), math.Inf(1)},
		high: [2]float64{math.Inf(-1), math.Inf(-1)}}
	left := [][2]int{start}
	for len(left) > 0 {
		at := left[len(left)-1]
		left = left[:len(left)-1]
		if !open[at] {
			continue
		}
		delete(open, at)
		hole.area += daylightPitch * daylightPitch
		middle := [2]float64{nose + (float64(at[0])+.5)*daylightPitch,
			float64(at[1]) * daylightPitch}
		hole.tops[at[0]] = max(hole.tops[at[0]], middle[1])
		for axis, value := range middle {
			hole.low[axis] = min(hole.low[axis], value-daylightPitch/2)
			hole.high[axis] = max(hole.high[axis], value+daylightPitch/2)
		}
		for _, step := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			left = append(left, [2]int{at[0] + step[0], at[1] + step[1]})
		}
	}
	return hole
}

// finding is the hole in words, with what to make bigger to shut it and all
// the holes beside it. The wall is nil where none stands behind.
func (hole daylightHole) finding(body sassess.PartRef, all daylightHole,
	wall *sassess.PartRef, count int) sassess.Finding {
	middle := hole.middle()
	more := ""
	if count > 1 {
		more = fmt.Sprintf(", the largest of %d in that opening", count)
		if wall == nil {
			more = fmt.Sprintf(", the largest of %d in all", count)
		}
	}
	return sassess.Finding{Code: CodeDaylight,
		Severity: sassess.SeverityWarning, PartPath: body.Path,
		Region: regionOf(maths.NewBox(
			maths.V(body.Bounds.Min.X, hole.low[1], hole.low[0]),
			maths.V(body.Bounds.Max.X, hole.high[1], hole.high[0]))),
		Measurement: sassess.Measurement{Quantity: "hole",
			Unit: "square metres", Measured: hole.area, Limit: daylightLeast},
		Message: fmt.Sprintf("from the side you see right through %s, in at "+
			"one opening and out at the other: a hole %.0f cm long and %.0f "+
			"cm high at along %.2f, up %.2f%s", plain(body.Path),
			100*(hole.high[0]-hole.low[0]), 100*(hole.high[1]-hole.low[1]),
			middle[0], middle[1], more),
		Hint: all.shut(wall)}
}

// middle is the middle of a hole's box.
func (hole daylightHole) middle() [2]float64 {
	return [2]float64{(hole.low[0] + hole.high[0]) / 2,
		(hole.low[1] + hole.high[1]) / 2}
}

// shut is the hint: what must stand behind a hole, or how far the wall that
// is there must reach. It never asks for less than the body's own underside.
func (hole daylightHole) shut(wall *sassess.PartRef) string {
	low, high := hole.low, hole.high
	for axis := range low {
		low[axis] -= daylightOver
		high[axis] += daylightOver
	}
	low[1] = max(low[1], hole.under)
	corners := " If its upper corners would come out through the skin, use a " +
		"thin body in place of the box, with sections that rise to the " +
		"middle of the arch and fall again."
	if wall == nil {
		return "" // archWalls says it, for all the holes at once
	}
	from := [2]float64{wall.Bounds.Min.Z, wall.Bounds.Min.Y}
	to := [2]float64{wall.Bounds.Max.Z, wall.Bounds.Max.Y}
	return fmt.Sprintf("%s stands behind that opening and does not cover "+
		"it: it runs from %.2f to %.2f along and from %.2f to %.2f up. "+
		"Make it run from %.2f to %.2f along and from %.2f to %.2f up, "+
		"by its at and size.", plain(wall.Path), from[0], to[0], from[1],
		to[1], min(from[0], low[0]), max(to[0], high[0]),
		min(from[1], low[1]), max(to[1], high[1])) + corners
}

// wall is the thin upright part behind an opening that comes nearest to a
// hole in it, if one comes within a hand of it: the wall of a wheel arch.
func (hole daylightHole) wall(body sassess.PartRef,
	parts []sassess.PartRef) *sassess.PartRef {
	// metres: how near, how thick at most, and how long and high at least
	const hand, thin, broad = .10, .05, .25
	var best *sassess.PartRef
	nearest := hand
	for i, ref := range parts {
		size := ref.Bounds.Max.Sub(ref.Bounds.Min)
		// a shut line or a letter is as thin, and shuts nothing
		if part, _ := ref.Value.(LookPart); part.Mark {
			continue
		}
		if ref.Path == body.Path || size.X > thin || size.Y < broad ||
			size.Z < broad {
			continue
		}
		off := max(ref.Bounds.Min.Z-hole.high[0], hole.low[0]-ref.Bounds.Max.Z,
			ref.Bounds.Min.Y-hole.high[1], hole.low[1]-ref.Bounds.Max.Y)
		if off < nearest {
			nearest, best = off, &parts[i]
		}
	}
	return best
}
