// Package form makes a tailor's dress form: a plain linen figure with arms
// and legs and no head, made to a table of measures, in any pose.
package form

import (
	"errors"
	"fmt"
	"math"
	"sync"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
)

// ErrForm is a form or a pose there is not.
var ErrForm = errors.New("wardrobe/form: no such form")

// Build is the table a form is made to, girths and lengths in metres.
type Build struct {
	Stature, Neck, Chest, Waist, Hip float64
	Shoulders                        float64 // joint to joint
	Arm                              float64 // shoulder to wrist
	UpperArm, Wrist                  float64
	Thigh, Knee, Calf, Ankle         float64
	// Front is how much of the chest's depth is ahead of the middle.
	Front float64
}

// Builds are the forms there are. Chest, waist and hip are pairs of
// EN 13402-3 as its article in Wikipedia tabulates them (read 2026-12-23,
// https://en.wikipedia.org/wiki/EN_13402), as are the statures, and the
// tall one's neck and arm. The rest is picked.
var Builds = map[string]Build{
	"middling": {Stature: 1.68, Neck: .355, Chest: .96, Waist: .80, Hip: 1.04, Shoulders: .350,
		Arm: .545, UpperArm: .295, Wrist: .162, Thigh: .585, Knee: .375, Calf: .365, Ankle: .235, Front: .60},
	"slight": {Stature: 1.60, Neck: .330, Chest: .84, Waist: .68, Hip: .92, Shoulders: .325,
		Arm: .515, UpperArm: .255, Wrist: .150, Thigh: .485, Knee: .345, Calf: .335, Ankle: .218, Front: .60},
	"round": {Stature: 1.64, Neck: .390, Chest: 1.22, Waist: 1.06, Hip: 1.27, Shoulders: .450,
		Arm: .530, UpperArm: .370, Wrist: .175, Thigh: .690, Knee: .430, Calf: .410, Ankle: .255, Front: .61},
	"tall-broad": {Stature: 1.92, Neck: .420, Chest: 1.08, Waist: .96, Hip: 1.06, Shoulders: .420,
		Arm: .635, UpperArm: .345, Wrist: .182, Thigh: .575, Knee: .410, Calf: .395, Ankle: .250, Front: .55},
}

// The poses a form can stand in.
const (
	Standing  = "standing"
	ArmRaised = "arm-raised"
	// ArmsEased stands with both arms a little out, as anybody's are in a
	// coat.
	ArmsEased = "arms-eased"
)

// turned is how far a pose lifts an arm out to the side from where it rests
// and bends its elbow up, in radians.
type turned struct{ lift, bend float64 }

// stance is what a pose does with the left arm and the right.
type stance struct{ left, right turned }

// hanging brings an arm down to the side from where it rests.
var hanging = turned{lift: -.39, bend: .06}

// eased holds an arm a hand's breadth off the side.
var eased = turned{lift: -.20, bend: .10}

// poses are each pose's turns. Picked: a hand held up to a high shelf.
var poses = map[string]stance{Standing: {hanging, hanging}, ArmsEased: {eased, eased},
	ArmRaised: {turned{lift: 1.75, bend: .45}, hanging}}

// Heights of the form's landmarks as shares of its stature. Picked from the
// proportions of the library's human.
const (
	forkShare     = .462
	hipShare      = .515
	waistShare    = .615
	chestShare    = .708
	shoulderShare = .800
	neckShare     = .838
	topShare      = .868
	kneeShare     = .268
	ankleShare    = .045
)

// armSplay is how far the resting arms stand out from the sides, in radians.
// They rest clear of it, so that a tape goes under them and a sleeve on.
const armSplay = .58

// New is a named form in a named pose.
func New(name, pose string) (*measure.Body, error) {
	if _, ok := Builds[name]; !ok {
		return nil, fmt.Errorf("%w: %q", ErrForm, name)
	}
	turn, ok := poses[pose]
	if !ok {
		return nil, fmt.Errorf("%w: pose %q", ErrForm, pose)
	}
	fitted, err := fittedOnce[name]()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return fitted.body(turn), nil
}

// fittedOnce is each form fitted to its table, worked out when first asked.
var fittedOnce = func() map[string]func() (Build, error) {
	all := map[string]func() (Build, error){}
	for name, build := range Builds {
		all[name] = sync.OnceValues(build.fitted)
	}
	return all
}()

// fittings is how many times a form is measured and let out or taken in.
const fittings = 3

// fitted is a build let out and taken in until a tape round the form made
// from it gives the first build's girths back.
func (build Build) fitted() (Build, error) {
	made := build
	for range fittings {
		taken, err := made.body(stance{}).Take()
		if err != nil {
			return made, err
		}
		made.Chest *= build.Chest / taken["chest"]
		made.Waist *= build.Waist / taken["waist"]
		made.Hip *= build.Hip / taken["hip"]
		made.Neck *= build.Neck / taken["neck"]
	}
	return made, nil
}

