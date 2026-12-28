package pinnipeds

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A pelt is the seal's own skin, cut along the belly and laid flat with the
// hair up. Each ring round the body is measured from the spine along its
// curve, so nothing is stretched, and every place on it remembers where on
// the animal it was: the coat is painted from there.

// How a pelt is cut and how it lies. Picked.
const (
	// peltTail and peltNeck are the stations it is cut at, along X: behind
	// the ankles' narrowing and at the back of the head.
	peltTail, peltNeck = -.70, .585
	peltLong, peltWide = 180, 220 // steps along it and across
	peltTurns          = 96       // steps a ring is measured in
	// peltRag is how far the knife wandered, as a share of the half width.
	peltRag = .055
	// peltThick is the hide's thickness, peltRuck how high it ruckles, and
	// peltCurl how far its edge lifts, in metres.
	peltThick, peltRuck, peltCurl = .004, .009, .016
	// peltHair is how much closer the hair grows than on a seal seen from
	// across a beach, for a pelt that is walked on.
	peltHair = .72
)

// peltRing is a ring round the body measured out from the spine: the angle
// from the top of the back at each distance along the curve.
type peltRing struct {
	section sealSection
	length  float64 // from the spine to the belly
	turns   [peltTurns + 1]float64
}

// at is the skin at an angle round the ring, from the top of the back.
func (ring peltRing) at(turn float64) maths.Vec {
	return maths.V(ring.section.x, ring.section.y+ring.section.height*math.Cos(turn),
		ring.section.width*math.Sin(turn))
}

// measuredRing is a section's ring, with the way round it added up.
func measuredRing(section sealSection) peltRing {
	ring := peltRing{section: section}
	last := ring.at(0)
	for i := 1; i <= peltTurns; i++ {
		here := ring.at(math.Pi * float64(i) / peltTurns)
		ring.length += here.Sub(last).Len()
		ring.turns[i], last = ring.length, here
	}
	return ring
}

// place is the skin a distance out from the spine, port for less than nought.
func (ring peltRing) place(out float64) maths.Vec {
	far := math.Min(math.Abs(out), ring.length)
	i := 1
	for i < peltTurns && ring.turns[i] < far {
		i++
	}
	share := (far - ring.turns[i-1]) / (ring.turns[i] - ring.turns[i-1])
	return ring.at(math.Copysign(math.Pi*(float64(i-1)+share)/peltTurns, out))
}

// peltLaid is one place on a laid pelt: where it lies, and where it was.
type peltLaid struct{ here, rest maths.Vec }

// peltPlace lays the pelt out: along is from the tail at nought to the neck at
// one, across from one flank at minus one to the other at one. The pelt lies
// in x and z with its hair toward plus y and its neck toward plus x.
func peltPlace(outline sealOutline, seed uint64, along, across float64) peltLaid {
	// the two ends are cut round, not square
	round := .10 * (1 - math.Sqrt(math.Max(0, 1-across*across)))
	x := peltTail + (peltNeck-peltTail)*(along*(1-2*round)+round)
	ring := measuredRing(outline.at(x))
	side := math.Copysign(1, across)
	rag := 1 - peltRag*(.5+noise.Fractal(seed+51, x*5.5, side*3, 1.7, 3))
	out := across * ring.length * rag
	ruck := peltRuck * noise.Fractal(seed+52, x*3.2, out*3.2, 5.1, 3)
	curl := math.Pow(math.Abs(across), 9) * peltCurl *
		(.45 + noise.Fractal(seed+53, x*4, side*2, 2.9, 2))
	return peltLaid{here: maths.V(x, peltThick+math.Max(ruck+peltRuck*.5, 0)+math.Max(curl, 0), out),
		rest: ring.place(out)}
}

