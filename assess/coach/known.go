package coach

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/slayer-engine/scrith/maths"
)

// This file holds a car to the five things its author says it is known by. It
// measures and says what is missing. It does not work the answer out: what
// the real car has there is the author's to look up.

// isBody is whether a part is a body made of rails, which is always there and
// always large, so that being there says nothing.
func (draft *Draft) isBody(name string) bool {
	part := draft.part(name)
	return part != nil && len(part.Rails) > 0 && part.stage() <= glass
}

// knownShapes asks of each thing the body is to carry whether a line of the
// body does what is said of it.
func knownShapes(seen view) []thing {
	if seen.draft.body() == nil {
		return nil
	}
	var unsaid, lacking, advice []string
	for _, one := range seen.draft.known() {
		if !seen.draft.isBody(one.Part) {
			continue
		}
		at := slices.IndexFunc(book().Shapes, func(words shapeWords) bool {
			return words.Name == one.Shows
		})
		if at < 0 || !within(one) {
			unsaid = append(unsaid, one.Name)
			continue
		}
		if short := seen.short(one); short != "" {
			words := book().Shapes[at]
			lacking = append(lacking, fmt.Sprintf("\"%s\" is said to be %s at "+
				"%s of the length. %s", one.Name, words.Says,
				row(one.At...), short))
			advice = append(advice, fmt.Sprintf("For \"%s\", look up %s. %s",
				one.Name, words.Look, words.Make))
		}
	}
	var found []thing
	if len(unsaid) > 0 {
		found = append(found, thing{code: "known-unsaid", here: "These are " +
			"said to be carried by the body, and nothing says what the body " +
			"does there: " + strings.Join(unsaid, "; ") + ".",
			write: "Add shows and at to each of those lines of known-by. at is " +
				"[from, to] along the car, 0 at the nose and 1 at the tail.\n" +
				strings.TrimRight(shapeList(), "\n")})
	}
	if len(lacking) > 0 {
		found = append(found, thing{code: "known-shape",
			here: strings.Join(lacking, "\n   And: "),
			write: strings.Join(advice, "\n") + "\nThe numbers are for you to " +
				"find: they are what makes it this car. If the place is wrong " +
				"and not the body, mend at."})
	}
	return found
}

// within is whether a thing says where it is, in shares of the length.
func within(one KnownFor) bool {
	return len(one.At) > 0 && len(one.At) <= 2 &&
		!slices.ContainsFunc(one.At, func(share float64) bool {
			return share < 0 || share > 1
		}) && (len(one.At) == 1 || one.At[0] < one.At[1])
}

// How much of each shape there must be before anybody would say it is there.
// All are picked: a straight that bows more than this is seen to bow, and a
// car people call flat-roofed or finned has far more than the least.
const (
	straightMost = .008 // the bow, as a share of the stretch
	levelMost    = 4.0  // degrees
	breakLeast   = 18.0 // degrees, within a hand
	choppedLeast = .30  // of the car's height
	lipLeast     = .02  // metres
	raisedLeast  = .03  // metres
	swollenLeast = .04  // metres to a side
)

// short is what a body lacks of a shape it is said to have, with what it
// measures, or nothing.
func (seen view) short(one KnownFor) string {
	body := seen.draft.body()
	place := func(share float64) float64 {
		return body.At[2] + body.nose() + share*(body.tail()-body.nose())
	}
	from, to := place(one.At[0]), place(one.At[len(one.At)-1])
	switch one.Shows {
	case "straight", "level":
		return seen.shortOfStraight(from, to, one.Shows == "level")
	case "break":
		return seen.shortOfBreak(from, to)
	case "chopped":
		return seen.shortOfChopped()
	case "lip":
		return seen.shortOfLip()
	case "raised":
		return seen.shortOfRaised(from, to)
	}
	return body.shortOfSwollen(seen.draft.wheels())
}

// skinTop is how high the outline is at a place along, from the skin as
// built, or from the rails where there is none.
func (seen view) skinTop(along float64) float64 {
	high := math.Inf(-1)
	for _, skin := range seen.made.Skins {
		if row := rowAt(skin, along); row != nil {
			for _, p := range row {
				high = max(high, p.Y)
			}
		}
	}
	if math.IsInf(high, -1) {
		body := seen.draft.body()
		return body.At[1] + body.top(along-body.At[2])
	}
	return high
}

// rowAt is the row of a skin nearest to a place along, if it reaches there.
func rowAt(skin [][]maths.Vec, along float64) []maths.Vec {
	const past = .005 // metres over its ends
	if len(skin) == 0 || along < skin[0][0].Z-past ||
		along > skin[len(skin)-1][0].Z+past {
		return nil
	}
	return slices.MinFunc(skin, func(a, b []maths.Vec) int {
		return compare(math.Abs(a[0].Z-along), math.Abs(b[0].Z-along))
	})
}

