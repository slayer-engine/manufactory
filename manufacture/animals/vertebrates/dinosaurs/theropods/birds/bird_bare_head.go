package birds

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The naked head of a vulture: folded skin over the skull and the bill's
// base, a brow, a lidded eye, a nostril, the line of the mouth, and a bill
// whose upper half hooks down over the lower.
//
// It is drawn in the head's own lengths: x forward from the condyle, one at
// the bill's root, y up from the neck's line and z to the right. Every
// station is picked by eye from how the bird is seen from the side.

// birdProfilePoint is a section of the head: where it is, the height of its
// crown line and its throat line, and its half width.
type birdProfilePoint struct{ x, top, low, wide float64 }

var birdBareHead = []birdProfilePoint{
	{-.16, .17, -.27, .20},
	{0, .29, -.32, .245},
	{.18, .385, -.33, .285},
	{.38, .425, -.325, .300},
	{.56, .410, -.310, .285},
	{.74, .345, -.290, .240},
	{.92, .275, -.265, .185},
	{1.06, .258, -.240, .152},
	{1.20, .268, -.215, .135},
	{1.33, .262, -.192, .120},
	{1.42, .225, -.165, .098},
}

// birdBillPoint is a section of a half of the bill: a point of its upper
// line, the point of its lower line facing it, and its half width.
type birdBillPoint struct{ topX, topY, lowX, lowY, wide float64 }

var (
	birdHookUpper = []birdBillPoint{
		{1.34, .225, 1.34, -.035, .104},
		{1.46, .238, 1.45, -.040, .100},
		{1.57, .212, 1.53, -.055, .089},
		{1.655, .145, 1.59, -.080, .073},
		{1.708, .045, 1.632, -.112, .053},
		{1.722, -.070, 1.665, -.155, .032},
		{1.708, -.190, 1.698, -.196, .006},
	}
	birdHookLower = []birdBillPoint{
		{1.30, -.055, 1.30, -.190, .100},
		{1.42, -.052, 1.42, -.176, .088},
		{1.52, -.066, 1.51, -.160, .070},
		{1.60, -.094, 1.59, -.146, .045},
		{1.635, -.122, 1.632, -.130, .010},
	}
)

// Where the head's features are, in head lengths; picked.
var (
	birdEyeSpot     = maths.V(.66, .115, 0)
	birdNostrilSpot = maths.V(1.24, .125, 0)
)

const (
	birdBareEye    = .078 // the eye's radius
	birdBareRings  = 220
	birdBareSides  = 160
	birdBillRings  = 40
	birdBillSides  = 40
	birdWartCount  = 46
	birdHookLength = .722 // the length the bill's stations were drawn to
)

// birdHump is a smooth bump of one at nought, gone by about two widths.
func birdHump(away, width float64) float64 {
	return math.Exp(-(away * away) / (width * width))
}

// birdMouthLine is the height of the line of the mouth at x.
func birdMouthLine(x float64) float64 { return -.135 + .15*(x-.80) }

// birdWart is one small pale swelling of the skin before and under the eye.
type birdWart struct {
	at   maths.Vec
	size float64
}

// birdWarts are the head's warts, the same count on either side, placed by
// seed in a patch before and below the eye.
func birdWarts(seed uint64) []birdWart {
	warts := []birdWart{}
	for i := 0; i < birdWartCount; i++ {
		x := .50 + .42*noise.Hash2(seed, int64(i), 11)
		y := -.17 + .22*noise.Hash2(seed, int64(i), 12)
		size := .010 + .012*noise.Hash2(seed, int64(i), 13)
		if math.Hypot(x-birdEyeSpot.X, y-birdEyeSpot.Y) < .13 {
			continue
		}
		warts = append(warts, birdWart{at: maths.V(x, y, 0), size: size})
	}
	return warts
}

