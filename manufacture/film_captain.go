// The film's captain, dressed whole. The coat is the library's; the trousers and
// the boots are cut by the wardrobe, on his own legs, by the wardrobe's way of
// dressing an adult (in wardrobe_kind.go beside this).
package manufacture

import (
	"math"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/manufactory/manufacture/briar"
	"github.com/slayer-engine/manufactory/manufacture/clothing/drape"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	wardrobe "github.com/slayer-engine/manufactory/manufacture/clothing/wear"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// below is what he has on under his coat's hem, in the wardrobe's own words.
const below = `
people:
  captain:
    from: male
    shoes: sea-boots
    wears: [{garment: sea-trousers, colour: [0.017, 0.018, 0.023]}]
`

// shodStudy is an adult study in a peacoat, trousers and boots. The legs stand
// still: the trousers fall once, on the legs at rest, and a clip that moves a
// leg would leave them behind.
type shodStudy struct{ dressedStudy }

// made is the study at rest, dressed whole.
func (row shodStudy) made(from seed) (good, error) {
	made, err := row.dressedStudy.made(from)
	if err != nil {
		return good{}, err
	}
	worn, err := row.legs()
	made.native = append(made.native, worn...)
	return made, err
}

// poseRig lets a pose clip drive the head and the coat, over the same legs.
func (row shodStudy) poseRig(from seed) (poseRig, error) {
	rig, err := row.dressedStudy.poseRig(from)
	if err != nil {
		return poseRig{}, err
	}
	worn, err := row.legs()
	if err != nil {
		return poseRig{}, err
	}
	coated := rig.pose
	rig.pose = func(key skeleton.Pose, held *visage.Held) (good, skeleton.BoneFrames, error) {
		made, frames, err := coated(key, held)
		made.native = append(made.native, worn...)
		return made, frames, err
	}
	return rig, nil
}

// legs is the trousers and the boots, fitted to him. The boots' soles are 25 mm under
// his feet, so a set stands him that much higher.
func (row shodStudy) legs() ([]thing.Thing, error) {
	people, err := wardrobe.ReadPeople([]byte(below))
	if err != nil {
		return nil, err
	}
	who := people["captain"]
	human, err := primates.NewHuman(row.study.study.Reference())
	if err != nil {
		return nil, err
	}
	body, err := dressable(human, who)
	if err != nil {
		return nil, err
	}
	boots, _, err := who.Shod(body)
	if err != nil {
		return nil, err
	}
	worn, err := wardrobe.Dress(body, who.Wears, drape.Fine)
	if err != nil {
		return nil, err
	}
	for _, sheet := range worn.Sheets {
		tucked(sheet.Points, body)
	}
	trousers, err := worn.Things()
	return append(boots, trousers...), err
}

// How a pipe hangs from the teeth, picked by eye: the bone it is held by, how
// long its weight takes to bring it down, and the share of the head's nod that
// the bite keeps in it.
const (
	hungFrom = "head"
	hungLate = 130 * time.Millisecond
	hungGrip = .18
	// hungSeat is where on the stem his lips have it, metres from its button. It
	// stays where it is in his mouth, and the pipe swings about it: with the button
	// kept still behind his teeth, the stem would go up and down through his lips.
	hungSeat = .012
)

// pipeHeld is where a pipe in his mouth is at a moment, given where it is with
// the head at rest, and the stem of it for his lips to close on, both in the
// figure's own space.
func pipeHeld(bones *skeleton.Skeleton, clip *skeleton.PoseClip, at time.Duration,
	rest maths.Subspace, from uint64,
) (maths.Subspace, *visage.Held) {
	bone, _ := bones.Find(hungFrom)
	stem := briar.Bite(briar.Photograph(from))
	seat := stem[0].Middle
	for i := 1; i < len(stem) && stem[i].Middle.Sub(stem[0].Middle).Len() < hungSeat; i++ {
		seat = stem[i].Middle
	}
	head := bones.Frames(clip.At(at))[bone]
	lips := head.Apply(bones.Bone(bone).Head().Add(rest.Origin).Add(rest.Orientation.Out(seat)))
	turned := pipeHangs(bones, clip, at).Then(rest.Orientation)
	placed := maths.NewSubspace(lips.Sub(turned.Out(seat)), turned, 1)
	held := &visage.Held{}
	for _, one := range stem {
		held.Sections = append(held.Sections, visage.HeldSection{Middle: placed.Out(one.Middle),
			Side: turned.Out(one.Side), Wide: one.Wide, High: one.High})
	}
	for _, one := range briar.Rounds(briar.Photograph(from)) {
		held.Rounds = append(held.Rounds, visage.HeldRound{Foot: placed.Out(one.Foot),
			Top: placed.Out(one.Top), Thick: one.Thick})
	}
	return placed, held
}

// How finely a clip is looked through for the hair round the pipe: the least time
// between two looks, and how far, in metres, the pipe goes past his head, his neck or
// his chest from one look to the next.
const (
	combStep = time.Second / 24
	combMove = .008
)

// pipeCombed looks through a clip up to its last key, for the hair that the pipe goes
// through at any moment of it: that hair is left out of the whole of the clip, and the
// rest keeps to its own side. He is only combed where the pipe has moved.
func pipeCombed(rig poseRig, clip *skeleton.PoseClip, last time.Duration,
	rest maths.Subspace, from uint64,
) (*visage.Hairs, error) {
	if rig.comb == nil {
		return nil, nil
	}
	hairs := visage.NewHairs()
	var were []maths.Vec
	for at := time.Duration(0); at <= last; at += combStep {
		marks, held := pipeMarks(rig.bones, clip, at, rest, from)
		moved := math.Inf(1)
		if were != nil {
			moved = 0
			for i, mark := range marks {
				moved = max(moved, mark.Sub(were[i]).Len())
			}
		}
		if moved < combMove && at+combStep <= last {
			continue
		}
		held.Hairs = hairs
		if err := rig.comb(clip.At(at), held); err != nil {
			return nil, err
		}
		hairs.Next()
		were = marks
	}
	hairs.Settle()
	return hairs, nil
}

// pipeMarks is where the ends of the pipe are at a moment to one who rides on his
// head, on his neck and on his chest, and the pipe as he holds it.
func pipeMarks(bones *skeleton.Skeleton, clip *skeleton.PoseClip, at time.Duration,
	rest maths.Subspace, from uint64,
) ([]maths.Vec, *visage.Held) {
	_, held := pipeHeld(bones, clip, at, rest, from)
	frames := bones.Frames(clip.At(at))
	var marks []maths.Vec
	for _, name := range []string{"head", "neck", "thorax"} {
		bone, _ := bones.Find(name)
		rides := frames[bone].Place(maths.Local())
		marks = append(marks, rides.In(held.Sections[0].Middle),
			rides.In(held.Rounds[0].Foot), rides.In(held.Rounds[0].Top))
	}
	return marks, held
}

// pipeHangs is how a pipe held in the teeth is turned at a moment. It goes round
// with the head; but its weight keeps the bowl down when the head tips back or
// forward, a little late. A tilt of the head to a side is left out of it.
func pipeHangs(bones *skeleton.Skeleton, clip *skeleton.PoseClip, at time.Duration) maths.Orientation {
	held, _ := bones.Find(hungFrom) // the socket was found by the same name
	looks := func(then time.Duration) (turn, nod float64) {
		way := bones.Frames(clip.At(max(then, 0)))[held].Direction(maths.ZAxis)
		return math.Atan2(way.X, way.Z), -math.Asin(max(-1, min(way.Y, 1)))
	}
	turn, nod := looks(at)
	_, before := looks(at - hungLate)
	nod -= (1 - hungGrip) * before
	return maths.Rotation(maths.YAxis, turn).Then(maths.Rotation(maths.XAxis, nod))
}

// Where the trousers go in under the coat, m up from the floor, and how far off
// the skin they may be above there: the coat's cloth begins 8 mm off it.
const (
	tuckFrom, tuckTo = .73, .79
	tuckRoom         = .004
	tuckLoose        = .060
)

// tucked draws cloth in to the skin under the coat, so that none of it comes
// out through the wool.
func tucked(points []maths.Vec, body *measure.Body) {
	for i, at := range points {
		if at.Y < tuckFrom {
			continue
		}
		skin, away := maths.Vec{}, math.Inf(1)
		for _, one := range body.Posed {
			if far := one.Sub(at).Len(); far < away {
				skin, away = one, far
			}
		}
		share := maths.Smooth(tuckFrom, tuckTo, at.Y)
		if most := tuckLoose + share*(tuckRoom-tuckLoose); away > most {
			points[i] = skin.Add(at.Sub(skin).Scale(most / away))
		}
	}
}
