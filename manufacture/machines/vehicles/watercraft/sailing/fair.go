package sailing

import (
	"fmt"
	"maps"
	"math"
	"slices"
)

// Fair is what is wrong with a hull's lines, or nothing: each a line, where on it
// is a hollow or a bump, and how deep. A hull's deck, sheer, profile, waterlines
// and ovals bend one way only; the turn into the keel is meant, and not asked
// about.
func (hull *Hull) Fair() []string {
	var wrong []string
	ask := func(name string, line []Point) {
		if at, deep := hollow(line); deep > fairDeep {
			wrong = append(wrong, fmt.Sprintf("%s: a hollow of %.0f mm at %.2f",
				name, deep*millimetres, at.Out))
		}
	}
	many := fairLook + 1
	deck, bottom := make([]Point, many), make([]Point, many)
	for i := range many {
		along := mixed(hull.bow, hull.stern, float64(i)/fairLook)
		deck[i] = Point{along, hull.Deck(along)}
		bottom[i] = Point{along, -hull.Bottom(along)}
	}
	ask("deck", deck)
	ask("profile", bottom)
	for _, share := range []float64{0, .3, .6, .9} {
		up := share * hull.Of(Freeboard)
		ask(fmt.Sprintf("waterline %.2f up", up), hull.waterline(up))
	}
	wrong = append(wrong, hull.creases()...)
	for i := 1; i < fairSections; i++ {
		along := mixed(hull.bow, hull.stern, float64(i)/fairSections)
		half := hull.canoeCut(along, hull.Bottom(along), fine.oval)
		// from the middle out, out is the way it goes and up what it does
		ask(fmt.Sprintf("section at %.2f", along), under(half))
	}
	return wrong
}

// creases are the places where a line fore and aft under her turns too hard, which
// is no hollow and is a crease all the same: in her profile, in her buttocks,
// which are the lines a saw would cut along her, and in the join where she turns
// into her keel.
func (hull *Hull) creases() []string {
	long := hull.aft - hull.fore
	from, to := hull.fore+fairFore*long, hull.aft-fairAft*long
	lines := map[string]func(along float64) float64{
		"profile": hull.Bottom,
		"join": func(along float64) float64 {
			return low(hull.Section(along), hull.joinOut())
		}}
	for _, share := range []float64{.25, .5} {
		out := share * hull.Of(Beam) / 2
		lines[fmt.Sprintf("buttock %.2f out", out)] = func(
			along float64) float64 {
			return low(hull.canoe(along, hull.Bottom(along)), out)
		}
	}
	var wrong []string
	for _, name := range slices.Sorted(maps.Keys(lines)) {
		at, tight := math.NaN(), math.Inf(1)
		step := (to - from) / fairTurns
		for i := 1; i < fairTurns; i++ {
			along := from + float64(i)*step
			place := func(x float64) Point { return Point{x, lines[name](x)} }
			bend := math.Abs(turning(place(along-step), place(along),
				place(along+step)))
			if 1/bend < tight {
				at, tight = along, 1/bend
			}
		}
		if tight < fairRadius*long {
			wrong = append(wrong, fmt.Sprintf("%s: a crease at %.2f, turning "+
				"as if round %.1f m", name, at, tight))
		}
	}
	return wrong
}

// joinOut is how far out the join into the keel is looked at: just outside where
// the keel's own side ends.
func (hull *Hull) joinOut() float64 {
	return hull.keel.thick + hull.keel.FilletMost*hull.Of(Beam)/2
}

// low is how low a section is, so far out from the middle, on its under side.
func low(half []Point, out float64) float64 {
	for i := len(half) - 1; i > 0; i-- {
		in, over := half[i], half[i-1]
		if in.Out <= out && over.Out > out {
			return mixed(in.Up, over.Up, (out-in.Out)/(over.Out-in.Out))
		}
	}
	return half[0].Up
}

// How closely a line is looked at for a hollow or a crease.
const (
	fairTurns = 60 // places along a line that its turn is asked at
	// fairFore and fairAft are left out at the ends, of the waterline: under an
	// upright bow the forefoot is meant to turn.
	fairFore, fairAft = .34, .12
	fairRadius        = .30 // of the waterline: a tighter turn is a crease
	fairLook          = 240
	fairSections      = 24
	fairDeep          = .010 // metres: under this no eye finds it on a boat this long
	millimetres       = 1000
)

// under is the under side of an oval, as a line that ought to be a hill: how far
// it is below the deck, from the widest place in to the middle.
func under(half []Point) []Point {
	widest := 0
	for i, p := range half {
		if p.Out > half[widest].Out {
			widest = i
		}
	}
	var line []Point
	for i := len(half) - 1; i >= widest; i-- {
		line = append(line, Point{half[i].Out, -half[i].Up})
	}
	return line
}

// waterline is the hull's outline at a height, over the places it has one.
func (hull *Hull) waterline(up float64) []Point {
	var line []Point
	for i := range fairLook + 1 {
		along := mixed(hull.bow, hull.stern, float64(i)/fairLook)
		if hull.Bottom(along) < up {
			line = append(line, Point{along, hull.Breadth(along, up)})
		}
	}
	return line
}

// hollow is the deepest place a line dips under a string drawn tight over it, and
// how deep. A fair hill has none.
func hollow(line []Point) (at Point, deep float64) {
	var tight []Point
	for _, p := range line {
		for len(tight) > 1 {
			a, b := tight[len(tight)-2], tight[len(tight)-1]
			if (b.Out-a.Out)*(p.Up-a.Up)-(b.Up-a.Up)*(p.Out-a.Out) < 0 {
				break
			}
			tight = tight[:len(tight)-1]
		}
		tight = append(tight, p)
	}
	side := 1
	for _, p := range line {
		for side < len(tight)-1 && tight[side].Out < p.Out {
			side++
		}
		if len(tight) < 2 {
			break
		}
		a, b := tight[side-1], tight[side]
		share := (p.Out - a.Out) / (b.Out - a.Out)
		gap := mixed(a.Up, b.Up, share) - p.Up
		lean := math.Hypot(1, (b.Up-a.Up)/(b.Out-a.Out))
		if gap/lean > deep {
			at, deep = p, gap/lean
		}
	}
	return at, deep
}
