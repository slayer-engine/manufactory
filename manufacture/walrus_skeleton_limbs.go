package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// A flipper is a hand: a row of carpals or tarsals, five long bones of the
// palm or sole, and the bones of five digits, two in the first digit and
// three in each other, as a carnivoran has (chosen; no walrus source read
// for the count). Lengths in metres, chosen. In the hind flipper the first
// and fifth digits are the longest, as in a pinniped's (chosen).
var (
	walrusForePalm   = [walrusDigitCount]float64{.11, .12, .115, .11, .10}
	walrusForeDigits = [walrusDigitCount][]float64{
		{.12, .10}, {.10, .08, .06}, {.095, .075, .055},
		{.09, .07, .05}, {.085, .065, .045},
	}
	walrusHindSole   = [walrusDigitCount]float64{.14, .12, .11, .12, .14}
	walrusHindDigits = [walrusDigitCount][]float64{
		{.13, .10}, {.09, .07, .05}, {.085, .065, .045},
		{.09, .07, .05}, {.12, .09, .06},
	}
)

// walrusHand is how a flipper's rays are laid: the joint at its root
// (wrist or ankle), along the flipper and across it toward the first
// digit; which flipper and side, and the name of its palm bones; the
// lengths of each ray's bones; the spacing and fan of the rays; and the
// carpal or tarsal each ray hangs from.
type walrusHand struct {
	root, along, across  maths.Vec
	kind, side, palmName string
	palm                 [walrusDigitCount]float64
	digits               [walrusDigitCount][]float64
	spacing, fan         float64
	carriers             [walrusDigitCount]string
}

// walrusFlipperFrame is along and across for a flipper pointing along
// direction, its sole down: across is level and square to along, toward
// the first digit.
func walrusFlipperFrame(direction maths.Vec) (along, across maths.Vec) {
	along = direction.Unit()
	across = maths.V(along.Z, 0, -along.X).Unit()
	return along, across
}

// walrusForeLimb lays one fore limb: shoulder blade on the chest wall,
// upper arm back and down inside the body, forearm out to the wrist at the
// body wall, and the hand of bones lying back along the ground.
func walrusForeLimb(body *skeleton, side float64) {
	name := walrusSideName(side)
	shoulder := maths.V(.62, -.06, side*.25)
	blade := shoulder.Add(maths.V(-.40, .88, -side*.20).Unit().
		Scale(walrusScapulaLength))
	body.add("scapula "+name, "thoracic 4", shoulder, flatBone{from: shoulder,
		to: blade, width: .220282 * walrusBullScale / 2, thickness: .012,
		start: .25, facing: maths.V(0, 0, 1)})
	elbow := shoulder.Add(maths.V(-.70, -.55, side*.45).Unit().
		Scale(walrusHumerusLength))
	body.add("humerus "+name, "scapula "+name, shoulder,
		longBone{from: shoulder, to: elbow, radius: .052, shaft: .55})
	forearm := maths.V(.35, -.45, side*.75).Unit()
	along, across := walrusFlipperFrame(maths.V(-.75, -.10, side*.65))
	wrist := elbow.Add(forearm.Scale(walrusRadiusLength)).Add(across.Scale(.02))
	behind := across.Scale(-.025)
	body.add("radius "+name, "humerus "+name, elbow, longBone{
		from: elbow.Add(across.Scale(.02)), to: wrist, radius: .026, shaft: .6})
	// The ulna hangs from the radius, so the forearm bends at the elbow
	// as one.
	body.add("ulna "+name, "radius "+name, elbow, longBone{
		from:   elbow.Sub(forearm.Scale(.06)).Add(behind),
		to:     elbow.Add(forearm.Scale(walrusUlnaLength - .06)).Add(behind),
		radius: .030, shaft: .6})
	walrusCarpus(body, wrist, along, across, name)
	walrusDigits(body, walrusHand{root: wrist, along: along, across: across,
		kind: "fore", side: name, palmName: "metacarpal", palm: walrusForePalm,
		digits: walrusForeDigits, spacing: .028, fan: .06,
		carriers: [walrusDigitCount]string{"trapezium", "trapezoid", "magnum",
			"unciform", "unciform"}})
}

// walrusCarpus lays the wrist bones, as a carnivoran has them: the
// scapholunar, cuneiform and pisiform, then the trapezium, trapezoid,
// magnum and unciform. The scapholunar hangs from the radius and turns at
// the wrist; the others hang from it. Places chosen.
func walrusCarpus(body *skeleton, wrist, along, across maths.Vec, side string) {
	hub := "scapholunar " + side
	walrusSmallBone(body, hub, "radius "+side, wrist, wrist.Add(along.Scale(.03)),
		along, .022)
	rows := []struct {
		name          string
		ahead, toward float64
	}{
		{"cuneiform", .03, -.04}, {"pisiform", .02, -.075},
		{"trapezium", .075, .05}, {"trapezoid", .075, .017},
		{"magnum", .075, -.017}, {"unciform", .075, -.05},
	}
	for _, row := range rows {
		at := wrist.Add(along.Scale(row.ahead)).Add(across.Scale(row.toward))
		walrusSmallBone(body, row.name+" "+side, hub, at, at, along, .018)
	}
}

// walrusSmallBone hangs a short block of bone, a carpal or a tarsal,
// centred at centre and lying along along, from parent, turning at joint.
func walrusSmallBone(body *skeleton, name, parent string, joint, centre,
	along maths.Vec, radius float64) {
	reach := along.Scale(radius)
	body.add(name, parent, joint, longBone{from: centre.Sub(reach),
		to: centre.Add(reach), radius: radius, shaft: .85})
}

