package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// vehicleUpholstery is how a cushion is covered.
type vehicleUpholstery struct {
	// Buttons are how many there are across and up, in the rows that have
	// most: the rows between are set over by half, and pleats run from each
	// button to its neighbours. Nought is a plain cushion.
	Buttons [2]int `yaml:"buttons"`
	// Welt is the radius of the piping along the two edges, in metres.
	Welt float64 `yaml:"welt"`
	// Seats is how many people have sat side by side, each leaving a hollow,
	// and Sat how deep the hollows have got, in metres.
	Seats int     `yaml:"seats"`
	Sat   float64 `yaml:"sat"`
	// Wear is how far the leather is rubbed pale on its crests and dark in
	// its folds, from nought to one.
	Wear float64 `yaml:"wear"`
	// Piping is what the front seam's welt is covered in. Left out it is the
	// cover's own.
	Piping *threadLook `yaml:"piping,omitempty"`
	// Plush is how much is under the cover, from nought, thin foam, to one,
	// a cloud: how far the puffs stand, how deep and soft the folds are, and
	// how far the face swells. Left out, it is a yacht's firm settee.
	Plush *float64 `yaml:"plush,omitempty"`
	// Button is how wide a button is, in metres. Left out it is 30 mm.
	Button float64 `yaml:"button,omitempty"`
	// Camel is how far the top edge rises in the middle, in metres.
	Camel float64 `yaml:"camel,omitempty"`
	// Quilt is a pattern of stitches over the whole face.
	Quilt *vehicleQuilt `yaml:"quilt,omitempty"`
	// Topstitch is a double row along the edges or the seams.
	Topstitch *vehicleTopstitch `yaml:"topstitch,omitempty"`
	// Straps are webbing that lies on it.
	Straps []vehicleStrap `yaml:"straps,omitempty"`
}

// A cushion's proportions, picked by eye from leather settees in yachts.
const (
	cushionCrown  = .34 // of the depth, that the face swells over its edge
	cushionCorner = 9.0 // the superellipse a cushion's outline is
	cushionStep   = .006
	tuftDeep      = .62   // of the depth over the back, that a button is drawn in
	pleatDeep     = .46   // of a button's depth, that a pleat is halfway along
	buttonWide    = .0150 // the radius of a button that does not say
	buttonProud   = .0045 // over the leather it draws in
	tuftStep      = .0028 // fine enough that a slanting pleat has no steps
	puckerDeep    = .0022
	cushionMost   = 560 // steps across one
)

// cushion is a padded thing facing plus z from the plane of its back, wide
// by tall by deep.
type cushion struct {
	wide, tall, deep float64
	cover            vehicleUpholstery
	seed             uint64
	// square is how square a padded cushion's corners are.
	square float64
	// sewing is the lines sewn on it, once they have been laid out.
	sewing *sewing
}

// cushion is the cushion a part asks for, not yet checked or sewn.
func (spec vehiclePartSpec) cushion() cushion {
	made := cushion{wide: spec.Size[0], tall: spec.Size[1], deep: spec.Size[2],
		seed: spec.Seed}
	if spec.Upholstery != nil {
		made.cover = *spec.Upholstery
	}
	made.square = made.corner()
	return made
}

// check refuses a cushion that cannot be made.
func (made cushion) check() error {
	cover := made.cover
	across, up := cover.Buttons[0], cover.Buttons[1]
	switch {
	case !vehicleDims(made.wide, made.tall, made.deep):
		return fmt.Errorf("a cushion requires size [width, height, depth]")
	case across < 0 || up < 0 || (across == 0) != (up == 0) || across > 40 || up > 20:
		return fmt.Errorf("buttons are how many across and how many up, both or neither")
	case across > 0 && min(made.wide/float64(across), made.tall/float64(up)) <
		buttonLeft*2*cover.buttonRadius():
		return fmt.Errorf("the buttons are too close to pleat between: they " +
			"need twice their own width from one to the next")
	case cover.Welt < 0 || cover.Welt > made.deep/4:
		return fmt.Errorf("a welt is at most a quarter of the cushion's depth")
	case cover.Seats < 0 || cover.Seats > 12 || cover.Sat < 0 || cover.Sat > made.deep/2:
		return fmt.Errorf("a hollow is at most half the cushion's depth")
	case cover.Wear < 0 || cover.Wear > 1:
		return fmt.Errorf("wear is from nought to one")
	}
	return made.checkPadding()
}