// shortOfStraight measures how far the outline bows from the straight line
// between two places.
func (seen view) shortOfStraight(from, to float64, level bool) string {
	const steps = 40
	first, last := seen.skinTop(from), seen.skinTop(to)
	most, where := 0.0, from
	for i := range steps + 1 {
		share := float64(i) / steps
		along := from + share*(to-from)
		if bow := math.Abs(seen.skinTop(along) - first -
			share*(last-first)); bow > most {
			most, where = bow, along
		}
	}
	slope := math.Atan2(last-first, to-from) * 180 / math.Pi
	switch {
	case most > straightMost*(to-from):
		return fmt.Sprintf("But the outline from along %s to %s is "+
			"one curve: at along %s it stands %.1f cm off the straight.",
			number(from), number(to), number(where), 100*most)
	case level && math.Abs(slope) > levelMost:
		return fmt.Sprintf("But the outline from along %s to %s %s "+
			"by %.0f cm.", number(from), number(to),
			choose(slope > 0, "rises", "falls"), 100*math.Abs(last-first))
	}
	return ""
}

// shortOfBreak measures the most the outline turns within a hand's breadth,
// near a place.
func (seen view) shortOfBreak(from, to float64) string {
	const near, step, out, in = .10, .01, .08, .015 // metres
	most, where := 0.0, from
	way := func(a, b float64) float64 {
		return math.Atan2(seen.skinTop(b)-seen.skinTop(a), b-a) * 180 / math.Pi
	}
	for along := from - near; along <= to+near; along += step {
		turn := math.Abs(way(along+in, along+out) - way(along-out, along-in))
		if turn > most {
			most, where = turn, along
		}
	}
	if most >= breakLeast {
		return ""
	}
	return fmt.Sprintf("But the outline goes round there and does not "+
		"break: the most it turns within a hand is %.0f degrees, at along %s.",
		most, number(where))
}

// shortOfChopped measures how high the tail still is where it ends.
func (seen view) shortOfChopped() string {
	body := seen.draft.body()
	end := body.tail()
	face := body.top(end) - body.skin(end, 0, true)
	if face >= choppedLeast*body.peak() {
		return ""
	}
	return fmt.Sprintf("But the rails close to a ring %.0f cm high at "+
		"the tail, which is %.0f in 100 of the car's height.", 100*face,
		100*face/body.peak())
}

// shortOfLip measures how far the end of the tail turns up.
func (seen view) shortOfLip() string {
	const hand, back, step = .12, .35, .01 // metres before the end
	end := seen.draft.body().At[2] + seen.draft.body().tail()
	high, low := math.Inf(-1), math.Inf(1)
	for off := back; off >= 0; off -= step {
		up := seen.skinTop(end - off)
		if off <= hand {
			high = max(high, up)
		} else {
			low = min(low, up)
		}
	}
	if high-low >= lipLeast {
		return ""
	}
	return fmt.Sprintf("But the end of the tail is %.1f cm %s than "+
		"the lowest place just before it.", 100*math.Abs(high-low),
		choose(high > low, "higher", "lower"))
}

// shortOfRaised measures how far the wings stand over the middle of the
// bonnet, on the mean of a stretch.
func (seen view) shortOfRaised(from, to float64) string {
	const steps, side = 20, .5 // places; a share of the way out to the side
	body := seen.draft.body()
	sum := 0.0
	for i := range steps + 1 {
		along := from + (to-from)*float64(i)/steps - body.At[2]
		_, middle := body.Rails[0].at(along)
		wing := math.Inf(-1)
		for _, rail := range body.Rails {
			if out, up := rail.at(along); out >= side*body.wide(along) {
				wing = max(wing, up)
			}
		}
		sum += wing - middle
	}
	over := sum / (steps + 1)
	if over >= raisedLeast {
		return ""
	}
	return fmt.Sprintf("But the tops of the wings there are %.1f cm "+
		"%s than the middle of the bonnet.", 100*math.Abs(over),
		choose(over > 0, "higher", "lower"))
}

// shortOfSwollen measures how far a body is drawn in between its wheels.
func (part Part) shortOfSwollen(hubs []*Part) string {
	const step = .02
	if len(hubs) < 2 {
		return "There are no wheels to swell over."
	}
	front, rear := hubs[0].At[2]-part.At[2], hubs[len(hubs)-1].At[2]-part.At[2]
	least := math.Inf(1)
	for along := front; along < rear; along += step {
		least = min(least, part.wide(along))
	}
	swell := min(part.wide(front), part.wide(rear)) - least
	if swell >= swollenLeast {
		return ""
	}
	return fmt.Sprintf("But the body is only %.1f cm wider to a side "+
		"at the wheels than between them.", 100*swell)
}

