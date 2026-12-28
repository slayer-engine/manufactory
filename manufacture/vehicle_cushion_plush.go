package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// A padded cover is one that asks for something a settee's does not: how
// plush it is, a camel's back, a quilt or a row of stitches. Its mesh is laid
// along its own pleats, and its folds are round where a settee's are sharp.
const (
	paddedHalf = .5    // how plush a cover is that does not say
	paddedStep = .0040 // metres between a plain cover's places
	quiltStep  = .0020 // and a stitched one's, for a dip 8 mm wide
	pleatStep  = .0024 // and a buttoned one's, on a puff's crest
	paddedMost = 1000  // steps across one, for a settee two metres long
	buttonLeft = 2.0   // button widths that must be left between buttons
	buttonLow  = .006  // metres across, the smallest button
	buttonHigh = .060  // and the largest
	domeSquash = .55   // a button's height over its radius
	buttonSunk = .001  // under the cover, that a cloud's button lies
	camelSpan  = .72   // of the half width, that a camel's back rises over
	probeStep  = .0005 // metres either side, to find which way a cover faces
	turnMost   = .48   // of the narrower way, that an edge may turn over in
	turnSteep  = .60   // of the half width at most, given fine steps
	turnWide   = 1.15  // of the crown, that an edge turns over in
	tuftFloor  = .15   // of the depth, that no button is drawn past
	alongWide  = .055  // how fast a pleat rises from its button, squared
	runOut     = .35   // of a pleat's depth, gone where it meets the edge
	slackWide  = .070  // metres across, a loose place in a cover
	puckerNear = .017  // metres from one crease at the seam to the next
	puckerLong = .032  // metres, that such a crease runs in
	cornerRoom = .80   // how near the outline the corner button may come
	cornerMost = 60    // the squarest a corner is made for that
)

// The soft creases that run out from a button over the puffs round it, in
// buttons, picked by eye from deep buttoned leather.
const (
	creaseNear, creaseRise = .04, .14 // where one starts, and is whole
	creaseShort, creaseLay = .55, .60 // the shortest, and how much longer
	creaseThin, creaseFat  = .040, .050
	creaseBow              = .55 // how far one bends, for each button along
	creaseShun             = .11 // how far from a pleat one has died away
	creaseFew              = 2   // from one button over one puff, at least
	creaseMore             = 3.6 // and up to as many more, on a cloud
)

// padding is what being plush comes to, each worked from nought to one.
type padding struct {
	crown  float64 // of the depth, that the face swells over its edge
	broad  float64 // of the crown, that is still rising in the middle
	draw   float64 // of the depth, that a button is drawn in at most
	steep  float64 // of the way between buttons, that it is drawn in at most
	midst  float64 // of a button's depth, that a pleat is halfway along
	reach  float64 // how far a fold goes on falling from its pleat
	soft   float64 // how round the bottom of a fold is
	slack  float64 // metres, that the cover is loose by
	crease float64 // metres, the deepest crease from a button
}

// padded is whether a cover asks for any of the new things.
func (cover vehicleUpholstery) padded() bool {
	return cover.Plush != nil || cover.Camel > 0 || cover.Quilt != nil ||
		cover.Topstitch != nil
}

// plushness is how plush a padded cover is.
func (cover vehicleUpholstery) plushness() float64 {
	if cover.Plush == nil {
		return paddedHalf
	}
	return *cover.Plush
}

// padding is a cover's proportions, from thin foam to a cloud. The ends were
// picked by eye from car seats and from deep buttoned sofas.
func (cover vehicleUpholstery) padding() padding {
	at := cover.plushness()
	return padding{
		crown:  lerp(.14, .58, at),
		broad:  lerp(.03, .32, at),
		draw:   lerp(.20, .66, at),
		steep:  lerp(.10, .46, at),
		midst:  lerp(.35, .60, at),
		reach:  lerp(.16, .50, at),
		soft:   lerp(.020, .045, at),
		slack:  lerp(.0006, .0040, at),
		crease: lerp(.0001, .0048, at),
	}
}

// buttonRadius is half how wide a button is.
func (cover vehicleUpholstery) buttonRadius() float64 {
	if cover.Button == 0 {
		return buttonWide
	}
	return cover.Button / 2
}