// lattice is where a place on the face is among the buttons. Turned an
// eighth, every pleat lies along a whole number of one or the other, and a
// button is where both are whole.
func (made cushion) lattice(x, y float64) (p, q float64) {
	u := (x/made.wide + .5) * float64(made.cover.Buttons[0])
	v := (y/made.tall + .5) * float64(made.cover.Buttons[1])
	return u - .5 + (v - .5), u - .5 - (v - .5)
}

// drawn is how far the cover is pulled in at a place, from nought on a
// puff's crest to one under a button.
func (made cushion) drawn(x, y float64) float64 {
	if made.cover.Buttons[0] == 0 {
		return 0
	}
	if made.cover.padded() {
		return made.tufted(x, y)
	}
	p, q := made.lattice(x, y)
	// the bottom of a fold is round, as thick leather bends
	off := func(at float64) float64 {
		return math.Hypot(at-math.Round(at), .030) - .030
	}
	a, b := off(p), off(q)
	// a pleat is a sharp fold, and shallower midway between two buttons
	fold := func(across, along float64) float64 {
		return math.Exp(-across/.085) * (pleatDeep + (1-pleatDeep)*math.Exp(-along*along/.030))
	}
	button := math.Exp(-(a*a + b*b) / .020)
	pillow := .30 * (1 - math.Sqrt(max(0, 4*a*(1-a)*4*b*(1-b))))
	return min(1, max(fold(a, b), fold(b, a), button)*(1-pillow)+pillow)
}

// hollow is how far the sitting has pressed the face down, in metres.
func (made cushion) hollow(x, y float64) float64 {
	deep := 0.0
	for i := range made.cover.Seats {
		each := made.wide / float64(made.cover.Seats)
		middle := -made.wide/2 + (float64(i)+.5)*each
		middle += .06 * each * (noise.Hash2(made.seed, int64(i), 1) - .5)
		dx, dy := (x-middle)/(.36*each), (y+.04*made.tall)/(.36*made.tall)
		deep += made.cover.Sat * (.7 + .6*noise.Hash2(made.seed, int64(i), 2)) *
			math.Exp(-dx*dx-dy*dy)
	}
	return deep
}

// place is the cover at u and v, each from minus one to one over the whole
// face: flat in the middle, turned over at the edge to stand along z.
func (made cushion) place(u, v float64) maths.Vec {
	// even steps round the turn of the edge
	u, v = math.Sin(u*math.Pi/2), math.Sin(v*math.Pi/2)
	ring := max(math.Abs(u), math.Abs(v))
	pinch := 1.0 // at the very middle there is no way out to pinch along
	if ring > 0 {
		pinch = math.Pow(math.Pow(math.Abs(u/ring), cushionCorner)+
			math.Pow(math.Abs(v/ring), cushionCorner), -1/cushionCorner)
	}
	x, y := made.wide/2*u*pinch, made.tall/2*v*pinch

	crown := cushionCrown * made.deep
	inward := (1 - ring) * min(made.wide, made.tall) / 2
	turn := min(1, inward/(1.15*crown))
	swell := math.Sqrt(max(0, 1-(1-turn)*(1-turn)))
	broad := .80 + .20*math.Sqrt(max(0, (1-u*u)*(1-v*v)))
	z := made.deep - crown + crown*swell*broad

	// the cover puckers where it is sewn: short creases that run in from
	// the seam, close together and no two alike
	along := x
	if math.Abs(u) > math.Abs(v) {
		along = y
	}
	pucker := noise.Fractal(made.seed+5, along/.017, inward/.09, 3.7, 2) *
		math.Exp(-inward/.032) * swell
	slack := noise.Fractal(made.seed+6, x/.11, y/.11, 1.3, 3)
	z += puckerDeep*2.2*pucker + puckerDeep*(.5+1.2*made.cover.Wear)*slack*swell
	z -= made.hollow(x, y) * swell
	z -= made.drawn(x, y) * tuftDeep * (z - .22*made.deep) * swell
	return maths.V(x, y, z)
}

