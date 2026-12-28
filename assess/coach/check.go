package coach

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/slayer-engine/scrith/maths"
)

// thing is something wrong with this file: which tale it is, the number and
// the place, and how the file is mended.
type thing struct {
	code string
	here string       // what is seen here, the number and the place
	mend func(*Draft) // writes the mended numbers into a copy
	// write is what to write where no mend can work it out.
	write string
}

// view is a file under the checks: its draft, and what was measured of the
// model it builds.
type view struct {
	draft Draft
	made  Measured
	kind  *Kind // nil until the facts are all there
}

// checks are the coach's own, which read the file's numbers. The order they
// run in does not matter: the tales say what comes first.
var checks = []func(view) []thing{factChecks, wallChecks, archChecks,
	wheelChecks, sizeChecks, shapeChecks, bellyChecks, glassChecks,
	astrayChecks, outsideChecks, lampChecks, paintChecks, knownShapes,
	knownParts, outlineChecks}

// factChecks asks for facts where there are none, and doubts odd ones.
func factChecks(seen view) []thing {
	if seen.draft.Facts != nil {
		if odd := seen.draft.Facts.odd(); len(odd) > 0 {
			return []thing{{code: "facts-odd", here: "Under facts, " +
				strings.Join(odd, ". ") + ".",
				write: "Mend each of them under facts, as said above."}}
		}
	}
	missing := seen.draft.missing()
	if len(missing) == 0 {
		return nil
	}
	return []thing{{code: "facts-none", here: "This file does not say the " +
		"real car's " + strings.Join(missing, ", ") + ".",
		write: "Put this under the name, and fill in every empty key from " +
			"what is published:\n" + seen.draft.factsText() + "# " + tyreHelp}}
}

// wallChecks finds dark boxes that stand out through the skin.
func wallChecks(seen view) []thing {
	const least, broad = .01, .25 // metres
	body := seen.draft.body()
	if body == nil {
		return nil
	}
	var found []thing
	for _, part := range seen.draft.Parts {
		if part.Shape != "box" || part.Finish != "dark" ||
			min(part.Size[1], part.Size[2]) < broad {
			continue
		}
		proud, along := body.proud(part.box())
		if proud <= least {
			continue
		}
		name := part.Name
		found = append(found, thing{code: "wall-proud", here: fmt.Sprintf(
			"The dark box %s is %s m long and %s m high, and it stands %.0f "+
				"cm out of the top of %s at along %s.", name,
			number(part.Size[2]), number(part.Size[1]), 100*proud, body.Name,
			number(along)),
			mend: func(draft *Draft) { draft.wallsFor(name) }})
	}
	return found
}

// wallsFor takes a box out and stands a wall behind each arch instead.
func (draft *Draft) wallsFor(name string) {
	draft.Parts = slices.DeleteFunc(draft.Parts, func(part Part) bool {
		return part.Name == name
	})
	for _, hub := range hubNames(draft) {
		if draft.body().archOver(*draft.part(hub)) != nil {
			draft.dressArch(hub)
		}
	}
}

// hubNames are the names of the wheels, since a mend moves the parts about.
func hubNames(draft *Draft) []string {
	var names []string
	for _, hub := range draft.wheels() {
		names = append(names, hub.Name)
	}
	return names
}

// proud is how far a box comes out through the top of a body, and where.
func (part Part) proud(box maths.Box) (most, along float64) {
	const steps = 40
	out := max(math.Abs(box.Min.X), math.Abs(box.Max.X))
	for i := range steps + 1 {
		z := box.Min.Z + (box.Max.Z-box.Min.Z)*float64(i)/steps
		if z < part.nose() || z > part.tail() {
			continue
		}
		if over := box.Max.Y - part.skin(z, out, false); over > most {
			most, along = over, z
		}
	}
	return most, along
}

// archChecks holds each arch to the tyre in it.
func archChecks(seen view) []thing {
	body := seen.draft.body()
	if body == nil {
		return nil
	}
	var said, wrong, none []string
	for _, one := range seen.draft.wheels() {
		standing := *one // a wheel off the ground is a thing of its own
		standing.At[1] = standing.Size[0]
		hub := &standing
		arch := body.archOver(*hub)
		if arch == nil {
			if body.covers(*hub) {
				none = append(none, hub.Name)
			}
			continue
		}
		if body.fits(*arch, *hub) {
			continue
		}
		over, astray := body.overTyre(*arch, *hub)
		wrong = append(wrong, hub.Name)
		said = append(said, fmt.Sprintf("the arch at along %s is %s m "+
			"across and the tyre in it %s m, so the hole is %.1f times the "+
			"size of the tyre, and its middle is %.0f cm from the hub",
			number(arch.Oval[0]), number(2*arch.Oval[2]),
			number(2*hub.Size[0]), over, 100*astray))
	}
	var found []thing
	if len(wrong) > 0 {
		found = append(found, thing{code: "arch-size", here: "From the side, " +
			strings.Join(said, "; ") + ".", mend: dressing(wrong)})
	}
	if len(none) > 0 {
		found = append(found, thing{code: "arch-none", here: "No arch is cut " +
			"for " + strings.Join(none, " or ") + ".", mend: dressing(none)})
	}
	return found
}

