package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A rug is tied knot by knot. Each knot is one tuft of one colour, so a slant
// line in the pattern goes in steps, as it must on a loom. No two dye lots are
// alike: a colour drifts in bands across the rug. The warp hangs out of the two
// ends as a fringe. Its place is the middle of its underside.

type vehicleRug struct {
	// Knot is the side of one tuft, and Pile how high it stands.
	Knot float64 `yaml:"knot"`
	Pile float64 `yaml:"pile"`
	// Border is how wide the border is.
	Border float64 `yaml:"border"`
	// Step is how wide each ring of the diamonds in the middle is.
	Step float64 `yaml:"step"`
	// Diamonds is how many there are along it.
	Diamonds int `yaml:"diamonds"`
	// Ruck is how high it is rucked up where feet have pushed it.
	Ruck float64 `yaml:"ruck"`
	// Colours are the field, the border and its line, then the diamonds'
	// rings from the middle out, and round again.
	Colours [][3]float64 `yaml:"colours"`
	Fringe  float64      `yaml:"fringe"`
	// Medallion makes it a rug with a medallion, corners and a vine in its
	// border, in place of the diamonds.
	Medallion *vehicleMedallion `yaml:"medallion,omitempty"`
}

const rugLots = 3 // shades of each colour, for its dye lots

// checkRug refuses a rug that cannot be knotted, and says the room one takes.
func (spec vehiclePartSpec) checkRug() (maths.Box, error) {
	r := spec.Rug
	if r == nil || !vehicleDims(spec.Size[0], spec.Size[2], r.Knot, r.Pile) ||
		r.Medallion == nil && !vehicleDims(r.Step) {
		return maths.Box{}, fmt.Errorf("rug requires size [width, 0, length], a knot, a pile and a step")
	}
	if knots := spec.Size[0] * spec.Size[2] / (r.Knot * r.Knot); knots > 90000 {
		return maths.Box{}, fmt.Errorf("rug of %.0f knots is over 90000: tie a larger knot", knots)
	}
	if len(r.Colours) < 4 || r.Medallion == nil && r.Diamonds < 1 ||
		!(r.Border >= 0) || !(r.Fringe >= 0) || !(r.Ruck >= 0 && r.Ruck < .1) {
		return maths.Box{}, fmt.Errorf("rug wants four colours or more, a diamond, and a ruck under 0.1 m")
	}
	x, z := spec.Size[0]/2+.02, spec.Size[2]/2+r.Fringe+.02
	if r.Medallion != nil {
		if err := r.soundMedallion(); err != nil {
			return maths.Box{}, err
		}
		z += r.Medallion.Kilim + .2*r.Fringe
	}
	return maths.NewBox(maths.V(-x, 0, -z), maths.V(x, r.Pile*2+r.Ruck*1.5+.01, z)), nil
}

// tied is which colour the knot at a place is.
func (r vehicleRug) tied(x, z, wide, long float64) int {
	edge := min(wide/2-math.Abs(x), long/2-math.Abs(z))
	line := r.Border * .12
	switch {
	case edge < line, edge > r.Border-line && edge < r.Border:
		return 2
	case edge < r.Border:
		// a row of small diamonds marches round the border
		run := z
		if long/2-math.Abs(z) < wide/2-math.Abs(x) {
			run = x
		}
		pitch := r.Border * .9
		off := math.Abs(run/pitch - math.Round(run/pitch))
		if d := off*2 + math.Abs(edge/r.Border-.5)*2.6; d < .30 {
			return 2
		} else if d < .85 {
			return 3 + int(math.Abs(math.Round(run/pitch)))%(len(r.Colours)-3)
		}
		return 1
	}
	each := (long - 2*r.Border) / float64(r.Diamonds)
	along := math.Mod(z+long/2-r.Border, each) - each/2
	out := math.Abs(x)*each/(wide-2*r.Border) + math.Abs(along)
	if out > each/2-r.Step*.35 {
		// what is left in the corners has a scatter of small stars
		if sx, sz := math.Mod(math.Abs(x), r.Step*1.6)-r.Step*.8, math.Mod(math.Abs(z), r.Step*1.6)-r.Step*.8; math.Abs(sx)+math.Abs(sz) < r.Step*.22 {
			return 2
		}
		return 0
	}
	return 3 + int(out/r.Step)%(len(r.Colours)-3)
}

// lie is how high the floor side of the rug is at a place.
func (r vehicleRug) lie(x, z float64, seed uint64) float64 {
	if r.Ruck == 0 {
		return 0
	}
	fold := math.Exp(-math.Pow((z+.35*x-.18*noise.Fractal(seed, x*1.5, 0, z*1.5, 2)-.25)/.055, 2))
	return r.Ruck * fold * maths.Smooth(-.35, .55, x)
}

