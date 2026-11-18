package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// An opening replaces a rectangle in the body grid with a flipper
// whose first ring shares the opening's exact vertex indices.
type sealOpening struct {
	start, end  int
	first, last int
	side        float64
	hind        bool
}

var sealOpenings = [...]sealOpening{
	{22, 26, 6, 10, 1, false},
	{22, 26, 14, 18, -1, false},
	{2, 6, 4, 9, 1, true},
	{2, 6, 15, 20, -1, true},
}

// NewSealRig builds the rest skin once. Both foreflippers and both hind
// flippers grow out of the same indexed shell as the trunk and head.
func NewSealRig() *SealRig {
	return newSealRig(sealShoulder)
}

// NewSealRigWithFlex uses the same rest skin with a different spine
// articulation. The start is an X coordinate in metres on the rest body.
func NewSealRigWithFlex(start float64) (*SealRig, error) {
	if math.IsNaN(start) || start < -.16 || start > .52 {
		return nil, fmt.Errorf("seal rig: flex start outside [-0.16, 0.52] m")
	}
	return newSealRig(start), nil
}

func newSealRig(start float64) *SealRig {
	rig := &SealRig{flexStart: start}
	rings := (HarborSealPose{}).body()
	for _, ring := range rings {
		for _, point := range ring {
			point = sealMuzzle(point)
			rig.add(point, point.X, 0, 0)
		}
	}
	for row := 0; row+1 < len(rings); row++ {
		for column := range sealSections {
			if !sealHole(row, column) {
				next := (column + 1) % sealSections
				rig.join(sealIndex(row, column), sealIndex(row, next),
					sealIndex(row+1, next), sealIndex(row+1, column))
			}
		}
	}
	rig.cap(sealBodyLoop(0), alfaMiddle(rings[0]), true, 0, 0)
	last := len(rings) - 1
	rig.cap(sealBodyLoop(last), alfaMiddle(rings[last]), false, 0, 0)
	for limb, opening := range sealOpenings {
		rig.branch(limb, opening)
	}
	rig.orient()
	rig.rest = make([]maths.Vec, len(rig.vertices))
	for index, vertex := range rig.vertices {
		rig.rest[index] = vertex.point
	}
	return rig
}

// The two whisker pads swell out of the same skin as the bridge and jaw.
// Keep the centre of the upper muzzle clear for the shallow nose break.
func sealMuzzle(point maths.Vec) maths.Vec {
	along := 1 - maths.Smooth(0, 1, math.Abs(point.X-.772)/.072)
	pad := 1 - maths.Smooth(0, 1, math.Abs(point.Y-.047)/.042)
	point.Z *= 1 + .23*along*pad
	bridge := 1 - maths.Smooth(0, 1, math.Abs(point.Z)/.060)
	upper := maths.Smooth(.077, .121, point.Y)
	point.Y -= .012 * along * bridge * upper
	// The outer forehead gives the eye an upper rim continuous with the skull.
	brow := 1 - maths.Smooth(0, 1, math.Abs(point.X-.660)/.068)
	corner := 1 - maths.Smooth(0, 1, math.Abs(math.Abs(point.Z)-.075)/.045)
	point.Y += .021 * brow * corner * maths.Smooth(.103, .146, point.Y)
	return point
}

func sealHole(row, column int) bool {
	for _, hole := range sealOpenings {
		if row >= hole.start && row < hole.end &&
			column >= hole.first && column < hole.last {
			return true
		}
	}
	return false
}

func sealIndex(row, column int) int { return row*sealSections + column }

func sealBodyLoop(row int) []int {
	loop := make([]int, sealSections)
	for column := range loop {
		loop[column] = sealIndex(row, column)
	}
	return loop
}

func (hole sealOpening) boundary() []int {
	loop := make([]int, 0, 2*(hole.end-hole.start+hole.last-hole.first))
	for column := hole.first; column < hole.last; column++ {
		loop = append(loop, sealIndex(hole.start, column))
	}
	for row := hole.start; row < hole.end; row++ {
		loop = append(loop, sealIndex(row, hole.last))
	}
	for column := hole.last; column > hole.first; column-- {
		loop = append(loop, sealIndex(hole.end, column))
	}
	for row := hole.end; row > hole.start; row-- {
		loop = append(loop, sealIndex(row, hole.first))
	}
	return loop
}

func (rig *SealRig) add(point maths.Vec, station float64, limb int, weight float64) int {
	index := len(rig.vertices)
	rig.vertices = append(rig.vertices, sealVertex{point, station, limb, weight})
	return index
}

