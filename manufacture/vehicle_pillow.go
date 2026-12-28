package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A pillow is two sheets of the quilt's kind of cloth sewn together round the
// edge and filled. Cloth will not stretch, so as the middle rises the edges are
// drawn in and pucker: the wrinkles at the seam are found, not drawn. A head
// leaves a hollow. Its place is the middle of its underside.

type vehiclePillow struct {
	// Plump is how hard it is filled: one is a new pillow, a half is an old one.
	Plump float64 `yaml:"plump"`
	// Hollow is where a head lay: x, z, how wide, and how high the pillow
	// still is under it. Nought is a pillow nobody has used.
	Hollow [4]float64 `yaml:"hollow"`
	// Rumple is how far it has been squashed in from its sides, as a share of
	// its size: nought is a made bed, and an eighth is a bad night.
	Rumple float64 `yaml:"rumple"`
	seed   uint64
}

const (
	pillowCell    = .0125 // metres of cloth between points of the net
	pillowTurns   = 300
	pillowPressed = .125   // metres it stands once it has been slept on
	pillowFill    = .0005  // metres a turn's filling moves a free point
	pillowSag     = .00025 // and its weight
	pillowThread  = .86    // of a cell: how much thread the seam has for its cloth
	pillowDrawn   = 2      // drawn cells along each cell of the net
)

// checkPillow refuses a pillow that cannot be filled, and says the room one
// takes.
func (spec vehiclePartSpec) checkPillow() (maths.Box, error) {
	p := spec.Pillow
	if p == nil || !vehicleDims(spec.Size[0], spec.Size[2]) || spec.Size[0] > 1.5 || spec.Size[2] > 1.5 {
		return maths.Box{}, fmt.Errorf("pillow requires how it is filled, and size [width, 0, depth] up to 1.5 m")
	}
	if !(p.Plump > 0 && p.Plump <= 2) || p.Hollow[2] < 0 || p.Hollow[3] < 0 || !(p.Rumple >= 0 && p.Rumple <= .25) {
		return maths.Box{}, fmt.Errorf("pillow wants a plump over 0 and up to 2, no hollow less than nought and a rumple up to a quarter")
	}
	x, z := spec.Size[0]/2+.03, spec.Size[2]/2+.03
	return maths.NewBox(maths.V(-x, -.01, -z), maths.V(x, .45, z)), nil
}

// filled is the pillow's top and its underside after it has come to rest.
func (p vehiclePillow) filled(wide, long float64, seed uint64) [2]quiltNet {
	p.seed = seed
	var nets [2]quiltNet
	across, along := int(math.Round(wide/pillowCell))+1, int(math.Round(long/pillowCell))+1
	for side := range nets {
		net := quiltNet{wide: across, long: along, cell: pillowCell, at: make([]maths.Vec, across*along)}
		for j := range along {
			for i := range across {
				x, z := (float64(i)-float64(across-1)/2)*pillowCell, (float64(j)-float64(along-1)/2)*pillowCell
				inside := min(i, j, across-1-i, along-1-j)
				lift := (.010 + .026*noise.Fractal(seed+uint64(side), x*13, 0, z*13, 3)) * min(float64(inside), 2) / 2
				net.at[j*across+i] = maths.V(x, .03+lift*float64(1-2*side), z)
			}
		}
		net.was = append([]maths.Vec(nil), net.at...)
		nets[side] = net
	}
	for turn := range pillowTurns {
		for side := range nets {
			net := &nets[side]
			full := p.Plump * pillowFill * float64(1-2*side)
			pushed := make([]maths.Vec, len(net.at))
			for j := range along {
				for i := range across {
					at := j*across + i
					east := net.at[j*across+min(i+1, across-1)].Sub(net.at[j*across+max(i-1, 0)])
					south := net.at[min(j+1, along-1)*across+i].Sub(net.at[max(j-1, 0)*across+i])
					// the filling pushes on the cloth there is, square to it
					pushed[at] = south.Cross(east).Scale(full / (4 * pillowCell * pillowCell))
				}
			}
			for i := range net.at {
				step := net.at[i].Sub(net.was[i]).Scale(.93)
				net.was[i] = net.at[i]
				net.at[i] = net.at[i].Add(step).Add(pushed[i]).Add(maths.V(0, -pillowSag, 0))
			}
		}
		for range quiltPulls {
			for side := range nets {
				net := &nets[side]
				net.pull(1, 0, 1, .9)
				net.pull(0, 1, 1, .9)
				net.pull(1, 1, math.Sqrt2, .35)
				net.pull(1, -1, math.Sqrt2, .35)
				net.pull(3, 0, 3, .015)
				net.pull(0, 3, 3, .015)
			}
			p.sewn(&nets, turn)
		}
	}
	return nets
}

