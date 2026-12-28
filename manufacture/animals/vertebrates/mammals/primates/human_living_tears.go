package primates

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// noiseAt is smooth noise at a place.
func noiseAt(seed uint64, at maths.Vec) float64 {
	return noise.Gradient(seed, at.X, at.Y, at.Z)
}

// tearHeight is how high the water stands at full wetness, in metres, at an
// angle round the opening: a third of a millimetre along the lower lid, less
// under the upper, and pooled at the inner corner.
func tearHeight(angle float64) float64 {
	sine, cosine := math.Sincos(angle)
	low := maths.Smooth(-.25, .35, -sine)
	pool := maths.Smooth(.55, .98, -cosine)
	return mix(mix(.00011, .00031, low), .00052, pool)
}

// tearProfile is how many corners go round the bead of water.
const tearProfile = 10

// tears is the bead of water between the lids and the eye, all the way round.
// Its front is hollow, as water is that climbs two walls, and that is what
// draws a lamp out into a bright line.
func (pose *HumanPose) tears(index int, wet float64) (thing.Thing, error) {
	rings := pose.human.lidRings[index]
	head, _ := pose.Frame("head")
	centre := pose.eyeCentre(index)
	forward := head.Direction(maths.ZAxis)
	scale := pose.human.spec.Stature / humanHeight
	var model humanMesh
	columns := make([][]int, len(rings.inner))
	for i, inner := range rings.inner {
		foot := pose.points[inner]
		up := foot.Sub(centre)
		section := tearSection{foot: foot, centre: centre, up: up.Unit(),
			reach: up.Len(), lid: pose.points[rings.outer[i]].Sub(foot).Unit(),
			high: wet * tearHeight(rings.angles[i]) * scale}
		section.over = forward.Sub(section.up.Scale(forward.Dot(section.up))).Unit()
		columns[i] = make([]int, tearProfile)
		for k := range tearProfile {
			at := section.corner(k)
			columns[i][k] = model.add(humanVertex{point: at, chart: at})
		}
	}
	for i := range columns {
		model.connect(columns[i], columns[(i+1)%len(columns)])
	}
	model.faceOut(centre)
	return model.painted(clearWater("living tears", .08))
}

// tearSection is the water at one place round the lids: where the lid meets
// the eye, the ways out of the eye, along the lid's edge and over the eye
// toward the opening's middle, and how high the water stands.
type tearSection struct {
	foot, lid, over, up, centre maths.Vec
	reach, high                 float64
}

// corner is one corner of the water's outline: the first seven along its
// hollow front, from the lid to the eye, and the rest hidden behind.
func (section tearSection) corner(k int) maths.Vec {
	const front, sunk = 7, .00034 // sunk under the eye's surface, in metres
	onLid := section.foot.Add(section.lid.Scale(.8 * section.high))
	turned := section.up.Add(section.over.Scale(section.high / section.reach)).Unit()
	onEye := section.centre.Add(turned.Scale(section.reach - sunk))
	hollow := section.foot.Add(section.over.Scale(.22 * section.high))
	if k < front {
		t := float64(k) / (front - 1)
		return onLid.Scale((1 - t) * (1 - t)).Add(hollow.Scale(2 * t * (1 - t))).
			Add(onEye.Scale(t * t))
	}
	switch k {
	case front:
		return onEye.Sub(turned.Scale(.0007))
	case front + 1:
		return section.foot.Sub(section.up.Scale(.0011))
	}
	return onLid.Sub(section.over.Scale(.0005))
}

// faceOut turns a closed skin the right way out, if it was wound inside out:
// the sum of what its faces sweep about a place is then less than nought.
func (model *humanMesh) faceOut(about maths.Vec) {
	volume := 0.0
	for _, face := range model.faces {
		a := model.vertices[face[0]].point.Sub(about)
		b := model.vertices[face[1]].point.Sub(about)
		c := model.vertices[face[2]].point.Sub(about)
		volume += a.Dot(b.Cross(c))
	}
	if volume >= 0 {
		return
	}
	for i, face := range model.faces {
		model.faces[i] = [3]int{face[0], face[2], face[1]}
	}
}

// fleshLump is one lump of the inner corner: how far its middle stands from
// the corner toward the iris and out, its half sizes across, up and out, all
// in metres, and its colour.
type fleshLump struct {
	aside, out float64
	half       maths.Vec
	colour     maths.Light
}

// fleshLumps are the pink flesh at the inner corner and the paler fold beside
// it. Colours are linear reflectance, picked by eye.
var fleshLumps = [...]fleshLump{
	{.00125, -.00130, maths.V(.00180, .00170, .00115), maths.RGB(.47, .205, .165)},
	{.0027, -.00150, maths.V(.00170, .00240, .00105), maths.RGB(.50, .31, .26)},
}

// flesh is the lumps of one eye's inner corner.
func (pose *HumanPose) flesh(index int) ([]thing.Thing, error) {
	side := humanSides[index]
	head, _ := pose.Frame("head")
	corner := pose.points[pose.human.lidRings[index].nose()]
	scale := pose.human.spec.Stature / humanHeight
	made := make([]thing.Thing, 0, len(fleshLumps))
	for number, one := range fleshLumps {
		seed := uint64(71 + 2*index + number)
		lump, err := one.ball(func(way maths.Vec) maths.Vec {
			rough := 1 + .10*noiseAt(seed, way.Scale(1.3))
			at := maths.V(side.sign*(one.aside+way.X*one.half.X*rough),
				way.Y*one.half.Y*rough, one.out+way.Z*one.half.Z*rough)
			return corner.Add(head.Direction(at).Scale(scale))
		})
		if err != nil {
			return nil, err
		}
		made = append(made, lump)
	}
	return made, nil
}

// nose is the corner of the inner ring nearest the nose.
func (rings lidRings) nose() int {
	best := 0
	for i, angle := range rings.angles {
		if math.Cos(angle) < math.Cos(rings.angles[best]) {
			best = i
		}
	}
	return rings.inner[best]
}

// ball is a lump as a wet pink ball, each way out put where place says.
func (one fleshLump) ball(place func(way maths.Vec) maths.Vec) (thing.Thing, error) {
	const around, rings = 48, 32
	var model humanMesh
	add := func(way maths.Vec) int {
		return model.add(humanVertex{point: place(way), chart: way})
	}
	var previous []int
	for ring := 1; ring < rings; ring++ {
		across, front := math.Sincos(math.Pi * (1 - float64(ring)/rings))
		rim := make([]int, around)
		for column := range rim {
			sine, cosine := math.Sincos(2 * math.Pi * float64(column) / around)
			rim[column] = add(maths.V(across*cosine, across*sine, front))
		}
		if ring > 1 {
			model.connect(previous, rim)
		} else {
			back := add(maths.V(0, 0, -1))
			for i, first := range rim {
				model.faces = append(model.faces,
					[3]int{rim[(i+1)%around], first, back})
			}
		}
		previous = rim
	}
	model.cap(previous, add(maths.V(0, 0, 1)))
	model.faceOut(place(maths.Vec{}))
	return model.painted(&thing.Material{Name: "living inner corner",
		Colour: one.colour, Gloss: .9, Index: tearIndex, Satin: .24})
}
