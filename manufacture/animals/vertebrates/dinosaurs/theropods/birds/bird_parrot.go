package birds

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// A parrot is a bird whose row says its plan is one. It has two toes before and
// two behind, a deep short neck lost in its feathers, a bare cere and eye
// ring, and feathers edged and lined with dark. Which parrot it is, how long
// its bill, how it is coloured and what shows under its wing, is the row's.

// The stances only a parrot takes.
const (
	Curious    = "curious"   // defined: standing, the head on one side
	WingOpened = "wing-open" // defined: standing, the right wing held open
)

// birdParrotStances are the parrot's own stances, beside birdStances.
var birdParrotStances = []string{Curious, WingOpened}

// birdSickle is a parrot's bill: an even curve down to a point, the lower
// half a short scoop under it.
const birdSickle = "sickle"

// birdParrotRegions are the parts a parrot's row colours over the usual
// ones: the breast; the smudge at its ear; its rump; its bare cere and eye
// ring, which tell its age; the dark that rims and lines each feather; what
// lies under its wing, with the bars on the flight feathers there; and the
// outer webs of its flight feathers.
var birdParrotRegions = []string{"breast", "ear", "rump", "cere", "ring",
	"rim", "underwing", "underflight", "bars", "webs", "lower-bill"}

// birdParrotFigures are the figures a parrot's row gives over the usual
// ones: how far its bill turns, in radians; how wide the rim of a feather of
// its back is, in metres; how many bars its flight feathers have; how long
// the longest small covert of its wing is, in metres; and how many times as
// wide as an old kea's the bare ring round its eye is.
var birdParrotFigures = []string{"bill-turn", "rim", "bar-count", "covert", "eye-ring"}

// birdParrotPlan is the plan a parrot's row names.
const birdParrotPlan = "parrot"

// parrot is whether the row is a parrot's.
func (species birdSpecies) parrot() bool { return species.Plan == birdParrotPlan }

// birdToe is one toe: which way it points from the foot, out being toward
// the bird's own side, its length as a share of the longest toe, and its
// count of phalanges.
type birdToe = struct {
	forward, out, length float64
	phalanges            int
}

// birdParrotToes are a parrot's toes, the first and the fourth behind. The
// lengths are a kea's, read in the Handbook of Australian, New Zealand and
// Antarctic Birds, volume 4: of the outer front toe, the inner front 68 to
// 73 parts in a hundred, the outer hind 82 to 94, the inner hind 49 to 59.
// The ways are picked.
var birdParrotToes = []birdToe{{-.90, -.42, .54, 2}, {.93, -.36, .71, 3},
	{.95, .30, 1, 4}, {-.80, .60, .88, 5}}

// birdParrotGirth is how much thicker a parrot's leg and toes are than the
// usual bird's; picked.
const birdParrotGirth = 1.55

// toes are the bird's toes.
func (body *birdBody) toeTable() []birdToe {
	if body.species.parrot() {
		return birdParrotToes
	}
	return birdToes
}

// How a parrot's coat lies and it stands; picked. Its feathers are flatter
// than a wader's, so that each one's dark rim shows whole.
const (
	birdParrotStand = .075
	birdParrotFlat  = .75
	// birdParrotBroad is how much wider than the usual bird's its body's
	// feathers are: a narrow one ends in a point, and reads as a leaf.
	birdParrotBroad = 1.42
)

// birdParrotNeckBend turns a parrot's neck forward as it leaves the back, so
// that its nape runs on from its mantle in one line.
var birdParrotNeckBend = [3]float64{-.45, -1.3, -1.5}

// A standing parrot's shank slopes back from a knee held high to a heel held
// low, and its tarsus forward again to its toes, so that its belly is near
// the ground; as seen from the side, the bird level. Picked.
var (
	birdParrotShank  = maths.V(-.74, -.67, 0)
	birdParrotTarsus = maths.V(.56, -.83, 0)
)

// birdParrotTrousers is how far down the tarsus the leg's feathers hang.
const birdParrotTrousers = .38