// checkPadding refuses a padded cover that cannot be made.
func (made cushion) checkPadding() error {
	cover := made.cover
	switch {
	case cover.Plush != nil && !(*cover.Plush >= 0 && *cover.Plush <= 1):
		return fmt.Errorf("plush is from nought, thin foam, to one, a cloud")
	case cover.Button != 0 &&
		!(cover.Button >= buttonLow && cover.Button <= buttonHigh):
		return fmt.Errorf("a button is from %g to %g m across",
			buttonLow, buttonHigh)
	case !(cover.Camel >= 0 && cover.Camel <= made.tall):
		return fmt.Errorf("a camel's back rises by its own height at most")
	case cover.Quilt != nil && cover.Buttons[0] > 0:
		return fmt.Errorf("a cushion is buttoned or quilted, not both")
	}
	if err := cover.Piping.check(); err != nil {
		return err
	}
	if cover.Quilt != nil {
		if err := cover.Quilt.check(made); err != nil {
			return err
		}
	}
	if cover.Topstitch != nil {
		if err := cover.Topstitch.check(made); err != nil {
			return err
		}
	}
	if len(cover.Straps) > strapMost {
		return fmt.Errorf("a cushion has at most %d straps", strapMost)
	}
	for i, strap := range cover.Straps {
		if err := strap.check(made); err != nil {
			return fmt.Errorf("strap %d: %w", i+1, err)
		}
	}
	return made.checkStitches()
}

// camelRise is how far the top edge has risen at a place across: a hump in
// the middle that falls in one curve to level shoulders.
func (made cushion) camelRise(x float64) float64 {
	out := min(1, math.Abs(x)/(camelSpan*made.wide/2))
	return made.cover.Camel * (1 + math.Cos(math.Pi*out)) / 2
}

// bent is a place on the plain cushion carried up by the camel's back: its
// foot stays, its top rises all the way, and the rows between in proportion.
func (made cushion) bent(p maths.Vec) maths.Vec {
	p.Y += made.camelRise(p.X) * (p.Y/made.tall + .5)
	return p
}

// unbent is where a place on the finished cushion was before it was bent.
func (made cushion) unbent(p maths.Vec) maths.Vec {
	rise := made.camelRise(p.X)
	p.Y = (p.Y - rise/2) / (1 + rise/made.tall)
	return p
}

// turning is how far in from its edge a padded cover turns over, in metres.
func (made cushion) turning() float64 {
	return min(turnWide*made.cover.padding().crown*made.deep,
		turnMost*min(made.wide, made.tall))
}

// eased carries even steps from minus one to one to places across a face:
// even over the middle, and closing up round the turn of the edge.
func (made cushion) eased(at, size float64) float64 {
	turn := min(turnSteep, made.turning()/(size/2))
	flat := 1 - turn
	until := flat / (flat + turn*math.Pi/2) // where the two ways meet evenly
	far := math.Abs(at)
	if far <= until {
		return at / until * flat
	}
	return math.Copysign(flat+
		turn*math.Sin((far-until)/(1-until)*math.Pi/2), at)
}

// corner is how square the outline is. It is a cushion's usual roundness,
// or as much squarer as it takes to hold the button in the corner.
func (made cushion) corner() float64 {
	square := cushionCorner
	if !made.cover.padded() || made.cover.Buttons[0] == 0 {
		return square
	}
	x := 1 - 1/float64(made.cover.Buttons[0])
	y := 1 - 1/float64(made.cover.Buttons[1])
	for square < cornerMost && math.Pow(x, square)+math.Pow(y, square) > cornerRoom {
		square++
	}
	return square
}

// level is how far out a place is, from nought in the middle to one on the
// outline: x and y are in half widths.
func (made cushion) level(x, y float64) float64 {
	return math.Pow(math.Pow(math.Abs(x), made.square)+
		math.Pow(math.Abs(y), made.square), 1/made.square)
}

// widest is how far out the outline is one way at a place the other way,
// both in half widths.
func (made cushion) widest(at float64) float64 {
	return math.Pow(max(0, 1-math.Pow(math.Abs(at), made.square)), 1/made.square)
}