// dressing is the mend that cuts and backs the arches of some wheels.
func dressing(names []string) func(*Draft) {
	return func(draft *Draft) {
		for _, name := range names {
			draft.dressArch(name)
		}
	}
}

// covers is whether a body's side runs over a wheel, so that it needs an
// arch. An open car's wheels stand clear of it.
func (part Part) covers(hub Part) bool {
	return hub.At[2] > part.nose() && hub.At[2] < part.tail() &&
		part.wide(hub.At[2]-part.At[2]) > hub.At[0]-hub.Size[1]/2
}

// wheelChecks asks whether there are wheels, on the ground and under the body.
func wheelChecks(seen view) []thing {
	body, hubs := seen.draft.body(), seen.draft.wheels()
	switch {
	case body == nil:
		return nil
	case len(hubs) == 0:
		return seen.wheelless()
	}
	var found []thing
	for _, hub := range hubs {
		found = append(found, hub.offGround()...)
		if body.archOver(*hub) != nil {
			found = append(found, hub.offSide(*body)...)
		}
	}
	return found
}

// offGround is a wheel whose tyre is over or under the road.
func (part Part) offGround() []thing {
	const least = .01 // metres
	name, gap := part.Name, part.At[1]-part.Size[0]
	if math.Abs(gap) <= least {
		return nil
	}
	return []thing{{code: "wheel-ground", here: fmt.Sprintf("%s has its hub "+
		"%s m up, and half its tyre is %s m, so its tread is %.0f cm %s the "+
		"ground.", name, number(part.At[1]), number(part.Size[0]),
		100*math.Abs(gap), choose(gap > 0, "over", "under")),
		mend: func(draft *Draft) {
			hub := draft.part(name)
			hub.At[1] = hub.Size[0]
			if draft.body().archOver(*hub) != nil {
				draft.dressArch(name)
			}
		}}}
}

// offSide is a wheel in an arch whose outer face is not near the body's side.
func (part Part) offSide(body Part) []thing {
	const stick, deep = .01, .10 // metres
	name, face := part.Name, part.At[0]+part.Size[1]/2
	side := body.wide(part.At[2] - body.At[2])
	inside := side - face
	if inside >= -stick && inside <= deep {
		return nil
	}
	return []thing{{code: "wheel-place", here: fmt.Sprintf("The outer face "+
		"of %s is %s m from the middle of the car and the body's side is %s "+
		"m: it is %.0f cm %s.", name, number(face), number(side),
		100*math.Abs(inside), choose(inside > 0, "inside the body",
			"outside it")),
		mend: func(draft *Draft) { draft.tucked(name) }}}
}

// choose is one of two words.
func choose(first bool, yes, no string) string {
	if first {
		return yes
	}
	return no
}

// wheelless is a body with no wheels, which its facts can give it. A wheel
// may be built of many parts, a tyre and a rim and wires, and is a wheel.
func (seen view) wheelless() []thing {
	if slices.ContainsFunc(seen.draft.Parts, func(part Part) bool {
		return strings.HasPrefix(part.Name, "wheel")
	}) {
		return nil
	}
	made := thing{code: "wheels-none", here: "There is no wheel in the file."}
	if seen.kind == nil {
		made.write = "Fill in the facts. The next run then gives the wheels " +
			"their size and place."
		return []thing{made}
	}
	made.mend = func(draft *Draft) {
		draft.addWheels(*seen.kind, *seen.draft.Facts)
		if seen.kind.Closed {
			dressing(hubNames(draft))(draft)
		}
	}
	return []thing{made}
}

// tucked sets a wheel's outer face just inside the body's side.
func (draft *Draft) tucked(name string) {
	hub, body := draft.part(name), draft.body()
	hub.At[0] = fine(body.wide(hub.At[2]-body.At[2]) - tyreInside -
		hub.Size[1]/2)
	draft.dressArch(name)
}

// sizeChecks holds the body's length, width and height, and the wheelbase, to
// the facts.
func sizeChecks(seen view) []thing {
	const near = .02 // a share of the fact
	if seen.kind == nil || seen.draft.body() == nil {
		return nil
	}
	facts, now := *seen.draft.Facts, seen.draft.sizes()
	var said []string
	for _, one := range []struct {
		name      string
		is, wants float64
	}{{"length", now.length, facts.Length}, {"width", now.width, facts.Width},
		{"height", now.height, facts.Height * seen.kind.BareHeight},
		{"wheelbase", now.wheelbase, facts.Wheelbase}} {
		if one.is > 0 && math.Abs(one.is-one.wants) > near*one.wants {
			said = append(said, fmt.Sprintf("its %s is %s m and should be %s, "+
				"%.0f cm too %s", one.name, number(one.is), number(one.wants),
				100*math.Abs(one.is-one.wants),
				choose(one.is > one.wants, "much", "little")))
		}
	}
	if len(said) == 0 {
		return nil
	}
	return []thing{{code: "size-off", here: "Held to the facts, " +
		strings.Join(said, "; ") + ".", mend: func(draft *Draft) {
		draft.fitted(facts, *seen.kind)
	}}}
}