// covering is the cushion's mesh: along its pleats, if it has round ones, and
// otherwise on a straight grid.
func (made cushion) covering() bentSkin {
	if made.cover.padded() && made.cover.Buttons[0] > 0 {
		return made.pleated()
	}
	return made.mesh()
}

// pinnedLen is how long a vector is, with its squares added in one said order.
// Vec.Len leaves the order to the compiler, which on arm64 changes its mind
// when something else in the file does, and moves the last bit.
func pinnedLen(v maths.Vec) float64 {
	return math.Sqrt(math.FMA(v.Z, v.Z, math.FMA(v.Y, v.Y, v.X*v.X)))
}

// mesh is the cushion closed: its face, the band round it and its back.
func (made cushion) mesh() bentSkin {
	step, most, padded := made.step(), cushionMost, made.cover.padded()
	if padded {
		most = paddedMost
	}
	steps := func(size float64) int {
		return min(most, max(24, int(size/step)))
	}
	across, up := steps(made.wide), steps(made.tall)
	at := func(i, j int) maths.Vec {
		u, v := 2*float64(i)/float64(across)-1, 2*float64(j)/float64(up)-1
		if padded {
			return made.spread(made.eased(u, made.wide), made.eased(v, made.tall))
		}
		return made.place(u, v)
	}
	places := make([][]maths.Vec, across+1)
	for i := range places {
		places[i] = make([]maths.Vec, up+1)
		for j := range places[i] {
			places[i][j] = at(i, j)
		}
	}
	out := func(i, j int) maths.Vec {
		du := places[min(i+1, across)][j].Sub(places[max(i-1, 0)][j])
		dv := places[i][min(j+1, up)].Sub(places[i][max(j-1, 0)])
		// the steps are very short in a corner, so each is made whole before
		// they are crossed
		if longU, longV := pinnedLen(du), pinnedLen(dv); longU > 0 && longV > 0 {
			normal := du.Scale(1 / longU).Cross(dv.Scale(1 / longV))
			if long := pinnedLen(normal); long > 1e-6 {
				return normal.Scale(1 / long)
			}
		}
		// where they run the same way the cover is turning over its edge
		p := places[i][j]
		away := maths.V(p.X/made.wide, p.Y/made.tall, 0)
		if long := pinnedLen(away); long > 1e-9 {
			return away.Scale(1 / long)
		}
		return maths.V(0, 0, 1)
	}
	var skin shell
	for i := range across {
		for j := range up {
			skin.quad([4]maths.Vec{places[i][j], places[i+1][j], places[i+1][j+1], places[i][j+1]},
				[4]maths.Vec{out(i, j), out(i+1, j), out(i+1, j+1), out(i, j+1)})
		}
	}
	// the band and the back hang from the face's own edge
	edge := made.edge(places)
	middle := maths.V(0, 0, 0)
	for i, p := range edge {
		q := edge[(i+1)%len(edge)]
		foot := func(v maths.Vec) maths.Vec { return maths.V(v.X, v.Y, 0) }
		skin.flat(foot(p), foot(q), q, p)
		skin.flat(foot(q), foot(p), middle, middle)
	}
	return skin.form()
}

// edge is the outline of a grid of places, once round.
func (made cushion) edge(places [][]maths.Vec) []maths.Vec {
	across, up := len(places)-1, len(places[0])-1
	var line []maths.Vec
	for i := range across {
		line = append(line, places[i][0])
	}
	for j := range up {
		line = append(line, places[across][j])
	}
	for i := range across {
		line = append(line, places[across-i][up])
	}
	for j := range up {
		line = append(line, places[0][up-j])
	}
	return line
}