// spread is a padded cover at u and v, each from minus one to one.
func (made cushion) spread(u, v float64) maths.Vec {
	in := 1.
	if ring := max(math.Abs(u), math.Abs(v)); ring > 0 {
		in = ring / made.level(u, v)
	}
	return made.laid(made.wide/2*u*in, made.tall/2*v*in)
}

// laid is a padded cover over a place on the unbent face, in metres. A place
// past the outline is brought back to it.
func (made cushion) laid(x, y float64) maths.Vec {
	if out := made.level(2*x/made.wide, 2*y/made.tall); out > 1 {
		x, y = x/out, y/out
	}
	return made.bent(maths.V(x, y, made.risen(x, y)))
}

// facing is the way a padded cover faces over a place on the unbent face.
func (made cushion) facing(x, y, probe float64) maths.Vec {
	across := made.laid(x+probe, y).Sub(made.laid(x-probe, y))
	up := made.laid(x, y+probe).Sub(made.laid(x, y-probe))
	return across.Cross(up).Unit()
}

// risen is how high a padded cover stands over its back.
func (made cushion) risen(x, y float64) float64 {
	pad, turn := made.cover.padding(), made.turning()
	u, v := 2*x/made.wide, 2*y/made.tall
	inX := max(0, made.widest(v)-math.Abs(u)) * made.wide / 2
	inY := max(0, made.widest(u)-math.Abs(v)) * made.tall / 2
	// each edge turns over by itself, so a corner has no mitre
	round := func(in float64) float64 {
		short := 1 - min(1, in/turn)
		return math.Sqrt(max(0, 1-short*short))
	}
	swell := round(inX) * round(inY)
	crown := pad.crown * made.deep
	broad := 1 - pad.broad + pad.broad*math.Sqrt(max(0, (1-u*u)*(1-v*v)))
	height := made.deep - crown + crown*swell*broad

	// each edge has its own puckers, and they fade before they meet
	pucker := func(along, in float64, seed uint64) float64 {
		return noise.Fractal(made.seed+seed, along/puckerNear, in/.09, 3.7, 2) *
			math.Exp(-in/puckerLong)
	}
	loose := noise.Fractal(made.seed+6, x/slackWide, y/slackWide, 1.3, 3)
	height += swell * pad.slack * (pucker(x, inY, 5) + pucker(y, inX, 7) + loose)
	height -= swell * (made.hollow(x, y) + made.creased(x, y))
	height -= swell * made.tufted(x, y) * made.tuftDepth(height)
	return height - swell*made.dipped(x, y)
}

// tuftDepth is how far under a crest a button is drawn, where the cover
// would stand at a height: never past the back, and in keeping with how far
// apart the buttons are.
func (made cushion) tuftDepth(height float64) float64 {
	if made.cover.Buttons[0] == 0 {
		return 0
	}
	pad := made.cover.padding()
	apart := min(made.wide/float64(made.cover.Buttons[0]),
		made.tall/float64(made.cover.Buttons[1]))
	return max(0, min(pad.draw*(height-tuftFloor*made.deep), pad.steep*apart))
}

// tuftPlace is where a place is among the buttons.
type tuftPlace struct {
	p, q float64 // a button is where both are whole
	a, b float64 // how far off the nearest pleat of each way
	past float64 // how far out past the outermost buttons
}

// among is where a place is among the buttons. Between buttons the pleats
// cross; past the outermost they run straight out to the edge, as an
// upholsterer folds them.
func (made cushion) among(x, y float64) tuftPlace {
	across := float64(made.cover.Buttons[0])
	up := float64(made.cover.Buttons[1])
	u, v := (x/made.wide+.5)*across, (y/made.tall+.5)*up
	nearU, nearV := clamp(u, .5, across-.5), clamp(v, .5, up-.5)
	pastU, pastV := math.Abs(u-nearU), math.Abs(v-nearV)
	// nought beside either pleat, and with no ridge between them
	corner := 2 * pastU * pastV / max(1e-12, pastU+pastV)
	p, q := nearU-.5+(nearV-.5), nearU-.5-(nearV-.5)
	return tuftPlace{
		p: u - .5 + (v - .5), q: u - .5 - (v - .5),
		a:    math.Abs(p-math.Round(p)) + corner,
		b:    math.Abs(q-math.Round(q)) + corner,
		past: math.Hypot(pastU, pastV),
	}
}