// sizes are a draft's own: its bodies, and hub to hub where it has wheels.
func (draft *Draft) sizes() sizes {
	long, wide, high := draft.size()
	made := sizes{length: long, width: wide, height: high}
	if hubs := draft.wheels(); len(hubs) > 1 {
		made.wheelbase = hubs[len(hubs)-1].At[2] - hubs[0].At[2]
	}
	return made
}

// fitted takes the bodies and what is drawn on them to the facts' size, sets
// the wheels on their hubs and cuts the arches again.
func (draft *Draft) fitted(facts Facts, kind Kind) {
	old := draft.sizes()
	now := sizes{facts.Length, facts.Width, facts.Height * kind.BareHeight,
		facts.Wheelbase}
	if old.wheelbase <= 0 {
		old.wheelbase = old.length * now.wheelbase / now.length
	}
	by := between(old, now)
	for i := range draft.Parts {
		draft.Parts[i].stretch(by)
	}
	for _, name := range hubNames(draft) {
		hub := draft.part(name)
		hub.At[2] = fine(math.Copysign(facts.Wheelbase/2, hub.At[2]))
		hub.At[0] = fine(hub.At[0] * by.across)
		if draft.body().archOver(*hub) != nil {
			draft.tucked(name)
		}
	}
}

// shapeChecks holds the outline's proportions to the kind's.
func shapeChecks(seen view) []thing {
	body := seen.draft.body()
	if seen.kind == nil || body == nil {
		return nil
	}
	hub := seen.draft.Facts.Wheelbase / 2
	measures := map[string]struct {
		code, said string
		is         float64
	}{
		"bonnet-height": {"bonnet-height", "Over the front wheels the bonnet " +
			"is %.2f of the car's height. On %s it is %.2f to %.2f.",
			body.top(-hub) / body.peak()},
		"roof-long": {"roof-short", "From the side, the part of the roof " +
			"that is nearly level is %.2f of the wheelbase long. On %s it is " +
			"%.2f to %.2f.", body.level() / (2 * hub)},
	}
	var found []thing
	for _, ratio := range seen.kind.Ratios {
		one := measures[ratio.Name]
		if one.is < ratio.Least || one.is > ratio.Most {
			found = append(found, thing{code: one.code, here: fmt.Sprintf(
				one.said, one.is, seen.kind.Title, ratio.Least, ratio.Most),
				mend: seen.replaced})
		}
	}
	return found
}

// replaced puts the rails of the kind's own body, fitted to the facts, in
// place of the ones there are. What is cut in the body stays.
func (seen view) replaced(draft *Draft) {
	start := seen.kind.Start(*seen.draft.Facts)
	draft.body().Rails = start.body().Rails
	for _, name := range hubNames(draft) {
		if draft.body().archOver(*draft.part(name)) != nil {
			draft.tucked(name)
		}
	}
}

// top is how high a body's outline is at a place along.
func (part Part) top(along float64) float64 {
	high := 0.0
	for _, rail := range part.Rails {
		_, up := rail.at(along)
		high = max(high, up)
	}
	return high
}

// peak is how high a body goes.
func (part Part) peak() float64 {
	high := 0.0
	for _, rail := range part.Rails {
		for _, p := range rail.Points {
			high = max(high, p[2])
		}
	}
	return high
}

// level is how long the stretch of a body is that is nearly as high as its
// highest place: its roof.
func (part Part) level() float64 {
	const near, step = .95, .01 // a share of the height; metres
	long, limit := 0.0, near*part.peak()
	for z := part.nose(); z < part.tail(); z += step {
		if part.top(z) >= limit {
			long += step
		}
	}
	return long
}

// bellyChecks finds an underside that rises toward the middle.
func bellyChecks(seen view) []thing {
	const least = .03 // metres
	body := seen.draft.body()
	if body == nil {
		return nil
	}
	most, along := 0.0, 0.0
	var high, beside string
	for i := body.waist() + 1; i < len(body.Rails); i++ {
		for _, p := range body.Rails[i].Points {
			_, up := body.Rails[i-1].at(p[0])
			if p[2]-up > most {
				most, along = p[2]-up, p[0]
				high, beside = body.Rails[i].Name, body.Rails[i-1].Name
			}
		}
	}
	if most <= least {
		return nil
	}
	return []thing{{code: "belly-arched", here: fmt.Sprintf("At along %s the "+
		"rail %s is %.0f cm higher than the rail %s outside it.",
		number(along), high, 100*most, beside),
		mend: func(draft *Draft) { levelled(draft.body()) }}}
}