// birdSkinFolds is how far the skin at p stands out from the plain shape of
// the head, in head lengths.
func birdSkinFolds(seed uint64, p maths.Vec, warts []birdWart) float64 {
	eye := math.Hypot(p.X-birdEyeSpot.X, p.Y-birdEyeSpot.Y)
	side := math.Min(1, math.Abs(p.Z)/.10)
	out := side * (-.040*birdHump(eye, .135) + .034*birdHump(eye-.108, .020) -
		.010*birdHump(eye-.150, .014))
	brow := math.Hypot((p.X-.70)/.20, (p.Y-.255)/.040)
	out += .026 * side * birdHump(brow, 1)
	// the skin gathers in folds across the nape and the throat
	wander := .035 * noise.Gradient(seed, p.X*5, p.Y*5, p.Z*5)
	nape := math.Min(math.Max((.46-p.X)/.40, 0), 1)
	out += .010 * nape * (.7 + wander*14) *
		math.Sin((p.X+.45*p.Y+1.7*wander)*58)
	crown := math.Min(math.Max((p.Y-.20)/.12, 0), 1) * birdHump(p.X-.52, .30)
	out += .003 * crown * math.Sin((p.X+1.8*wander)*70)
	out += .006 * noise.Gradient(seed+2, p.X*26, p.Y*26, p.Z*26)
	if p.X > .78 {
		ease := math.Min(1, (p.X-.78)/.12)
		out -= .026 * ease * side * birdHump(p.Y-birdMouthLine(p.X), .013)
	}
	nostril := math.Hypot((p.X-birdNostrilSpot.X)/.075,
		(p.Y-birdNostrilSpot.Y)/.034)
	out -= .070 * side * birdHump(nostril, .8)
	out += .012 * side * birdHump(nostril-1.35, .3)
	for _, wart := range warts {
		away := math.Hypot(p.X-wart.at.X, p.Y-wart.at.Y)
		if away < 3*wart.size {
			out += .75 * wart.size * side * birdHump(away, wart.size*.8)
		}
	}
	return out
}

// birdBareSection is the head's section at x, eased through the stations.
func birdBareSection(x float64) birdProfilePoint {
	return birdSectionOf(birdBareHead, x)
}

// birdTube is a closed skin over rings of points and a middle at each end,
// its faces turned outward whichever way round the rings were given: a left
// wing is a right one seen in a mirror.
func birdTube(rings [][]maths.Vec) ([]maths.Vec, [][3]int) {
	n := len(rings[0])
	points, faces := []maths.Vec{}, [][3]int{}
	for r, ring := range rings {
		points = append(points, ring...)
		for k := 0; k < n && r+1 < len(rings); k++ {
			a, b := r*n+k, r*n+(k+1)%n
			faces = append(faces, [3]int{a, a + n, b}, [3]int{b, a + n, b + n})
		}
	}
	back, front := len(points), len(points)+1
	last := (len(rings) - 1) * n
	points = append(points, birdMiddle(rings[0]),
		birdMiddle(rings[len(rings)-1]))
	for k := 0; k < n; k++ {
		faces = append(faces, [3]int{back, k, (k + 1) % n},
			[3]int{front, last + (k+1)%n, last + k})
	}
	volume := 0.0
	for _, f := range faces {
		volume += points[f[0]].Sub(points[back]).Dot(points[f[1]].
			Sub(points[back]).Cross(points[f[2]].Sub(points[back])))
	}
	if volume < 0 {
		for i, f := range faces {
			faces[i] = [3]int{f[0], f[2], f[1]}
		}
	}
	return points, faces
}

// birdBareSkin is the head's skin in head lengths, folds and all.
func birdBareSkin(seed uint64) ([]maths.Vec, [][3]int) {
	rings := [][]maths.Vec{}
	first, last := birdBareHead[0].x, birdBareHead[len(birdBareHead)-1].x
	for i := 0; i <= birdBareRings; i++ {
		x := first + (last-first)*float64(i)/birdBareRings
		s := birdBareSection(x)
		ring := make([]maths.Vec, birdBareSides)
		for k := range ring {
			angle := 2 * math.Pi * float64(k) / birdBareSides
			ring[k] = maths.V(x, (s.top+s.low)/2+(s.top-s.low)/2*
				math.Sin(angle), s.wide*math.Cos(angle))
		}
		rings = append(rings, ring)
	}
	points, faces := birdTube(rings)
	normals := geometry.UnitNormals(points, faces)
	warts := birdWarts(seed)
	folded := make([]maths.Vec, len(points))
	for i, p := range points {
		folded[i] = p.Add(normals[i].Scale(birdSkinFolds(seed, p, warts)))
	}
	return folded, faces
}

