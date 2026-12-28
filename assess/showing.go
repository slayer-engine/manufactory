package assess

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// The codes of the parts that do not show as parts. Each was first a fault
// seen against photographs, 2026-12-22.
const (
	// CodePartBuried is a part inside the others, where nobody sees it.
	CodePartBuried = "part-buried"
	// CodePartFloating is a part, or a group, attached to nothing.
	CodePartFloating = "part-floating"
)

// The limits of the two checks, measured over every vehicle 2026-12-22.
const (
	// leastShown is the share of a part's skin that must be outside every
	// other part.
	leastShown = .10
	// gapShare and gapLeast are how far a part may stand off: a share of
	// the model's length, or half a centimetre, whichever is more. Ten times
	// this let a submarine's planes stand 9 cm off her sail.
	gapShare = .0002
	gapLeast = .005
	// wallShare is the share of a part that may be in a ring's wall while
	// the part is still carried in the ring's hollow.
	wallShare = .05
)

// BuriedCriterion asks of every part whether enough of it is outside the
// others to be seen. Glass hides nothing, and nothing is asked of a part
// behind glass, an open tub, or one made to be inside.
func BuriedCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.buried",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			return buried(solidsOf(subject)), nil
		})
}

// FloatingCriterion asks of every part whether it is joined, through the
// parts it touches, to the body of the model.
func FloatingCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.floating",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			return floating(solidsOf(subject), subject.Bounds()), nil
		})
}

// ShowingCriterion is the buried, floating, askew and twice checks together,
// which readies each part once for all four.
func ShowingCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.showing",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			parts := solidsOf(subject)
			if none := unread(subject, parts); none != nil {
				return none, nil
			}
			return slices.Concat(buried(parts),
				floating(parts, subject.Bounds()), askew(parts), twice(parts)), nil
		})
}

// buried is each part with too little of its skin outside the others.
func buried(parts []*solid) []sassess.Finding {
	var found copies
	for _, one := range parts {
		if one.excused(parts) {
			continue
		}
		shown, hider := one.shown(parts)
		if shown >= leastShown || hider == nil {
			continue
		}
		found.add(one, hider, sassess.Finding{Code: CodePartBuried,
			Severity: sassess.SeverityWarning, PartPath: one.ref.Path,
			Region: regionOf(one.box),
			Measurement: sassess.Measurement{Quantity: "shown",
				Unit: "share", Measured: shown, Limit: leastShown,
				Minimum: true},
			Message: fmt.Sprintf("%s is inside %s: %.0f%% of it can be seen",
				one.ref.Path, hider.ref.Path, 100*shown),
			Hint: one.wayOut(hider, parts)})
	}
	return found.told()
}

// copies gathers findings, one for all the copies of a name that have the
// same trouble with the same neighbour.
type copies struct {
	findings []sassess.Finding
	count    []int
	at       map[string]int
}

// add keeps a finding, or counts it against the one already kept.
func (kept *copies) add(one, other *solid, finding sassess.Finding) {
	key := plain(one.ref.Path) + "|" + plain(other.ref.Path)
	if index, seen := kept.at[key]; seen {
		kept.count[index]++
		return
	}
	if kept.at == nil {
		kept.at = map[string]int{}
	}
	kept.at[key] = len(kept.findings)
	kept.findings = append(kept.findings, finding)
	kept.count = append(kept.count, 1)
}

// told is the findings kept, each saying how many there are of it.
func (kept *copies) told() []sassess.Finding {
	for i, count := range kept.count {
		if count > 1 {
			kept.findings[i].Message += fmt.Sprintf(
				" (and %d more of this name)", count-1)
		}
	}
	return kept.findings
}

// excused is whether a part is rightly out of sight or seen another way:
// made to be inside, a cockpit, behind glass, or on a duct's axis.
func (one *solid) excused(parts []*solid) bool {
	if one.part.Meant || one.part.Works || one.part.Cockpit || len(one.samples) == 0 {
		return true
	}
	return slices.ContainsFunc(parts, func(other *solid) bool {
		if other == one {
			return false
		}
		glazed := other.part.Glass && !one.part.Glass &&
			under(one.box, other.box)
		return glazed || other.looksDown(one)
	})
}

// looksDown is whether a part sits on a ring's axis, within its outer
// skin: a fan face, a spike or a recess, which is looked at down the duct.
func (one *solid) looksDown(other *solid) bool {
	if one.filled == nil || apart(one.box, other.box) > 0 {
		return false
	}
	out := middle(other.box).Sub(middle(one.box))
	size := one.box.Max.Sub(one.box.Min)
	if math.Abs(out.X) > size.X/4 || math.Abs(out.Y) > size.Y/4 {
		return false
	}
	inside := 0
	for _, p := range other.samples {
		if one.within(p) {
			inside++
		}
	}
	return float64(inside) >= (1-wallShare)*float64(len(other.samples))
}