// crouched is pose with the legs bent as a standing parrot's are, the toes
// flat on the ground.
func (body *birdBody) crouched(pose skeleton.Pose) skeleton.Pose {
	level := maths.Rotation(birdAcross, -body.measures.stance)
	for _, side := range birdSides {
		pose = body.bones.Aim(pose, "tibiotarsus-"+side.name, level.Out(birdParrotShank))
		pose = body.bones.Aim(pose, "tarsometatarsus-"+side.name, level.Out(birdParrotTarsus))
		for n, toe := range body.toeTable() {
			way := maths.V(toe.forward, 0, side.sign*toe.out)
			pose = body.bones.Aim(pose, fmt.Sprintf("toe%d-1-%s", n+1, side.name),
				level.Out(way))
		}
	}
	return pose
}

// birdParrotTailDrop is how far a parrot's shut tail points below the line
// of its back, so that its wings lie over the root of it; picked.
const birdParrotTailDrop = .12

// birdParrotRoof is how far the outermost tail feather's tip hangs below the
// middle pair's, of the bird's length, and birdParrotPitch how far it tips
// outward. A flat tail is gone when it is seen from the side. Picked.
const (
	birdParrotRoof  = .070
	birdParrotPitch = .85
)

// roofed is a tail feather in its place in a tail shaped like a roof: the
// middle pair uppermost, the rest lower and more tipped the further out.
func (body *birdBody) roofed(blade birdVane, share float64) birdVane {
	out, long := math.Abs(share), body.measures.length
	blade.root = blade.root.Add(birdUp.Scale(.0035 * (1 - out)))
	blade.tip = blade.tip.Add(birdUp.Scale(.0035*(1-out) - birdParrotRoof*long*share*share))
	blade.up = birdUp.Add(birdAcross.Scale(birdParrotPitch * share)).Unit()
	return blade
}

// parrotUnderwing is what shows under a parrot's wing on the plain bird, as a
// blade on each bone of the arm beneath the coverts there; the bird drawn
// feather by feather has armCoat instead.
func (body *birdBody) parrotUnderwing() []birdPiece {
	if !body.species.parrot() {
		return nil
	}
	m := body.measures
	thin := birdVaneThick * m.length * 4
	pieces := []birdPiece{}
	for _, side := range birdSides {
		for _, name := range []string{"humerus-", "ulna-", "carpometacarpus-"} {
			at, _ := body.bones.Find(name + side.name)
			bone := body.bones.Bone(at)
			under := birdUp.Scale(-3 * thin)
			pieces = append(pieces, birdPiece{bone: name + side.name, region: "underwing",
				form: skeleton.NewBlade(bone.Head().Add(under), bone.Tail().Add(under),
					.25*bone.Length(), thin, .7, birdUp)})
		}
	}
	return pieces
}

// How a curious parrot holds its head, in radians: tipped over about its
// bill, and turned to look with one eye. Picked, within the 15 to 40 degrees
// a kea is seen to tip it.
const (
	birdCuriousTip  = .52
	birdCuriousTurn = .38
)

// curious is pose with the head on one side.
func (body *birdBody) curious(pose skeleton.Pose) skeleton.Pose {
	pose = pose.Compose("cranium", skeleton.NewTurn(birdAlong, birdCuriousTip))
	return pose.Compose("cranium", skeleton.NewTurn(birdUp, birdCuriousTurn))
}

// The opened wing's joints, in radians: the arm raised and swept forward,
// the elbow and the wrist a little bent. Picked.
const (
	birdOpenRaise    = .62
	birdOpenShoulder = .18
	birdOpenElbow    = -.42
	birdOpenWrist    = -.30
)

