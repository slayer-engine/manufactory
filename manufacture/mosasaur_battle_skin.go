package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/maths/noise"
	"github.com/janearc/slayer/kernel/scene/texture"
	"github.com/janearc/slayer/kernel/scene/thing"
)

// Tracks are drawn in the dorsal X/Z rest chart, with Y masking the underside.
// Widths and spacing are in metres. The cheek nick has a dark centre and a
// subdued warm edge; the older marks have closed, paler ridges.
type battleTrack struct{ x0, z0, x1, z1, width, bow float64 }

var healedTracks = [...]battleTrack{
	{4.73, -.120, 4.85, .051, .012, .009},
	{4.64, -.126, 4.73, -.013, .008, .006},
	{4.28, .170, 4.83, .046, .017, -.012},
	{1.52, -.35, 1.92, -.09, .029, .023},
	{1.48, -.27, 1.75, -.10, .015, .012},
}
var cheekNick = battleTrack{4.43, .148, 4.66, .118, .024, -.009}

// mask returns the normalized scar or nick intensity at rest point p for footprint fp.
func (s battleTrack) mask(p maths.Vec, fp float64) float64 {
	dx, dz := s.x1-s.x0, s.z1-s.z0
	u := ((p.X-s.x0)*dx + (p.Z-s.z0)*dz) / (dx*dx + dz*dz)
	if u <= 0 || u >= 1 {
		return 0
	}
	taper := math.Sin(math.Pi * u)
	// Deflect the centre of the scar sideways, returning to both endpoints.
	signed := ((p.X-s.x0)*dz - (p.Z-s.z0)*dx) / math.Hypot(dx, dz)
	gap := math.Abs(signed - s.bow*taper)
	w := s.width * math.Sqrt(taper)
	return (1 - maths.Smooth(.32*w, w+fp*.45, gap)) * (1 - maths.Smooth(w, 2.5*w, fp))
}

type battleSkin struct {
	base, painted *thing.Material
	seed          uint64
}

// detail returns the scale plate, healed scar and cheek nick weights at rest point p.
func (b battleSkin) detail(p maths.Vec, fp float64) (scale, seam, wound float64) {
	if p.X < 1.3 || p.Y <= .012 || skinOralAt(b.base.Texture, p) {
		return
	}
	top := maths.Smooth(.012, .065, p.Y)
	for _, s := range healedTracks {
		seam = max(seam, s.mask(p, fp))
	}
	seam *= top
	wound = top * cheekNick.mask(p, fp)
	size := .032 + .014*(1-maths.Smooth(3.7, 4.2, p.X))
	cover := top * (1 - maths.Smooth(.20*size, .50*size, fp))
	if cover > 0 {
		cell := noise.Cellular(b.seed+5443, p.X/size, .78*p.Y/size, p.Z/size)
		scale = cover * (maths.Smooth(.015, .17, cell.Border) - .7) * (.8 + .2*cell.Identity) * (1 - max(seam, wound))
	}
	return
}

// At returns the scarred battle coat colour at rest point p.
func (b battleSkin) At(p maths.Vec) maths.Light { return b.Within(p, 0) }

// Within returns the scarred battle coat colour filtered over footprint fp.
func (b battleSkin) Within(p maths.Vec, fp float64) maths.Light {
	coat := texture.Sample(b.painted.Texture, p, fp)
	plate, scar, nick := b.detail(p, fp)
	coat = coat.Scale(1 + .22*plate)
	avg := (coat.R + coat.G + coat.B) / 3
	healed := maths.RGB(.62*avg+.17, .64*avg+.17, .64*avg+.16)
	coat = coat.Scale(1 - .78*scar).Add(healed.Scale(.78 * scar))
	return coat.Scale(1 - .77*nick).Add(maths.RGB(.16, .058, .046).Scale(.77 * nick))
}

// FinishAt adds scale, scar and nick surface slopes to the painted finish at p.
func (b battleSkin) FinishAt(p maths.Vec, fp float64) (maths.Vec, float64) {
	var slope maths.Vec
	satin := b.painted.Satin
	if b.painted.Finish != nil {
		slope, satin = b.painted.Finish.FinishAt(p, fp)
	}
	if p.X < 1.3 || p.Y <= .012 || fp > .075 || skinOralAt(b.base.Texture, p) {
		return slope, satin
	}
	height := func(q maths.Vec) float64 { a, s, w := b.detail(q, fp); return .0018*a + .0038*s - .0048*w }
	step := max(.0019, .20*fp)
	diff := func(axis maths.Vec) float64 {
		d := axis.Scale(step)
		return (height(p.Add(d)) - height(p.Sub(d))) / (2 * step)
	}
	extra := maths.V(diff(maths.XAxis), diff(maths.YAxis), diff(maths.ZAxis))
	if n := extra.Len(); n > .31 {
		extra = extra.Scale(.31 / n)
	}
	return slope.Add(extra), satin
}

// battleToothID returns a stable per-tooth hash offset for upper or lower row i.
func battleToothID(upper bool, side float64, i int) uint64 {
	id := uint64(i)
	if upper {
		id += 32
	}
	if side > 0 {
		id += 64
	}
	return id
}

// Retain the original root cap, rings and connecting triangles. The new
// flat fan closes the cut on the last retained polygon, inside the crown.
func bluntBattleTooth(tooth skinSolid, missing int) skinSolid {
	rings := (len(tooth.points) - 2) / skinToothSides
	keep := (rings - missing) * skinToothSides
	points := append([]maths.Vec(nil), tooth.points[:keep]...)
	var centre maths.Vec
	for _, p := range points[keep-skinToothSides:] {
		centre = centre.Add(p)
	}
	points = append(points, tooth.points[len(tooth.points)-2], centre.Scale(1./skinToothSides))
	faces := append([][3]int(nil), tooth.faces[:2*(keep-skinToothSides)]...)
	for i := range skinToothSides {
		j := (i + 1) % skinToothSides
		faces = append(faces, [3]int{keep, i, j}, [3]int{keep + 1, keep - skinToothSides + i, keep - skinToothSides + j})
	}
	return skinSolid{points: points, faces: faces}
}

type battleEnamel struct {
	jaw  bool
	seed uint64
}

// At returns the stained and worn enamel colour at rest point p.
func (e battleEnamel) At(p maths.Vec) maths.Light {
	base := skinEnamel{jaw: e.jaw}.At(p)
	first, gap, count := skinUpperFirst, skinUpperGap, skinUpperTeeth
	section := skinBlend(skinSkullKeys, p.X)
	height := skinLowerEdge(skinSkullKeys, p.X, skinUpperLateral*section[skinKeyHalf]) - p.Y
	if e.jaw {
		first, gap, count = skinLowerFirst, skinLowerGap, skinLowerTeeth
		section = skinBlend(skinJawKeys, p.X)
		height = p.Y - skinSurfaceHeight(skinJawKeys, p.X, skinLowerLateral*section[skinKeyHalf])
	}
	// Correct for the rearward crown sweep before assigning the tooth's tint.
	i := max(0, min(count-1, int(math.Round((first-p.X-skinToothLean*max(0, height))/gap))))
	wear := noise.Stirred(e.seed + battleToothID(!e.jaw, p.Z, i))
	stain := (.12 + .22*wear) * (1 - maths.Smooth(.004, .045, height))
	return base.Times(maths.RGB(.84+.16*wear, .78+.21*wear, .71+.26*wear)).Scale(1 - stain)
}