// under is whether a box lies beneath or within a pane seen from above:
// its middle is inside the pane's outline and it reaches up to the pane.
func under(part, pane maths.Box) bool {
	at := middle(part)
	return at.X >= pane.Min.X && at.X <= pane.Max.X &&
		at.Z >= pane.Min.Z && at.Z <= pane.Max.Z &&
		part.Max.Y >= pane.Min.Y && part.Min.Y <= pane.Max.Y
}

// middle is the middle of a box.
func middle(box maths.Box) maths.Vec {
	return box.Min.Add(box.Max).Scale(.5)
}

// shown is the share of a part's skin outside every other part, and the
// part that hides the most of it.
func (one *solid) shown(parts []*solid) (float64, *solid) {
	var near []*solid
	carried := map[*solid]bool{}
	for _, other := range parts {
		if other != one && !other.part.Glass && apart(one.box, other.box) == 0 {
			near = append(near, other)
			carried[other] = other.carries(one)
		}
	}
	hides := map[*solid]int{}
	out := 0
	for _, p := range one.samples {
		hidden := false
		for _, other := range near {
			if other.hides(p, carried[other]) && !seenInto(parts, p) {
				hides[other]++
				hidden = true
				break
			}
		}
		if !hidden {
			out++
		}
	}
	var most *solid
	for _, other := range near {
		if hides[other] > 0 && (most == nil || hides[other] > hides[most]) {
			most = other
		}
	}
	return float64(out) / float64(len(one.samples)), most
}

// hides is whether a place is out of sight in a part. A thing carried in a
// ring's hollow is seen down it.
func (one *solid) hides(p maths.Vec, carried bool) bool {
	if carried {
		return one.walled(p)
	}
	return one.within(p)
}

// carries is whether a ring holds a part in its hollow, clear of its wall.
func (one *solid) carries(other *solid) bool {
	if one.filled == nil || len(other.samples) == 0 {
		return false
	}
	walled, inside := 0, 0
	for _, p := range other.samples {
		if one.walled(p) {
			walled++
		}
		if one.within(p) {
			inside++
		}
	}
	count := float64(len(other.samples))
	return float64(walled) <= wallShare*count && inside > 0
}

// seenInto is whether a place is where some part lets the eye in: in the
// room an opening makes, or standing in an open tub, all of which is seen
// through its mouth, under the scuttle too.
func seenInto(parts []*solid, p maths.Vec) bool {
	for _, one := range parts {
		if one.part.Cockpit && holds(one.box, p) && !one.walled(p) {
			return true
		}
		for _, box := range one.part.Open {
			if holds(box, p) {
				return true
			}
		}
	}
	return false
}

// way is one of the six ways a buried part may be moved.
type way struct {
	along maths.Vec
	words string
}

// ways are the six, in the words of a hint. Y is up and minus Z forward.
func ways(side float64) []way {
	return []way{
		{maths.V(0, -1, 0), "down (-y)"},
		{maths.V(0, 1, 0), "up (+y)"},
		{maths.V(side, 0, 0), "outward from the centreline (x)"},
		{maths.V(0, 0, -1), "forward (-z)"},
		{maths.V(0, 0, 1), "aft (+z)"},
	}
}

// wayOut is the hint: the shortest move that puts half the part outside
// all that lies that way.
func (one *solid) wayOut(hider *solid, parts []*solid) string {
	from := middle(one.box)
	size := one.box.Max.Sub(one.box.Min)
	side := 1.0
	if from.X < 0 {
		side = -1
	}
	best, words := math.MaxFloat64, ""
	for _, try := range ways(side) {
		skin := 0.0
		for _, other := range parts {
			if other != one && !other.part.Glass {
				skin = max(skin, other.reach(from, try.along))
			}
		}
		// its middle must come as far as the skin, to put half of it out
		if skin < best {
			best, words = skin, try.words
		}
	}
	long := max(size.X, size.Y, size.Z)
	return fmt.Sprintf("%s hides it. Move %s about %.2f %s, or make it "+
		"reach that much further that way, so half of it is outside.",
		hider.ref.Path, one.ref.Path, rounded(best, long), "m "+words)
}

// rounded is a distance to move, never so small as to read as nothing.
func rounded(distance, long float64) float64 {
	return max(distance, long/10, gapLeast)
}

// reach is how far from a point, one way, a part's skin goes.
func (one *solid) reach(from, along maths.Vec) float64 {
	skin := one.skin
	if one.filled != nil {
		skin = one.filled
	}
	if skin == nil {
		return 0
	}
	_, last := skin.crossings(from, along)
	return last
}

