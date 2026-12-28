package assess

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// What makes some parts a flight of steps, in metres.
const (
	flightLeast  = 3    // treads
	flightThick  = .09  // no tread is thicker
	flightWide   = 1.6  // nor wider
	flightNarrow = .15  // nor is its longer side shorter
	flightLow    = .05  // a rise is between these
	flightHigh   = .45  //
	flightEven   = .012 // and every rise is the same to this
	flightOn     = .03  // each tread is this much further on, or it is a shelf
	flightReach  = .8   // and no further than this
)

// flight is some treads, the lowest first.
type flight []sassess.PartRef

// Flights are the stairs and ladders among some parts that an animal cannot
// take: with steps too high for it, or open behind the treads. A flight is
// known by its treads: flat things of one name that climb evenly.
func Flights(parts []sassess.PartRef, animal Animal) []sassess.Finding {
	groups := map[string]flight{}
	var names []string
	for _, part := range parts {
		if !treadLike(part.Bounds) {
			continue
		}
		name := family(part.Path)
		if groups[name] == nil {
			names = append(names, name)
		}
		groups[name] = append(groups[name], part)
	}
	var flights []flight
	for _, name := range names {
		if one := groups[name].climbing(); len(one) >= flightLeast {
			flights = append(flights, one)
		}
	}
	var found []sassess.Finding
	for _, one := range alone(flights) {
		found = append(found, one.told(parts, animal)...)
	}
	return found
}

// treadLike is whether a box might be a tread.
func treadLike(box maths.Box) bool {
	size := box.Max.Sub(box.Min)
	long := max(size.X, size.Z)
	return size.Y <= flightThick && long >= flightNarrow && long <= flightWide
}

// family is a part's name without what counts it.
func family(path string) string {
	name, _, _ := strings.Cut(path, "#")
	return strings.Map(func(letter rune) rune {
		if unicode.IsDigit(letter) {
			return -1
		}
		return letter
	}, name)
}

// top is how high a part is.
func top(part sassess.PartRef) float64 { return part.Bounds.Max.Y }

// climbing is the longest run of a group that climbs evenly, each tread a
// little further on than the last.
func (group flight) climbing() flight {
	slices.SortStableFunc(group, func(a, b sassess.PartRef) int {
		return cmp.Compare(top(a), top(b))
	})
	var best, run flight
	for _, next := range group {
		if len(run) > 0 && top(next)-top(run[len(run)-1]) < flightLow {
			continue // the other end of the same step
		}
		if len(run) > 0 && !run.goesOnTo(next) {
			run = run[max(0, len(run)-1):]
			if !run.goesOnTo(next) {
				run = nil
			}
		}
		run = append(slices.Clone(run), next)
		if len(run) > len(best) {
			best = run
		}
	}
	return best
}

// goesOnTo is whether a part is the next tread.
func (one flight) goesOnTo(next sassess.PartRef) bool {
	last := one[len(one)-1]
	rise := top(next) - top(last)
	on := middle(next.Bounds).Sub(middle(last.Bounds))
	along := math.Hypot(on.X, on.Z)
	return rise >= flightLow && rise <= flightHigh && along >= flightOn &&
		along <= flightReach && (len(one) < 2 ||
		math.Abs(rise-one.rise()) <= flightEven)
}

// rise is how high a step is, on the whole.
func (one flight) rise() float64 {
	return (top(one[len(one)-1]) - top(one[0])) / float64(len(one)-1)
}

// alone leaves out a flight that is another's nosings, or its brackets: one
// that starts beside a flight of bigger treads and climbs as it does.
func alone(flights []flight) []flight {
	slices.SortStableFunc(flights, func(a, b flight) int {
		return cmp.Compare(b.broad(), a.broad())
	})
	var kept []flight
	for _, one := range flights {
		if !slices.ContainsFunc(kept, func(other flight) bool {
			return math.Abs(other.rise()-one.rise()) <= flightEven &&
				apart(one[0].Bounds, other[0].Bounds) < flightReach
		}) {
			kept = append(kept, one)
		}
	}
	return kept
}

// broad is how much there is to stand on, on the lowest tread.
func (one flight) broad() float64 {
	size := one[0].Bounds.Max.Sub(one[0].Bounds.Min)
	return size.X * size.Z
}

// told is what is wrong with a flight.
func (one flight) told(parts []sassess.PartRef,
	animal Animal) []sassess.Finding {
	name, _, _ := strings.Cut(one[0].Path, "#")
	rise, step := one.rise(), waysStep*animal.Breast
	region := sassess.PointRegion(middle(one[0].Bounds), flightReach)
	var found []sassess.Finding
	if rise > step {
		found = append(found, sassess.Finding{Code: CodeStepTooHigh,
			Severity: sassess.SeverityWarning, PartPath: name, Region: region,
			Measurement: sassess.Measurement{Quantity: "rise", Unit: "m",
				Measured: rise, Limit: step},
			Message: fmt.Sprintf("%s climbs %d steps of %.3f m, and the breast "+
				"of %s is %.3f m off the floor", name, len(one)-1, rise,
				animal.Name, animal.Breast),
			Hint: "Give it a way of its own, as a lift, and a low gate at " +
				"the head and the foot of these."})
	}
	open := one.behind()
	if limit := waysTight * animal.Skull; open > limit && !risen(parts, name) {
		found = append(found, sassess.Finding{Code: CodeOpenBehind,
			Severity: sassess.SeverityWarning, PartPath: name, Region: region,
			Measurement: sassess.Measurement{Quantity: "gap", Unit: "m",
				Measured: open, Limit: limit},
			Message: fmt.Sprintf("%s is open behind its treads by %.3f m, and "+
				"the head of %s is %.3f m across", name, open, animal.Name,
				animal.Skull),
			Hint: "Close it with a riser, or gate the foot and the head of it."})
	}
	return found
}

// behind is how much is open between one tread and the next.
func (one flight) behind() float64 {
	size := one[0].Bounds.Max.Sub(one[0].Bounds.Min)
	return one.rise() - size.Y
}

// risen is whether a flight has risers: parts called so, beside its treads.
func risen(parts []sassess.PartRef, name string) bool {
	stem, _, _ := strings.Cut(name, "/")
	return slices.ContainsFunc(parts, func(part sassess.PartRef) bool {
		return strings.HasPrefix(part.Path, stem+"/") &&
			strings.Contains(part.Path, "riser")
	})
}
