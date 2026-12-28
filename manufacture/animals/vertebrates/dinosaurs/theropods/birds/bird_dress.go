package birds

import (
	"math"
	"strings"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A dressed bird is one drawn to be seen close: its skin is covered feather
// by feather, every flight feather and covert has a shaft and barbs, and its
// head may be bare. A row asks for it with a contour figure, the length of
// its back's feathers; a row without one is drawn as it always was.

// How a dressed bird's neck fills out with feathers, as shares; picked.
const (
	birdRuffAt      = .60                   // where up the neck the feathers end
	birdRuffRing    = birdNeckRings * 3 / 5 // the same, in rings
	birdNeckFull    = .68                   // the feathered neck's half thickness at the chest
	birdRuffFull    = 1.22
	birdNakedNeck   = 1.02
	birdSkinSmooth  = 90  // passes that ease the breast into the neck
	birdNeckSmooth  = 700 // the same for a neck feathered to the skull
	birdRuffRows    = 7
	birdRowStep     = .34 // from one row to the next, of a feather's length
	birdQuillHalf   = .30 // a contour feather's half width, of its length
	birdQuillBeside = 1.15
)

// dressedOf is whether the bird's row asks for it to be drawn feather by
// feather.
func (body *birdBody) dressedOf() bool { return body.measures.contour > 0 }

// dressedRings are the outline's rings from the tail to the skull, the neck
// filled out as far as its ruff and naked past it.
func (body *birdBody) dressedRings() []birdRing {
	m := body.measures
	rings := body.outlineRings()
	rings = rings[:len(rings)-birdHeadRings]
	first := birdTrunkRings + birdJoinRings
	base := birdNeckFull * m.width / 2
	top := birdNeckTop * birdSkullWide * m.head
	for i := first; i < len(rings); i++ {
		share := float64(i-first) / birdNeckRings
		naked := birdNakedNeck * top
		radius := naked
		if body.feathered() {
			chest, skull := body.neckEnds()
			radius = birdWay(chest*m.width/2, skull*m.head, share)
		} else if share < birdRuffAt+.08 {
			t := math.Min(share/birdRuffAt, 1)
			t = t * t * (3 - 2*t)
			radius = base + (birdRuffFull*top-base)*t
			if over := share - birdRuffAt; over > 0 {
				radius += (naked - radius) * over / .08
			}
		}
		rings[i].wide, rings[i].high = radius, 1.08*radius
	}
	for i := birdTrunkRings; i < first; i++ {
		t := float64(i-birdTrunkRings+1) / (birdJoinRings + 1)
		from, to := rings[birdTrunkRings-1], rings[first]
		rings[i].wide = from.wide + (to.wide-from.wide)*t
		rings[i].high = from.high + (to.high-from.high)*t
	}
	return rings
}

// dressedSkin is the posed skin under the feathers.
func (body *birdBody) dressedSkin(frames []skeleton.Frame) birdHide {
	rings := body.dressedRings()
	posed := make([][]maths.Vec, len(rings))
	for i, ring := range rings {
		before, after := rings[max(i-1, 0)], rings[min(i+1, len(rings)-1)]
		along := after.centre.Sub(before.centre).Unit()
		side := along.Cross(birdUp).Unit()
		normal := side.Cross(along).Unit()
		posed[i] = make([]maths.Vec, birdOutlineSides)
		for k := range posed[i] {
			angle := 2 * math.Pi * float64(k) / birdOutlineSides
			rest := ring.centre.Add(side.Scale(ring.wide * math.Cos(angle))).
				Add(normal.Scale(ring.high * math.Sin(angle)))
			posed[i][k] = skeleton.Carry(rest, frames, ring.held)
		}
	}
	ruff := birdTrunkRings + birdJoinRings + birdRuffRing
	passes := birdSkinSmooth
	if body.feathered() {
		ruff, passes = len(posed)-1, birdNeckSmooth
	}
	for pass := 0; pass < passes; pass++ {
		was := make([][]maths.Vec, len(posed))
		copy(was, posed)
		for i := birdTrunkRings / 2; i < ruff; i++ {
			eased := make([]maths.Vec, birdOutlineSides)
			for k := range eased {
				eased[k] = was[i][k].Scale(.5).Add(was[i-1][k].
					Add(was[i+1][k]).Scale(.25))
			}
			posed[i] = eased
		}
	}
	return newBirdHide(posed)
}

// birdDresser lays feathers on a bird: the sheet they gather in, the colour
// of each, and the seed their differences come from.
type birdDresser struct {
	body  *birdBody
	sheet birdSheet
	paint birdVanePaint
	// under are the hides beside the body that feathers were laid on, drawn
	// under them so that no gap between two feathers is a hole.
	under []birdUnder
	// opened is whether the right wing is held open
	opened bool
}

// birdUnder is a hide drawn under its feathers, and its colour.
type birdUnder struct {
	hide   birdHide
	colour maths.Light
}

// numbered adds a feather's colours to the paint and gives its number.
func (dress *birdDresser) numbered(vane birdVaneColour) int {
	dress.paint.vanes = append(dress.paint.vanes, vane)
	return len(dress.paint.vanes) - 1
}

// chance is a number from nought to one, the same for a seed, a row, a place
// and a use.
func (dress *birdDresser) chance(row, place, use int) float64 {
	return noise.Hash3(dress.paint.seed, int64(row), int64(place), int64(use))
}

// birdCoat is a patch of a hide to cover: from one ring up to another, with
// feathers as long as long gives at a ring and side.
type birdCoat struct {
	from, to       float64
	row            int
	stand, rise    float64
	long           func(ring, side float64) float64
	colour, fringe func(ring, side float64) maths.Light
	edge           float64
	// slim is the share of its usual width a feather keeps; nought is all
	slim float64
	// slims is the same share where it changes up the coat; nil is no change
	slims func(ring float64) float64
	// wild is how much more than usual one feather differs from the next
	wild float64
	// bare is where no feather is rooted; nil is nowhere
	bare func(ring, side float64) bool
	// mark is what is drawn on the feather there; nil is nothing
	mark func(ring, side float64) *birdVaneMark
	// flat is how much of its arch a feather lacks; nought is none
	flat float64
}

// cover lays rows of feathers over the coat, the rearmost first, each row
// set half a feather across from the last as tiles are.
func (dress *birdDresser) cover(hide birdHide, coat birdCoat) {
	sides := float64(len(hide.rings[0]))
	ring, row := coat.from, coat.row
	for ring < coat.to {
		place, side := 0, .5*float64(row%2)
		round := 0.0
		for round < sides {
			long := coat.long(ring, side)
			half := birdQuillHalf * long
			if coat.slim > 0 {
				half *= coat.slim
			}
			if coat.slims != nil {
				half *= coat.slims(ring)
			}
			step := birdQuillBeside * half / hide.spacing(ring, side)
			one := func(use int) float64 {
				return (1 + coat.wild) *
					(dress.chance(row, place, use) - .5)
			}
			// a root a whole ring before the first is off the hide
			root := math.Max(ring+1.6*one(1), -.99)
			at := side + .5*step*one(2)
			grown := long * (1 + .22*one(3))
			if coat.bare != nil && coat.bare(root, at) {
				side += step
				round += step
				place++
				continue
			}
			vane := birdVaneColour{
				vane: coat.colour(ring, side), edge: coat.fringe(ring, side),
				under: coat.colour(ring, side), fringe: coat.edge,
				long: grown, half: half}
			if coat.mark != nil {
				vane.mark = coat.mark(ring, side)
			}
			number := dress.numbered(vane)
			dress.sheet.lay(hide, birdQuill{ring: root, side: at,
				long: grown, half: half * (1 + .15*one(4)),
				stand: coat.stand * (1 + .5*one(5)), lean: .22 * one(6),
				rise:   coat.rise * (1 + .6*one(8)),
				number: number, ruffling: .25 * one(7), flat: coat.flat})
			side += step
			round += step
			place++
		}
		next := ring + .5
		for next < coat.to && hide.climb(ring, next) <
			birdRowStep*coat.long(ring, 0) {
			next += .5
		}
		ring = next
		row++
	}
}

// birdWay is a mix of a and b, t from the one to the other, held at the ends
// and eased between.
func birdWay(a, b, t float64) float64 {
	t = math.Min(math.Max(t, 0), 1)
	return a + (b-a)*t*t*(3-2*t)
}

// bodyCoat covers the trunk and the neck up to the ruff, and the ruff.
func (dress *birdDresser) bodyCoat(hide birdHide) {
	body := dress.body
	contour := body.measures.contour * body.measures.length
	back, belly, neck := body.colour("back"), body.colour("belly"),
		body.colour("neck")
	pale := body.colour("wing").Scale(2.4)
	neckFrom := float64(birdTrunkRings + birdJoinRings)
	ruff := neckFrom + body.ruffAt()*birdNeckRings
	above := func(side float64) float64 {
		return .5 + .5*math.Sin(2*math.Pi*side/birdOutlineSides)
	}
	colour := func(ring, side float64) maths.Light {
		up := above(side)
		mixed := belly.Scale(1 - up).Add(back.Scale(up))
		t := birdWay(0, 1, (ring-neckFrom+10)/30)
		return mixed.Scale(1 - t).Add(neck.Scale(t))
	}
	fringe := func(ring, side float64) maths.Light {
		up := above(side) * (1 - birdWay(0, 1, (ring-neckFrom)/20))
		return colour(ring, side).Scale(1 - up).Add(pale.Scale(up))
	}
	long := func(ring, side float64) float64 {
		size := birdWay(1, .62, (ring-20)/(neckFrom-20))
		return contour * birdWay(size, .60, (ring-neckFrom)/(ruff-neckFrom))
	}
	dress.cover(hide, birdCoat{from: 3, to: ruff - 5, stand: .07,
		rise: .0008, long: long, colour: colour, fringe: fringe, edge: .10})
	if body.feathered() {
		return
	}
	for i := 0; i < birdRuffRows; i++ {
		share := float64(i) / (birdRuffRows - 1)
		dress.cover(hide, birdCoat{from: ruff - 7 + 2*float64(i),
			to: ruff - 7 + 2*float64(i) + .4, row: 100 + i, slim: .50,
			wild:  .9,
			stand: birdWay(.16, .30, share), rise: .001,
			long: func(_, side float64) float64 {
				return contour * birdWay(.50, .56, above(side))
			}, colour: func(_, _ float64) maths.Light { return neck },
			fringe: func(_, _ float64) maths.Light {
				return neck.Scale(1.6)
			}, edge: .10})
	}
}

// legCoat covers each thigh and shank down to the heel.
func (dress *birdDresser) legCoat(frames []skeleton.Frame) {
	const rings, sides, bareFrom = 40, 24, .86
	body := dress.body
	m := body.measures
	for _, side := range birdSides {
		end := func(name string, tail bool) maths.Vec {
			i, _ := body.bones.Find(name + side.name)
			bone := body.bones.Bone(i)
			if tail {
				return frames[i].Apply(bone.Tail())
			}
			return frames[i].Apply(bone.Head())
		}
		hip, knee := end("femur-", false), end("femur-", true)
		heel := end("tibiotarsus-", true)
		low := knee.Add(heel.Sub(knee).Scale(bareFrom))
		rows := make([][]maths.Vec, rings)
		for i := range rows {
			t := float64(i) / (rings - 1)
			// a curve from the heel past the knee to the hip
			a := low.Add(knee.Sub(low).Scale(t))
			b := knee.Add(hip.Sub(knee).Scale(t))
			middle := a.Add(b.Sub(a).Scale(t))
			way := knee.Sub(low).Scale(1 - t).Add(hip.Sub(knee).Scale(t)).Unit()
			normal := birdAcross.Cross(way).Unit()
			radius := m.width * birdWay(.055, .30, t/.8)
			rows[i] = make([]maths.Vec, sides)
			for k := range rows[i] {
				angle := 2 * math.Pi * float64(k) / sides
				rows[i][k] = middle.Add(birdAcross.Scale(.8 * radius *
					math.Cos(angle))).Add(normal.Scale(radius *
					math.Sin(angle)))
			}
		}
		hide := newBirdHide(rows)
		belly := body.colour("belly")
		dress.under = append(dress.under, birdUnder{hide, belly})
		same := func(_, _ float64) maths.Light { return belly }
		dress.cover(hide, birdCoat{from: 1, to: rings - 1, row: 200,
			stand: .10, rise: .0006, long: func(ring, _ float64) float64 {
				return m.contour * m.length * birdWay(.48, .8, ring/rings)
			}, colour: same, fringe: func(_, _ float64) maths.Light {
				return belly.Scale(1.5)
			}, edge: .10})
	}
}

// wingCoat draws every feather hung on the bones.
func (dress *birdDresser) wingCoat(frames []skeleton.Frame, shut bool) {
	body := dress.body
	silver := maths.RGB(.30, .29, .28)
	pale := body.colour("wing").Scale(2.6)
	for _, feather := range body.feathers {
		folded := shut
		if dress.opened && feather.sign > 0 && birdOnWing(feather.group) {
			folded = false
		}
		blade := body.forms[feather.name].(birdVane)
		if folded && birdUnderShell(feather.group) {
			continue
		}
		if feather.group == birdUpperCovert ||
			feather.group == birdUnderCovert {
			blade.width *= birdTailCovertSlim
		}
		bone, _ := body.bones.Find(feather.name)
		vane := body.colour(birdRegionOf(feather.group))
		coat := birdVaneColour{vane: vane, edge: pale, under: vane,
			fringe: .13, long: blade.tip.Sub(blade.root).Len(),
			half: blade.width / 2}
		fingered := false
		switch feather.group {
		case birdPrimary, birdSecondary:
			coat.under, coat.fringe = silver, .05
			if folded {
				coat.under, coat.fringe = vane, .10
			}
			fingered = feather.group == birdPrimary && feather.share > .40
		case birdRectrix:
			coat.under, coat.fringe = silver.Scale(.7), .04
		}
		if body.species.parrot() {
			if dress.hiddenWhenShut(feather) {
				continue
			}
			if feather.group == birdRectrix {
				blade = body.roofed(blade, feather.share)
			}
			coat = dress.parrotFlight(feather, coat.long, coat.half)
		}
		dress.sheet.vane(blade, frames[bone], dress.numbered(coat),
			fingered)
	}
}

// dressed is the bird covered feather by feather, carried by frames.
func (body *birdBody) dressed(frames []skeleton.Frame, stance string,
	at maths.Subspace) ([]thing.Thing, maths.Box, error) {
	seed := uint64(body.from.Draw(3, 0, 0) * (1 << 52))
	hide := body.dressedSkin(frames)
	dress := &birdDresser{body: body, paint: birdVanePaint{seed: seed},
		opened: stance == WingOpened}
	dress.sheet.far = body.far
	if body.species.parrot() {
		var skull [][]maths.Vec
		hide, skull = body.parrotSkin(frames)
		dress.parrotCoat(hide, skull)
		dress.trouserCoat(frames)
	} else {
		dress.bodyCoat(hide)
		dress.legCoat(frames)
	}
	dress.wingCoat(frames, stance != Gliding)
	if body.species.parrot() {
		dress.tailCoat(frames)
	}
	if stance != Gliding && body.species.parrot() {
		dress.shutCoat(frames)
	} else if stance != Gliding {
		dress.foldCoat(frames)
	}
	if dress.opened {
		dress.armCoat(frames)
	}
	skull, _ := body.bones.Find("cranium")
	head := body.bareHead
	if body.species.parrot() {
		head = body.parrotHead
	} else if body.feathered() {
		dress.headCoat(frames[skull])
		head = body.shoeHead
	}
	points, faces := birdTube(hide.rings)
	rest := make([]maths.Vec, len(points))
	for i := range rest {
		rest[i] = maths.V(float64(i/birdOutlineSides), points[i].X*20,
			points[i].Y*20)
	}
	skin, err := mesh.NewWithRestPoints(points, rest, faces,
		geometry.UnitNormals(points, faces), true)
	if err != nil {
		return nil, maths.Box{}, err
	}
	coat, err := mesh.NewWithRestPoints(dress.sheet.points,
		dress.sheet.places, dress.sheet.faces,
		geometry.UnitNormals(dress.sheet.points, dress.sheet.faces), true)
	if err != nil {
		return nil, maths.Box{}, err
	}
	down := body.colour("neck")
	if body.species.parrot() { // its down is dark, as its feathers' rims are
		down = body.colour("face").Scale(.45)
	}
	parts := []thing.Thing{
		{Shape: skin, Material: &thing.Material{Name: body.species.Name +
			" skin", Colour: body.colour("neck"), Texture: birdNeckPaint{
			seed: seed, down: down,
			skin: body.colour("crown"), feathered: body.feathered()}},
			Motion: thing.Still(at)},
		{Shape: coat, Material: &thing.Material{Name: body.species.Name +
			" feathers", Gloss: .16, Satin: .62, Colour: body.colour("back"), Texture: dress.paint},
			Motion: thing.Still(at)},
	}
	for _, under := range dress.under {
		corners, sides := birdTube(under.hide.rings)
		shell, err := mesh.New(corners, sides,
			geometry.UnitNormals(corners, sides), true)
		if err != nil {
			return nil, maths.Box{}, err
		}
		parts = append(parts, thing.Thing{Shape: shell,
			Material: &thing.Material{Name: body.species.Name + " down",
				Colour: under.colour, Gloss: .06, Satin: .85}, Motion: thing.Still(at)})
	}
	headParts, headPoints, err := head(frames[skull], seed, at)
	if err != nil {
		return nil, maths.Box{}, err
	}
	bare := append(append(append(body.legPieces(),
		body.scutePieces()...), body.clawPieces()...),
		body.webPieces()...)
	if body.species.parrot() {
		bare = body.parrotClaws()
		skin, sides := body.parrotFeet(frames)
		feet, err := mesh.New(skin, sides, geometry.UnitNormals(skin, sides), true)
		if err != nil {
			return nil, maths.Box{}, err
		}
		material := body.material("feet")
		material.Gloss, material.Satin = .15, .6
		parts = append(parts, thing.Thing{Shape: feet, Material: material,
			Motion: thing.Still(at)})
		points = append(points, skin...)
	}
	pieces := []birdPiece{}
	for _, piece := range bare {
		if !strings.HasPrefix(piece.bone, "femur-") {
			pieces = append(pieces, piece)
		}
	}
	legs, box, err := body.things(pieces, frames, at)
	if err != nil {
		return nil, maths.Box{}, err
	}
	box = geometry.GrowBox(box, points)
	box = geometry.GrowBox(box, dress.sheet.points)
	box = geometry.GrowBox(box, headPoints)
	return append(append(parts, headParts...), legs...), box, nil
}

// birdNeckPaint colours the skin under the feathers by ring: down as far as
// the ruff, naked skin past it.
type birdNeckPaint struct {
	seed       uint64
	down, skin maths.Light
	feathered  bool
}

// At is the colour at p, whose x is the ring.
func (paint birdNeckPaint) At(p maths.Vec) maths.Light {
	if paint.feathered || p.X < birdTrunkRings+birdJoinRings+birdRuffRing {
		return paint.down
	}
	return paint.skin.Scale(.62 + .2*noise.Gradient(paint.seed, p.X*.5, p.Y,
		p.Z))
}