// HarborSealPelt is a harbor seal's skin laid flat with its fur on, for a
// seed: the hide, and the hair rooted in it. No two seeds are one animal.
func HarborSealPelt(seed uint64) ([]thing.Thing, error) {
	outline := harborSealOutline
	laid := make([][]peltLaid, peltLong+1)
	for i := range laid {
		laid[i] = make([]peltLaid, peltWide+1)
		for j := range laid[i] {
			laid[i][j] = peltPlace(outline, seed, float64(i)/peltLong, 2*float64(j)/peltWide-1)
		}
	}
	up := func(i, j int) maths.Vec {
		along := laid[min(i+1, peltLong)][j].here.Sub(laid[max(i-1, 0)][j].here)
		across := laid[i][min(j+1, peltWide)].here.Sub(laid[i][max(j-1, 0)].here)
		normal := across.Cross(along)
		if normal.Y < 0 {
			normal = normal.Neg()
		}
		return normal.Unit()
	}
	var hide, hair sealFurCloth
	for i := range laid {
		for j := range laid[i] {
			hide.corners = append(hide.corners, laid[i][j].here)
			hide.rest = append(hide.rest, laid[i][j].rest)
			hide.normals = append(hide.normals, up(i, j))
		}
	}
	at := func(i, j int) int { return i*(peltWide+1) + j }
	for i := range peltLong {
		for j := range peltWide {
			hide.faces = append(hide.faces, [3]int{at(i, j), at(i, j+1), at(i+1, j+1)},
				[3]int{at(i, j), at(i+1, j+1), at(i+1, j)})
		}
	}
	growPelt(&hair, hide, seed)
	coat := sealHide{pelt: harborSealPelt, outline: outline, seed: seed}
	skin, err := mesh.NewWithRestPoints(hide.corners, hide.rest, hide.faces, hide.normals, true)
	if err != nil {
		return nil, err
	}
	fur, err := mesh.NewWithRestPoints(hair.corners, hair.rest, hair.faces, hair.normals, true)
	if err != nil {
		return nil, err
	}
	under := *coat.look()
	under.Name, under.Texture, under.Gloss = "seal hide", sealDimmed{coat, sealUnderskin}, 0
	over := *coat.look()
	over.Name = "seal fur"
	return []thing.Thing{
		{Shape: skin, Material: &under, Motion: thing.Still(maths.Local())},
		{Shape: fur, Material: &over, Motion: thing.Still(maths.Local())},
	}, nil
}

// growPelt roots the hair in a laid hide. It lies from the neck toward the
// tail and a little out toward the flanks, as it did on the seal.
func growPelt(hair *sealFurCloth, hide sealFurCloth, seed uint64) {
	blade := sealFurFor(0)
	blade.spacing *= peltHair
	blade.lift *= .8
	for index, face := range hide.faces {
		a, b, c := hide.corners[face[0]], hide.corners[face[1]], hide.corners[face[2]]
		expected := b.Sub(a).Cross(c.Sub(a)).Len() / 2 / (blade.spacing * blade.spacing)
		count := int(expected)
		if noise.Hash3(seed, int64(index), -1, 0) < expected-float64(count) {
			count++
		}
		for strand := range count {
			random := func(channel int64) float64 {
				return noise.Hash3(seed, int64(index), int64(strand), channel)
			}
			across, along := random(1), random(2)
			if across+along > 1 {
				across, along = 1-across, 1-along
			}
			mix := func(of []maths.Vec) maths.Vec {
				return of[face[0]].Scale(1 - across - along).Add(of[face[1]].Scale(across)).
					Add(of[face[2]].Scale(along))
			}
			base, normal := mix(hide.corners), mix(hide.normals).Unit()
			// where feet have been the hair is pushed about
			trod := noise.Fractal(seed+61, base.X*5, base.Z*5, .4, 2)
			lie := maths.V(-1, 0, .35*base.Z)
			lie = maths.Rotation(maths.YAxis, .9*trod+(random(3)-.5)*sealFurScatter).Out(lie)
			lie = lie.Sub(normal.Scale(lie.Dot(normal))).Unit()
			long := blade.length * (1 + sealFurVary*(random(4)-.5)*2)
			hair.add(base, mix(hide.rest), normal, lie, long, blade)
		}
	}
}