// wingOpened is pose with the right wing, which folded laid along the flank,
// held open instead.
func (body *birdBody) wingOpened(pose skeleton.Pose) skeleton.Pose {
	still := skeleton.NewTurn(birdUp, 0)
	for _, feather := range body.feathers {
		if birdOnWing(feather.group) && feather.sign > 0 {
			pose = pose.With(feather.name, still)
		}
	}
	pose = pose.With("humerus-right", skeleton.NewTurn(birdUp, birdOpenShoulder))
	pose = pose.Compose("humerus-right", skeleton.NewTurn(birdAlong, -birdOpenRaise))
	for _, bone := range []string{"radius-right", "ulna-right"} {
		pose = pose.With(bone, skeleton.NewTurn(birdUp, birdOpenElbow))
	}
	return pose.With("carpometacarpus-right", skeleton.NewTurn(birdUp, birdOpenWrist))
}

// marked is the rim and the shaft line of a body feather, its rim wide of
// the row's.
func (body *birdBody) marked(wide float64) *birdVaneMark {
	rim := body.species.pick("rim", 0)
	return &birdVaneMark{rim: body.colour("rim"), rimWide: rim * wide,
		shaft: .06 * rim * math.Min(1, wide)}
}

// parrotFlight is how a parrot's flight or tail feather is coloured: plain
// above, its outer web another colour, a dark band by a tail feather's tip;
// and barred underneath.
func (dress *birdDresser) parrotFlight(feather birdFeather,
	long, half float64) birdVaneColour {
	body := dress.body
	vane := body.colour(birdRegionOf(feather.group))
	coat := birdVaneColour{vane: vane, edge: vane, under: vane, long: long, half: half}
	mark := body.marked(1)
	mark.toward = feather.sign
	switch feather.group {
	case birdPrimary, birdSecondary:
		coat.under = body.colour("underflight")
		mark.rimWide, mark.shaft = .4*mark.rimWide, 1.5*mark.shaft
		mark.outer, mark.outerWeb = body.colour("webs"), .85
		if feather.group == birdPrimary {
			// bluer out on the hand, and each edged pale, or a shut wing's
			// point is one black slab
			web := mark.outer
			mark.outer, mark.outerWeb = maths.RGB(.6*web.R, .65*web.G, 1.1*web.B), .8
			mark.rim = vane.Scale(4)
		}
		mark.bar, mark.barTo = body.colour("bars"), .74
		// a secondary's outer web is the one that shows from below
		mark.bothWebs = feather.group == birdSecondary
		mark.bars = body.species.count("bar-count", 0)
	case birdRectrix:
		coat.under = body.colour("underflight").Scale(1.5)
		mark.rimWide, mark.band = .5*mark.rimWide, .85
		mark.toward = math.Copysign(1, feather.share)
		mark.bar, mark.barTo = body.colour("bars"), .60
		mark.bars = body.species.count("bar-count", 0)
	case birdUpperCovert:
		// olive at the root and red toward the tip
		coat.vane = body.colour("rump").Scale(.55).Add(body.colour("back").Scale(.45))
		coat.under = coat.vane
	case birdGreater, birdMedian, birdLesser, birdAlula, birdScapular:
		// seen from below only past the arm's own coverts, on the flight
		// feathers' roots, where the wing is brown
		coat.under = body.colour("underflight")
	}
	coat.mark = mark
	return coat
}

// The opened wing's covered arm, in shares; picked. Its skin runs from the
// shoulder to the wrist and out along the hand, thin, its front edge drawn
// straight across the bend of the elbow as the skin there is.
const (
	birdArmRings = 34 // from the back edge to the front
	birdArmSpan  = 60 // out along the wing, once above and once below
	birdArmDeep  = .46
	birdArmRoot  = .60 // how far into the body it begins, of the humerus
	birdArmThick = .030
	birdArmFore  = .07
)

