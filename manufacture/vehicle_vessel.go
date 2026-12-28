package manufacture

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/larder"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
	"gopkg.in/yaml.v3"
)

// A vehicleVessel is a bottle or a jar, with what is in it. It stands on y
// nought. The glass is glass and the liquid is liquid: how deep its colour
// looks is how far one looks through it.
type vehicleVessel struct {
	Form  string `yaml:"form"`
	Holds string `yaml:"holds"`
	// Full is how far up its height it is filled. Nought is as full as such a
	// vessel is sold.
	Full float64 `yaml:"full"`
	// Lying says it lies on its side, as wine is kept: turn it down with
	// turn-deg [90, any, 0]. What it holds then wets the cork, with a flat
	// bubble on top.
	Lying bool `yaml:"lying"`
	// Sides is how many flats go round it. Nought is 96, for one seen close;
	// 48 will do for a bottle in a rack of hundreds.
	Sides int `yaml:"sides"`
	// Open leaves the closure off.
	Open  bool         `yaml:"open"`
	Label *vesselLabel `yaml:"label"`
	// Cap is a cloth tied over a jar's lid.
	Cap *larder.Cap `yaml:"cap"`
}

// vesselLabel is a paper label stuck round the front, which is plus z.
type vesselLabel struct {
	larder.Label `yaml:",inline"`
	From         float64 `yaml:"from"` // metres up the side
	To           float64 `yaml:"to"`
	WideDeg      float64 `yaml:"wide-deg"`
	// TurnDeg turns it round the vessel, from the front toward plus x: for a
	// bottle that lies down, 180 is on top.
	TurnDeg float64 `yaml:"turn-deg"`
	Oval    bool    `yaml:"oval"`
}

// vesselForm is a row of vessels.yaml: a vessel's outside and its glass.
type vesselForm struct {
	Wall, Foot, Full float64
	Glass, Closure   string
	Outside          [][2]float64
	sides            int
}

// vesselMedium is a glass: how it bends light, and what it takes of it.
type vesselMedium struct {
	Index float64
	Takes [3]float64
}

// vesselBook is vessels.yaml.
type vesselBook struct {
	Forms    map[string]vesselForm
	Glasses  map[string]vesselMedium
	Contents map[string]larder.Contents
}

//go:embed vessels.yaml
var vesselRows []byte

// vessels is the book, read once.
var vessels = sync.OnceValues(func() (vesselBook, error) {
	var book vesselBook
	reader := yaml.NewDecoder(bytes.NewReader(vesselRows))
	reader.KnownFields(true)
	err := reader.Decode(&book)
	return book, err
})

// How a vessel is made. Lengths are in metres, and picked.
const (
	vesselSides  = 96
	vesselCork   = .038  // how far down the neck a cork goes
	vesselBubble = .80   // of its radius, how high wine stands when it lies
	vesselOver   = .0004 // the liquid runs this far into the glass
	vesselGlass  = 2     // the glass outranks what it holds
	vesselSmooth = 3     // roundings of a form's corners
	vesselCrease = .75   // a turn of 41 degrees or more is an edge: its cosine
	vesselProud  = .024  // what a bail, a lid or a cloth stands out by
	vesselTurn   = .006  // how round the hollow is where it meets the foot
)

// errVessel is a vessel that cannot be made. The error says what can.
var errVessel = errors.New("cannot make this vessel")

// contained is what the book says of something held, or the names it has.
func contained(holds string) (larder.Contents, error) {
	book, err := vessels()
	if err != nil || holds == "" {
		return larder.Contents{}, err
	}
	inside, known := book.Contents[holds]
	if !known {
		return inside, fmt.Errorf("%w: it cannot hold %q; it can hold %s",
			errVessel, holds, strings.Join(slices.Sorted(
				maps.Keys(book.Contents)), ", "))
	}
	return inside, nil
}