// birdHornSkin is a half of the bill in head lengths, through its stations.
func birdHornSkin(table []birdBillPoint) ([]maths.Vec, [][3]int) {
	rings := [][]maths.Vec{}
	last := len(table) - 1
	for i := 0; i <= birdBillRings; i++ {
		place := float64(i) / birdBillRings * float64(last)
		j := min(int(place), last-1)
		t := place - float64(j)
		p, a, b, q := table[max(j-1, 0)], table[j], table[j+1],
			table[min(j+2, last)]
		top := maths.V(birdCurve(p.topX, a.topX, b.topX, q.topX, t),
			birdCurve(p.topY, a.topY, b.topY, q.topY, t), 0)
		low := maths.V(birdCurve(p.lowX, a.lowX, b.lowX, q.lowX, t),
			birdCurve(p.lowY, a.lowY, b.lowY, q.lowY, t), 0)
		wide := math.Max(birdCurve(p.wide, a.wide, b.wide, q.wide, t), .003)
		middle, half := top.Add(low).Scale(.5), top.Sub(low).Scale(.5)
		ring := make([]maths.Vec, birdBillSides)
		for k := range ring {
			angle := 2 * math.Pi * float64(k) / birdBillSides
			ring[k] = middle.Add(half.Scale(math.Sin(angle))).
				Add(birdAcross.Scale(wide * math.Cos(angle)))
		}
		rings = append(rings, ring)
	}
	return birdTube(rings)
}

// birdSkinPaint colours the naked head by its place in head lengths.
type birdSkinPaint struct {
	seed  uint64
	skin  maths.Light
	warts []birdWart
}

// At is the skin's colour at p: redder over the crown, darker in the folds
// and round the eye, pinker on the bill's base, pale on the warts.
func (paint birdSkinPaint) At(p maths.Vec) maths.Light {
	mottle := noise.Gradient(paint.seed+5, p.X*9, p.Y*9, p.Z*9)
	fine := noise.Gradient(paint.seed+6, p.X*60, p.Y*60, p.Z*60)
	colour := paint.skin.Scale(1 + .30*mottle + .22*fine)
	blend := func(to maths.Light, share float64) {
		share = math.Min(math.Max(share, 0), 1)
		colour = colour.Scale(1 - share).Add(to.Scale(share))
	}
	eye := math.Hypot(p.X-birdEyeSpot.X, p.Y-birdEyeSpot.Y)
	blend(maths.RGB(.23, .055, .085), .55*birdHump(eye, .19))
	blend(maths.RGB(.50, .13, .12), .55*math.Min(1, math.Max(0, (p.X-1)/.3)))
	blend(maths.RGB(.17, .030, .045), .55*math.Max(0, (.20-p.X)/.36))
	nostril := math.Hypot((p.X-birdNostrilSpot.X)/.062,
		(p.Y-birdNostrilSpot.Y)/.026)
	blend(maths.RGB(.012, .004, .004), 1.3*birdHump(nostril, .8))
	if p.X > .80 && math.Abs(p.Z) > .02 {
		blend(maths.RGB(.09, .015, .018), .8*birdHump(p.Y-
			birdMouthLine(p.X), .010))
	}
	for _, wart := range paint.warts {
		away := math.Hypot(p.X-wart.at.X, p.Y-wart.at.Y)
		blend(maths.RGB(.66, .50, .44), .85*birdHump(away, wart.size*.8))
	}
	return colour
}

// birdHornPaint colours the bill: the row's horn, a little darker and
// yellower toward the root, with growth lines across it.
type birdHornPaint struct {
	seed uint64
	horn maths.Light
}

// At is the horn's colour at p.
func (paint birdHornPaint) At(p maths.Vec) maths.Light {
	lines := noise.Gradient(paint.seed+8, p.X*48, p.Y*10, p.Z*10)
	root := math.Min(math.Max((1.52-p.X)/.16, 0), 1)
	return paint.horn.Scale(1 + .16*lines).Times(maths.RGB(1-.10*root,
		1-.20*root, 1-.32*root))
}