// piping is a closed cord along the cushion's outline at a height.
func (made cushion) piping(z float64) bentSkin {
	const sides, round = 10, 240
	line := make([]maths.Vec, round)
	for i := range line {
		turn := 2 * math.Pi * float64(i) / round
		c, s := math.Cos(turn), math.Sin(turn)
		reach := math.Pow(math.Pow(math.Abs(c)/(made.wide/2), made.square)+
			math.Pow(math.Abs(s)/(made.tall/2), made.square), -1/made.square)
		line[i] = maths.V(c*reach, s*reach, z)
		if made.cover.Camel > 0 {
			line[i] = made.bent(line[i])
		}
	}
	ring := func(i int) (at, out [sides]maths.Vec) {
		i = (i + round) % round
		way := line[(i+1)%round].Sub(line[(i+round-1)%round]).Unit()
		side := way.Cross(maths.V(0, 0, 1)).Unit()
		for k := range sides {
			turn := 2 * math.Pi * float64(k) / sides
			out[k] = side.Scale(math.Cos(turn)).Add(maths.V(0, 0, math.Sin(turn)))
			at[k] = line[i].Add(out[k].Scale(made.cover.Welt))
		}
		return at, out
	}
	var skin shell
	for i := range round {
		p, n := ring(i)
		q, m := ring(i + 1)
		for k := range sides {
			next := (k + 1) % sides
			skin.quad([4]maths.Vec{p[k], p[next], q[next], q[k]},
				[4]maths.Vec{n[k], n[next], m[next], m[k]})
		}
	}
	return skin.form()
}

// buttons are the covered buttons, each a low dome in the bottom of its tuft.
func (made cushion) buttons() []maths.Vec {
	var all []maths.Vec
	across, up := made.cover.Buttons[0], made.cover.Buttons[1]
	for j := range 2*up - 1 {
		for i := range across - j%2 {
			x := (float64(i) + .5 + .5*float64(j%2)) / float64(max(1, across))
			y := (float64(j)*.5 + .5) / float64(max(1, up))
			if made.cover.padded() {
				all = append(all, made.laid((x-.5)*made.wide, (y-.5)*made.tall).
					Add(maths.V(0, 0, made.buttonLift())))
				continue
			}
			u := 2 / math.Pi * math.Asin(2*x-1)
			v := 2 / math.Pi * math.Asin(2*y-1)
			all = append(all, made.place(u, v).Add(maths.V(0, 0, buttonProud)))
		}
	}
	return all
}

// dome is a covered button, facing plus z.
func dome(radius float64) bentSkin {
	const round, rings = 20, 6
	at := func(k, i int) (maths.Vec, maths.Vec) {
		lift := math.Pi / 2 * float64(k) / rings
		turn := 2 * math.Pi * float64(i) / round
		out := maths.V(math.Cos(lift)*math.Cos(turn), math.Cos(lift)*math.Sin(turn), math.Sin(lift))
		return maths.V(out.X*radius, out.Y*radius, out.Z*radius*domeSquash), out
	}
	var skin shell
	for k := range rings {
		for i := range round {
			a, an := at(k, i)
			b, bn := at(k, i+1)
			c, cn := at(k+1, i+1)
			d, dn := at(k+1, i)
			skin.quad([4]maths.Vec{a, b, c, d}, [4]maths.Vec{an, bn, cn, dn})
		}
	}
	for i := range round {
		a, _ := at(0, i)
		b, _ := at(0, i+1)
		skin.flat(b, a, maths.Vec{}, maths.Vec{})
	}
	return skin.form()
}

// draw adds the cushion, its piping, its buttons and, last, its thread.
func (made cushion) draw(b *showcaseBuild, finish slot) {
	made = made.sewn()
	b.add(made.covering(), maths.Local(), finish)
	if made.cover.Welt > 0 {
		high := made.deep * (1 - cushionCrown)
		if made.cover.padded() {
			high = made.deep * (1 - made.cover.padding().crown)
		}
		welt := finish
		if made.cover.Piping != nil {
			welt = made.cover.Piping.slot(showcaseLeather)
		}
		b.add(made.piping(high), maths.Local(), welt)
		// the back seam keeps the cover's own
		b.add(made.piping(made.cover.Welt), maths.Local(), finish)
	}
	for _, at := range made.buttons() {
		b.add(dome(made.cover.buttonRadius()), engineFrameAt(at), finish)
	}
	made.strapped(b)
	made.sew(b)
}

// hide is a cushion's leather: dark where it folds, rubbed pale and red
// where it stands proud, and mottled as a hide is.
type hide struct {
	base maths.Light
	over cushion
	// nap is a brushed cloth in place of leather: matt, with light and dark
	// patches where hands have turned the pile.
	nap bool
}