// tufted is how far a padded cover is pulled in, from nought on a puff's
// crest to one under a button.
func (made cushion) tufted(x, y float64) float64 {
	if made.cover.Buttons[0] == 0 {
		return 0
	}
	pad, at := made.cover.padding(), made.among(x, y)
	fold := (1 - pad.pleat(at.a, at.b+at.past)) * (1 - pad.pleat(at.b, at.a+at.past))
	return (1 - fold) * (1 - runOut*eases(2*at.past))
}

// pleat is how deep one fold is at a way off it and a way along it from the
// nearest button, both in buttons.
func (pad padding) pleat(off, along float64) float64 {
	floor := pad.midst + (1-pad.midst)*math.Exp(-along*along/alongWide)
	round := min(1, (math.Hypot(off, pad.soft)-pad.soft)/pad.reach)
	// the side of a puff is a quarter round
	return floor * (1 - math.Sqrt(max(0, round*(2-round))))
}

// eases goes from nought to one, level at both ends.
func eases(at float64) float64 {
	at = clamp(at, 0, 1)
	return at * at * (3 - 2*at)
}

// creased is how deep the soft creases are at a place on a buttoned cover, in
// metres. They run out from every button over the puffs round it, die away
// before a pleat, and no two are alike.
func (made cushion) creased(x, y float64) float64 {
	if made.cover.Buttons[0] == 0 {
		return 0
	}
	at := made.among(x, y)
	shun := eases(at.a/creaseShun) * eases(at.b/creaseShun)
	if shun == 0 {
		return 0
	}
	deep, p, q := 0., math.Floor(at.p), math.Floor(at.q)
	for side := range 4 {
		m, n := p+float64(side&1), q+float64(side>>1)
		u, v := (m+n+1)/2, (m-n+1)/2
		if u < .4 || v < .4 || u > float64(made.cover.Buttons[0])-.4 ||
			v > float64(made.cover.Buttons[1])-.4 {
			continue // there is no button past the outermost
		}
		number := (int64(m)*4096+int64(n))*4 + int64(side)
		offP, offQ := math.Abs(at.p-m), math.Abs(at.q-n)
		deep += eases(offP/creaseShun) * eases(offQ/creaseShun) *
			made.fan(number, math.Hypot(offP, offQ), math.Atan2(offQ, offP))
	}
	return shun * deep * made.cover.padding().crease
}

// fan is how deep one button's creases over one puff are, as a share of the
// deepest, at a distance from it and a turn between its two pleats.
func (made cushion) fan(number int64, far, turn float64) float64 {
	chance := func(what int64) float64 {
		return noise.Hash2(made.seed+31, number, what)
	}
	many := creaseFew + int(creaseMore*made.cover.plushness()*chance(0))
	deep := 0.
	for i := range many {
		one := int64(i) * 8
		way := (float64(i) + .2 + .6*chance(one+1)) / float64(many) * math.Pi / 2
		way += creaseBow * (2*chance(one+2) - 1) * far
		wide := creaseThin + creaseFat*chance(one+3)
		long := creaseShort + creaseLay*chance(one+4)
		off := far * (turn - way) / wide
		// a crease lifts a soft lip on either side of it
		deep += (.35 + .65*chance(one+5)) * (1 - off*off) * math.Exp(-off*off) *
			eases((far-creaseNear)/creaseRise) * (1 - eases(far/long))
	}
	return deep
}

// buttonLift is how far over the cover a button's foot is: proud of thin
// foam, and right under a cloud, whose puffs close over it.
func (made cushion) buttonLift() float64 {
	under := domeSquash*made.cover.buttonRadius() + buttonSunk
	return lerp(buttonProud, -under, made.cover.plushness())
}

// step is how far apart the places of a cover on a straight grid are, in
// metres. A pleated one has its own.
func (made cushion) step() float64 {
	switch {
	case made.cover.Quilt != nil || made.cover.Topstitch != nil:
		return quiltStep
	case made.cover.Buttons[0] > 0:
		return tuftStep
	case made.cover.padded():
		return paddedStep
	}
	return cushionStep
}
