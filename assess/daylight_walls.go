package assess

import (
	"fmt"
	"math"
	"slices"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeSwallowed is a part inside a body that comes out through its top for
// much of its length.
const CodeSwallowed = "body-swallowed"

const (
	// archGap is how far apart along a body two holes are when they belong
	// to two wheels, in metres.
	archGap = .5
	// archSections is how many sections a wall is given.
	archSections = 5
	// archIn is how far inside the body's widest a wall stands, in metres:
	// inside the tyre.
	archIn = .35
	// archUnder is how far under the skin a wall must stay, in metres.
	archUnder = .04
	// swallowedShare is how much of a body's length a part must be seen
	// over before it is told of. An engine that stands out of a bonnet has
	// less.
	swallowedShare = .25
	// swallowedProud is how far out of the skin it must be, in metres.
	swallowedProud = .01
	// swallowedBody is the least length of a body that is asked, in metres: a
	// lamp is a body too.
	swallowedBody = 1.5
	// underRoad is how far down a line of sight up through a vehicle
	// starts, in metres: past any vehicle's floor.
	underRoad = 10
)

// bareHint opens the hint for holes that nothing stands behind.
const bareHint = "An author left the wheel arches open to each other, and " +
	"the sky was seen over the tyres; it looked like a shell with nothing in " +
	"it. Another put one long box through the whole car to shut them, and it " +
	"came up through the bonnet and the boot. What mended it was a thin dark " +
	"wall behind each opening, inside the tyre and under the skin.\n"

// archWalls says what to do for holes that have nothing behind them: walls, as
// parts to paste, one for each wheel, as high as its holes and no higher than
// the skin over it; or what is wrong with an opening too big for one.
func (view sight) archWalls(holes []daylightHole, lines []SkinLine) string {
	columns := map[int]float64{}
	for _, hole := range holes {
		for at, top := range hole.tops {
			columns[at] = max(columns[at], top)
		}
	}
	order := make([]int, 0, len(columns))
	for at := range columns {
		order = append(order, at)
	}
	slices.Sort(order)
	var said, walls strings.Builder
	first, count := 0, 0
	for i := 1; i <= len(order); i++ {
		if i < len(order) &&
			float64(order[i]-order[i-1])*daylightPitch < archGap {
			continue
		}
		count++
		if !view.cutThrough(&said, order[first:i], lines) {
			view.archWall(&walls, count, columns, order[first:i], lines)
		}
		first = i
	}
	if walls.Len() > 0 {
		said.WriteString("Paste under parts, as it is:\n" + walls.String())
	}
	return said.String()
}

// stretch is where the wall behind some open columns of sight runs from and
// to, and how far out it stands.
func stretch(columns []int, lines []SkinLine) (from, to, out float64) {
	nose := lines[0].Points[0].Z
	from = nose + float64(columns[0])*daylightPitch - daylightOver
	to = nose + float64(columns[len(columns)-1]+1)*daylightPitch +
		daylightOver
	half := 0.0
	for _, line := range lines {
		half = max(half, math.Abs(lineAt(line, (from+to)/2).X))
	}
	return from, to, max(half-archIn, half/2)
}

// cutThrough writes what is wrong where an opening has been cut out through
// the top of the body, and is whether it has: no wall can hide there.
func (view sight) cutThrough(said *strings.Builder, columns []int,
	lines []SkinLine) bool {
	from, to, out := stretch(columns, lines)
	middle := (from + to) / 2
	low, high := outlined(lines, middle)
	if top, met := topOf(view.solid, nil, out, middle); met &&
		top > (low+high)/2 {
		return false
	}
	fmt.Fprintf(said, "  At along %.2f no wall will do yet: the opening, "+
		"%.2f m across, is cut out through the top of the body, and half "+
		"its side is gone. An author gave an oval the wheel's whole size, "+
		"and its last two numbers are HALF its length and HALF its "+
		"height. Write both as the tyre's radius plus 0.04, and check "+
		"again for the wall.\n", middle, to-from-2*daylightOver)
	return true
}

// archWall writes one wall, for the columns of sight that are open.
func (view sight) archWall(said *strings.Builder, number int,
	tops map[int]float64, columns []int, lines []SkinLine) {
	from, to, out := stretch(columns, lines)
	step := (to - from) / (archSections - 1)
	fmt.Fprintf(said, "  - {name: arch/wall-%d, shape: body, "+
		"finish: dark, mirror: true, at: [%.2f,0,0], ends: [flat, flat], "+
		"sections: [", number, out)
	for i := range archSections {
		along, high := from+float64(i)*step, 0.0
		nose := lines[0].Points[0].Z
		for _, at := range columns {
			if math.Abs(nose+(float64(at)+.5)*daylightPitch-along) <= step {
				high = max(high, tops[at])
			}
		}
		high += daylightOver
		low, _ := outlined(lines, along)
		if top, met := topOf(view.solid, nil, out, along); met {
			high = min(high, top-archUnder)
		}
		if i > 0 {
			said.WriteString(", ")
		}
		fmt.Fprintf(said, "[%.2f,0.012,%.3f,%.3f]", along, low, high)
	}
	said.WriteString("]}\n")
}

// swallowed is the finding of a part that starts inside a body and comes up
// through its top for much of its length. It shuts every hole behind the
// wheels, so it is asked before they are.
func (view sight) swallowed(lines []SkinLine, body sassess.PartRef,
	subject sassess.Subject) *sassess.Finding {
	skin, _ := body.Value.(LookPart)
	own := grow(skin.Faces)
	least := swallowedShare * (body.Bounds.Max.Z - body.Bounds.Min.Z)
	for _, ref := range subject.Parts() {
		part, known := ref.Value.(LookPart)
		if !known || ref.Path == body.Path || part.Clear || part.Mark ||
			len(part.Lines) > 0 {
			continue
		}
		proud, most := part.proud(own, ref, lines, least)
		if proud < least {
			continue
		}
		bare := sightOf(subject, plain(ref.Path))
		mend := " out."
		if walls := bare.archWalls(bare.holes(lines), lines); walls != "" {
			mend = " out.\n" + walls
		}
		return &sassess.Finding{Code: CodeSwallowed,
			Severity: sassess.SeverityWarning, PartPath: ref.Path,
			Region: regionOf(ref.Bounds),
			Measurement: sassess.Measurement{Quantity: "length out of the skin",
				Unit: "metres", Measured: proud, Limit: least},
			Message: fmt.Sprintf("%s comes up through the top of %s for %.1f m "+
				"of its length, by as much as %.0f cm: from outside it is a "+
				"block standing in the paint", plain(ref.Path), plain(body.Path),
				proud, 100*most),
			Hint: "An author was asked for something dark behind the wheels, " +
				"and put in one box from nose to tail. It shut the sky out, and " +
				"it hid the bonnet and the boot, which was worse. Each wheel " +
				"wants a thin wall of its own. Take " + plain(ref.Path) + mend}
	}
	return nil
}

// proud is how much of a body's length a part comes out through the top of,
// and by how much at the most, or nought if it is shorter than least. It
// counts only where the part also goes down inside, so that a hood or a roof
// rack is none.
func (part LookPart) proud(skin *tree, ref sassess.PartRef, lines []SkinLine,
	least float64) (length, most float64) {
	// metres: between places along, and out from the middle, where two halves
	// may meet
	const pitch, off = .05, .01
	from, to := ref.Bounds.Min.Z, ref.Bounds.Max.Z
	if to-from < least || least < swallowedShare*swallowedBody {
		return 0, 0
	}
	own := grow(part.Faces)
	for along := from + pitch/2; along < to; along += pitch {
		low, high := outlined(lines, along)
		if ref.Bounds.Min.Y > (low+high)/2 {
			continue
		}
		over := 0.0
		for _, share := range []float64{0, .3, -.3, .6, -.6} {
			out := off + share*ref.Bounds.Max.X
			top, shut := topOf(skin, nil, out, along)
			mine, there := topOf(own, part.Fields, out, along)
			// under an open cockpit the skin over a floor is the belly: no top
			if shut && there && top > (low+high)/2 {
				over = max(over, mine-top)
			}
		}
		if over > swallowedProud {
			length, most = length+pitch, max(most, over)
		}
	}
	return length, most
}

// topOf is how high the top of some faces and solids is at a place, and
// whether there is any.
func topOf(faces *tree, fields []Field, out, along float64) (float64, bool) {
	high, met := math.Inf(-1), false
	if faces != nil {
		if _, last := faces.crossings(maths.V(out, -underRoad, along),
			maths.YAxis); last > 0 {
			high, met = last-underRoad, true
		}
	}
	for _, field := range fields {
		box := field.box()
		if along < box.Min.Z || along > box.Max.Z || out < box.Min.X ||
			out > box.Max.X {
			continue
		}
		for y := box.Max.Y; y >= box.Min.Y; {
			far := field.distance(maths.V(out, y, along))
			if far <= 0 {
				high, met = max(high, y), true
				break
			}
			y -= max(daylightStep, far)
		}
	}
	return high, met
}