// At is the leather at a place in the cushion's own space.
func (skin hide) At(point maths.Vec) maths.Light {
	over := skin.over
	if over.cover.Camel > 0 {
		point = over.unbent(point)
	}
	if skin.nap {
		return skin.brushed(point)
	}
	mottle := noise.Fractal(over.seed+11, point.X/.16, point.Y/.16, point.Z/.16, 3)
	fine := noise.Fractal(over.seed+12, point.X/.004, point.Y/.004, point.Z/.004, 2)
	drawn := over.drawn(point.X, point.Y)
	seam := math.Exp(-max(0, min(over.wide/2-math.Abs(point.X),
		over.tall/2-math.Abs(point.Y))) / .014)
	wear := over.cover.Wear
	rub := wear * max(0, 1-2.4*drawn) * (1 - .8*seam) * (.55 + .8*mottle +
		1.1*min(1, over.hollow(point.X, point.Y)/.02))
	dirt := (.35 + .65*wear) * min(1, 1.15*drawn*drawn+.55*seam)
	light := skin.base.Scale(1 + .28*mottle + .14*fine)
	pale := maths.RGB(skin.base.R*2.5+.02, skin.base.G*2.7+.012, skin.base.B*2.6+.006)
	light = light.Scale(1 - min(1, max(0, rub)*.6)).Add(pale.Scale(min(1, max(0, rub)*.6)))
	return light.Scale(1 - .78*dirt)
}

// covered gives a cushion's pieces their leather.
func (item vehiclePart) covered(pieces []thing.Thing, index int) {
	cut := *pieces[0].Material
	cut.Name = fmt.Sprintf("%s, cushion %d", cut.Name, index)
	over := item.spec.cushion().sewn()
	cut.Texture = hide{base: cut.Colour, over: over,
		nap: item.finish == showcaseAlcantara}
	pieces[0].Material = &cut
	if over.cover.Piping != nil && over.cover.Welt > 0 {
		// the front seam's piping was drawn straight after the cover
		pieces[1].Material = over.cover.Piping.dyed(pieces[1].Material)
	}
	// the threads were drawn last, one piece for each look
	looks := over.looks()
	over.webbed(pieces, len(looks))
	threads := pieces[len(pieces)-len(looks):]
	for i, look := range looks {
		threads[i].Material = look.dyed(threads[i].Material)
	}
}

// How a nap lies, in metres and shares of its light, picked by eye from
// alcantara in cars: a hand leaves soft strokes, much longer than wide.
const (
	strokeWide, strokeLong = .010, .075
	strokeLean             = .35 // across, for each metre along
	strokeShade            = .16 // lighter or darker, most of the way
	driftWide, driftLong   = .050, .160
	driftShade             = .07
	pileWide, pileLong     = .0009, .0024 // the ends of the fibres
	pileShade              = .16
	napSewn                = .003 // a dip this deep is as dark as one gets
)

// brushed is alcantara at a place: fine pile, stroked one way in soft narrow
// streaks, flattened where people have sat and dark where it is sewn down.
func (skin hide) brushed(point maths.Vec) maths.Light {
	over := skin.over
	across, along := point.X+strokeLean*point.Y, point.Y-strokeLean*point.X
	stroke := noise.Fractal(over.seed+21, across/strokeWide, along/strokeLong,
		point.Z/strokeLong, 2)
	drift := noise.Fractal(over.seed+23, across/driftWide, along/driftLong,
		point.Z/driftLong, 2)
	pile := noise.Fractal(over.seed+22, across/pileWide, along/pileLong,
		point.Z/pileWide, 2)
	drawn := over.drawn(point.X, point.Y)
	sat := min(1, over.hollow(point.X, point.Y)/.03)
	light := 1 + strokeShade*stroke + driftShade*drift + pileShade*pile +
		.30*over.cover.Wear*sat
	sewn := min(1, over.dipped(point.X, point.Y)/napSewn)
	return skin.base.Scale(light * (1 - .60*drawn*drawn) * (1 - .45*sewn*sewn))
}