// floating is each group of touching parts that stands off from the body.
func floating(parts []*solid, bounds maths.Box) []sassess.Finding {
	size := bounds.Max.Sub(bounds.Min)
	limit := max(gapLeast, gapShare*max(size.X, size.Y, size.Z))
	groups := joinedGroups(parts, limit)
	if len(groups) < 2 {
		return nil
	}
	body := 0
	for i, group := range groups {
		if bulk(group) > bulk(groups[body]) {
			body = i
		}
	}
	var found copies
	for i, group := range groups {
		if i == body || allMeant(group) {
			continue
		}
		first, nearest, finding := adrift(group, groups[body], limit)
		found.add(first, nearest, finding)
	}
	return found.told()
}

// joinedGroups are the parts gathered with all that they touch.
func joinedGroups(parts []*solid, limit float64) [][]*solid {
	group := make([]int, len(parts))
	for i := range group {
		group[i] = i
	}
	root := func(i int) int {
		for group[i] != i {
			group[i] = group[group[i]]
			i = group[i]
		}
		return i
	}
	for i, one := range parts {
		for j := i + 1; j < len(parts); j++ {
			if root(i) != root(j) && touches(one, parts[j], limit) {
				group[root(i)] = root(j)
			}
		}
	}
	var made [][]*solid
	at := map[int]int{}
	for i, one := range parts {
		index, known := at[root(i)]
		if !known {
			index = len(made)
			at[root(i)] = index
			made = append(made, nil)
		}
		made[index] = append(made[index], one)
	}
	return made
}

// touches is whether two parts meet: their skins come within the limit,
// one holds some of the other, or one is in the other's open tub.
func touches(a, b *solid, limit float64) bool {
	if apart(a.box, b.box) > limit {
		return false
	}
	// a tub's seats and fittings stand on mounts that are not drawn
	return a.part.Cockpit && holds(a.box, middle(b.box)) ||
		b.part.Cockpit && holds(b.box, middle(a.box)) ||
		// nothing past twice the limit is of any interest here
		distance(a, b, 2*limit, limit) <= limit ||
		slices.ContainsFunc(a.samples, b.within) ||
		slices.ContainsFunc(b.samples, a.within)
}

// distance is the least distance between two parts' skins, under best,
// looked for no further once it is within stop.
func distance(a, b *solid, best, stop float64) float64 {
	best = near(a.skin, b.skin, best, stop)
	for _, pair := range [2][2]*solid{{a, b}, {b, a}} {
		from, to := pair[0], pair[1]
		for _, field := range to.part.Fields {
			for _, p := range from.samples {
				best = min(best, max(0, field.distance(p)))
			}
		}
		// a field has no triangles: its samples are measured to the others'
		if len(from.part.Fields) > 0 {
			for _, p := range from.samples {
				best = to.skin.point(p, best)
			}
		}
	}
	return best
}

// bulk is the box volume of a group's parts, which picks the body.
func bulk(group []*solid) float64 {
	sum := 0.0
	for _, one := range group {
		size := one.box.Max.Sub(one.box.Min)
		sum += size.X * size.Y * size.Z
	}
	return sum
}

// allMeant is whether every part of a group is made to be inside.
func allMeant(group []*solid) bool {
	return !slices.ContainsFunc(group, func(one *solid) bool {
		return !one.part.Meant
	})
}

// adrift is the finding for one group, told by its largest part, with
// that part and the nearest one of the body. What floats is never sent
// toward something else that floats.
func adrift(group, rest []*solid, limit float64) (*solid, *solid,
	sassess.Finding) {
	first := slices.MaxFunc(group, func(a, b *solid) int {
		return int(math.Copysign(1, bulk([]*solid{a})-bulk([]*solid{b})))
	})
	best, nearest := math.MaxFloat64, rest[0]
	for _, one := range group {
		for _, other := range rest {
			if found := distance(one, other, best, 0); found < best {
				best, nearest = found, other
			}
		}
	}
	name := first.ref.Path
	if len(group) > 1 {
		name = fmt.Sprintf("%s and %d touching it (%s)", name,
			len(group)-1, named(group, first))
	}
	return first, nearest, sassess.Finding{Code: CodePartFloating,
		Severity: sassess.SeverityWarning, PartPath: first.ref.Path,
		Region: regionOf(first.box),
		Measurement: sassess.Measurement{Quantity: "gap", Unit: "m",
			Measured: best, Limit: limit},
		Message: fmt.Sprintf("%s floats %.2f m from %s", name, best,
			nearest.ref.Path),
		Hint: fmt.Sprintf("nothing holds it. Move it %.2f m or more toward "+
			"%s until they overlap, or add the part that joins them: a "+
			"strut, pylon or shaft (shape: beam).", best,
			nearest.ref.Path)}
}

// named lists a group's other parts, the first few of them.
func named(group []*solid, first *solid) string {
	const few = 3
	var names []string
	for _, one := range group {
		if one != first && len(names) < few {
			names = append(names, one.ref.Path)
		}
	}
	return strings.Join(names, ", ")
}