// rug ties the part's rug, a mesh for each dye lot.
func (spec vehiclePartSpec) rug(b *showcaseBuild) error {
	if spec.Rug.Medallion != nil {
		return spec.medallionRug(b)
	}
	r := *spec.Rug
	wide, long := spec.Size[0], spec.Size[2]
	nx, nz := int(wide/r.Knot), int(long/r.Knot)
	type lot struct {
		points, normals []maths.Vec
		faces           [][3]int
	}
	lots := make([]lot, len(r.Colours)*rugLots)
	corner := func(i, j int) maths.Vec {
		x, z := (float64(i)-float64(nx)/2)*r.Knot, (float64(j)-float64(nz)/2)*r.Knot
		return maths.V(x, r.lie(x, z, spec.Seed)+r.Pile*.55, z)
	}
	for j := range nz {
		for i := range nx {
			x, z := (float64(i)+.5-float64(nx)/2)*r.Knot, (float64(j)+.5-float64(nz)/2)*r.Knot
			fine := noise.Fractal(spec.Seed+5, x*160, 0, z*160, 1)
			dye := noise.Fractal(spec.Seed+6, x*.8, 0, z*9, 3) + .35*fine
			shade := min(max(int(math.Round(1+dye*1.6)), 0), rugLots-1)
			one := &lots[r.tied(x, z, wide, long)*rugLots+shade]
			tip := maths.V(x+.25*r.Knot*fine, r.lie(x, z, spec.Seed)+r.Pile*(1+.22*fine), z+.12*r.Knot)
			rim := [4]maths.Vec{corner(i, j), corner(i, j+1), corner(i+1, j+1), corner(i+1, j)}
			first := len(one.points)
			one.points = append(one.points, tip, rim[0], rim[1], rim[2], rim[3])
			one.normals = append(one.normals, maths.V(0, 1, 0))
			for _, at := range rim {
				one.normals = append(one.normals, at.Sub(tip).Add(maths.V(0, r.Knot*.9, 0)).Unit())
			}
			for k := range 4 {
				one.faces = append(one.faces, [3]int{first, first + 1 + k, first + 1 + (k+1)%4})
			}
		}
	}
	// the sides down to the floor, and the fringe, are the line colour
	under := &lots[2*rugLots+1]
	quad := func(p, q, s, t maths.Vec) {
		first, up := len(under.points), q.Sub(p).Cross(t.Sub(p)).Unit()
		under.points = append(under.points, p, q, s, t)
		under.normals = append(under.normals, up, up, up, up)
		under.faces = append(under.faces, [3]int{first, first + 1, first + 2}, [3]int{first, first + 2, first + 3})
	}
	down := func(p maths.Vec) maths.Vec { return maths.V(p.X, max(p.Y-r.Pile*.55, 0), p.Z) }
	for i := range nx {
		quad(corner(i, nz), down(corner(i, nz)), down(corner(i+1, nz)), corner(i+1, nz))
		quad(corner(i+1, 0), down(corner(i+1, 0)), down(corner(i, 0)), corner(i, 0))
	}
	for j := range nz {
		quad(corner(0, j), down(corner(0, j)), down(corner(0, j+1)), corner(0, j+1))
		quad(corner(nx, j+1), down(corner(nx, j+1)), down(corner(nx, j)), corner(nx, j))
	}
	if r.Fringe > 0 {
		for i := range nx {
			for _, end := range [2]float64{-1, 1} {
				x := (float64(i) + .5 - float64(nx)/2) * r.Knot
				sway := r.Knot * 1.6 * noise.Fractal(spec.Seed+8, x*40, end, 0, 2)
				far := r.Fringe * (.85 + .3*noise.Fractal(spec.Seed+9, x*70, end, 0, 1))
				at := func(t, side float64) maths.Vec {
					z := end * (float64(nz)*r.Knot/2 + far*t)
					return maths.V(x+sway*t*t+side*r.Knot*.32*(1-.4*t), r.lie(x, z, spec.Seed)+max(r.Pile*.5*(1-t), .0012), z)
				}
				for k := range 3 {
					t, u := float64(k)/3, float64(k+1)/3
					if end > 0 {
						quad(at(t, -1), at(u, -1), at(u, 1), at(t, 1))
					} else {
						quad(at(t, 1), at(u, 1), at(u, -1), at(t, -1))
					}
				}
			}
		}
	}
	for index, one := range lots {
		if len(one.faces) == 0 {
			continue
		}
		piece, err := mesh.New(one.points, one.faces, one.normals, true)
		if err != nil {
			return fmt.Errorf("rug: %w", err)
		}
		colour, shade := r.Colours[index/rugLots], .78+.22*float64(index%rugLots)
		b.object.native = append(b.object.native, thing.Thing{Shape: piece,
			Motion: thing.Still(maths.Local()),
			Material: &thing.Material{Name: fmt.Sprintf("rug wool, %s, %d", spec.Name, index), Satin: .95,
				Colour: maths.RGB(colour[0]*shade, colour[1]*shade, colour[2]*shade)}})
	}
	return nil
}
