// Package measure is the body a garment is cut for: its skin and joints,
// at rest and as posed, and a tape to go round it.
//
// A wearer's measures are taken when a garment is cut and are never written
// to a file.
package measure

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/slayer-engine/scrith/maths"
)

// ErrBody is a body with no skin, or without a joint a garment hangs from.
var ErrBody = errors.New("wardrobe/measure: a body needs a skin and its joints")

// The names of the bones a garment can be laid on.
const (
	Trunk    = "trunk"
	Head     = "head"
	UpperArm = "upper-arm"
	Forearm  = "forearm"
	Thigh    = "thigh"
	Shin     = "shin"
	Foot     = "foot"
)

// Left and Right are the wearer's own. Left is the side of greater x, for a
// wearer who faces along z with y up.
const (
	Left  = "left"
	Right = "right"
)

// Bone is one straight run of the body, and how the pose carried it.
type Bone struct {
	// From and To are its ends at rest.
	From, To maths.Vec
	// Carry takes a place at rest to where the pose has it.
	Carry func(maths.Vec) maths.Vec
}

// Skin is a closed skin of triangles.
type Skin struct {
	Points []maths.Vec
	Faces  [][3]int
}

// Body is somebody, or a form, to be dressed.
type Body struct {
	// Rest is the skin as it is measured, and Posed the same points where
	// the pose has them.
	Rest, Posed []maths.Vec
	Faces       [][3]int
	// Bones are by name, a limb's with its side before it: left-thigh.
	// Each carries to where it is while the clothes go on.
	Bones map[string]Bone
	// Between is the skin a share of the way from how the wearer stands to
	// be dressed, with the arms held clear, to the pose. Nought is the
	// first, and one is Posed.
	Between func(share float64) []maths.Vec
	// Shod is what is on their feet as they stand: clothes go over it.
	Shod []Skin
	// Bridged is a box in which cloth goes straight over the skin's hollows,
	// as it does over what is worn next to it, or nil for nowhere.
	Bridged *maths.Box
	// Private is somebody whose clothes are worked out afresh each time and
	// never kept on the disk, since close clothes have their wearer's shape.
	Private bool
	// Top is as high as a garment's measures look: the root of the neck's
	// column on somebody with a head.
	Top float64
}

// Side is a limb's bone's name on one side.
func Side(side, bone string) string { return side + "-" + bone }

// Check refuses a body with a bone missing.
func (body *Body) Check() error {
	if body == nil || len(body.Faces) == 0 || len(body.Rest) != len(body.Posed) || body.Between == nil {
		return ErrBody
	}
	need := []string{Trunk}
	for _, side := range []string{Left, Right} {
		for _, bone := range []string{UpperArm, Forearm, Thigh, Shin} {
			need = append(need, Side(side, bone))
		}
	}
	for _, name := range need {
		if bone, ok := body.Bones[name]; !ok || bone.Carry == nil {
			return fmt.Errorf("%w: no %s", ErrBody, name)
		}
	}
	return nil
}

// onBone is the place on a bone's run nearest a place at rest.
func onBone(at maths.Vec, bone Bone) maths.Vec {
	along := bone.To.Sub(bone.From)
	share := at.Sub(bone.From).Dot(along) / along.Dot(along)
	return bone.From.Add(along.Scale(min(max(share, 0), 1)))
}

// nearBone is how far a place at rest is from a bone's run.
func nearBone(at maths.Vec, bone Bone) float64 { return at.Sub(onBone(at, bone)).Len() }

// blendReach is how far past the nearest bone another still has a say in
// where cloth between them is carried, in metres.
const blendReach = .07

// Carried is a place near the body at rest, taken to the pose. Between two
// bones it is shared by how near each is.
func (body *Body) Carried(at maths.Vec, bones ...string) maths.Vec {
	least := math.Inf(1)
	for _, name := range bones {
		least = min(least, nearBone(at, body.Bones[name]))
	}
	var sum maths.Vec
	total := 0.0
	for _, name := range bones {
		bone := body.Bones[name]
		share := 1 - (nearBone(at, bone)-least)/blendReach
		if share <= 0 {
			continue
		}
		sum = sum.Add(bone.Carry(at).Scale(share))
		total += share
	}
	return sum.Scale(1 / total)
}

// girths are about how thick each part of a body is round its bone, in
// metres, so that a place can be told to belong to the one it is on.
var girths = map[string]float64{Trunk: .140, UpperArm: .050, Forearm: .040, Thigh: .080, Shin: .050,
	Head: .090, Foot: .040}

// owned is how far, in its own thicknesses, a place may be past the nearest
// bone's and still be partly another's.
const owned = .4

// Thinned is the skin as the wearer stands to be dressed, drawn in to a share
// of its size about the bones. A garment is sewn round it so.
func (body *Body) Thinned(share float64) []maths.Vec {
	type one struct {
		Bone
		thick float64
	}
	var bones []one
	for _, name := range slices.Sorted(maps.Keys(body.Bones)) {
		part := name
		if _, limb, sided := strings.Cut(name, "-"); sided && girths[name] == 0 {
			part = limb
		}
		bones = append(bones, one{body.Bones[name], girths[part]})
	}
	made := slices.Clone(body.Between(0)) // which may be kept, and given again
	for i, at := range body.Rest {
		least := math.Inf(1)
		for _, bone := range bones {
			least = min(least, nearBone(at, bone.Bone)/bone.thick)
		}
		var sum maths.Vec
		total := 0.0
		for _, bone := range bones {
			hold := 1 - (nearBone(at, bone.Bone)/bone.thick-least)/owned
			if hold <= 0 {
				continue
			}
			sum = sum.Add(bone.Carry(onBone(at, bone.Bone)).Scale(hold))
			total += hold
		}
		middle := sum.Scale(1 / total)
		made[i] = middle.Add(made[i].Sub(middle).Scale(share))
	}
	return made
}

// Still is the carry of a bone the pose does not move.
func Still(at maths.Vec) maths.Vec { return at }
