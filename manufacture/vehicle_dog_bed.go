package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A dog's bed is a stuffed ring, high at the back for a chin and low in front to
// step over, round a cushion that has been slept in. Outside it is plain cloth;
// inside, and on the cushion, it is fleece. It stands on y nought with its front
// to plus z.

// vehicleDogBed is a dog's bed. Its part's size is [width, height, depth] over
// all.
type vehicleDogBed struct {
	// Ring is how thick the stuffed ring is, across.
	Ring float64 `yaml:"ring"`
	// Front is how high the ring is in front, of its height at the back.
	Front float64 `yaml:"front"`
	// Pad is how thick the cushion is, and Slept how deep its hollow.
	Pad   float64 `yaml:"pad"`
	Slept float64 `yaml:"slept"`
	// Cloth is the outside's colour, and Fleece the inside's.
	Cloth  [3]float64 `yaml:"cloth"`
	Fleece [3]float64 `yaml:"fleece"`
}

// How a bed is made, in metres unless they say; picked by eye.
const (
	bedStep   = .0040 // from one corner of the fleece to the next
	bedCloth  = .0090 // and of the cloth
	bedSquare = 3.0   // the superellipse its outline is
	bedCurl   = .0085 // the width of a curl of the fleece
	bedStands = .0032 // how high a curl stands
	bedPucker = .0030 // how deep the cloth puckers at its seams
	bedSeam   = .0028 // the radius of the cord sewn between them
	bedTop    = .62   // radians in from the top, where that cord is
	bedMost   = 1.5
)

// check refuses a bed with no room in it.
func (made vehicleDogBed) check(size [3]float64) error {
	if !vehicleDims(size[0], size[1], size[2], made.Ring, made.Pad) ||
		max(size[0], size[2]) > bedMost {
		return fmt.Errorf("a dog's bed requires size [width, height, depth] "+
			"up to %.1f m, a ring and a pad", bedMost)
	}
	if made.Ring*3 > min(size[0], size[2]) {
		return fmt.Errorf("a dog's bed with a ring %.2f m thick has no room "+
			"in it: make it %.2f or less", made.Ring, min(size[0], size[2])/3)
	}
	if !(made.Front > .2 && made.Front <= 1) || made.Pad >= size[1]*made.Front ||
		!(made.Slept >= 0 && made.Slept < made.Pad) {
		return fmt.Errorf("a dog's bed is a fifth as high in front or more, " +
			"higher there than its pad, and its hollow is not through the pad")
	}
	return nil
}

// checkDogBed gives the box a bed stays in.
func (spec vehiclePartSpec) checkDogBed() (maths.Box, error) {
	if spec.DogBed == nil {
		return maths.Box{}, fmt.Errorf("a dog's bed requires its dog-bed")
	}
	if err := spec.DogBed.check(spec.Size); err != nil {
		return maths.Box{}, err
	}
	const over = 2 * (bedStands + bedSeam)
	x, z := spec.Size[0]/2+over, spec.Size[2]/2+over
	return maths.NewBox(maths.V(-x, 0, -z),
		maths.V(x, spec.Size[1]+over, z)), nil
}

// bedRound is a place on a superellipse of half sizes, at a turn from z to x.
func bedRound(wide, deep, turn float64) maths.Vec {
	sin, cos := math.Sincos(turn)
	reach := math.Pow(math.Pow(math.Abs(sin)/wide, bedSquare)+
		math.Pow(math.Abs(cos)/deep, bedSquare), -1/bedSquare)
	return maths.V(sin*reach, 0, cos*reach)
}

// curl is how far the fleece stands out at a place.
func curl(seed uint64, at maths.Vec) float64 {
	near := noise.Cellular(seed, at.X/bedCurl, at.Y/bedCurl, at.Z/bedCurl).First
	return bedStands * max(0, 1-1.5*near*near)
}

// ring is a place on the stuffed ring: turn goes round the bed from its front,
// and lean round the ring, from nought at its foot, out, over its top and in.
func (spec vehiclePartSpec) ring(turn, lean float64) (at, out maths.Vec) {
	made := *spec.DogBed
	thick := made.Ring / 2
	line := func(turn float64) maths.Vec {
		return bedRound(spec.Size[0]/2-thick, spec.Size[2]/2-thick, turn)
	}
	way := line(turn + .01).Sub(line(turn - .01)).Unit()
	side := way.Cross(maths.V(0, 1, 0)).Unit() // out from the bed's middle
	front := math.Pow(math.Max(0, math.Cos(turn)), 3)
	high := spec.Size[1] / 2 * (1 - (1-made.Front)*front)
	sin, cos := math.Sincos(lean)
	out = side.Scale(sin * high).Add(maths.V(0, -cos*thick, 0)).Unit()
	at = line(turn).Add(side.Scale(thick * sin)).
		Add(maths.V(0, high*(1-cos), 0))
	return at, out
}

// bedSkin is a grid of places closed round its first way, as a mesh.
func bedSkin(rows [][]maths.Vec) (*mesh.Mesh, error) {
	var corners []maths.Vec
	var faces [][3]int
	round, along := len(rows), len(rows[0])
	for i, row := range rows {
		corners = append(corners, row...)
		for k := range along - 1 {
			a, b := i*along+k, (i+1)%round*along+k
			faces = append(faces, [3]int{a, b, a + 1}, [3]int{b, b + 1, a + 1})
		}
	}
	return mesh.New(corners, faces, geometry.SmoothNormals(corners, faces), true)
}