// birdEyePaint colours an eye by the way out from its middle: a dark pupil,
// the row's iris round it, and a darker rim.
type birdEyePaint struct{ iris maths.Light }

// At is the eye's colour on the side p points to from the eye's middle.
func (paint birdEyePaint) At(p maths.Vec) maths.Light {
	off := math.Acos(math.Min(1, math.Abs(p.Unit().Z)))
	switch {
	case off < .66:
		return maths.RGB(.004, .004, .004)
	case off < 1.02:
		return paint.iris
	}
	return maths.RGB(.010, .008, .008)
}

// bareHead is the naked head carried by the skull: its skin, its bill and
// its eyes.
func (body *birdBody) bareHead(frame skeleton.Frame, seed uint64,
	at maths.Subspace) ([]thing.Thing, []maths.Vec, error) {
	m := body.measures
	condyle := body.atlasEnd()
	reach := m.bill / m.head / birdHookLength
	place := func(p maths.Vec) maths.Vec {
		if p.X > 1 {
			p.X = 1 + (p.X-1)*reach
		}
		return frame.Apply(condyle.Add(p.Scale(m.head)))
	}
	parts, all := []thing.Thing{}, []maths.Vec{}
	add := func(points, rest []maths.Vec, faces [][3]int,
		material *thing.Material) error {
		placed := make([]maths.Vec, len(points))
		for i, p := range points {
			placed[i] = place(p)
		}
		shape, err := mesh.NewWithRestPoints(placed, rest, faces,
			geometry.UnitNormals(placed, faces), true)
		if err != nil {
			return err
		}
		material.Name = body.species.Name + " " + material.Name
		parts = append(parts, thing.Thing{Shape: shape, Material: material,
			Motion: thing.Still(at)})
		all = append(all, placed...)
		return nil
	}
	skin, faces := birdBareSkin(seed)
	if err := add(skin, skin, faces, &thing.Material{Name: "bare head",
		Colour: body.colour("crown"), Gloss: .25, Bumps: 2e-7,
		Texture: birdSkinPaint{seed: seed, skin: body.colour("crown"),
			warts: birdWarts(seed)}}); err != nil {
		return nil, nil, err
	}
	for i, table := range [][]birdBillPoint{birdHookUpper, birdHookLower} {
		horn, faces := birdHornSkin(table)
		if err := add(horn, horn, faces, &thing.Material{
			Name:   []string{"upper bill", "lower bill"}[i],
			Colour: body.colour("bill"), Gloss: .5, Bumps: 1e-7,
			Texture: birdHornPaint{seed: seed,
				horn: body.colour("bill")}}); err != nil {
			return nil, nil, err
		}
	}
	section := birdBareSection(birdEyeSpot.X)
	for _, side := range birdSides {
		lift := (birdEyeSpot.Y - (section.top+section.low)/2) /
			((section.top - section.low) / 2)
		wide := section.wide * math.Sqrt(1-lift*lift)
		middle := maths.V(birdEyeSpot.X, birdEyeSpot.Y,
			side.sign*(wide-.050))
		ball, faces := birdBallSkin(birdBareEye)
		points := make([]maths.Vec, len(ball))
		for i, p := range ball {
			points[i] = middle.Add(p)
		}
		if err := add(points, ball, faces, &thing.Material{
			Name: "eye " + side.name, Colour: body.colour("eye"), Gloss: .7,
			Index: 1.38, Texture: birdEyePaint{
				iris: body.colour("eye")}}); err != nil {
			return nil, nil, err
		}
	}
	return parts, all, nil
}

// birdBallSkin is a ball of radius about nought.
func birdBallSkin(radius float64) ([]maths.Vec, [][3]int) {
	const rings, sides = 32, 48
	rows := [][]maths.Vec{}
	for i := 1; i < rings; i++ {
		tilt := math.Pi * float64(i) / rings
		row := make([]maths.Vec, sides)
		for k := range row {
			turn := 2 * math.Pi * float64(k) / sides
			row[k] = maths.V(-radius*math.Cos(tilt),
				radius*math.Sin(tilt)*math.Sin(turn),
				radius*math.Sin(tilt)*math.Cos(turn))
		}
		rows = append(rows, row)
	}
	return birdTube(rows)
}