// read is the vessel's form, what is in it and its glass.
func (v vehicleVessel) read() (form vesselForm, inside larder.Contents,
	glass vesselMedium, err error) {
	book, err := vessels()
	if err != nil {
		return form, inside, glass, err
	}
	form, known := book.Forms[v.Form]
	if !known {
		return form, inside, glass, fmt.Errorf("%w: form %q is not one of %s",
			errVessel, v.Form, strings.Join(slices.Sorted(
				maps.Keys(book.Forms)), ", "))
	}
	if inside, err = contained(v.Holds); err != nil {
		return form, inside, glass, err
	}
	if err = v.check(form, inside); err != nil {
		return form, inside, glass, err
	}
	form.sides = v.Sides
	if form.sides == 0 {
		form.sides = vesselSides
	}
	if v.Full > 0 {
		form.Full = v.Full
	}
	return form.rounded(), inside, book.Glasses[form.Glass], nil
}

// check refuses what a vessel of a form cannot be.
func (v vehicleVessel) check(form vesselForm, inside larder.Contents) error {
	const most, fewest, finest = .97, 24, 256
	switch {
	case v.Holds != "" && inside.Index == 0:
		return fmt.Errorf("%w: %s is dry; a box holds it, not glass",
			errVessel, v.Holds)
	case !(v.Full >= 0 && v.Full <= most):
		return fmt.Errorf("%w: full is a share of its height, to %.2f",
			errVessel, most)
	case v.Sides != 0 && (v.Sides < fewest || v.Sides > finest):
		return fmt.Errorf("%w: it has %d to %d sides, or nought for %d",
			errVessel, fewest, finest, vesselSides)
	case v.Lying && (len(inside.Bits) > 0 || v.Full > 0):
		return fmt.Errorf("%w: a lying one is a full bottle, with no fruit "+
			"or fish in it", errVessel)
	case v.Cap != nil && (v.Open || form.Closure != "lid"):
		return fmt.Errorf("%w: a cap is tied over a jar's lid", errVessel)
	}
	return v.Label.check(form)
}

// check refuses a label that is off the glass, or has nothing on it.
func (l *vesselLabel) check(form vesselForm) error {
	const round = 350 // degrees, the widest
	if l == nil {
		return nil
	}
	if !(l.From >= 0 && l.To > l.From && l.To < form.high() &&
		l.WideDeg > 0 && l.WideDeg <= round && math.Abs(l.TurnDeg) <= 360) {
		return fmt.Errorf("%w: its label runs from one height up its side to "+
			"a higher one, under %.3f m, and up to %d degrees round",
			errVessel, form.high(), round)
	}
	if err := l.Label.Check(); err != nil {
		return fmt.Errorf("%w: %w", errVessel, err)
	}
	return nil
}

// high is how tall the glass is.
func (form vesselForm) high() float64 {
	return form.Outside[len(form.Outside)-1][1]
}

// rounded takes the corners off a form, as blown glass has none.
func (form vesselForm) rounded() vesselForm {
	form.Outside = softened(form.Outside)
	return form
}

// softened takes the corners off a line, a quarter from each side of each, and
// off those that leaves. Its ends stay.
func softened(line [][2]float64) [][2]float64 {
	for range vesselSmooth {
		next := [][2]float64{line[0]}
		for i := range len(line) - 1 {
			p, q := line[i], line[i+1]
			next = append(next,
				[2]float64{.75*p[0] + .25*q[0], .75*p[1] + .25*q[1]},
				[2]float64{.25*p[0] + .75*q[0], .25*p[1] + .75*q[1]})
		}
		line = append(next, line[len(line)-1])
	}
	return line
}

// out is the outside's radius at a height.
func (form vesselForm) out(y float64) float64 {
	line := form.Outside
	for i := range len(line) - 1 {
		if p, q := line[i], line[i+1]; y <= q[1] {
			if q[1]-p[1] < 1e-9 {
				return q[0]
			}
			return p[0] + (q[0]-p[0])*max(0, y-p[1])/(q[1]-p[1])
		}
	}
	return line[len(line)-1][0]
}

// hollow is the inside's radius at a height, rounded where it meets the foot.
func (form vesselForm) hollow(y float64) float64 {
	r := form.out(y) - form.Wall
	if up := y - form.Foot; up < vesselTurn {
		up = max(up, 0)
		r -= vesselTurn - math.Sqrt(up*(2*vesselTurn-up))
	}
	return r
}

