package walking

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// flat is a place in the plane a leg works in: ahead, and up.
type flat struct{ x, y float64 }

// from is the way from one place to another.
func (one flat) from(other flat) flat { return flat{one.x - other.x, one.y - other.y} }

// turned is a way turned by an angle, up from ahead.
func (one flat) turned(by float64) flat {
	sin, cos := math.Sincos(by)
	return flat{one.x*cos - one.y*sin, one.x*sin + one.y*cos}
}

// long is how long a way is, and angle which way it goes.
func (one flat) long() float64 { return math.Hypot(one.x, one.y) }

// angle is which way a way goes, up from ahead.
func (one flat) angle() float64 { return math.Atan2(one.y, one.x) }

// limb is one leg at rest, on the right: its joints from the body to the ball
// of its foot and then its toes, in the plane it works in, and where its toes
// are to the side of its first joint.
type limb struct {
	names  []string
	joints []flat
	out    float64
	first  maths.Vec
}

// limbOf is the leg at an end of a body, its toes the place given: ahead, and
// up.
func (body Body) limbOf(end int, toes [2]float64) (limb, error) {
	made := limb{names: legBones[end]}
	for i, name := range made.names {
		row, err := body.bone(name)
		if err != nil {
			return limb{}, err
		}
		if i == 0 {
			made.first = vec(row.From)
		}
		made.out = row.From[2] - made.first.Z
		made.joints = append(made.joints, flat{row.From[0], row.From[1]})
	}
	made.joints = append(made.joints, flat{toes[0], toes[1]})
	return made, nil
}

// toes is where the pads of the foot are at rest, on the right.
func (one limb) toes() maths.Vec {
	at := one.joints[len(one.joints)-1]
	return maths.V(at.x, at.y, one.first.Z+one.out)
}

// asked is what a leg is asked: where its toes are to be, in the rest space of
// the part it hangs on, the angles its pastern and its foot are to be at there,
// and how far its blade swings.
type asked struct {
	toes          maths.Vec
	pastern, foot float64
	blade         float64
}

// solve is the turns of a leg that put its toes where they are asked, in
// radians: how far the whole leg tips to the side, and each bone's swing
// against the bone above it. Short is how much longer it would have to be.
//
// The whole leg tips until its toes are in its own plane; there the foot and the
// pastern are laid out from the toes up, and the two long bones meet what is
// left as an elbow or a stifle does, the one bending back and the other ahead.
func (one limb) solve(ask asked) (tip float64, swings []float64, short float64) {
	d := ask.toes.Sub(one.first)
	below := -math.Sqrt(math.Max(d.Y*d.Y+d.Z*d.Z-one.out*one.out, 0))
	tip = math.Atan2(d.Z, d.Y) - math.Atan2(one.out, below)
	tip = way.NearTurn(tip, 0)
	n := len(one.joints)
	bone := func(i int) flat { return one.joints[i+1].from(one.joints[i]) }
	ball := flat{d.X, below}.from(bone(n - 2).turned(ask.foot))
	wrist := ball.from(bone(n - 3).turned(ask.pastern))
	upper, bends := 0, 1.
	top := flat{}
	above := 0.
	if len(one.names) == len(legBones[0]) {
		// a fore leg has its blade first
		upper, bends, above = 1, -1, ask.blade
		top = bone(0).turned(ask.blade)
		swings = append(swings, ask.blade)
	}
	reach := wrist.from(top)
	long, low := bone(upper).long(), bone(upper+1).long()
	far := math.Min(math.Max(reach.long(), math.Abs(long-low)+1e-6),
		long+low-1e-6)
	short = math.Max(reach.long()-far, 0)
	corner := math.Acos((long*long + far*far - low*low) / (2 * long * far))
	first := reach.angle() + bends*corner
	knee := flat{math.Cos(first) * long, math.Sin(first) * long}
	second := reach.from(knee).angle()
	turned := []float64{first - bone(upper).angle(),
		second - bone(upper+1).angle(), ask.pastern, ask.foot}
	for _, each := range turned {
		swings = append(swings, way.NearTurn(each-above, 0))
		above = each
	}
	return tip, swings, short
}

// turns is a solved leg as turns of its joints, on one side. The tip comes
// after the swing, so that the plane tips and not the bone in it.
func (one limb) turns(right bool, tip float64, swings []float64) []muscle.Turn {
	side := sideOf(right)
	if !right {
		tip = -tip
	}
	made := []muscle.Turn{}
	for i, swing := range swings {
		made = append(made, muscle.Turn{Joint: one.names[i] + side,
			Swing: swing / maths.Degree})
		if i == 0 {
			made = append(made, muscle.Turn{Joint: one.names[0] + side,
				Roll: tip / maths.Degree})
		}
	}
	return made
}

// sideOf is what a joint's name ends with on a side.
func sideOf(right bool) string {
	if right {
		return "-right"
	}
	return "-left"
}