// gather draws two places on the seam together: the thread is shorter than the
// cloth, so the cloth puckers along it.
func (net *quiltNet) gather(a, b int) {
	apart := net.at[b].Sub(net.at[a])
	if length := apart.Len(); length > pillowThread*net.cell {
		move := apart.Scale(.45 * (length - pillowThread*net.cell) / length)
		net.at[a], net.at[b] = net.at[a].Add(move), net.at[b].Sub(move)
	}
}

// sewn joins the two sheets round the edge, and keeps them on the bed and
// under the head.
func (p vehiclePillow) sewn(nets *[2]quiltNet, turn int) {
	across, along := nets[0].wide, nets[0].long
	for side := range nets {
		net := &nets[side]
		for i := range across - 1 {
			net.gather(i, i+1)
			net.gather((along-1)*across+i, (along-1)*across+i+1)
		}
		for j := range along - 1 {
			net.gather(j*across, (j+1)*across)
			net.gather(j*across+across-1, (j+1)*across+across-1)
		}
	}
	for j := range along {
		for i := range across {
			at := j*across + i
			if i == 0 || j == 0 || i == across-1 || j == along-1 {
				seam := nets[0].at[at].Add(nets[1].at[at]).Scale(.5)
				nets[0].at[at], nets[1].at[at] = seam, seam
			}
			for side := range nets {
				one := nets[side].at[at]
				if p.Rumple > 0 && turn > pillowTurns/4 {
					// pushed in from the sides and down from above, unevenly, by
					// an arm and a cheek: the cloth has nowhere to go but folds
					in := 1 - p.Rumple*min(float64(turn-pillowTurns/4)/(pillowTurns/3), 1)
					halfX, halfZ := in*float64(across-1)*pillowCell/2, in*float64(along-1)*pillowCell/2
					halfX -= .02 * (1 + math.Sin(one.Z*17+float64(p.seed%7)))
					halfZ -= .02 * (1 + math.Sin(one.X*13+float64(p.seed%5)))
					one.X, one.Z = min(max(one.X, -halfX), halfX), min(max(one.Z, -halfZ), halfZ)
					lump := noise.Fractal(p.seed+4, one.X*5, 0, one.Z*7, 2)
					one.Y = min(one.Y, pillowPressed+.035*lump)
				}
				if p.Hollow[2] > 0 && turn > pillowTurns/2 {
					gone := math.Hypot(one.X-p.Hollow[0], (one.Z-p.Hollow[1])*1.15) / (p.Hollow[2] / 2)
					one.Y = min(one.Y, p.Hollow[3]+.055*gone*gone+.10*math.Pow(max(gone-1, 0), 2))
				}
				if one.Y < 0 {
					before := nets[side].was[at]
					one = maths.V(one.X+.4*(before.X-one.X), 0, one.Z+.4*(before.Z-one.Z))
				}
				nets[side].at[at] = one
			}
			// the filling keeps the sheets apart
			if gap := nets[0].at[at].Y - nets[1].at[at].Y; gap < 0 {
				nets[0].at[at].Y -= gap / 2
				nets[1].at[at].Y += gap / 2
			}
		}
	}
}

// pillow draws the part's pillow as one closed case.
func (spec vehiclePartSpec) pillow(b *showcaseBuild) error {
	cotton := &thing.Material{Name: "pillow cotton, " + spec.Name, Colour: maths.RGB(.50, .46, .38), Satin: .9}
	if c := spec.Colour; c != nil {
		cotton.Colour = maths.RGB(c[0], c[1], c[2])
	}
	nets := spec.Pillow.filled(spec.Size[0], spec.Size[2], spec.Seed)
	for side, net := range nets {
		wide, long := (net.wide-1)*pillowDrawn+1, (net.long-1)*pillowDrawn+1
		points := make([]maths.Vec, wide*long)
		for j := range long {
			for i := range wide {
				points[j*wide+i] = net.spline(float64(i)/pillowDrawn, float64(j)/pillowDrawn)
			}
		}
		normals, up := make([]maths.Vec, len(points)), float64(1-2*side)
		var faces [][3]int
		for j := range long {
			for i := range wide {
				east := points[j*wide+min(i+1, wide-1)].Sub(points[j*wide+max(i-1, 0)])
				south := points[min(j+1, long-1)*wide+i].Sub(points[max(j-1, 0)*wide+i])
				normals[j*wide+i] = south.Cross(east).Unit().Scale(up)
				if i == wide-1 || j == long-1 {
					continue
				}
				a, c := j*wide+i, (j+1)*wide+i
				if side == 0 {
					faces = append(faces, [3]int{a, c, a + 1}, [3]int{a + 1, c, c + 1})
				} else {
					faces = append(faces, [3]int{a, a + 1, c}, [3]int{a + 1, c + 1, c})
				}
			}
		}
		sheet, err := mesh.New(points, faces, normals, true)
		if err != nil {
			return fmt.Errorf("pillow: %w", err)
		}
		b.object.native = append(b.object.native, thing.Thing{Shape: sheet,
			Motion: thing.Still(maths.Local()), Material: cotton})
	}
	return nil
}
