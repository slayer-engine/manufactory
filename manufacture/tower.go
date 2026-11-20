package manufacture

import (
	"github.com/janearc/slayer/manufacture/cities"
)

// TowerSpec is what a set says of a tower recipe: how irregular its
// towers are, or that each draws its own, and the features it pins. See
// cities.Tower for what irregularity means. A zero field is not pinned.
type TowerSpec struct {
	// Irregularity is from nought to one; Drawn takes it from the
	// skyline's distribution instead.
	Irregularity float64
	Drawn        bool
	// Plan is the pinned plan, one of TowerPlans.
	Plan string
	// Shafts is the pinned number of shafts.
	Shafts int
	// Taper, Twist, Setbacks, Spire and LitCrown pin a feature on or off
	// for every part of the tower that could have it.
	Taper, Twist, Setbacks, Spire, LitCrown *bool
	// Stack and Nest pin a stack of flared modules and a slim core carried
	// on over the body, on or off.
	Stack, Nest *bool
	// Span is the pinned join between shafts, one of TowerSpans.
	Span string
	// Room is the width of the block the tower stands in, in metres, or
	// nought for no limit.
	Room float64
}

// TowerPlans are the plans a set may pin a tower to.
func TowerPlans() []string {
	var names []string
	for _, plan := range cities.PlanNames() {
		names = append(names, string(plan))
	}
	return names
}

// TowerSpans are the joins a set may pin between shafts.
func TowerSpans() []string {
	return []string{string(cities.SpanNone), string(cities.SpanSkybridge),
		string(cities.SpanDeck)}
}

// towerRow is the kind tower: a tower drawn by package cities from the
// seed, at the irregularity and with the pins a recipe gives it, and made
// a good here, which is where a material becomes a slot. Without a recipe
// it is a plain block.
type towerRow struct{ spec TowerSpec }

// Tower is the kind tower with a recipe's irregularity and pins. It
// draws a tower once to check the pins, and refuses those it cannot keep.
func Tower(spec TowerSpec) (Kind, error) {
	row := towerRow{spec: spec}
	if _, err := row.drawn(sow(0)); err != nil {
		return Kind{}, err
	}
	return Kind{name: "tower", how: row}, nil
}

// drawn is the tower of a seed, before it is made a good.
func (row towerRow) drawn(from seed) (*cities.Tower, error) {
	spec := row.spec
	return cities.NewTower(cities.Seed(from.number),
		cities.Irregularity{Value: spec.Irregularity, Drawn: spec.Drawn},
		cities.Pins{Plan: cities.Plan(spec.Plan), Shafts: spec.Shafts,
			Taper: spec.Taper, Twist: spec.Twist, Setbacks: spec.Setbacks,
			Spire: spec.Spire, LitCrown: spec.LitCrown, Stack: spec.Stack,
			Nest: spec.Nest, Room: spec.Room,
			Span: cities.SpanKind(spec.Span)})
}

// made is the tower at the quick detail level.
func (row towerRow) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

// madeAt is the tower at the named detail level, at time nought, which
// is where a lit crown's band starts. It returns errGood when the seed is
// not made.
func (row towerRow) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	tower, err := row.drawn(from)
	if err != nil {
		return good{}, err
	}
	design, err := tower.Design(cities.Detail(detail), 0)
	if err != nil {
		return good{}, err
	}
	drawn, err := design.Rendered(cities.Detail(detail))
	if err != nil {
		return good{}, err
	}
	return goodOfRendered(drawn)
}
