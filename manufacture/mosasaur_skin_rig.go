package manufacture

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/mesh"
	"github.com/janearc/slayer/kernel/scene/thing"
	"github.com/janearc/slayer/manufactory/bioforms/skeleton"
)

// The rig's axial segmentation and appendage lengths are controls for the
// authored skin. The long vertebral column, ribs, four paddles and downturned
// caudal axis follow mosasaur anatomy. The joint count is for animation.
type mosasaurSkeleton struct {
	bones   *skeleton.Skeleton
	axial   []int
	centres []float64
	forms   map[string]skeleton.BoneForm
	paddles [2][2]mosasaurPaddleRig
	skull   int
	jaw     int
}

var mosasaurRestRig = sync.OnceValues(makeMosasaurSkeleton)

// makeMosasaurSkeleton constructs the rest-pose skull, jaw, vertebral column, ribs and paddle bones.
func makeMosasaurSkeleton() (*mosasaurSkeleton, error) {
	rig := &mosasaurSkeleton{bones: skeleton.New(), forms: map[string]skeleton.BoneForm{}}
	hinge := maths.V(skinHingeX, skinHingeY, 0)
	add := func(name, parent string, head, end maths.Vec, width float64) (int, error) {
		index := rig.bones.Len()
		return index, rig.bones.Add(name, parent, head, end, width, width*.8)
	}
	var err error
	rig.skull, err = add("skull", "", maths.V(skinSkullBack, .025, 0),
		maths.V(skinSkullTip, .015, 0), .105)
	if err != nil {
		return nil, err
	}
	jawTip := skinJawKeys[len(skinJawKeys)-1]
	rig.jaw, err = add("mandible", "skull", hinge, maths.V(jawTip.at, jawTip.values[skinKeyCentre], 0), .045)
	if err != nil {
		return nil, err
	}
	regions := []struct {
		name  string
		end   float64
		count int
	}{
		{"cervical", skinNeckEdge2, 7}, {"dorsal", skinHipEdge, 20},
		{"caudal", -6.58, 24},
	}
	parent := "skull"
	start := skinSkullBack
	for _, region := range regions {
		for n := range region.count {
			x := start + (region.end-start)*float64(n)/float64(region.count)
			next := start + (region.end-start)*float64(n+1)/float64(region.count)
			name := fmt.Sprintf("%s-%02d", region.name, n+1)
			head, end := mosasaurColumnAt(x), mosasaurColumnAt(next)
			radius := .25 * skinBlend(skinBodyKeys, x)[skinKeyHalf]
			index, err := add(name, parent, head, end, radius)
			if err != nil {
				return nil, err
			}
			rig.axial = append(rig.axial, index)
			rig.centres = append(rig.centres, (x+next)*.5)
			rig.forms[name] = skeleton.NewCentrum(head, end, radius, .62*radius, .45*radius)
			if region.name == "dorsal" {
				if err := rig.addRibs(name, head); err != nil {
					return nil, err
				}
			}
			parent = name
		}
		start = region.end
	}
	for pair, limb := range skinLimbs {
		for sideIndex, side := range []float64{-1, 1} {
			sideName := []string{"left", "right"}[sideIndex]
			name := []string{"pectoral", "pelvic"}[pair] + "-" + sideName
			root := skinMirror(limb.root, side)
			axis := rig.bones.Bone(rig.axial[rig.nearestStation(root.X)])
			girdle := axis.Head()
			if _, err := add(name+"-girdle", axis.Name(), girdle, root, .075*limb.scale); err != nil {
				return nil, err
			}
			joint := skinLimbFrame(limb, side, .56*limb.stalk).origin
			bone := []string{"humerus", "femur"}[pair] + "-" + sideName
			paddle, err := add(bone, name+"-girdle", root, joint, .090*limb.scale)
			if err != nil {
				return nil, err
			}
			wrist := skinLimbFrame(limb, side, limb.stalk+.18*limb.scale)
			forearm := -1
			forearmName := []string{"radius", "tibia"}[pair] + "-" + sideName
			for _, entry := range []struct {
				name   string
				offset float64
			}{
				{[]string{"radius", "tibia"}[pair], .10},
				{[]string{"ulna", "fibula"}[pair], -.11},
			} {
				parent := bone
				if forearm >= 0 {
					parent = forearmName
				}
				index, err := add(entry.name+"-"+sideName, parent, joint,
					wrist.origin.Add(wrist.ey.Scale(entry.offset*limb.scale)), .038*limb.scale)
				if err != nil {
					return nil, err
				}
				if forearm < 0 {
					forearm = index
				}
			}
			wristName := name + "-distal-joint"
			distal, err := add(wristName, forearmName, wrist.origin,
				wrist.origin.Add(wrist.ex.Scale(.17*limb.scale)), .046*limb.scale)
			if err != nil {
				return nil, err
			}
			rig.paddles[pair][sideIndex] = mosasaurPaddleRig{
				root: paddle, forearm: forearm, wrist: distal,
				space: skinLimbFrame(limb, side, 0), stalk: limb.stalk, span: limb.scale,
			}
			for digit := range 5 {
				chord := float64(digit - 2)
				base := wrist.origin.Add(wrist.ey.Scale(.082 * chord * limb.scale))
				tip := wrist.origin.Add(wrist.ex.Scale((.96 - .16*math.Abs(chord)) * limb.scale)).
					Add(wrist.ey.Scale((.113*chord - .10) * limb.scale))
				mid := base.Add(tip.Sub(base).Scale(.49))
				digitName := fmt.Sprintf("%s-digit-%d", name, digit+1)
				if _, err := add(digitName, wristName, base, mid, .027*limb.scale); err != nil {
					return nil, err
				}
				if _, err := add(digitName+"-distal", digitName, mid, tip, .020*limb.scale); err != nil {
					return nil, err
				}
			}
		}
	}
	return rig, nil
}