// walrusDigits lays the five rays of a flipper: each a long bone of the
// palm or sole hung from its carpal or tarsal, then its digit's bones, the
// rays fanned out from the middle one.
func walrusDigits(body *skeleton, hand walrusHand) {
	const (
		start  = .10
		radius = .018
		thin   = .82
	)
	normal := hand.along.Cross(hand.across)
	for ray := 0; ray < walrusDigitCount; ray++ {
		offset := float64(2 - ray)
		heading := maths.Rotation(normal, offset*hand.fan).Out(hand.along)
		at := hand.root.Add(hand.along.Scale(start)).
			Add(hand.across.Scale(offset * hand.spacing))
		parent := hand.carriers[ray] + " " + hand.side
		lengths := append([]float64{hand.palm[ray]}, hand.digits[ray]...)
		size := radius
		for bone, length := range lengths {
			name := fmt.Sprintf("%s phalanx %d.%d %s", hand.kind, ray+1, bone, hand.side)
			if bone == 0 {
				name = fmt.Sprintf("%s %d %s", hand.palmName, ray+1, hand.side)
			}
			tip := at.Add(heading.Scale(length))
			parent = body.add(name, parent, at,
				longBone{from: at, to: tip, radius: size, shaft: .55})
			at, size = tip, size*thin
		}
	}
}

// walrusHindLimb lays one hind limb from the sacrum: the hip bone, a
// short thigh bone and knee inside the body, the long shank back to the
// ankle at the body wall, and the hand of bones turned forward under the
// body, as the walrus holds it on land.
func walrusHindLimb(body *skeleton, side float64, sacrum string) {
	name := walrusSideName(side)
	joint := maths.V(-.86, .07, side*.075)
	hip := maths.V(-1.05, -.04, side*.10)
	body.add("innominate "+name, sacrum, joint, flatBone{from: joint,
		to: maths.V(-1.25, -.07, side*.08), width: .045, thickness: .015,
		start: .8, facing: maths.V(0, 0, 1)})
	knee := hip.Add(maths.V(-.30, -.55, side*.78).Unit().Scale(walrusFemurLength))
	body.add("femur "+name, "innominate "+name, hip,
		longBone{from: hip, to: knee, radius: .040, shaft: .65})
	kneecap := knee.Add(maths.V(1, .2, 0).Unit().Scale(.035))
	walrusSmallBone(body, "patella "+name, "femur "+name, knee, kneecap,
		maths.V(0, 1, 0), .02)
	ankle := knee.Add(maths.V(-.70, -.50, side*.40).Unit().
		Scale(walrusTibiaLength))
	body.add("tibia "+name, "femur "+name, knee,
		longBone{from: knee, to: ankle, radius: .030, shaft: .6})
	outside := maths.V(0, 0, side*.035)
	body.add("fibula "+name, "tibia "+name, knee, longBone{from: knee.Add(outside),
		to: ankle.Add(outside), radius: .017, shaft: .6})
	along, across := walrusFlipperFrame(maths.V(.80, -.05, side*.60))
	walrusTarsus(body, ankle, along, across, name)
	walrusDigits(body, walrusHand{root: ankle, along: along, across: across,
		kind: "hind", side: name, palmName: "metatarsal", palm: walrusHindSole,
		digits: walrusHindDigits, spacing: .032, fan: .08,
		carriers: [walrusDigitCount]string{"medial cuneiform",
			"intermediate cuneiform", "lateral cuneiform", "cuboid", "cuboid"}})
}

// walrusTarsus lays the ankle bones: the astragalus, which hangs from the
// shank and turns at the ankle, and from it the calcaneus behind and below,
// the navicular, the cuboid and the three cuneiforms. Places chosen.
func walrusTarsus(body *skeleton, ankle, along, across maths.Vec, side string) {
	hub := "astragalus " + side
	walrusSmallBone(body, hub, "tibia "+side, ankle,
		ankle.Add(along.Scale(.02)), along, .026)
	heel := ankle.Sub(along.Scale(.03)).Sub(maths.V(0, .02, 0)).
		Sub(across.Scale(.02))
	reach := along.Scale(.045)
	body.add("calcaneus "+side, hub, heel, longBone{from: heel.Sub(reach),
		to: heel.Add(reach), radius: .022, shaft: .7})
	rows := []struct {
		name          string
		ahead, toward float64
	}{
		{"navicular", .06, .015}, {"cuboid", .06, -.03},
		{"medial cuneiform", .095, .045}, {"intermediate cuneiform", .095, .015},
		{"lateral cuneiform", .095, -.005},
	}
	for _, row := range rows {
		at := ankle.Add(along.Scale(row.ahead)).Add(across.Scale(row.toward))
		walrusSmallBone(body, row.name+" "+side, hub, at, at, along, .016)
	}
}

// walrusAnkleTurn is the angle at one ankle between the shank and the sole
// in the pose given by motions: nought when the flipper lies straight on
// from the shank, as it does trailing behind in the water.
func walrusAnkleTurn(body *skeleton, motions []maths.Subspace,
	side string) (float64, error) {
	shin, err := body.motion(motions, "tibia "+side)
	if err != nil {
		return 0, err
	}
	foot, err := body.motion(motions, "metatarsal 3 "+side)
	if err != nil {
		return 0, err
	}
	tibia, _ := body.bones[body.index["tibia "+side]].form.(longBone)
	sole, _ := body.bones[body.index["metatarsal 3 "+side]].form.(longBone)
	shank := shin.Out(tibia.to).Sub(shin.Out(tibia.from)).Unit()
	ray := foot.Out(sole.to).Sub(foot.Out(sole.from)).Unit()
	return math.Acos(math.Max(-1, math.Min(1, shank.Dot(ray)))), nil
}