// ringSkin is the ring's cover from one lean to another, moved out by raised.
func (spec vehiclePartSpec) ringSkin(from, to, step float64,
	raised func(at maths.Vec, turn, share float64) float64) (*mesh.Mesh, error) {
	outline := math.Pi * (spec.Size[0] + spec.Size[2]) / 2
	section := (to - from) * (spec.DogBed.Ring + spec.Size[1]) / 4
	rows := make([][]maths.Vec, int(outline/step))
	along := max(8, int(section/step))
	for i := range rows {
		turn := 2 * math.Pi * float64(i) / float64(len(rows))
		for k := range along + 1 {
			share := float64(k) / float64(along)
			at, out := spec.ring(turn, from+(to-from)*share)
			at = at.Add(out.Scale(raised(at, turn, share)))
			rows[i] = append(rows[i], maths.V(at.X, max(at.Y, 0), at.Z))
		}
	}
	return bedSkin(rows)
}

// pad is the cushion: a dome with a hollow where a dog curls up.
func (spec vehiclePartSpec) pad() (*mesh.Mesh, error) {
	made := *spec.DogBed
	// it goes in under the ring, so that no floor shows between them
	wide, deep := spec.Size[0]/2-.72*made.Ring, spec.Size[2]/2-.72*made.Ring
	rings := int(min(wide, deep) / bedStep)
	rows := make([][]maths.Vec, 4*rings)
	for i := range rows {
		turn := 2 * math.Pi * float64(i) / float64(len(rows))
		rim := bedRound(wide, deep, turn)
		for k := range rings + 1 {
			share := max(float64(k)/float64(rings), 1e-4)
			at := rim.Scale(share)
			high := made.Pad*(1-.45*math.Pow(share, 6)) -
				made.Slept*math.Exp(-math.Pow(share/.55, 2)) +
				.004*noise.Fractal(spec.Seed+3, at.X*11, 0, at.Z*11, 2)
			rows[i] = append(rows[i],
				maths.V(at.X, high+curl(spec.Seed, at), at.Z))
		}
	}
	for i := range rows { // the faces look up, so the grid is run inward
		for a, b := 0, len(rows[i])-1; a < b; a, b = a+1, b-1 {
			rows[i][a], rows[i][b] = rows[i][b], rows[i][a]
		}
	}
	return bedSkin(rows)
}

// dogBed draws the bed: its cloth, its fleece, its cushion and the cord.
func (spec vehiclePartSpec) dogBed(b *showcaseBuild) error {
	seam := math.Pi + bedTop
	cloth, err := spec.ringSkin(0, seam, bedCloth,
		func(at maths.Vec, turn, share float64) float64 {
			// it puckers toward the seam, and sags between
			pull := math.Exp(-(1 - share) / .10)
			crease := noise.Fractal(spec.Seed+1, turn*26, share*2, 0, 2)
			slack := noise.Fractal(spec.Seed+2, turn*3, share*3, 0, 2)
			return bedPucker * (pull*(crease-.6) + slack)
		})
	if err != nil {
		return fmt.Errorf("a dog's bed: %w", err)
	}
	fleece, err := spec.ringSkin(seam, 2*math.Pi, bedStep,
		func(at maths.Vec, _, share float64) float64 {
			return curl(spec.Seed, at) * maths.Smooth(0, .06, share)
		})
	if err != nil {
		return fmt.Errorf("a dog's bed's fleece: %w", err)
	}
	cushion, err := spec.pad()
	if err != nil {
		return fmt.Errorf("a dog's bed's cushion: %w", err)
	}
	cord, err := spec.bedCord(seam)
	if err != nil {
		return fmt.Errorf("a dog's bed's cord: %w", err)
	}
	put := func(name string, shape *mesh.Mesh, of [3]float64, shade float64) {
		b.object.native = append(b.object.native, thing.Thing{Shape: shape,
			Motion: thing.Still(maths.Local()), Material: &thing.Material{
				Name: fmt.Sprintf("%s, %s", name, spec.Name), Satin: .95,
				Colour: maths.RGB(of[0]*shade, of[1]*shade, of[2]*shade)}})
	}
	put("dog bed cloth", cloth, spec.DogBed.Cloth, 1)
	put("dog bed cord", cord, spec.DogBed.Cloth, .55)
	put("fleece", fleece, spec.DogBed.Fleece, 1)
	put("slept on fleece", cushion, spec.DogBed.Fleece, .88)
	return nil
}

// bedCord is the cord in the seam between the cloth and the fleece.
func (spec vehiclePartSpec) bedCord(seam float64) (*mesh.Mesh, error) {
	const round, sides = 260, 8
	rows := make([][]maths.Vec, round)
	for i := range rows {
		at, out := spec.ring(2*math.Pi*float64(i)/round, seam)
		next, _ := spec.ring(2*math.Pi*(float64(i)+.5)/round, seam)
		side := out.Cross(next.Sub(at).Unit()).Unit()
		for k := range sides + 1 {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / sides)
			rows[i] = append(rows[i], at.Add(out.Scale(bedSeam*cos)).
				Add(side.Scale(bedSeam*sin)))
		}
	}
	return bedSkin(rows)
}
