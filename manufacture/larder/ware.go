package larder

import (
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Contents is what can be in a vessel: a liquid, if it has an index of
// refraction, and the pieces in it.
type Contents struct {
	Index        float64
	Takes, Shade [3]float64
	Milk, Lees   float64
	Bits         []Bit
	// Heap is what is too fine to be pieces, as flour is. It is then all that
	// is seen.
	Heap *Heap
}

// Ware is what food is put up in that is not glass: a tin, a crock, a keg, a
// sack, a crate, a net, a hook.
type Ware struct {
	// Form is a row of wares.yaml.
	Form string `yaml:"form"`
	// Top and Side are its labels. A tin has to have both, a keg its top. On
	// a sack, a case and a bin they are stencilled.
	Top  *Label `yaml:"top"`
	Side *Label `yaml:"side"`
	// Open takes the lid off, and Holds is then what is seen in it. A crate, a
	// net, a hook, a rack and an open sack always hold something.
	Open  bool   `yaml:"open"`
	Holds string `yaml:"holds"`
}

// making is how a ware is made, and what it can be asked for.
type making struct {
	make func(Ware, *bench, wareForm)
	// marked is that it takes a side label with no band for one, bare that it
	// takes none at all, and opens that it has a lid.
	marked, bare, opens bool
	// shows is that what it holds is always seen, and hangs that it goes down
	// from its place and not up.
	shows, hangs bool
	// upright is that it is flat and faces plus z, its middle at its place.
	upright bool
	// grained is that a seed matters to it when it is shut.
	grained bool
}

// makings are the ways a ware is made, by the word in wares.yaml.
var makings = map[string]making{
	"tin":       {make: Ware.tin, marked: true, opens: true},
	"stoneware": {make: Ware.crock},
	"oak":       {make: Ware.keg, grained: true},
	"copper":    {make: Ware.canister},
	"lacquer":   {make: Ware.lacquer, opens: true},
	"sack":      {make: Ware.sack, marked: true, grained: true},
	"open-sack": {make: Ware.openSack, marked: true, shows: true},
	"case":      {make: Ware.packed, marked: true, opens: true, grained: true},
	"crate":     {make: Ware.crate, marked: true, shows: true},
	"bin":       {make: Ware.bin, marked: true, opens: true, grained: true},
	"rack":      {make: Ware.eggRack, bare: true, shows: true},
	"hook":      {make: Ware.hanging, bare: true, shows: true, hangs: true},
	"net":       {make: Ware.netted, bare: true, shows: true, hangs: true},
	"netting":   {make: Ware.netting, bare: true},
	"book":      {make: Ware.ledger},
	"card":      {make: Ware.card, upright: true},
}

// wareForm is one row of wares.yaml.
type wareForm struct {
	Made    string
	Size    [3]float64
	High    float64
	Outline [][2]float64
	Band    [2]float64
	Hoops   []float64
	Opener  string
}

//go:embed wares.yaml
var wareRows []byte

// wares is the book, read once.
var wares = sync.OnceValues(func() (map[string]wareForm, error) {
	var book struct{ Wares map[string]wareForm }
	err := strictly(wareRows, &book)
	return book.Wares, err
})

// Wares are the names of the forms there are.
func Wares() []string {
	book, err := wares()
	if err != nil {
		return nil
	}
	return slices.Sorted(maps.Keys(book))
}

// plan is the form from above.
func (form wareForm) plan() Plan {
	return Plan{Wide: form.Size[0], Deep: form.Size[1], Corner: form.Size[2]}
}

// high is how tall it is.
func (form wareForm) high() float64 {
	if form.High > 0 {
		return form.High
	}
	top := 0.0
	for _, p := range form.Outline {
		top = max(top, p[1])
	}
	return top
}

// read is the ware's form, or what is wrong with it.
func (ware Ware) read() (wareForm, error) {
	book, err := wares()
	if err != nil {
		return wareForm{}, err
	}
	form, known := book[ware.Form]
	if !known {
		return form, fmt.Errorf("%w: a ware's form %q is not one of %s",
			ErrLarder, ware.Form, strings.Join(Wares(), ", "))
	}
	if err := ware.sense(form, makings[form.Made]); err != nil {
		return form, err
	}
	for _, label := range []*Label{ware.Top, ware.Side} {
		if label != nil {
			err = errors.Join(err, label.Check())
		}
	}
	return form, err
}

// sense is what a form is asked for that it cannot be, if anything.
func (ware Ware) sense(form wareForm, made making) error {
	switch {
	case form.Made == "tin" && (ware.Top == nil && !ware.Open ||
		ware.Side == nil):
		return fmt.Errorf("%w: a tin is printed: give it a side and, "+
			"unless it is open, a top", ErrLarder)
	case (form.Made == "oak" || form.Made == "book" || made.upright) &&
		ware.Top == nil:
		return fmt.Errorf("%w: a %s says on its top what is in it",
			ErrLarder, ware.Form)
	case made.bare && (ware.Top != nil || ware.Side != nil):
		return fmt.Errorf("%w: a %s has nowhere for a label", ErrLarder,
			ware.Form)
	case form.Band[1] == 0 && !made.marked && ware.Side != nil:
		return fmt.Errorf("%w: a %s has no room for a side label",
			ErrLarder, ware.Form)
	case ware.Open && !made.opens:
		return fmt.Errorf("%w: a %s has no lid to be open", ErrLarder,
			ware.Form)
	case made.shows && ware.Holds == "":
		return fmt.Errorf("%w: a %s holds: something, and it is seen",
			ErrLarder, ware.Form)
	case ware.Holds != "" && !ware.Open && !made.shows:
		return fmt.Errorf("%w: nobody sees what it holds until it is "+
			"open: true", ErrLarder)
	}
	return nil
}

// Box is the room the ware takes.
func (ware Ware) Box() (maths.Box, error) {
	form, err := ware.read()
	const proud = .020  // for a key, an ear, a rolled lid or a knob
	const heaped = .070 // for what is piled over a rim
	made := makings[form.Made]
	wide, deep := form.Size[0]+proud, form.Size[1]+proud
	low, high := 0.0, form.high()+2*proud
	if made.upright {
		return maths.NewBox(maths.V(-form.Size[0], -form.Size[1], 0),
			maths.V(form.Size[0], form.Size[1], form.high())), err
	}
	switch {
	case made.hangs:
		low, high = -form.high(), proud
	case made.shows:
		high += heaped
	case form.Made == "bin" && ware.Open:
		high += 2 * form.Size[1] // its lid stands up behind it
	}
	return maths.NewBox(maths.V(-wide, low, -deep),
		maths.V(wide, high, deep)), err
}

// bench is where a ware's pieces are put together: what it holds, and the seed
// it is made with.
type bench struct {
	inside Contents
	seed   uint64
	made   []thing.Thing
	faults []error
}

// put adds a skin in a material.
func (on *bench) put(skin *Skin, crease float64, of *thing.Material) {
	shape, err := skin.Mesh(crease)
	if err != nil {
		on.faults = append(on.faults, fmt.Errorf("%s: %w", of.Name, err))
		return
	}
	made := thing.Thing{Shape: shape, Material: of,
		Motion: thing.Still(maths.Local())}
	made.Attrs.Clear = of.Through > 0
	on.made = append(on.made, made)
}

// label adds a printed skin of a size.
func (on *bench) label(skin *Skin, of *Label, wide, high float64,
	lacquered bool) {
	made, err := of.Material(wide, high, lacquered)
	if err != nil {
		on.faults = append(on.faults, err)
		return
	}
	on.put(skin, Edged, made)
}

// Alike is the same for two wares that would be made the same. A seed matters
// to what is seen in one, and to the grain of its wood.
func (ware Ware) Alike(seed uint64) string {
	if form, err := ware.read(); err == nil && !ware.Open &&
		!makings[form.Made].shows && !makings[form.Made].grained {
		seed = 0
	}
	said := fmt.Sprint("ware ", ware.Form, ware.Open, ware.Holds, seed)
	for _, label := range []*Label{ware.Top, ware.Side} {
		if label != nil {
			said += fmt.Sprintf(" %q", *label)
		}
		said += ";"
	}
	return said
}

// Make is the ware's pieces. Inside is what it holds, where that is seen.
func (ware Ware) Make(inside Contents, seed uint64) ([]thing.Thing, error) {
	form, err := ware.read()
	if err != nil {
		return nil, err
	}
	on := &bench{inside: inside, seed: seed}
	makings[form.Made].make(ware, on, form)
	return on.made, errors.Join(on.faults...)
}

// canister is copper, its lid on.
func (ware Ware) canister(on *bench, form wareForm) {
	body := &Skin{}
	body.Loft(form.plan(), eased(form.Outline), true, nil)
	on.put(body, Edged, coppered())
	ware.banded(on, form, false)
}

// coppered is old copper, brown where nobody rubs it. The film's numbers are
// the ship's old copper finish's, picked.
func coppered() *thing.Material {
	return &thing.Material{Name: "canister copper",
		Colour: maths.RGB(.14, .055, .025), Metal: thing.Copper(), Gloss: .85,
		Satin: .36, Film: &thing.Film{Index: 1.5, Thickness: 1,
			Absorbs: [3]float64{.10, .17, .24}},
		Crinkle: &thing.Crinkle{Size: .02, Slope: .04, Seed: 6}}
}

// fill puts what an open tin or a lacquer box holds in it, and what that lies
// in. One that holds nothing is empty.
func (on *bench) fill(name string, form wareForm) {
	if name == "" {
		return
	}
	const wall, floor, under = .0030, .0018, .0050
	inside := on.inside
	plan := form.plan()
	plan.Wide, plan.Deep = plan.Wide-wall, plan.Deep-wall
	plan.Corner = max(plan.Corner-wall, planLeft)
	low, level := floor, form.high()-under
	if form.Made == "lacquer" {
		low = form.Outline[2][1] + floor
	}
	on.pieces(name, FlatCell(low, level, plan))
	if inside.Index == 0 {
		return // it is dry
	}
	medium, err := thing.NewClearMedium(name, light(inside.Takes), 1)
	if err != nil {
		on.faults = append(on.faults, err)
		return
	}
	const into = .0004 // it runs this far into the wall
	skin := &Skin{}
	skin.plug(plan, -into, low-into, level)
	on.put(skin, Edged, &thing.Material{Name: name, Colour: maths.Grey(1),
		Gloss: 1, Index: inside.Index, Through: 1, Rank: 1,
		ClearMedium: medium})
}

// plug is a solid of one plan from one height to another.
func (skin *Skin) plug(plan Plan, in, low, high float64) {
	stations := plan.stations()
	first := len(skin.Corners)
	for _, ring := range [][2]float64{{0, low}, {1, low}, {1, high},
		{0, high}} {
		for _, here := range stations {
			spot := plan.at(here, in)
			at := maths.V(spot[0]*ring[0], ring[1], spot[1]*ring[0])
			skin.Corners = append(skin.Corners, at)
			skin.Paint = append(skin.Paint, at)
		}
	}
	skin.Grid(first, 3, len(stations)-1)
}

// The line of a drawn tin with a rolled seam, in metres in from its edge and
// up from its foot or down from its top. Picked, after an ordinary one.
var (
	tinFoot = [][2]float64{{.0120, .0008}, {.0050, .0003}, {.0028, .0008},
		{.0014, .0020}, {.0010, .0034}}
	tinSeam = [][2]float64{{.0010, .0040}, {.0002, .0034}, {0, .0027},
		{0, .0007}, {.0005, .0001}, {.0011, 0}, {.0018, .0001},
		{.0024, .0007}, {.0024, .0030}}
	tinLid = [][2]float64{{.0024, .0030}, {.0032, .0037}, {.0052, .0037},
		{.0064, .0029}, {.0090, .0029}, {.0102, .0035}, {.0126, .0035},
		{.0138, .0027}}
)

// under is a line measured down from a height.
func under(line [][2]float64, from float64) [][2]float64 {
	made := make([][2]float64, len(line))
	for i, p := range line {
		made[i] = [2]float64{p[0], from - p[1]}
	}
	return made
}

// tinplate is the bare metal at a tin's seams. Its colour and gloss are picked.
func tinplate() *thing.Material {
	return &thing.Material{Name: "tinplate", Colour: maths.RGB(.44, .43, .40),
		Gloss: .85, Index: 2.4, Satin: .30}
}

// tin is a printed tin, shut or with its lid rolled back.
func (ware Ware) tin(on *bench, form wareForm) {
	plan, high := form.plan(), form.High
	metal := &Skin{}
	metal.Loft(plan, tinFoot, false, nil)
	metal.Loft(plan, under(tinSeam, high), false, nil)
	side := &Skin{}
	low, top := tinFoot[len(tinFoot)-1], under(tinSeam, high)[0]
	side.Loft(plan, [][2]float64{low, {low[0], (low[1] + top[1]) / 2}, top},
		false, nil)
	on.label(side, ware.Side, plan.Edge(), top[1]-low[1], true)
	if ware.Open {
		metal.Loft(plan, [][2]float64{{.0024, high - .0030},
			{.0026, high / 2}, {.0026, .0018}, {.0040, .0014}}, true, nil)
		metal.rolledBack(plan, high)
		on.put(metal, Edged, tinplate())
		on.fill(ware.Holds, form)
		return
	}
	const rim = .0024
	lid := &Skin{}
	lid.Loft(plan, under(tinLid, high), true, nil)
	lid.FromAbove(plan, rim)
	on.label(lid, ware.Top, 2*(plan.Wide-rim), 2*(plan.Deep-rim), true)
	if form.Opener != "" {
		metal.opener(form)
	}
	on.put(metal, Edged, tinplate())
}

// opener is the key soldered to a lid, or the ring that pulls it.
func (skin *Skin) opener(form wareForm) {
	const wire, turns = .0008, 40
	up := form.High - .0027 + wire
	loop := func(from, wide, deep float64) []maths.Vec {
		var line []maths.Vec
		for i := range turns + 1 {
			sine, cosine := math.Sincos(math.Pi * (.98*2*float64(i)/turns + .02))
			line = append(line, maths.V(from-wide*cosine, up, deep*sine))
		}
		return line
	}
	if form.Opener == "key" {
		const shaft, eye = .030, .0062
		end := form.Size[0] * .34
		line := []maths.Vec{maths.V(end-shaft, up, 0),
			maths.V(end-shaft/2, up, .0002), maths.V(end-eye, up, 0)}
		skin.Cord(append(line, loop(end, eye, eye)[1:]...), wire, 12, 0, nil)
		return
	}
	const long, wide = .0105, .0068
	end := form.Size[0] - .0165
	skin.Cord(loop(end-long, long, wide), 1.5*wire, 14, 0, nil)
	skin.Wrap(10, 24, false, 0, func(u, v float64) maths.Vec {
		at := globe(u, v)
		return maths.V(end+.0032*at.X, up+.0009*at.Y, .0032*at.Z)
	})
}

// rolledBack is a lid wound up on its key at the tin's far end.
func (skin *Skin) rolledBack(plan Plan, high float64) {
	const thick, wound, round = .00012, 3.2, .0062
	one := piece{Bit: Bit{Bend: wound}, half: maths.V(round,
		.86*plan.Deep, thick)}
	shape := roll(one)
	at := maths.V(-plan.Wide+1.2*round, high+.70*round, 0)
	const rows, around = 200, 16
	skin.Wrap(rows, around, false, 1, func(u, v float64) maths.Vec {
		p := shape(u, v)
		return at.Add(maths.V(p.X, p.Z, -p.Y))
	})
	const wire, eye, turns = .0009, .0060, 30
	line := []maths.Vec{at.Add(maths.V(0, 0, -.95*plan.Deep)), at}
	for i := range turns + 1 {
		sine, cosine := math.Sincos(fullTurn * .97 * float64(i) / turns)
		line = append(line, at.Add(maths.V(eye*sine, 0,
			1.05*plan.Deep+eye-eye*cosine)))
	}
	skin.Cord(line, wire, 12, 2, nil)
}

// following is the part of an outline between two heights, a hair outside it.
func following(outline [][2]float64, from, to float64) [][2]float64 {
	const rows, off = 28, .00012
	var line [][2]float64
	for i := range rows + 1 {
		up := from + (to-from)*float64(i)/rows
		for k := range len(outline) - 1 {
			a, b := outline[k], outline[k+1]
			if up >= a[1] && up <= b[1] && b[1] > a[1] {
				share := (up - a[1]) / (b[1] - a[1])
				line = append(line,
					[2]float64{a[0] + (b[0]-a[0])*share - off, up})
				break
			}
		}
	}
	return line
}

// eased is an outline with its corners cut to a curve.
func eased(outline [][2]float64) [][2]float64 {
	const rounds = 3
	line := outline
	for range rounds {
		next := [][2]float64{line[0]}
		for i := range len(line) - 1 {
			p, q := line[i], line[i+1]
			next = append(next, [2]float64{.75*p[0] + .25*q[0],
				.75*p[1] + .25*q[1]}, [2]float64{.25*p[0] + .75*q[0],
				.25*p[1] + .75*q[1]})
		}
		line = append(next, line[len(line)-1])
	}
	return line
}

// banded adds a ware's side label, all round it.
func (ware Ware) banded(on *bench, form wareForm, lacquered bool) {
	if ware.Side == nil {
		return
	}
	skin, line := &Skin{}, eased(form.Outline)
	skin.Loft(form.plan(), following(line, form.Band[0], form.Band[1]),
		false, nil)
	on.label(skin, ware.Side, form.plan().Edge(), form.Band[1]-form.Band[0],
		lacquered)
}

// crock is grey stoneware under a salt glaze, with two ears and a wooden lid.
func (ware Ware) crock(on *bench, form wareForm) {
	skin, line := &Skin{}, eased(form.Outline)
	skin.Loft(form.plan(), line, false, nil)
	size, high := form.Size[0], form.high()
	for _, hand := range []float64{-1, 1} {
		const pieces, clay = 24, .0075
		var ear []maths.Vec
		for i := range pieces + 1 {
			sine, cosine := math.Sincos(math.Pi * float64(i) / pieces)
			ear = append(ear, maths.V(hand*(size-.010+.022*sine),
				.80*high, .026*cosine))
		}
		skin.Cord(ear, clay, 18, 1, nil)
	}
	// salt glaze pits like the skin of an orange
	on.put(skin, Edged, &thing.Material{Name: "salt-glazed stoneware",
		Colour: maths.RGB(.360, .350, .315), Gloss: .9, Index: 1.5, Satin: .34,
		Crinkle: &thing.Crinkle{Size: .0016, Slope: .10, Seed: 12}})
	ware.banded(on, form, true)
	lid := &Skin{}
	mouth := Plan{Wide: size - .0055, Deep: size - .0055, Corner: size - .0055}
	lid.plug(mouth, 0, high+.0002, high+.012)
	lid.Wrap(20, 40, false, 1, func(u, v float64) maths.Vec {
		at := globe(u, v)
		return maths.V(.016*at.X, high+.021+.012*at.Y, .016*at.Z)
	})
	lid.Paint = slices.Clone(lid.Corners)
	on.put(lid, Edged, wooden("crock lid", [3]float64{.42, .25, .11},
		maths.V(1, 0, 0), maths.V(0, 0, 1), 5))
}

// wooden is bare wood with its grain one way. Its skin's chart has to be its
// own places.
func wooden(name string, colour [3]float64, along, across maths.Vec,
	seed uint64) *thing.Material {
	return &thing.Material{Name: fmt.Sprintf("%s, %d", name, seed),
		Colour: light(colour), Gloss: .35, Index: 1.45, Satin: .5,
		Texture: weathering.Timber{Base: light(colour), Along: along,
			Across: across, Seed: seed}}
}

// blackIron is a hoop's or a strap's iron. Its colour and gloss are picked.
func blackIron() *thing.Material {
	return &thing.Material{Name: "black iron hoop",
		Colour: maths.RGB(.045, .042, .040), Gloss: .5, Index: 1.7, Satin: .5,
		Crinkle: &thing.Crinkle{Size: .004, Slope: .10, Seed: 4}}
}

// keg is oak staves in iron hoops, its head painted.
func (ware Ware) keg(on *bench, form wareForm) {
	const staves, gap, sharp = 16, .0016, .030
	plan, line := form.plan(), eased(form.Outline)
	skin := &Skin{}
	skin.Loft(plan, line, false, func(round float64) float64 {
		off := math.Abs(round*staves - math.Round(round*staves))
		return gap * math.Exp(-off*off/(sharp*sharp))
	})
	skin.Paint = slices.Clone(skin.Corners)
	on.put(skin, Edged, wooden("oak staves", [3]float64{.33, .185, .080},
		maths.V(0, 1, 0), maths.V(1, 0, 0), on.seed))
	hoops := &Skin{}
	for _, from := range form.Hoops {
		const wide, thick = .026, .0016
		band := following(line, from, from+wide)
		first, last := band[0], band[len(band)-1]
		hoop := [][2]float64{first}
		for _, p := range band {
			hoop = append(hoop, [2]float64{p[0] - thick, p[1]})
		}
		hoops.Loft(plan, append(hoop, last), false, nil)
	}
	on.put(hoops, Edged, blackIron())
	inner := form.Outline[len(form.Outline)-1]
	head := &Skin{}
	head.Loft(plan, [][2]float64{{inner[0] - .001, inner[1] + .004},
		{inner[0] + .002, inner[1] + .004}}, true, nil)
	head.FromAbove(plan, inner[0])
	across := 2 * (plan.Wide - inner[0])
	on.label(head, ware.Top, across, across, false)
}

// urushi is black lacquer, in many coats: a black that is deep, and a mirror.
func urushi(name string, colour [3]float64) *thing.Material {
	return &thing.Material{Name: name, Colour: light(colour), Gloss: 1,
		Index: 1.54, Satin: .10}
}

// lacquer is a box of black lacquer, red inside, with gold on its lid.
func (ware Ware) lacquer(on *bench, form wareForm) {
	plan, body := form.plan(), &Skin{}
	body.Loft(plan, eased(form.Outline), false, nil)
	high := form.high()
	black := [3]float64{.012, .008, .007}
	ware.banded(on, form, true)
	if ware.Open {
		on.put(body, Edged, urushi("black lacquer", black))
		lining := &Skin{}
		lining.Loft(plan, [][2]float64{{.0050, high}, {.0060, high - .0010},
			{.0060, .0085}, {.0075, .0070}}, true, nil)
		on.put(lining, Edged, urushi("red lacquer",
			[3]float64{.300, .022, .010}))
		on.fill(ware.Holds, form)
		return
	}
	// the lid sits in the lip and domes a little
	edge := eased([][2]float64{{.0010, high + .0004}, {.0002, high + .0012},
		{0, high + .0028}, {.0002, high + .0062}, {.0010, high + .0078},
		{.0022, high + .0082}})
	body.Loft(plan, edge, false, nil)
	on.put(body, Edged, urushi("black lacquer", black))
	top := &Skin{}
	const rim = .0022
	top.Loft(plan, [][2]float64{{rim, high + .0082}, {.0060, high + .0092},
		{.0140, high + .0100}}, true, nil)
	top.FromAbove(plan, rim)
	if ware.Top == nil {
		on.put(top, Edged, urushi("black lacquer lid", black))
		return
	}
	on.label(top, ware.Top, 2*(plan.Wide-rim), 2*(plan.Deep-rim), true)
}