// lathed carries a line of [radius, y], going up its outside, once round y.
// Nothing of it goes past low along z: there it is flat. It is shaded as the
// curve it stands for, but at an edge.
func lathed(line [][2]float64, sides int, low float64) (*mesh.Mesh, error) {
	var pile glassPile
	var before []int
	for _, p := range line {
		ring := make([]int, sides)
		for k := range ring {
			if k == 0 || p[0] > 0 {
				s, c := math.Sincos(2 * math.Pi * float64(k) / float64(sides))
				pile.corners = append(pile.corners,
					maths.V(p[0]*c, p[1], max(low, -p[0]*s)))
			}
			ring[k] = len(pile.corners) - 1
		}
		pile.between(before, ring)
		before = ring
	}
	skin := larder.Skin{Corners: pile.corners, Faces: pile.broad()}
	return skin.Mesh(vesselCrease)
}

// vesselSliver is twice the area, in square metres, under which a face is only
// a line: a facet of the finest bottle is a hundred thousand times as much.
const vesselSliver = 1e-13

// broad are the faces with an area. Where a level end of a line meets the flat
// at low, the corners of a face are all on one line, and there is no face.
func (pile *glassPile) broad() [][3]int {
	return slices.DeleteFunc(pile.faces, func(face [3]int) bool {
		a, b, c := pile.corners[face[0]], pile.corners[face[1]],
			pile.corners[face[2]]
		return b.Sub(a).Cross(c.Sub(a)).Len() < vesselSliver
	})
}

// between faces two rings, either of which may be all one place.
func (pile *glassPile) between(low, high []int) {
	for k := range low {
		next := (k + 1) % len(low)
		if low[k] != low[next] {
			pile.faces = append(pile.faces, [3]int{low[k], low[next], high[k]})
		}
		if high[k] != high[next] {
			pile.faces = append(pile.faces,
				[3]int{low[next], high[next], high[k]})
		}
	}
}

// glassLine is up the outside, over the lip and down to the foot inside.
func (form vesselForm) glassLine() [][2]float64 {
	line := [][2]float64{{0, 0}, {form.Outside[0][0] * .98, 0}}
	line = append(line, form.Outside...)
	top := form.high()
	r := form.out(top)
	line = append(line, [2]float64{r - .3*form.Wall, top + .3*form.Wall},
		[2]float64{r - .7*form.Wall, top + .3*form.Wall},
		[2]float64{r - form.Wall, top})
	return append(line, form.down(top, 0)[1:]...)
}

// down is the hollow from a height to the foot, grown by over into the glass.
func (form vesselForm) down(from, over float64) [][2]float64 {
	const steps, round = 60, 12
	var line [][2]float64
	whole := from - form.Foot
	add := func(up float64) {
		y := form.Foot + up
		line = append(line, [2]float64{form.hollow(y) + over,
			y - over*(1-up/whole)})
	}
	corner := min(whole, vesselTurn)
	if whole > vesselTurn {
		for i := range steps {
			t := float64(i) / steps
			add(corner + (whole-corner)*(1-t)*(1-t*.5))
		}
	}
	// round the corner by even turns: by even heights it would show as rings
	first := math.Asin(1 - corner/vesselTurn)
	for i := range round + 1 {
		turned := first + (math.Pi/2-first)*float64(i)/round
		add(vesselTurn * (1 - math.Sin(turned)))
	}
	return append(line, [2]float64{0, form.Foot - over})
}

// liquidLine is what is poured in, up to a height, from its foot up.
func (form vesselForm) liquidLine(to float64) [][2]float64 {
	line := form.down(to, vesselOver)
	slices.Reverse(line)
	return append(line, [2]float64{0, to})
}

// checkVessel is the vessel's box, or what is wrong with it.
func (spec vehiclePartSpec) checkVessel() (maths.Box, error) {
	if spec.Vessel == nil {
		return maths.Box{}, fmt.Errorf("%w: %q has no vessel, with its form "+
			"and what it holds", errVessel, spec.Name)
	}
	form, _, _, err := spec.Vessel.read()
	if err != nil {
		return maths.Box{}, fmt.Errorf("%q: %w", spec.Name, err)
	}
	wide := vesselProud
	for _, p := range form.Outside {
		wide = max(wide, p[0]+vesselProud)
	}
	const above = .05 // a closure, at most
	return maths.NewBox(maths.V(-wide, 0, -wide),
		maths.V(wide, form.high()+above, wide)), nil
}