func (rig *SealRig) join(first, second, third, fourth int) {
	rig.faces = append(rig.faces, [3]int{first, second, third},
		[3]int{first, third, fourth})
}

func (rig *SealRig) cap(loop []int, centre maths.Vec, reverse bool, limb int, weight float64) {
	station := centre.X
	if weight > 0 {
		station = rig.limbs[limb].root.X
	}
	pole := rig.add(centre, station, limb, weight)
	for index, first := range loop {
		second := loop[(index+1)%len(loop)]
		if reverse {
			first, second = second, first
		}
		rig.faces = append(rig.faces, [3]int{pole, first, second})
	}
}

type sealBranchRing struct {
	dx, dy, dz, width, height, turn, influence float64
}

var foreBranch = []sealBranchRing{
	{-.011, -.019, .047, .99, .86, .08, .44},
	{-.043, -.042, .092, 1.03, .63, .26, .66},
	{-.087, -.063, .130, .98, .40, .53, .87},
	{-.136, -.083, .156, .71, .29, .70, 1},
	{-.189, -.089, .176, .37, .16, .77, 1},
	{-.211, -.089, .178, .12, .08, .77, 1},
}

var hindBranch = []sealBranchRing{
	{-.018, -.007, .040, .87, .84, .35, .18},
	{-.065, -.015, .066, .88, .70, .74, .53},
	{-.127, -.024, .091, 1.16, .55, 1.05, .85},
	{-.198, -.027, .110, 1.37, .38, 1.26, 1},
	{-.253, -.025, .120, 1.20, .24, 1.38, 1},
	{-.282, -.019, .126, .63, .14, 1.38, 1},
	{-.294, -.017, .128, .23, .09, 1.38, 1},
}

func (rig *SealRig) branch(limb int, hole sealOpening) {
	boundary := hole.boundary()
	root := maths.Vec{}
	for _, index := range boundary {
		root = root.Add(rig.vertices[index].point.Scale(1 / float64(len(boundary))))
	}
	profile := foreBranch
	if hole.hind {
		profile = hindBranch
	}
	rig.limbs[limb] = sealLimb{root: root, side: hole.side, hind: hole.hind}
	if !hole.hind {
		rig.shoulder(limb, hole)
	}
	previous := boundary
	for _, section := range profile {
		ring, centre := rig.branchRing(limb, boundary, section)
		for index, first := range previous {
			next := (index + 1) % len(previous)
			rig.join(first, previous[next], ring[next], ring[index])
		}
		previous = ring
		rig.limbs[limb].tip = centre
	}
	rig.cap(previous, rig.limbs[limb].tip, false, limb, 1)
}

// shoulder carries the foreflipper's movement into the surrounding trunk
// skin, with an influence that falls off away from the shared root.
func (rig *SealRig) shoulder(limb int, hole sealOpening) {
	const rows, columns = 4, 2
	const rootInfluence = .27
	for row := hole.start - rows; row <= hole.end+rows; row++ {
		for column := hole.first - columns; column <= hole.last+columns; column++ {
			long := max(0, max(hole.start-row, row-hole.end))
			across := max(0, max(hole.first-column, column-hole.last))
			reach := math.Hypot(float64(long)/rows, float64(across)/columns)
			if reach < 1 {
				point := &rig.vertices[sealIndex(row, column)]
				point.limb = limb
				point.weight = rootInfluence * (1 - sealEase(reach))
			}
		}
	}
}

func (rig *SealRig) branchRing(limb int, boundary []int, section sealBranchRing) ([]int, maths.Vec) {
	joint := rig.limbs[limb]
	to := joint.root.Add(maths.V(section.dx, section.dy, joint.side*section.dz))
	turn := maths.Rotation(maths.Up, -joint.side*section.turn)
	ring := make([]int, 0, len(boundary))
	for _, index := range boundary {
		base := rig.vertices[index].point
		offset := base.Sub(joint.root)
		shaped := maths.V(offset.X*section.width, offset.Y*section.height,
			offset.Z*(1-section.influence))
		station := base.X + section.influence*(joint.root.X-base.X)
		ring = append(ring, rig.add(to.Add(turn.Out(shaped)), station, limb, section.influence))
	}
	return ring, to
}

func (rig *SealRig) orient() {
	var signedVolume float64
	for _, face := range rig.faces {
		a, b, c := rig.vertices[face[0]].point, rig.vertices[face[1]].point, rig.vertices[face[2]].point
		signedVolume += a.Dot(b.Cross(c))
	}
	if signedVolume < 0 {
		for index := range rig.faces {
			face := &rig.faces[index]
			face[1], face[2] = face[2], face[1]
		}
	}
}