// body is the form's skin at rest, which is how it stands to be dressed, and
// as the pose has it.
func (build Build) body(turn stance) *measure.Body {
	rest := build.bones(stance{})
	made := &measure.Body{Bones: rest, Top: topShare * build.Stature}
	made.Rest, made.Faces = contour(build.field(rest), build.box())
	made.Between = func(share float64) []maths.Vec {
		part := func(one turned) turned { return turned{share * one.lift, share * one.bend} }
		bones := build.bones(stance{part(turn.left), part(turn.right)})
		posed := make([]maths.Vec, len(made.Rest))
		for i, at := range made.Rest {
			posed[i] = build.pointed(build.carried(bones, at), (1-share)*pointing)
		}
		return posed
	}
	made.Posed = made.Between(1)
	return made
}

// How far the toes are pointed down while a leg goes into its cloth, as
// anybody's are, in radians, and over what height the ankle takes the bend,
// in metres. Without it a hem is caught on the foot. Picked.
const (
	pointing    = 1.0
	ankleSpread = .035
)

// pointed is a place of the skin with the feet turned down about the ankles.
func (build Build) pointed(at maths.Vec, angle float64) maths.Vec {
	ankle := maths.V(at.X, ankleShare*build.Stature, 0)
	hold := 1 - maths.Smooth(-ankleSpread, ankleSpread, at.Y-ankle.Y)
	return about(ankle, maths.About(maths.XAxis, angle*hold))(at)
}

// bones are the form's joints and what the pose does with them.
func (build Build) bones(turn stance) map[string]measure.Bone {
	tall := build.Stature
	bones := map[string]measure.Bone{measure.Trunk: {Carry: measure.Still,
		From: maths.V(0, forkShare*tall, 0), To: maths.V(0, neckShare*tall, 0)}}
	for _, side := range [2]struct {
		name string
		sign float64
		turn turned
	}{{measure.Left, 1, turn.left}, {measure.Right, -1, turn.right}} {
		aside := func(x, y float64) maths.Vec { return maths.V(side.sign*x, y, 0) }
		shoulder := aside(build.Shoulders/2, (shoulderShare-.016)*tall)
		sine, cosine := math.Sincos(armSplay)
		down := aside(sine, -cosine)
		elbow := shoulder.Add(down.Scale(.54 * build.Arm))
		wrist := shoulder.Add(down.Scale(build.Arm))
		lift := about(shoulder, maths.About(maths.V(0, 0, 1), side.sign*side.turn.lift))
		fold := about(elbow, maths.About(maths.V(0, 0, 1), side.sign*side.turn.bend))
		bend := func(at maths.Vec) maths.Vec { return lift(fold(at)) }
		// the legs stand far enough apart for cloth to go between them
		apart := max(.054*tall, build.Thigh/(2*math.Pi)+.006)
		hip := aside(apart, (forkShare+.03)*tall)
		knee, ankle := aside(apart, kneeShare*tall), aside(apart+.003*tall, ankleShare*tall)
		bones[measure.Side(side.name, measure.UpperArm)] = measure.Bone{From: shoulder, To: elbow, Carry: lift}
		bones[measure.Side(side.name, measure.Forearm)] = measure.Bone{From: elbow, To: wrist, Carry: bend}
		bones[measure.Side(side.name, measure.Thigh)] = measure.Bone{From: hip, To: knee, Carry: measure.Still}
		bones[measure.Side(side.name, measure.Shin)] = measure.Bone{From: knee, To: ankle, Carry: measure.Still}
	}
	return bones
}

// about is a turn about a place.
func about(centre maths.Vec, turn maths.Orientation) func(maths.Vec) maths.Vec {
	return func(at maths.Vec) maths.Vec { return centre.Add(turn.Out(at.Sub(centre))) }
}

// The widths over which the pose's bend is spread at the shoulder and the
// elbow, in metres.
const (
	shoulderSpread = .085
	elbowSpread    = .055
)

// carried is a place of the resting skin, posed.
func (build Build) carried(bones map[string]measure.Bone, at maths.Vec) maths.Vec {
	side, sign := measure.Left, 1.0
	if at.X < 0 {
		side, sign = measure.Right, -1
	}
	upper, fore := bones[measure.Side(side, measure.UpperArm)], bones[measure.Side(side, measure.Forearm)]
	along := upper.To.Sub(upper.From).Unit()
	past := at.Sub(upper.From)
	// the arm is whatever is out past a slanted cut through the armhole,
	// and near its own bones
	out := sign*past.X*.97 - .22*past.Y
	arm := maths.Smooth(-shoulderSpread*.45, shoulderSpread*.55, out)
	reach := past.Dot(along)
	aside := past.Sub(along.Scale(reach)).Len()
	arm *= maths.Smooth(-.03, .03, reach+.06) * (1 - maths.Smooth(.9, 1.5, aside/(.16*build.UpperArm+.05)))
	bent := maths.Smooth(-elbowSpread, elbowSpread, at.Sub(upper.To).Dot(along))
	posed := upper.Carry(at).Scale(1 - bent).Add(fore.Carry(at).Scale(bent))
	return at.Scale(1 - arm).Add(posed.Scale(arm))
}