// vessel draws the glass, what is in it, and what shuts it.
func (spec vehiclePartSpec) vessel(b *showcaseBuild) error {
	if b.kept == nil {
		b.kept = newLarderStore()
	}
	key := vesselKey{*spec.Vessel, spec.Seed}
	made, known := b.kept.vessels[key]
	if !known {
		own := &showcaseBuild{kept: b.kept}
		own.object.dressed, own.fine = b.object.dressed, b.fine
		var err error
		if made.turns, err = spec.blown(own); err != nil {
			return err
		}
		made.good = own.object
		b.kept.vessels[key] = made
	}
	b.object.native = append(b.object.native, made.turned(spec.turnedBy)...)
	b.object.parts = append(b.object.parts, made.parts...)
	return nil
}

// vesselMaker puts one vessel together.
type vesselMaker struct {
	b      *showcaseBuild
	form   vesselForm
	flat   float64 // the lowest z anything reaches: a lying bottle's surface
	faults []error
	turns  []int // the pieces that may be turned round it: see blownVessel
}

// fill adds pieces that may be turned round the vessel.
func (on *vesselMaker) fill(made []thing.Thing, err error) {
	on.faults = append(on.faults, err)
	for _, one := range made {
		on.turns = append(on.turns, len(on.b.object.native))
		on.b.object.native = append(on.b.object.native, one)
	}
}

// put adds a shape in a material.
func (on *vesselMaker) put(shape *mesh.Mesh, err error, of thing.Material) {
	if err != nil {
		on.faults = append(on.faults,
			fmt.Errorf("vessel's %s: %w", of.Name, err))
		return
	}
	one := thing.Thing{Shape: shape, Motion: thing.Still(maths.Local()),
		Material: &of}
	one.Attrs.Clear = of.Through > 0
	on.b.object.native = append(on.b.object.native, one)
}

// turn adds a line carried round, in a material by its name.
func (on *vesselMaker) turn(name string, line [][2]float64,
	of thing.Material) {
	of.Name = name
	shape, err := on.b.kept.skin(
		fmt.Sprint("turned ", on.form.sides, on.flat, line),
		func() (*mesh.Mesh, error) {
			return lathed(line, on.form.sides, on.flat)
		})
	on.put(shape, err, of)
}

// medium is what a clear thing takes of light.
func (on *vesselMaker) medium(name string, takes [3]float64) *thing.ClearMedium {
	made, err := thing.NewClearMedium(name,
		maths.RGB(takes[0], takes[1], takes[2]), 1)
	if err != nil {
		on.faults = append(on.faults, err)
	}
	return made
}

// blown makes a vessel that has not been made before, and says which of its
// pieces may be turned round it.
func (spec vehiclePartSpec) blown(b *showcaseBuild) ([]int, error) {
	v := *spec.Vessel
	form, inside, glass, err := v.read()
	if err != nil {
		return nil, err
	}
	on := &vesselMaker{b: b, form: form, flat: math.Inf(-1)}
	name := form.Glass + " bottle glass"
	on.turn(name, form.glassLine(), thing.Material{Colour: maths.Grey(1),
		Gloss: 1, Index: glass.Index, Through: 1, Rank: vesselGlass,
		ClearMedium: on.medium(name, glass.Takes)})
	if v.Holds != "" {
		on.poured(v, inside, spec.Seed)
	}
	on.flat = math.Inf(-1)
	if v.Label != nil {
		on.labelled(*v.Label)
	}
	if !v.Open {
		on.shut()
	}
	if v.Cap != nil {
		on.capped(*v.Cap, spec.Seed)
	}
	return on.turns, errors.Join(on.faults...)
}

// poured fills the vessel: the liquid, how cloudy it is, what has sunk in it,
// and the pieces in it.
func (on *vesselMaker) poured(v vehicleVessel, inside larder.Contents,
	seed uint64) {
	form := on.form
	level := form.Foot + (form.high()-form.Foot)*form.Full
	if v.Lying {
		level = form.high() - vesselCork
		on.flat = -vesselBubble * form.hollow(form.high()/4)
	}
	shade := thing.Material{Colour: maths.RGB(inside.Shade[0],
		inside.Shade[1], inside.Shade[2])}
	if inside.Milk < 1 {
		on.turn(v.Holds, form.liquidLine(level), thing.Material{
			Colour: maths.Grey(1), Gloss: 1, Index: inside.Index, Through: 1,
			Rank: 1, ClearMedium: on.medium(v.Holds, inside.Takes)})
	}
	if inside.Milk > 0 {
		on.clouded(v, inside.Milk, level, shade)
	}
	if inside.Lees > 0 && !v.Lying {
		line := form.down(form.Foot+inside.Lees, -vesselOver)
		slices.Reverse(line)
		line[0][1] += vesselOver / 2
		on.turn(v.Holds+" lees", append(line,
			[2]float64{0, form.Foot + inside.Lees}), shade)
	}
	cell := larder.RoundCell(form.Foot, level, form.hollow)
	if inside.Milk > 0 {
		cell.Dark = cloudDepth(inside.Milk)
	}
	on.fill(on.b.kept.filling(fillingKey{v.Form, v.Holds, form.Full, seed},
		inside, cell))
}

