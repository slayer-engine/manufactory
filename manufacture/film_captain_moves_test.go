// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// filmFrame is how long a frame of the small film lasts.
const filmFrame = time.Second / 12

// turnedAll is a pose from a set's own words: a name and three degrees.
func turnedAll(turns map[string][3]float64) skeleton.Pose {
	pose := skeleton.Pose{}
	for name, degrees := range turns {
		pose = jointTurned(pose, name, degrees)
	}
	return pose
}

// filmKey is one key of a film's clip, its face with it.
func filmKey(at, neck, neckTurn, head, headTurn, eyes, inner, outer, lids, smile float64) skeleton.PoseKey {
	return skeleton.PoseKey{At: time.Duration(at * float64(time.Second)),
		Pose: turnedAll(map[string][3]float64{
			"neck": {neck, neckTurn}, "head": {head, headTurn},
			"left-eye": {eyes, 4}, "right-eye": {eyes, 5},
			"face-brow-inner-up": {inner}, "face-brow-outer-up": {outer},
			"face-lids-up": {lids}, "face-smile": {smile},
			"left-face-cheeks-in": {40}, "left-face-dimple": {30}})}
}

// filmClips are the keys of the two shots he looks up in, as their sets have them.
var filmClips = map[string][]skeleton.PoseKey{
	"O4": {
		filmKey(0, 2, 0, 3, 0, -1, 0, 0, 0, 0), filmKey(1.4, 2, 1, 3, 1, -1, 0, 0, 0, 0),
		filmKey(2, 1, 0, 2, 1, -14, 6, 8, 18, 0), filmKey(3.2, -7, 0, -9, 4, -14, 28, 32, 38, 0),
		filmKey(4.5, -9, 0, -10, 4, -12, 32, 34, 30, 0), filmKey(6, -11, 0, -12, 4, -12, 26, 30, 24, 18)},
	"O11": {
		filmKey(0, -3, -6, -5, -12, -14, 28, 32, 38, 0), filmKey(4.4, -5, -8, -7, -14, -14, 28, 32, 38, 0),
		filmKey(6, -13, -11, -18, -20, -4, 32, 34, 30, 0), filmKey(8.5, -15, -11, -20, -20, -4, 26, 30, 24, 18)},
}

// farthestHair is how far the hair of a figure went from one moment to the next past
// what its head's own turning does to it, at its worst corner.
func farthestHair(was, now good, headWas, head maths.Subspace) float64 {
	worst := 0.0
	for i, one := range now.native {
		if !strings.HasSuffix(one.Material.Name, " hair") {
			continue
		}
		old := was.native[i].Shape.(*mesh.Mesh).Points()
		for j, p := range one.Shape.(*mesh.Mesh).Points() {
			worst = max(worst, head.Out(headWas.In(old[j])).Sub(p).Len())
		}
	}
	return worst
}

// TestNoHairOfTheCaptainJumps
//
//	tests: pipeCombed, visage.Hairs
//	behaviour: through all of each shot he looks up in, no corner of his hair
//	  goes more than six millimetres in a frame past what his head's own
//	  turning does to it, though the pipe swings in his beard
//	ft:id=manufacture.film.captain.no_hair_jumps
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoHairOfTheCaptainJumps(t *testing.T) {
	t.Parallel()
	const most = .006
	for name, times := range map[string][2]float64{"O4": {1.4, 6}, "O11": {4.5, 8}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rig, err := peopleRows()["adult-human-male-captain"].(shodStudy).dressedStudy.study.poseRig(sow(7))
			if err != nil {
				t.Fatal(err)
			}
			keys := filmClips[name]
			clip, err := rig.bones.NewPoseClip(keys)
			if err != nil {
				t.Fatal(err)
			}
			clip = clip.WithSmoothTiming()
			hairs, err := pipeCombed(rig, clip, keys[len(keys)-1].At, inHisMouth(), sow(7).number)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s: %d hairs are left out", name, hairs.LeftOut())
			at := func(when time.Duration) (good, maths.Subspace) {
				_, held := pipeHeld(rig.bones, clip, when, inHisMouth(), sow(7).number)
				held.Hairs = hairs
				made, frames, err := rig.pose(clip.At(when), held)
				if err != nil {
					t.Fatal(err)
				}
				head, _ := frames.Frame("head")
				return made, head.Place(maths.Local())
			}
			when := time.Duration(times[0] * float64(time.Second))
			was, headWas := at(when)
			for ; when < time.Duration(times[1]*float64(time.Second)); when += filmFrame {
				now, head := at(when + filmFrame)
				if far := farthestHair(was, now, headWas, head); far > most {
					t.Errorf("%s: after %.2f s a hair jumps %.1f mm", name, when.Seconds(), 1000*far)
				}
				was, headWas = now, head
			}
		})
	}
}

// TestWhatOnlyTurnsWithTheCaptainIsTheSameMesh
//
//	tests: keptParts.again, skinCuts
//	behaviour: from one frame of a shot to the next, two thirds of his parts
//	  are the meshes they were, and each that is new has as many corners and
//	  faces as it had
//	ft:id=manufacture.film.captain.what_only_turns_is_the_same_mesh
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestWhatOnlyTurnsWithTheCaptainIsTheSameMesh(t *testing.T) {
	t.Parallel()
	for _, when := range []time.Duration{2500 * time.Millisecond, 5 * time.Second} {
		was, err := nodded.at(when)
		if err != nil {
			t.Fatal(err)
		}
		made, err := nodded.at(when + filmFrame)
		if err != nil {
			t.Fatal(err)
		}
		same, fresh := 0, 0
		for j, one := range made.native {
			now, ok := one.Shape.(*mesh.Mesh)
			if !ok {
				continue
			}
			before := was.native[j].Shape.(*mesh.Mesh)
			if now == before {
				same++
				continue
			}
			fresh++
			if now.FaceCount() != before.FaceCount() || len(now.Points()) != len(before.Points()) {
				t.Errorf("%s has %d faces for %d", one.Material.Name, now.FaceCount(), before.FaceCount())
			}
		}
		t.Logf("after %v: %d parts the same and %d new", when, same, fresh)
		if same < 2*fresh {
			t.Errorf("after %v only %d parts are the same", when, same)
		}
	}
}
