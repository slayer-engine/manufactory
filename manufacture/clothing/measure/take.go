package measure

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Measures are a wearer's sizes in metres, by the names an author writes in
// a pattern. A name ending in -up or -down is a height from the waist.
type Measures map[string]float64

// The shares of the trunk's height between which each girth is looked for.
// The trunk runs from the fork of the legs to the root of the neck. Picked
// from the proportions of the library's human.
const (
	chestLow, chestHigh = .58, .82
	waistLow, waistHigh = .32, .56
	hipLow, hipHigh     = .02, .26
	tapeStep            = .006 // metres from one try to the next
	neckRoot            = .026 // metres from the neck's side to where the shoulder is met
	legMost             = 1.85 // knees round: past this it has both legs in it
	armMost             = 1.55 // elbows round: past this a tape has the chest in it too
)

// search is the height between two at which a girth is the most, or the
// least when sign is minus one, and the girth there.
func (body *Body) search(low, high, sign float64) (height, girth float64) {
	best := math.Inf(-1)
	axis := body.Bones[Trunk].From
	for at := low; at <= high; at += tapeStep {
		plane := level(at)
		plane.at = maths.V(axis.X, at, axis.Z)
		if body.armed(plane) {
			break // a tape goes under the arms, not over them
		}
		if one := body.girth(plane); one > 0 && sign*one > best {
			best, height, girth = sign*one, at, one
		}
	}
	return height, girth
}

// armed is whether a level cut's line round the trunk goes round an arm too.
func (body *Body) armed(plane cut) bool {
	bone := body.Bones[Side(Left, UpperArm)]
	share := (plane.at.Y - bone.From.Y) / (bone.To.Y - bone.From.Y)
	if share < 0 || share > 1 {
		return false
	}
	arm := plane.flat(bone.From.Add(bone.To.Sub(bone.From).Scale(share)))
	for _, line := range body.loops(plane) {
		if holds(line, flat{}) && holds(line, arm) {
			return true
		}
	}
	return false
}

// forkDrop is how far under the hip joint the legs part, as a share of the
// thigh. It is told from the joints and not from the skin, since thighs that
// touch would have it halfway to the knee. Picked from the library's human.
const forkDrop = .15

// fork is the height of the fork of the legs.
func (body *Body) fork() float64 {
	thigh := body.Bones[Side(Left, Thigh)]
	return thigh.From.Y - forkDrop*(thigh.From.Y-thigh.To.Y)
}

// Lap is a box round the front of the fork, where somebody's own body is
// bridged by what they wear next to it.
func (body *Body) Lap() *maths.Box {
	const aside, under, over, behind, ahead = .085, .075, .120, -.010, .260
	low := maths.V(body.Bones[Trunk].From.X-aside, body.fork()-under, body.Bones[Trunk].From.Z+behind)
	box := maths.NewBox(low, maths.V(low.X+2*aside, body.fork()+over, body.Bones[Trunk].From.Z+ahead))
	return &box
}

// TopAt is how high the skin is over a place aside from the middle, under
// the root of the neck.
func (body *Body) TopAt(aside float64) float64 {
	const near = .012 // metres either way that count as there
	top := math.Inf(-1)
	for _, at := range body.Rest {
		if math.Abs(math.Abs(at.X)-aside) < near && at.Y < body.Top {
			top = max(top, at.Y)
		}
	}
	return top
}

// limbs are the places along each limb the tape goes round.
var limbs = []struct {
	name, bone string
	share      float64
}{
	{"elbow", UpperArm, 1}, {"forearm", Forearm, .25},
	{"wrist", Forearm, .96}, {"knee", Thigh, 1},
	{"calf", Shin, .30}, {"ankle", Shin, .92},
}

// Take is every measure of a body, off its own skin at rest.
func (body *Body) Take() (Measures, error) {
	if err := body.Check(); err != nil {
		return nil, err
	}
	made := Measures{}
	fork, trunk := body.fork(), body.Bones[Trunk]
	tall := trunk.To.Y - fork
	at := func(share float64) float64 { return fork + share*tall }
	waist, girth := body.search(at(waistLow), at(waistHigh), -1)
	made["waist"] = girth
	chest, girth := body.search(at(chestLow), at(chestHigh), 1)
	made["chest"], made["chest-up"] = girth, chest-waist
	hip, girth := body.search(at(hipLow), at(hipHigh), 1)
	made["hip"], made["hip-down"] = girth, waist-hip
	made["waist-height"], made["body-rise"], made["inside-leg"] = waist, waist-fork, fork
	for _, one := range limbs {
		made[one.name] = body.limb(Side(Left, one.bone), one.share)
	}
	// the upper arm is measured as high as the tape still goes round it alone
	made["upper-arm"] = made["elbow"]
	for share := .9; share > .3; share -= .05 {
		one := body.limb(Side(Left, UpperArm), share)
		if one > armMost*made["elbow"] {
			break
		}
		made["upper-arm"] = max(made["upper-arm"], one)
	}
	thigh := body.Bones[Side(Left, Thigh)]
	// and the thigh as high as it goes round one leg alone
	for share := forkDrop + .02; share < .6; share += .03 {
		at := thigh.From.Add(thigh.To.Sub(thigh.From).Scale(share))
		under := level(at.Y)
		under.at = at
		if one := body.girth(under); one < legMost*made["knee"] {
			made["thigh"] = one
			break
		}
	}
	body.lengths(made, waist)
	for name, size := range made {
		if !(size > 0) {
			return nil, fmt.Errorf("%w: the tape finds no %s", ErrBody, name)
		}
	}
	return made, nil
}

// lengths are the measures along the body and across it.
func (body *Body) lengths(made Measures, waist float64) {
	trunk := body.Bones[Trunk]
	neck, girth := body.search(trunk.To.Y, body.Top, -1)
	made["neck"], made["neck-up"] = girth, neck-waist
	upper, fore := body.Bones[Side(Left, UpperArm)], body.Bones[Side(Left, Forearm)]
	thigh, shin := body.Bones[Side(Left, Thigh)], body.Bones[Side(Left, Shin)]
	made["shoulder-width"] = 2 * upper.From.X
	// the root of the neck is a little wider than the neck
	made["neck-width"] = girth / math.Pi * 1.16
	made["shoulder-up"] = body.TopAt(upper.From.X) - waist
	// where the neck comes out of the shoulders: just outside its column,
	// and up by what the shoulder rises in that much
	made["nape-up"] = body.TopAt(girth/(2*math.Pi)+neckRoot) + neckRoot/2 - waist
	made["upper-arm-length"] = upper.To.Sub(upper.From).Len()
	made["arm-length"] = made["upper-arm-length"] + fore.To.Sub(fore.From).Len()
	made["knee-aside"], made["ankle-aside"] = thigh.To.X, shin.To.X
	made["knee-down"] = waist - thigh.To.Y
	made["ankle-down"] = waist - shin.To.Y
}
