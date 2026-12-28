package whales

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/swimming"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals"
	"github.com/slayer-engine/scrith/maths"
)

// The names of the bones that are not the back's.
const (
	dolphinSkull   = "cranium"
	dolphinJaw     = "mandible"
	dolphinFlipper = "-humerus" // after its side
	dolphinFluke   = "fluke-"   // before its side, and so the eye
	dolphinEyeball = "eye-"
)

// Where a dolphin's bones lie, in hundredths of its length. Chosen from the
// shape of the skin over them: no measured skeleton was reached.
const (
	boneCondyle  = 20.5 // the back of the skull, along the body
	boneBrow     = 13.0 // the front of the braincase
	boneEnd      = 99.0 // the last bone of the tail
	boneHigh     = .36  // the back's height in the chest, of the body's top
	boneLow      = .10  // and in the tail
	boneFalls    = 55.0 // where it begins to come down
	boneFallen   = 85.0
	boneThick    = .9  // half a backbone's thickness
	boneThin     = .25 // and at the tail's end
	boneFlukeAt  = 95.5
	boneFlukeOut = 1.0
	boneShoulder = 3 // the chest bone the flippers hang from
)

// dolphinRegions is the back: the neck's bones very short, the loin's the
// longest, the tail's smaller to the end. Lengths are against one another.
func dolphinRegions(counts [4]int) []skeleton.Region {
	return []skeleton.Region{
		skeleton.NewRegion("C", counts[0], .40, .45),
		skeleton.NewRegion("T", counts[1], .85, 1.20),
		skeleton.NewRegion("L", counts[2], 1.22, 1.32),
		skeleton.NewRegion("Ca", counts[3], 1.30, .50),
	}
}

// bones is the rest skeleton of a shape, as the skin is made: jaw open.
func (made *dolphinShape) bones() (*skeleton.Skeleton, error) {
	unit := made.unit
	bones := skeleton.New()
	path := func(share float64) (maths.Vec, float64) {
		return made.spine(boneCondyle + share*(boneEnd-boneCondyle))
	}
	condyle, thick := made.spine(boneCondyle)
	brow := maths.V(made.along(boneBrow), condyle.Y, 0)
	if err := bones.Add(dolphinSkull, "", condyle, brow, 2*thick, thick); err != nil {
		return nil, err
	}
	if err := bones.Column(dolphinSkull, dolphinRegions(made.form.Back),
		path); err != nil {
		return nil, err
	}
	reach := maths.V(math.Cos(made.mouthRise-dolphinOpen),
		math.Sin(made.mouthRise-dolphinOpen), 0).Scale(made.mouthLong)
	if err := bones.Add(dolphinJaw, dolphinSkull, made.corner,
		made.corner.Add(reach), boneThick*unit, boneThin*unit); err != nil {
		return nil, err
	}
	for _, side := range orcaSides {
		if err := made.sideBones(bones, side); err != nil {
			return nil, err
		}
	}
	return bones, nil
}

// spine is the back's line at a place along the body, and half its thickness.
func (made *dolphinShape) spine(along float64) (maths.Vec, float64) {
	x := made.along(along)
	one := made.body.at(x)
	share := boneLow + (boneHigh-boneLow)*orcaStep(boneFallen, boneFalls, along)
	thick := boneThin + (boneThick-boneThin)*orcaStep(boneEnd, boneFalls, along)
	return maths.V(x, one.middle+share*(one.top-one.middle), 0),
		thick * made.unit
}

// sideBones adds one side's flipper, half of the flukes and eye.
func (made *dolphinShape) sideBones(bones *skeleton.Skeleton, side orcaSide) error {
	unit := made.unit
	mirror := func(p maths.Vec) maths.Vec { return maths.V(p.X, p.Y, side.sign*p.Z) }
	root := made.flipperRoot
	tip := root.Add(made.flipperOut.Scale(made.flipperReach))
	shoulder := fmt.Sprintf("T%d", min(boneShoulder, made.form.Back[1]))
	if err := bones.Add(side.name+dolphinFlipper, shoulder, mirror(root),
		mirror(tip), unit, boneThin*unit); err != nil {
		return err
	}
	level := made.form.Flukes.Level * unit
	head := maths.V(made.along(boneFlukeAt), level, boneFlukeOut*unit)
	out := maths.V(made.flukes.tip, level, made.flukes.long)
	if err := bones.Add(dolphinFluke+side.name, made.tailBone(bones), mirror(head),
		mirror(out), boneThin*unit, boneThin*unit); err != nil {
		return err
	}
	return bones.Add(dolphinEyeball+side.name, dolphinSkull, mirror(made.eye),
		mirror(made.eye.Add(made.eyeOut.Scale(unit))), boneThin*unit,
		boneThin*unit)
}

// tailBone is the bone of the tail the flukes' halves hang from.
func (made *dolphinShape) tailBone(bones *skeleton.Skeleton) string {
	name := dolphinSkull
	for i := range bones.Len() {
		bone := bones.Bone(i)
		region, _ := orcaVertebraOf(bone.Name())
		if region != "" && bone.Head().X >= made.along(boneFlukeAt) {
			name = bone.Name()
		}
	}
	return name
}

