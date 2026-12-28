package clothing

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/scrith/maths"
)

// The reference arm and leg joints of the adult, in metres, which the
// pose's frames carry to where they are.
var (
	restShoulder = maths.V(.181, 1.327, -.005)
	restElbow    = maths.V(.229, 1.061, -.025)
	restWrist    = maths.V(.253, .820, -.004)
)

// armReach is how far from the arm's bones, in metres, skin still counts
// as arm; armRoot is the height over which the shoulder is trunk.
const (
	armReach = .062
	armRoot  = 1.30
	armInner = .15
)

// limb is one arm as it is posed: its joints and its skin.
type limb struct {
	shoulder, elbow, wrist maths.Vec
	skin                   []maths.Vec
}

// wearer is the posed body parted into what each piece of cloth goes over.
type wearer struct {
	trunk []maths.Vec
	arms  [2]limb
}

// beside is how far a place is from the segment from a to b.
func beside(at, a, b maths.Vec) float64 {
	along := b.Sub(a)
	share := min(max(at.Sub(a).Dot(along)/along.Dot(along), 0), 1)
	return at.Sub(a.Add(along.Scale(share))).Len()
}

// measure parts a posed adult into trunk and arms.
func measure(pose *primates.HumanPose) (wearer, error) {
	var body wearer
	for i, side := range [2]struct {
		name string
		sign float64
	}{{"left", 1}, {"right", -1}} {
		upper, one := pose.Frame(side.name + "-upper-arm")
		fore, two := pose.Frame(side.name + "-forearm")
		if !one || !two {
			return body, ErrCoat
		}
		mirror := func(p maths.Vec) maths.Vec { return maths.V(side.sign*p.X, p.Y, p.Z) }
		body.arms[i] = limb{shoulder: upper.Apply(mirror(restShoulder)),
			elbow: upper.Apply(mirror(restElbow)), wrist: fore.Apply(mirror(restWrist))}
	}
	for _, at := range pose.Points() {
		owner := -1
		for i, arm := range body.arms {
			hand := arm.wrist.Add(arm.wrist.Sub(arm.elbow).Unit().Scale(.11))
			near := min(beside(at, arm.shoulder, arm.elbow), beside(at, arm.elbow, arm.wrist),
				beside(at, arm.wrist, hand))
			if near < armReach && at.Y < armRoot && math.Abs(at.X) > armInner {
				owner = i
			}
		}
		if owner < 0 {
			body.trunk = append(body.trunk, at)
			continue
		}
		body.arms[owner].skin = append(body.arms[owner].skin, at)
	}
	return body, nil
}