// cloudDepth is how far into something so cloudy one sees.
func cloudDepth(milk float64) float64 {
	const least, clear = .0008, .030 // with all of the milk, and with none
	return least + clear*(1-milk)
}

// clouded is the core of something cloudy: it is seen a little way into and no
// further.
func (on *vesselMaker) clouded(v vehicleVessel, milk, level float64,
	shade thing.Material) {
	deep := cloudDepth(milk)
	var line [][2]float64
	for _, p := range on.form.liquidLine(level) {
		line = append(line, [2]float64{max(0, p[0]-vesselOver-deep),
			min(max(p[1], on.form.Foot+vesselOver), level-.0006)})
	}
	if v.Lying {
		on.flat += .0006
	}
	on.turn(v.Holds+" cloud", line, shade)
}

// labelled sticks a label on the outside, a tenth of a millimetre off.
func (on *vesselMaker) labelled(l vesselLabel) {
	const across, up, off = 64, 40, .0001
	skin, wide := &larder.Skin{}, l.WideDeg*maths.Degree
	skin.Sheet(up, across, func(u, v float64) maths.Vec {
		half := wide / 2
		if l.Oval {
			t := 2*v - 1
			half *= math.Sqrt(max(1-t*t, 1e-6))
		}
		y := l.From + (l.To-l.From)*v
		s, c := math.Sincos(l.TurnDeg*maths.Degree + half*(2*u-1))
		return maths.V((on.form.out(y)+off)*s, y, (on.form.out(y)+off)*c)
	}, func(u, v float64) maths.Vec {
		if l.Oval {
			t := 2*v - 1
			u = .5 + (u-.5)*math.Sqrt(max(1-t*t, 1e-6))
		}
		return maths.V(u, v, 0)
	})
	paper, err := l.Material(wide*on.form.out((l.From+l.To)/2), l.To-l.From,
		false)
	if err != nil {
		on.faults = append(on.faults, err)
		return
	}
	where := l
	where.Label = larder.Label{} // the paper alone, whatever is on it
	shape, err := on.b.kept.skin(fmt.Sprint("paper ", on.form.Outside, where),
		func() (*mesh.Mesh, error) { return skin.Mesh(larder.Round) })
	on.put(shape, err, *paper)
}

// capped ties a cloth over the lid.
func (on *vesselMaker) capped(one larder.Cap, seed uint64) {
	top := on.form.high() + .3*on.form.Wall
	r := on.form.out(on.form.high())
	const lid, over, tied = .0022, .0020, .0145
	neck := on.form.out(top-tied) + .0006
	made, err := on.b.kept.things(
		fmt.Sprint("cloth ", r, top, neck, one.Skirt, seed),
		func() ([]thing.Thing, error) {
			return one.Over(r+lid, top+over, neck, top-tied, seed)
		})
	on.fill(one.Dyed(made), err)
}

// stopperLine is a flat stopper's line, its edges eased.
func stopperLine(r, low, high float64) [][2]float64 {
	const edge = .0006
	return [][2]float64{{0, low}, {r - edge, low}, {r, low + edge},
		{r, high - edge}, {r - edge, high}, {0, high}}
}

// The looks of what shuts a vessel. All are picked.
var (
	vesselCorkLook = thing.Material{Colour: maths.RGB(.52, .33, .17)}
	vesselTinLook  = thing.Material{Colour: maths.RGB(.70, .47, .16),
		Metal: brassMetal(), Gloss: .9, Satin: .25}
	vesselRubber = thing.Material{Colour: maths.RGB(.62, .035, .020),
		Gloss: .3, Index: 1.5, Satin: .5}
	vesselChina = thing.Material{Colour: maths.Grey(.82), Gloss: .8, Index: 1.5}
)