// backOf is the skull and the column of a whale's bones, front to back, with
// how far each joint may turn: each region's bends shared by its joints.
func backOf(bones *skeleton.Skeleton, bends map[string][2]float64) []swimming.Joint {
	var back []swimming.Joint
	for i := range bones.Len() {
		bone := bones.Bone(i)
		region, _ := orcaVertebraOf(bone.Name())
		if region == "" && bone.Name() != dolphinSkull {
			continue
		}
		count := math.Max(float64(countRegion(bones, region)), 1)
		most := bends[region]
		back = append(back, swimming.Joint{Bone: bone.Name(), X: bone.Head().X,
			Flex: most[0] * maths.Degree / count,
			Bend: most[1] * maths.Degree / count})
	}
	return back
}

// countRegion is how many bones of the back are in a region.
func countRegion(bones *skeleton.Skeleton, region string) int {
	count := 0
	for i := range bones.Len() {
		if at, _ := orcaVertebraOf(bones.Bone(i).Name()); at == region {
			count++
		}
	}
	return count
}

// swimmer is what the swim's rig is told of this shape.
func (made *dolphinShape) swimmer(bones *skeleton.Skeleton) swimming.Body {
	form := made.form
	bends := map[string][2]float64{}
	for i, region := range []string{"C", "T", "L", "Ca"} {
		bends[region] = form.Bends[i]
	}
	side := func(before, after string) swimming.Pair {
		return swimming.Pair{Right: before + "right" + after,
			Left: before + "left" + after}
	}
	const whole = 100 // hundredths
	return swimming.Body{Length: whole * made.unit, Snout: made.along(0),
		Blowhole: made.blow, Back: backOf(bones, bends),
		Hinge: made.along(form.Hinge), Flippers: side("", dolphinFlipper),
		Tips: side(dolphinFluke, ""), Jaw: dolphinJaw,
		Open: dolphinOpen + dolphinPress,
		Eyes: side(dolphinEyeball, ""), Rings: made.rings()}
}

// dolphinRings is how many balls stand for a body where it must keep clear.
const dolphinRings = 14

// rings is balls that fill the body from its beak to its flukes.
func (made *dolphinShape) rings() []swimming.Ring {
	rings := make([]swimming.Ring, dolphinRings)
	for i := range rings {
		along := 3 + 94*float64(i)/(dolphinRings-1)
		x := made.along(along)
		one := made.body.at(x)
		if first := made.form.Body[0][0]; along < first+1 {
			one = made.beak.at(x)
		}
		middle := (one.top + one.bottom) / 2
		rings[i] = swimming.Ring{At: maths.V(x, middle, 0),
			Radius: (one.wide + (one.top-one.bottom)/2) / 2}
	}
	return rings
}

// How the skin holds to the bones, in hundredths of the length. Chosen.
const (
	holdFlipper  = 1.6 // over which a flipper's hold fades into the flank
	holdFlukes   = 3.6 // how far out the flukes' halves hold wholly
	holdFlukesIn = .5
	holdFlukesAt = 92.5 // along the body, behind which they hold at all
)

// weigh is the bones that carry a point of the skin, and their shares.
func (made *dolphinShape) weigh(bones *skeleton.Skeleton,
	spans []mammals.Span) func(maths.Vec) []skeleton.Influence {
	find := func(name string) int { return orcaMust(bones, name) }
	jaw, skull := find(dolphinJaw), find(dolphinSkull)
	side := func(z float64) string {
		if z < 0 {
			return "left"
		}
		return "right"
	}
	unit := made.unit
	return func(p maths.Vec) []skeleton.Influence {
		if p.X > made.corner.X-dolphinHeadBack*unit {
			_, goes, _ := made.jaw(p)
			if goes == 1 {
				return []skeleton.Influence{skeleton.NewInfluence(jaw, 1)}
			}
			if goes > 0 {
				return []skeleton.Influence{skeleton.NewInfluence(jaw, goes),
					skeleton.NewInfluence(skull, 1-goes)}
			}
		}
		hold := mammals.AxialHold(spans, p.X, orcaBlendReach, nil)
		if p.X < made.along(holdFlukesAt) {
			share := orcaStep(holdFlukesIn*unit, holdFlukes*unit, math.Abs(p.Z))
			return shared(hold, find(dolphinFluke+side(p.Z)), share)
		}
		lead := made.flippersAway(p) - made.body.away(p) + holdFlipper/4*unit
		share := orcaStep(holdFlipper/2*unit, -holdFlipper/2*unit, lead)
		if p.Y > 0 {
			share = 0
		}
		return shared(hold, find(side(p.Z)+dolphinFlipper), share)
	}
}

// shared is a hold with one more bone taking a share of it.
func shared(hold []skeleton.Influence, bone int, share float64) []skeleton.Influence {
	if share == 0 {
		return hold
	}
	total := 0.
	for _, each := range hold {
		total += each.Weight()
	}
	made := make([]skeleton.Influence, 0, len(hold)+1)
	for _, each := range hold {
		made = append(made, skeleton.NewInfluence(each.Bone(),
			each.Weight()*(1-share)/total))
	}
	return append(made, skeleton.NewInfluence(bone, share))
}
