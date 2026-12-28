package form

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
)

// section is one cut across the trunk: its half breadth, how far it goes
// ahead of the middle and behind, and where its middle is.
type section struct{ height, broad, ahead, behind float64 }

// oval is the half breadth of an oval of a girth, whose depth is a share of
// its breadth, by Ramanujan's first rule.
func oval(girth, depth float64) float64 {
	round := math.Pi * (3*(1+depth) - math.Sqrt((3+depth)*(1+3*depth)))
	return girth / round
}

// sections are the trunk from the fork up. The depths are picked.
func (build Build) sections() []section {
	tall := build.Stature
	one := func(share, girth, depth, front float64) section {
		broad := oval(girth, depth)
		return section{share * tall, broad, 2 * front * depth * broad, 2 * (1 - front) * depth * broad}
	}
	chest := one(chestShare, build.Chest, .82, build.Front)
	yoke := section{shoulderShare * tall, .43 * build.Shoulders, .062, .078}
	neck := one(neckShare, build.Neck, .98, .5)
	return []section{
		one(forkShare-.03, .80*build.Hip, .80, .46), one(forkShare, .93*build.Hip, .78, .46),
		one(hipShare, build.Hip, .76, .44), one((hipShare+waistShare)/2, (.55*build.Hip + .45*build.Waist), .74, .48),
		one(waistShare, build.Waist, .74, .52), one((waistShare+chestShare)/2, .46*build.Waist+.52*build.Chest, .72, .54),
		chest, one(.6*chestShare+.4*shoulderShare, .90*build.Chest, .84, .50),
		yoke, neck, {topShare * tall, neck.broad, neck.ahead, neck.behind},
	}
}

// between is the trunk's section at a height, eased from table to table.
func between(table []section, height float64) section {
	last := len(table) - 1
	if height <= table[0].height {
		return table[0]
	}
	for i := range last {
		low, high := table[i], table[i+1]
		if height > high.height {
			continue
		}
		// a cubic through four sections, so the sides have no corners
		before, after := table[max(i-1, 0)], table[min(i+2, last)]
		t := (height - low.height) / (high.height - low.height)
		bend := func(a, b, c, d float64) float64 {
			return b + .5*t*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a)))
		}
		return section{height, bend(before.broad, low.broad, high.broad, after.broad),
			bend(before.ahead, low.ahead, high.ahead, after.ahead),
			bend(before.behind, low.behind, high.behind, after.behind)}
	}
	return table[last]
}

// trunk is about how far a place is outside the trunk.
func trunk(table []section, at maths.Vec) float64 {
	cut := between(table, at.Y)
	deep := cut.ahead
	if at.Z < 0 {
		deep = cut.behind
	}
	share := math.Hypot(at.X/cut.broad, at.Z/deep)
	steep := math.Hypot(at.X/(cut.broad*cut.broad), at.Z/(deep*deep))
	aside := -min(cut.broad, deep)
	if steep > 0 {
		aside = share * (share - 1) / steep
	}
	return max(aside, at.Y-table[len(table)-1].height)
}

// stage is a place along a limb and how thick it is there.
type stage struct {
	at     maths.Vec
	radius float64
}

// limb is how far a place is outside a run of stages.
func limb(run []stage, at maths.Vec) float64 {
	best := math.Inf(1)
	for k := range len(run) - 1 {
		from, to := run[k], run[k+1]
		along := to.at.Sub(from.at)
		share := min(max(at.Sub(from.at).Dot(along)/along.Dot(along), 0), 1)
		eased := share * share * (3 - 2*share)
		radius := from.radius + (to.radius-from.radius)*eased
		best = min(best, at.Sub(from.at.Add(along.Scale(share))).Len()-radius)
	}
	return best
}

// blend is the lesser of two distances, rounded where they are alike.
func blend(one, two, width float64) float64 {
	near := max(width-math.Abs(one-two), 0) / width
	return min(one, two) - width*near*near/4
}

// arm is one arm's stages, ending in a rounded wrist: a form has no hand.
func (build Build) arm(upper, fore measure.Bone) []stage {
	at := func(bone measure.Bone, share float64) maths.Vec {
		return bone.From.Add(bone.To.Sub(bone.From).Scale(share))
	}
	round := func(girth float64) float64 { return girth / (2 * math.Pi) }
	return []stage{{at(upper, .04), round(1.12 * build.UpperArm)}, {at(upper, .45), round(build.UpperArm)},
		{at(upper, 1), round(.88 * build.UpperArm)}, {at(fore, .25), round(.87 * build.UpperArm)},
		{at(fore, .96), round(build.Wrist)}, {at(fore, 1.12), round(build.Wrist)}}
}

// leg is one leg's stages, down to a plain foot.
func (build Build) leg(thigh, shin measure.Bone) (leg, foot []stage) {
	at := func(bone measure.Bone, share float64) maths.Vec {
		return bone.From.Add(bone.To.Sub(bone.From).Scale(share))
	}
	round := func(girth float64) float64 { return girth / (2 * math.Pi) }
	leg = []stage{{at(thigh, 0), round(build.Thigh)}, {at(thigh, .22), round(build.Thigh)},
		{at(thigh, .65), round(.52*build.Thigh + .48*build.Knee)}, {at(thigh, 1), round(build.Knee)},
		{at(shin, .30), round(build.Calf)}, {at(shin, .70), round(.4*build.Calf + .6*build.Ankle)},
		{at(shin, .95), round(build.Ankle)}}
	heel := shin.To
	foot = []stage{{maths.V(heel.X, .036, -.030), .036}, {maths.V(heel.X, .038, .045), .036},
		{maths.V(1.08*heel.X, .026, .150), .026}}
	return leg, foot
}

// The widths, in metres, over which the limbs run into the trunk.
const (
	armBlend  = .060
	legBlend  = .045
	footBlend = .040
)

// field is how far any place is outside the resting form.
func (build Build) field(bones map[string]measure.Bone) func(maths.Vec) float64 {
	table := build.sections()
	name := measure.Side
	left := measure.Left
	arm := build.arm(bones[name(left, measure.UpperArm)], bones[name(left, measure.Forearm)])
	leg, foot := build.leg(bones[name(left, measure.Thigh)], bones[name(left, measure.Shin)])
	low := table[1].height
	return func(at maths.Vec) float64 {
		// the form is the same on both sides, and is joined down the middle
		there := maths.V(math.Abs(at.X), at.Y, at.Z)
		away := maths.V(-there.X, at.Y, at.Z)
		body := trunk(table, there)
		if at.Y < low {
			// under the fork there is only a rounded end to it
			under := low - at.Y
			body = math.Hypot(max(body+.03, 0), under) - .03
		}
		legs := blend(blend(limb(leg, there), limb(foot, there), footBlend), limb(leg, away), .012)
		return blend(blend(body, legs, legBlend), limb(arm, there), armBlend)
	}
}

// box is a box the resting form is well inside.
func (build Build) box() maths.Box {
	const room = .06
	wide := build.Shoulders/2 + math.Sin(armSplay)*1.12*build.Arm + .5*build.UpperArm
	deep := .5 * build.Chest / 2
	return maths.NewBox(maths.V(-wide, -room, -deep), maths.V(wide, topShare*build.Stature+room, deep))
}
