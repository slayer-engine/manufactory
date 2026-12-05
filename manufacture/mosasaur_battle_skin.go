package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/texture"
	"github.com/janearc/slayer/scene/thing"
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

func (b battleSkin) At(p maths.Vec) maths.Light { return b.Within(p, 0) }
func (b battleSkin) Within(p maths.Vec, fp float64) maths.Light {
	coat := texture.Sample(b.painted.Texture, p, fp)
	plate, scar, nick := b.detail(p, fp)
	coat = coat.Scale(1 + .22*plate)
	avg := (coat.R + coat.G + coat.B) / 3
	healed := maths.RGB(.62*avg+.17, .64*avg+.17, .64*avg+.16)
	coat = coat.Scale(1 - .78*scar).Add(healed.Scale(.78 * scar))
	return coat.Scale(1 - .77*nick).Add(maths.RGB(.16, .058, .046).Scale(.77 * nick))
}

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
