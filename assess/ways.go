package assess

import (
	"fmt"
	"math"
	"slices"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// The findings about ways through a vessel. They were first a hallway's door
// with a painted sea behind it, 2026-12-24.
const (
	// CodeWayNowhere is a door, a hatch or a stair with no space at one end.
	CodeWayNowhere = "way-nowhere"
	// CodeWayWalled is a doorway with something solid standing in it.
	CodeWayWalled = "way-walled"
	// CodeWayStep is a sill far over or under the sole beside it.
	CodeWayStep = "way-step"
	// CodeRoomShutIn is a room that no way leads to.
	CodeRoomShutIn = "room-shut-in"
)

// Space is a place aboard that one can stand in: a room, a passage, a deck.
type Space struct {
	Name string
	// Inside is the box one can stand in, its bottom the sole.
	Inside maths.Box
	// Built says it is made, and not only drawn on the plan.
	Built bool
	// Out says one is out of doors there, or in the sea, and may start from it.
	Out bool
}

// Way is one way through: a doorway, a hatch, or a stair or ladder.
type Way struct {
	Name string
	// At is the place on the sole at its middle, and Through the way one
	// walks, level, from the first space to the second.
	At, Through maths.Vec
	// Sill is how high one steps over to go through, as at a watertight door.
	Sill float64
	// Wide and Tall are the clear opening.
	Wide, Tall float64
	// Between are the spaces at its two ends.
	Between [2]string
	// Top is the other end of a stair, a ladder or a hatch, and nil for a
	// doorway, whose two ends are the two sides of it.
	Top *maths.Vec
	// Leaf are the first words of the names of the parts that shut it, which
	// may stand in it.
	Leaf []string
}

// The limits of the check, picked 2026-12-24.
const (
	wayReach         = .55 // how far each side of a doorway one must be able to stand
	wayKnee          = .30 // the height over the sill that is asked about
	wayStep          = .25 // the highest step that is no stair
	waySill          = .60 // the highest sill a person steps over
	wayEdge          = .08 // how far in from the frame the opening is looked through
	wayShare         = .06 // the share of the opening that a thing may take
	wayStill         = .01 // how finely, in metres, the way is gone along
	wayAcross, wayUp = 7, 9
)

// WaysThrough asks of every way whether it leads anywhere, whether anything
// stands in it, and of every room that is built whether one can get to it.
func WaysThrough(spaces []Space, ways []Way, rooms []Placed) (
	[]sassess.Finding, error) {
	var parts []*solid
	for _, room := range rooms {
		// a ship is a great many parts, and few of them are near a door
		near := Placed{Name: room.Name}
		for _, ref := range room.Parts {
			if slices.ContainsFunc(ways, func(way Way) bool {
				return way.Top == nil && apart(way.Opening(), ref.Bounds) == 0
			}) {
				ref.Path = room.Name + " " + ref.Path
				near.Parts = append(near.Parts, ref)
			}
		}
		if len(near.Parts) == 0 {
			continue
		}
		made, err := near.solids()
		if err != nil {
			return nil, err
		}
		parts = append(parts, made...)
	}
	var found []sassess.Finding
	for _, way := range ways {
		found = append(found, way.nowhere(spaces)...)
		if way.Top == nil {
			found = append(found, way.walled(parts)...)
		}
	}
	return append(found, shutIn(spaces, ways)...), nil
}

// ends are where one stands before and after going through.
func (way Way) ends() [2]maths.Vec {
	if way.Top != nil {
		return [2]maths.Vec{way.At, *way.Top}
	}
	step := way.Through.Unit().Scale(wayReach)
	return [2]maths.Vec{way.At.Sub(step), way.At.Add(step)}
}

// region is about where the way is.
func (way Way) region() sassess.Region {
	half := maths.V(way.Wide/2, 0, way.Wide/2)
	return regionOf(maths.NewBox(way.At.Sub(half),
		way.At.Add(half).Add(maths.V(0, way.Tall, 0))))
}

// nowhere is each end of a way that is not in the space it is said to be in,
// or is a step up or down from its sole.
func (way Way) nowhere(spaces []Space) []sassess.Finding {
	var found []sassess.Finding
	for i, end := range way.ends() {
		wanted := way.Between[i]
		at := end.Add(maths.V(0, wayKnee, 0))
		var here []string
		var space *Space
		for k := range spaces {
			if holds(spaces[k].Inside, at) {
				here = append(here, spaces[k].Name)
			}
			if spaces[k].Name == wanted {
				space = &spaces[k]
			}
		}
		if space == nil || !slices.Contains(here, wanted) {
			found = append(found, way.lost(wanted, end, here, space != nil))
			continue
		}
		step := math.Abs(end.Y - space.Inside.Min.Y)
		if step > wayStep {
			found = append(found, way.high(step, wayStep, "stands", wanted))
		}
	}
	if way.Sill > waySill {
		found = append(found, way.high(way.Sill, waySill, "has its sill",
			way.Between[0]))
	}
	return found
}

// high is the finding for a way too far over or under a sole.
func (way Way) high(step, limit float64, does, sole string) sassess.Finding {
	return sassess.Finding{Code: CodeWayStep,
		Severity: sassess.SeverityWarning, PartPath: way.Name,
		Region: way.region(),
		Measurement: sassess.Measurement{Quantity: "step", Unit: "m",
			Measured: step, Limit: limit},
		Message: fmt.Sprintf("%s %s %.2f m from the sole of %s", way.Name,
			does, step, sole),
		Hint: "bring it to the sole, or make a stair there."}
}

// lost is the finding for an end with no space at it.
func (way Way) lost(wanted string, end maths.Vec, here []string,
	known bool) sassess.Finding {
	behind := "nothing is there"
	if len(here) > 0 {
		behind = "what is there is " + strings.Join(here, " and ")
	}
	if !known {
		behind += ", and no space has that name"
	}
	return sassess.Finding{Code: CodeWayNowhere,
		Severity: sassess.SeverityViolation, PartPath: way.Name,
		Region: way.region(),
		Measurement: sassess.Measurement{Quantity: "spaces-behind",
			Unit: "count", Measured: 0, Limit: 1, Minimum: true},
		Message: fmt.Sprintf("%s should lead to %s, and does not: at "+
			"(%.2f, %.2f, %.2f) %s", way.Name, wanted, end.X, end.Y, end.Z,
			behind),
		Hint: "a door has a room or a hatch behind it. Put it where the room " +
			"is, or make the room; never paint a view behind a pane."}
}

// shuts says whether a part is one of those that shut the way.
func (way Way) shuts(path string) bool {
	return slices.ContainsFunc(way.Leaf, func(name string) bool {
		return strings.HasPrefix(path, name)
	})
}

// frame is the way one walks through a doorway, as far as is asked about, half
// the way across it, and the middles of its foot and its head.
func (way Way) frame() (reach, half, low, high maths.Vec) {
	through := way.Through.Unit()
	return through.Scale(wayReach),
		maths.YAxis.Cross(through).Unit().Scale(way.Wide/2 - wayEdge),
		way.At.Add(maths.V(0, way.Sill+wayEdge, 0)),
		way.At.Add(maths.V(0, way.Sill+way.Tall-wayEdge, 0))
}

// Opening is the box a doorway needs kept clear, on both its sides.
func (way Way) Opening() maths.Box {
	reach, half, low, high := way.frame()
	return joined(
		boxOf(low.Sub(reach).Sub(half), low.Add(reach).Add(half)),
		boxOf(high.Sub(reach).Sub(half), high.Add(reach).Add(half)))
}

// walled is the part that most stands in a doorway, if any does.
func (way Way) walled(parts []*solid) []sassess.Finding {
	reach, half, low, high := way.frame()
	through, tube := way.Through.Unit(), way.Opening()
	most, worst := 0, ""
	for _, one := range parts {
		if apart(tube, one.box) > 0 || way.shuts(one.ref.Path) {
			continue
		}
		met := 0
		for i := range wayAcross {
			across := half.Scale(2*float64(i)/(wayAcross-1) - 1)
			for j := range wayUp {
				from := low.Add(high.Sub(low).Scale(float64(j) / (wayUp - 1))).
					Add(across)
				if one.crosses(from.Sub(reach), through, 2*wayReach) {
					met++
				}
			}
		}
		if met > most {
			most, worst = met, one.ref.Path
		}
	}
	share := float64(most) / (wayAcross * wayUp)
	if share <= wayShare {
		return nil
	}
	return []sassess.Finding{{Code: CodeWayWalled,
		Severity: sassess.SeverityViolation, PartPath: worst,
		Region: way.region(),
		Measurement: sassess.Measurement{Quantity: "opening-taken",
			Unit: "share", Measured: share, Limit: wayShare},
		Message: fmt.Sprintf("%s stands in %s and takes %.0f%% of it", worst,
			way.Name, 100*share),
		Hint: fmt.Sprintf("leave an opening %.2f m wide and %.2f m high there: "+
			"cut the wall in two and put a lintel over, and move what stands "+
			"in front of it.", way.Wide, way.Tall)}}
}

// boxOf is the box round two places, whichever way round they are.
func boxOf(a, b maths.Vec) maths.Box {
	return joined(maths.NewBox(a, a), maths.NewBox(b, b))
}

// crosses is whether a line of some length goes into the part. One that starts
// or ends in a curved part is inside a hull there, where the room is, for a
// hull is read as filled.
func (one *solid) crosses(from, way maths.Vec, long float64) bool {
	if one.part.Curved && (one.walled(from) ||
		one.walled(from.Add(way.Scale(long)))) {
		return false
	}
	for far := 0.0; far <= long; far += wayStill {
		if one.walled(from.Add(way.Scale(far))) {
			return true
		}
	}
	return false
}

// shutIn is every built room that cannot be walked to from out of doors, or,
// where nothing is out of doors, from the first space of all.
func shutIn(spaces []Space, ways []Way) []sassess.Finding {
	met := map[string]bool{}
	var next []string
	for _, space := range spaces {
		if space.Out {
			next = append(next, space.Name)
		}
	}
	if len(next) == 0 && len(spaces) > 0 {
		next = append(next, spaces[0].Name)
	}
	for len(next) > 0 {
		here := next[0]
		next = next[1:]
		if met[here] {
			continue
		}
		met[here] = true
		for _, way := range ways {
			for i, name := range way.Between {
				if name == here {
					next = append(next, way.Between[1-i])
				}
			}
		}
	}
	var found []sassess.Finding
	for _, space := range spaces {
		if met[space.Name] || !space.Built {
			continue
		}
		doors := 0
		for _, way := range ways {
			if slices.Contains(way.Between[:], space.Name) {
				doors++
			}
		}
		found = append(found, sassess.Finding{Code: CodeRoomShutIn,
			Severity: sassess.SeverityWarning, PartPath: space.Name,
			Region: regionOf(space.Inside),
			Measurement: sassess.Measurement{Quantity: "ways-in",
				Unit: "count", Measured: float64(doors), Limit: 1,
				Minimum: true},
			Message: fmt.Sprintf("nobody can get to %s: it has %d ways in, "+
				"and none of them comes from the rest of her", space.Name,
				doors),
			Hint: "give it a door on to a passage. A wall left off for the " +
				"camera is not a door."})
	}
	return found
}