// armCoat covers the opened right wing's arm: the row's coverts above, and
// what lies under the wing below.
func (dress *birdDresser) armCoat(frames []skeleton.Frame) {
	body := dress.body
	m := body.measures
	secondary := m.secondary * body.longestPrimary()
	shoulder, wrist := body.shoulder(1), body.wrist(1)
	out, inside := m.humerus+m.forearm+.98*m.hand, .8*birdArmRoot*m.humerus
	bones := []struct {
		name   string
		middle float64
		reach  float64
	}{{"humerus-right", (.5 - .5*birdArmRoot) * m.humerus, (.5 + .5*birdArmRoot) * m.humerus},
		{"ulna-right", m.humerus + .5*m.forearm, .5 * m.forearm},
		{"carpometacarpus-right", m.humerus + m.forearm + .5*m.hand, .5 * m.hand}}
	carry := func(p maths.Vec, along float64) maths.Vec {
		held := []skeleton.Influence{}
		for _, bone := range bones {
			over := math.Abs(along-bone.middle) - bone.reach
			if weight := 1 - maths.Smooth(-.012, .012, over); weight > 0 {
				held = append(held, body.holding(bone.name, weight))
			}
		}
		return skeleton.Carry(p, frames, held)
	}
	rows := make([][]maths.Vec, birdArmRings)
	for i := range rows {
		fore := float64(i) / (birdArmRings - 1) // nought at the back edge
		rows[i] = make([]maths.Vec, 2*birdArmSpan)
		for k := range rows[i] {
			at, up := float64(k)/(birdArmSpan-1), 1.
			if k >= birdArmSpan {
				at, up = float64(2*birdArmSpan-1-k)/(birdArmSpan-1), -1
			}
			// it begins inside the body, and is deepest there, or the wing
			// hangs in the air beside the bird
			along := at*(out+inside) - inside
			deep := birdArmDeep * secondary * (1 - .55*maths.Smooth(.55, 1, at) +
				.45*(1-maths.Smooth(0, .35, at)))
			front := birdArmFore * secondary * (1 - .6*at)
			x := shoulder.X + (wrist.X-shoulder.X)*math.Max(0,
				math.Min(1, along/(m.humerus+m.forearm)))
			thick := birdArmThick * secondary * math.Sqrt(math.Max(.02,
				4*(.15+.85*fore)*(1-fore)))
			rows[i][k] = carry(maths.V(x+front-(1-fore)*(deep+front),
				shoulder.Y+up*thick, shoulder.Z+along), along)
		}
	}
	hide := newBirdHide(rows).wound()
	dress.under = append(dress.under, birdUnder{hide, body.colour("rim").Scale(1.5)})
	covert := body.species.pick("covert", 0)
	top := func(side float64) bool { return math.Mod(side+2*birdArmSpan, 2*birdArmSpan) < birdArmSpan }
	front := func(ring float64) float64 { return ring / birdArmRings }
	dress.coverWound(hide, birdCoat{from: 1, to: birdArmRings - 1.2, row: 900,
		stand: birdParrotStand, flat: birdParrotFlat, rise: .0004,
		long: func(ring, _ float64) float64 {
			return covert * birdWay(1.4, .40, front(ring)*1.05)
		},
		colour: func(ring, side float64) maths.Light {
			if top(side) {
				return body.colour("wing")
			}
			// yellower along the front edge, as the bars are
			t := .30 * birdWay(0, 1, (front(ring)-.86)/.12)
			one := body.colour("underwing").Scale(1 - t).Add(body.colour("bars").Scale(t))
			// and gone to the hand's brown past the wrist, not all at once
			at := (2*birdArmSpan - 1 - side) / (birdArmSpan - 1)
			gone := birdWay(0, 1, (at-.70+.10*(front(ring)-.5))/.24)
			return one.Scale(1 - gone).Add(body.colour("underflight").Scale(1.4 * gone))
		},
		fringe: func(_, _ float64) maths.Light { return body.colour("wing") },
		// the lower coverts stop short of the back edge, or their tips
		// stand up through the flight feathers' bow
		bare: func(ring, side float64) bool { return !top(side) && ring < 13 },
		mark: func(ring, side float64) *birdVaneMark {
			if top(side) {
				return body.marked(1 - .35*front(ring))
			}
			return body.marked(.45)
		}})
}
