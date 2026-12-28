package walking

import (
	"cmp"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// How a skid goes. Each is chosen.
const (
	holdsFeet = .5 // of a skid, over which no foot is picked up
	scrapesAt = .1 // metres a second a foot slides at, to be heard
)

// slide works out how far the animal goes on feet that do not step, and how far
// its hips swing out on them, at every row.
func (made *Walk) slide() {
	slid, swung, turned := 0., 0., 0.
	for i := range made.course.rows {
		one := &made.course.rows[i]
		held := made.posture(way.Second(i))
		slid += held.Slid * one.speed * way.TableStep
		// its hips swing out and stay: they come back under it by stepping
		if now := held.Turned; math.Abs(now) > math.Abs(turned) {
			swung += made.hips * (math.Sin(now*maths.Degree) -
				math.Sin(turned*maths.Degree))
			turned = now
		} else if held.Slid == 0 {
			turned = 0
		}
		one.slid, one.swung = slid, swung
	}
}

// laid is where a foot that is down is at a moment: where it landed, or where a
// skid has taken it since.
func (made *Walk) laid(foot Foot, now footfall, at float64) maths.Vec {
	state := made.course.at(math.Min(at, now.to))
	slid, swung := state.slid-now.slid, state.swung-now.swung
	if foot.end() == 0 {
		swung = 0
	}
	if slid <= 0 && swung == 0 {
		return now.place
	}
	here := made.course.spot(now.along + slid)
	here.place.Y += made.floor(now.along + slid)
	return here.place.Add(rightOf(here.heading).Scale(now.side + swung))
}

// Scrape is a foot that is down and slides, for whoever must hear it.
type Scrape struct {
	Foot Foot
	// At is the second it begins to slide, and Until the one it stops or leaves
	// the ground.
	At, Until float64
	Place     maths.Vec // where it begins
	// Hard is how fast it slides, of the quickest gait's speed, to one.
	Hard float64
}

// Scrapes is every time a foot slides from nought seconds on, in order.
func (made *Walk) Scrapes() []Scrape {
	var found []Scrape
	most := made.quickest()
	for foot := range feet {
		for _, one := range made.prints[foot] {
			var now *Scrape
			was := one.place
			until := math.Min(one.to, made.Ends())
			for at := math.Max(one.from, 0); at < until; at += way.TableStep {
				place := made.laid(foot, one, at)
				speed := place.Sub(was).Len() / way.TableStep
				was = place
				if speed < scrapesAt {
					now = nil
					continue
				}
				if now == nil {
					found = append(found, Scrape{Foot: foot, At: at,
						Place: made.lifted(place, at)})
					now = &found[len(found)-1]
				}
				now.Until = at + way.TableStep
				now.Hard = math.Max(now.Hard, math.Min(1, speed/most))
			}
		}
	}
	slices.SortStableFunc(found, func(a, b Scrape) int {
		return cmp.Compare(a.At, b.At)
	})
	return found
}

// quickest is the speed of its quickest gait.
func (made *Walk) quickest() float64 {
	return made.moves.Gaits[len(made.moves.Gaits)-1].Speed
}
