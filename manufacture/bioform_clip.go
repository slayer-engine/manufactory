package manufacture

import (
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// BioformClipSpec describes complete pose keys and optional rigid props.
// Keys use the selected maker's rest axes and are sampled at scene time.
type BioformClipSpec struct {
	Keys   []skeleton.PoseKey
	Smooth bool
	Props  []BoneProp
}

// BoneProp carries a static manufacture kind on a named bone. Placement
// gives its offset from the bone's head in the figure's rest axes.
type BoneProp struct {
	Name, Bone, Kind string
	Placement        maths.Subspace
}

type poseRigMaker interface {
	poseRig(seed) (poseRig, error)
}

type poseRig struct {
	bones *skeleton.Skeleton
	// pose is the figure in a pose, its lips closed round what it holds, if
	// anything.
	pose func(skeleton.Pose, *visage.Held) (good, skeleton.BoneFrames, error)
	// comb lays the figure's hair past what it holds, for that to be noted, or is
	// nil where the figure has no hair.
	comb func(skeleton.Pose, *visage.Held) error
}

// WithBioformClip adds authored posing to a kind that supplies a native rig.
// The rig keeps its own appearance, deformation and attachment geometry.
func WithBioformClip(kind Kind, spec BioformClipSpec) (Kind, error) {
	rig, ok := kind.how.(poseRigMaker)
	if !ok {
		return Kind{}, fmt.Errorf("manufacture: %s does not take a pose clip", kind.name)
	}
	if len(spec.Keys) == 0 || spec.Keys[0].At != 0 {
		return Kind{}, fmt.Errorf("manufacture: a pose clip needs a key at zero")
	}
	for i := 1; i < len(spec.Keys); i++ {
		if spec.Keys[i].At <= spec.Keys[i-1].At {
			return Kind{}, fmt.Errorf("manufacture: pose key %d must follow the preceding key", i+1)
		}
	}
	for _, prop := range spec.Props {
		kind, err := KindNamed(prop.Kind)
		if err != nil {
			return Kind{}, fmt.Errorf("attachment %q: %w", prop.Name, err)
		}
		if Deforms(kind) {
			return Kind{}, fmt.Errorf("attachment %q needs a static kind", prop.Name)
		}
	}
	spec.Keys, spec.Props = slices.Clone(spec.Keys), slices.Clone(spec.Props)
	kind.how = authoredBioformClip{rig: rig, spec: spec}
	return kind, nil
}

type authoredBioformClip struct {
	rig  poseRigMaker
	spec BioformClipSpec
}

// made builds the authored bioform clip at its initial time.
func (row authoredBioformClip) made(from seed) (good, error) {
	sample, err := row.prepareDeformation(from, "quick")
	if err != nil {
		return good{}, err
	}
	return sample(0)
}

// extent bounds the clip using the bioform’s standard extent path.
func (row authoredBioformClip) extent(from seed) (maths.Box, error) {
	return greedyExtent(row, from)
}

// prepareDeformation binds the authored clip and props to a reusable timed deformation.
func (row authoredBioformClip) prepareDeformation(from seed, detail string) (func(time.Duration) (good, error), error) {
	if detail != "quick" {
		return nil, fmt.Errorf("manufacture: pose clips give the quick representation")
	}
	rig, err := row.rig.poseRig(from)
	if err != nil {
		return nil, err
	}
	clip, err := rig.bones.NewPoseClip(row.spec.Keys)
	if err != nil {
		return nil, err
	}
	if row.spec.Smooth {
		clip = clip.WithSmoothTiming()
	}
	props, err := prepareBoneProps(rig.bones, from, row.spec.Props)
	if err != nil {
		return nil, err
	}
	var combed sync.Once
	var hairs *visage.Hairs
	kept := &keptParts{}
	return func(at time.Duration) (good, error) {
		var held *visage.Held
		var hung maths.Subspace
		for _, prop := range props {
			if !prop.hangs {
				continue
			}
			combed.Do(func() {
				last := row.spec.Keys[len(row.spec.Keys)-1].At
				hairs, err = pipeCombed(rig, clip, last, prop.rest, from.number)
			})
			if err != nil {
				return good{}, err
			}
			hung, held = pipeHeld(rig.bones, clip, at, prop.rest, from.number)
			held.Hairs = hairs
		}
		made, frames, err := rig.pose(clip.At(at), held)
		if err != nil {
			return good{}, err
		}
		made.native = kept.again(made.native, frames)
		for _, prop := range props {
			placement, err := prop.socket.Place(frames)
			if err != nil {
				return good{}, fmt.Errorf("attachment %q: %w", prop.name, err)
			}
			if prop.hangs {
				placement = hung
			}
			for _, part := range prop.parts {
				part.Motion = thing.Still(part.At(0).Within(placement))
				made.native = append(made.native, part)
			}
		}
		return made, nil
	}, nil
}

type boundBoneProp struct {
	name   string
	socket skeleton.Socket
	parts  []thing.Thing
	// hangs is for a pipe held in the mouth: see pipeHeld, in film_captain.go. A
	// mouth holds one. Rest is its placement from the bone's head.
	hangs bool
	rest  maths.Subspace
}

// prepareBoneProps resolves each attached prop and its named bone before sampling.
func prepareBoneProps(bones *skeleton.Skeleton, from seed, specs []BoneProp) ([]boundBoneProp, error) {
	props := make([]boundBoneProp, 0, len(specs))
	for _, spec := range specs {
		socket, err := bones.NewSocket(spec.Bone, spec.Placement)
		if err != nil {
			return nil, fmt.Errorf("attachment %q: %w", spec.Name, err)
		}
		kind, err := KindNamed(spec.Kind)
		if err != nil {
			return nil, fmt.Errorf("attachment %q: %w", spec.Name, err)
		}
		made, err := makeOf(kind, from)
		if err != nil {
			return nil, fmt.Errorf("attachment %q: %w", spec.Name, err)
		}
		if len(made.lights) != 0 {
			return nil, fmt.Errorf("attachment %q cannot carry lights", spec.Name)
		}
		parts, err := made.things(maths.Local())
		if err != nil {
			return nil, fmt.Errorf("attachment %q: %w", spec.Name, err)
		}
		props = append(props, boundBoneProp{name: spec.Name, socket: socket, parts: parts,
			hangs: spec.Kind == BriarPipeKind && spec.Bone == hungFrom,
			rest:  spec.Placement})
	}
	return props, nil
}