// noticed is the least share of a car's outline that anybody would notice
// from across a street: about a hand's breadth square on a car's front.
const noticed = .004

// knownParts asks of each thing a part is to carry whether the part is there,
// and can be seen from its side, and is large enough there to be noticed.
func knownParts(seen view) []thing {
	if seen.draft.stage() < parts {
		return nil
	}
	var missing, hidden, small []string
	for _, one := range seen.draft.known() {
		if seen.draft.isBody(one.Part) {
			continue
		}
		share, elsewhere := seen.share(one)
		switch {
		case !seen.draft.has(one.Part):
			missing = append(missing, fmt.Sprintf("%s (no part is called %s; "+
				"it is to be seen from the %s)", one.Name, one.Part, one.Seen))
		case share == 0:
			hidden = append(hidden, fmt.Sprintf("%s: nothing of %s is seen "+
				"from the %s%s", one.Name, one.Part, one.Seen, elsewhere))
		case share < noticed:
			small = append(small, fmt.Sprintf("%s: from the %s, %s is %.1f in "+
				"1000 of the car", one.Name, one.Seen, one.Part, 1000*share))
		}
	}
	var found []thing
	add := func(code, write string, said []string) {
		if len(said) > 0 {
			found = append(found, thing{code: code, write: write,
				here: strings.Join(said, "; ") + "."})
		}
	}
	add("known-missing", "Take the first of them. Look up how large it is, "+
		"where it sits from the nose and from the ground, and what shape it "+
		"is from the side people see it. Then make a part of that name, and "+
		"run this again before you make the next.", missing)
	add("known-hidden", "Look at the at of that part, or at the view of its "+
		"trace, and at what is in front of it. A trace is seen from the view "+
		"it is drawn on.", hidden)
	add("known-small", "Look up how large it is on the real car, against the "+
		"height or the width of the whole car, and measure the same in your "+
		fmt.Sprintf("file. Under %.0f in 1000 nobody notices it.",
			1000*noticed), small)
	return found
}

// has is whether a part of a name is in the file, or parts under that name.
func (draft *Draft) has(name string) bool {
	return slices.ContainsFunc(draft.Parts, func(part Part) bool {
		return carries(part.Name, name)
	})
}

// carries is whether a part is the one named, or one of its pieces.
func carries(part, name string) bool {
	return part == name || strings.HasPrefix(part, name+"/") ||
		strings.HasPrefix(part, name+"-")
}

// share is how much of the car's outline a thing is, from the side it is said
// to be seen from, and where else it is seen if not there.
func (seen view) share(one KnownFor) (float64, string) {
	sum := func(side string) float64 {
		all := 0.0
		for name, share := range seen.made.Seen[side] {
			if carries(name, one.Part) {
				all += share
			}
		}
		return all
	}
	var others []string
	for _, side := range []string{"front", "side", "rear", "top"} {
		if side != one.Seen && sum(side) >= noticed {
			others = append(others, side)
		}
	}
	if len(others) == 0 {
		return sum(one.Seen), ""
	}
	return sum(one.Seen), ", though it is from the " +
		strings.Join(others, " and the ")
}

// outlineChecks holds the body's top to the outline its author traced.
func outlineChecks(seen view) []thing {
	const near, most = .03, 3 // a share of the height; places told of
	body := seen.draft.body()
	if body == nil || seen.kind == nil || len(seen.draft.Outline) == 0 {
		return nil
	}
	type miss struct{ share, along, is, wants float64 }
	var misses []miss
	facts := *seen.draft.Facts
	for _, p := range seen.draft.Outline {
		along := body.At[2] + body.nose() + p[0]*(body.tail()-body.nose())
		one := miss{p[0], along, seen.skinTop(along), p[1] * facts.Height}
		if math.Abs(one.is-one.wants) > near*facts.Height {
			misses = append(misses, one)
		}
	}
	if len(misses) == 0 {
		return nil
	}
	slices.SortStableFunc(misses, func(a, b miss) int {
		return compare(math.Abs(b.is-b.wants), math.Abs(a.is-a.wants))
	})
	count := len(misses)
	var said []string
	for _, one := range misses[:min(most, count)] {
		said = append(said, fmt.Sprintf("at %s of the length, along %s, it is "+
			"%.0f cm too %s", number(one.share), number(one.along),
			100*math.Abs(one.is-one.wants),
			choose(one.is > one.wants, "high", "low")))
	}
	return []thing{{code: "outline-off", here: fmt.Sprintf("Your body parts "+
		"from your outline at %d of its %d places. The worst: %s.", count,
		len(seen.draft.Outline), strings.Join(said, "; ")),
		write: "At each of those places move the point of the rail top, and " +
			"those of the rails beside it, by that much. If the outline you " +
			"traced is wrong there, mend the outline."}}
}