// shut puts on what closes it.
func (on *vesselMaker) shut() {
	form := on.form
	top := form.high() + .3*form.Wall
	r := form.out(form.high())
	switch form.Closure {
	case "cork":
		on.turn("cork", stopperLine(r-form.Wall+.0002, top-vesselCork+.002,
			top+.0005), vesselCorkLook)
	case "swing":
		on.turn("swing-top seal", stopperLine(r+.0008, top, top+.0035),
			vesselRubber)
		on.turn("swing-top stopper", softened([][2]float64{{0, top + .0035},
			{r - .0005, top + .0035}, {r + .0012, top + .0042},
			{r + .0015, top + .006}, {r + .001, top + .010},
			{r - .003, top + .0135}, {0, top + .0145}}), vesselChina)
		on.bail(form.high()-.034, r+.004, top+.0125)
	case "foil":
		on.foiled(top, r)
	case "lid":
		on.turn("jar lid", [][2]float64{{r + .0010, top - .013},
			{r + .0022, top - .013}, {r + .0022, top + .0008},
			{r + .0012, top + .0020}, {r - .003, top + .0020},
			{r - .005, top + .0012}, {0, top + .0012}}, vesselTinLook)
	case "clip":
		on.clipped(top, r)
	}
}

// foiled is the foil over a champagne cork.
func (on *vesselMaker) foiled(top, r float64) {
	const down, rows = .085, 24
	var line [][2]float64
	for i := range rows + 1 {
		y := on.form.high() - down + down*float64(i)/rows
		line = append(line, [2]float64{on.form.out(y) + .0005, y})
	}
	on.turn("foil", append(line, [2]float64{r + .002, top + .004},
		[2]float64{r + .001, top + .016}, [2]float64{r - .003, top + .021},
		[2]float64{0, top + .022}), vesselTinLook)
}

// clipped is a glass lid on a rubber ring, held down by a wire. The ring is a
// ring: a whole disc of it would show red all through the glass.
func (on *vesselMaker) clipped(top, r float64) {
	const wide, thick = .0062, .003
	on.turn("jar seal", [][2]float64{{r - wide, top}, {r + .002, top},
		{r + .0026, top + thick/2}, {r + .002, top + thick},
		{r - wide, top + thick}, {r - wide, top}}, vesselRubber)
	on.turn("jar lid", softened([][2]float64{{0, top + thick},
		{r - .0015, top + thick}, {r + .0008, top + .0036},
		{r + .001, top + .0055}, {r - .0005, top + .0078},
		{r - .005, top + .012}, {r * .5, top + .0158}, {0, top + .017}}),
		thing.Material{Colour: maths.Grey(1), Gloss: 1, Index: 1.527,
			Through: 1, Rank: vesselGlass})
	on.bail(on.form.high()-.010, r+.003, top+.0185)
}

// bail is bent wire: one length up a side from a collar round the neck, over
// the top and down the other.
func (on *vesselMaker) bail(low, wide, high float64) {
	const wire, around = .0011, 24
	collar := on.form.out(low)
	up := [][2]float64{{collar + .001, low}, {wide + .004, low + .004},
		{wide + .005, (low + high) / 2}, {wide, high - .004},
		{wide * .6, high}, {0, high}}
	var over, ring []maths.Vec
	for _, p := range up {
		over = append(over, maths.V(0, p[1], p[0]))
	}
	for i := len(up) - 2; i >= 0; i-- {
		over = append(over, maths.V(0, up[i][1], -up[i][0]))
	}
	for k := range around + 2 { // past its beginning, and so shut
		s, c := math.Sincos(2 * math.Pi * float64(k) / around)
		ring = append(ring, maths.V((collar+.0008)*c, low, (collar+.0008)*s))
	}
	shape, err := on.b.kept.skin(fmt.Sprint("wire ", collar, up),
		func() (*mesh.Mesh, error) { return larder.Wire(wire, over, ring) })
	chrome := thing.Material{}
	if of := on.b.object.dressed[showcaseChrome]; of != nil {
		chrome = *of
	}
	chrome.Name = "bail wire"
	on.put(shape, err, chrome)
}