// mosasaurColumnAt returns the rest-space vertebral column centre at axial coordinate x.
func mosasaurColumnAt(x float64) maths.Vec {
	section := skinBlend(skinBodyKeys, x)
	y := section[skinKeyCentre] + .18*section[skinKeyUp]
	y -= .92 * maths.Smooth(5.8, 6.58, -x)
	return maths.V(x, y, 0)
}

// addRibs attaches paired curved dorsal rib bones to parent at head.
func (rig *mosasaurSkeleton) addRibs(parent string, head maths.Vec) error {
	section := skinBlend(skinBodyKeys, head.X)
	half, below := section[skinKeyHalf], section[skinKeyDown]
	for index, side := range []float64{-1, 1} {
		base := head.Add(maths.V(0, -.03, .09*half*side))
		elbow := head.Add(maths.V(-.07, -.12*below, .90*half*side))
		curl := head.Add(maths.V(-.16, -.54*below, .92*half*side))
		tip := head.Add(maths.V(-.19, -1.03*below, .34*half*side))
		name := parent + []string{"-left-rib", "-right-rib"}[index]
		width := .041 * half
		if err := rig.bones.Add(name, parent, base, tip, width, width*.7); err != nil {
			return err
		}
		rig.forms[name] = skeleton.NewArc([4]maths.Vec{base, elbow, curl, tip}, width, width*.75, maths.Up)
	}
	return nil
}

// stationAfter returns the first axial station index at or aft of x.
func (rig *mosasaurSkeleton) stationAfter(x float64) int {
	return sort.Search(len(rig.centres), func(index int) bool { return rig.centres[index] <= x })
}

// nearestStation returns the axial station index closest to x.
func (rig *mosasaurSkeleton) nearestStation(x float64) int {
	after := rig.stationAfter(x)
	switch {
	case after == 0:
		return 0
	case after == len(rig.centres):
		return after - 1
	case rig.centres[after-1]-x < x-rig.centres[after]:
		return after - 1
	default:
		return after
	}
}

// posed evaluates the skeleton bone frames for the given pose.
func (rig *mosasaurSkeleton) posed(pose MosasaurSkinPose) []skeleton.Frame {
	jaws := rig.bones.Bone(rig.jaw)
	joints := (skeleton.Pose{}).With(jaws.Name(), skeleton.NewTurn(maths.ZAxis, -pose.Gape))
	previous := 0.
	for index, slot := range rig.axial {
		angle := mosasaurAxialSwimAngle(rig.centres[index], pose)
		joints = joints.With(rig.bones.Bone(slot).Name(), skeleton.NewTurn(maths.Up, angle-previous))
		previous = angle
	}
	neck := maths.V(0, pose.HeadYaw, pose.HeadPitch)
	if angle := neck.Len(); angle > 0 {
		joints = joints.With(rig.bones.Bone(rig.skull).Name(), skeleton.NewTurn(neck, angle))
		cervical := rig.bones.Bone(rig.axial[0])
		joints = joints.Compose(cervical.Name(), skeleton.NewTurn(neck, -angle))
	}
	return rig.bones.Frames(rig.swimPaddles(joints, pose))
}

// carryAxial binds a rest-space surface point to its two neighbouring
// vertebral frames. End vertices have one owner. Skull, jaw and paddle meshes
// use their named limb frames explicitly to keep opposing surfaces separate.
func (rig *mosasaurSkeleton) carryAxial(point maths.Vec, frames []skeleton.Frame) maths.Vec {
	after := rig.stationAfter(point.X)
	if after == 0 || after == len(rig.axial) {
		slot := rig.axial[rig.nearestStation(point.X)]
		return frames[slot].Apply(point)
	}
	weight := maths.Smooth(-rig.centres[after-1], -rig.centres[after], -point.X)
	influences := [...]skeleton.Influence{
		skeleton.NewInfluence(rig.axial[after-1], 1-weight),
		skeleton.NewInfluence(rig.axial[after], weight),
	}
	return skeleton.Carry(point, frames, influences[:])
}

// mosasaurBones renders the posed anatomical skeleton rig as a mesh thing.
func mosasaurBones(pose MosasaurSkinPose, at maths.Subspace) ([]thing.Thing, error) {
	rig, err := mosasaurRestRig()
	if err != nil {
		return nil, err
	}
	points, faces := rig.bones.Draw(rig.posed(pose), rig.forms)
	bones, err := mesh.New(points, faces, nil, false)
	if err != nil {
		return nil, err
	}
	return []thing.Thing{{Shape: bones, Material: &thing.Material{
		Name: "mosasaur skeletal rig", Colour: maths.RGB(.76, .62, .45)},
		Motion: thing.Still(at)}}, nil
}
