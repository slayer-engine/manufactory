// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestMosasaurEyelidsCloseOverTheCorneaAndSquintKeepsASlit
//
//	tests: MosasaurSkin, visibleMosasaurCornea
//	behaviour: blink closes eyelids completely while squint narrows the visible corneal slit
//	added: 2026-12-20
//
//	ft:id=manufacture.mosasaur_skin_eyelids.mosasaur_eyelids_close_over_the_cornea_and_squint_keeps_a_slit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;short-gated
//	ft:objective=none
func TestMosasaurEyelidsCloseOverTheCorneaAndSquintKeepsASlit(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		eye := skinEyeCentre(1)
		out := skinEyeOut(1)
		if out.Len() < 0.99 || eye.Z <= 0 {
			t.Fatalf("invalid right eye geometry: centre=%v out=%v", eye, out)
		}
		return
	}
	options := MosasaurSkinOptions{Part: MosasaurSkinHead, Skeleton: true}
	var poses [][]thing.Thing
	for _, pose := range []MosasaurSkinPose{
		{}, {EyeBlink: .001}, {EyeSquint: 1},
		{EyeBlink: 1, GazeForward: .32, GazeLift: .15},
	} {
		parts, err := MosasaurSkin(pose, options, maths.Local())
		if err != nil {
			t.Fatal(err)
		}
		poses = append(poses, parts)
	}
	for _, side := range []float64{-1, 1} {
		for _, oblique := range []float64{0, .48} {
			open := visibleMosasaurCornea(poses[0], side, oblique)
			onset := visibleMosasaurCornea(poses[1], side, oblique)
			squint := visibleMosasaurCornea(poses[2], side, oblique)
			shut := visibleMosasaurCornea(poses[3], side, oblique)
			t.Logf("side %.0f, oblique %.2f: %d open, %d onset, %d squint, %d shut corneal samples",
				side, oblique, open, onset, squint, shut)
			if open < 30 || squint < 4 || squint*4 >= open*3 || shut != 0 {
				t.Error("eye aperture failed to open, narrow, or close")
			}
			if onset*100 < open*96 {
				t.Error("lids abruptly occlude the cornea when a blink starts")
			}
		}
	}
}

func visibleMosasaurCornea(parts []thing.Thing, side, oblique float64) int {
	centre := skinEyeCentre(side)
	normal := skinEyeOut(side)
	across := maths.XAxis.Sub(normal.Scale(normal.X)).Unit()
	sight := normal.Add(across.Scale(oblique)).Unit()
	across = maths.XAxis.Sub(sight.Scale(sight.X)).Unit()
	up := sight.Cross(across).Scale(side)
	count := 0
	for x := -18; x <= 18; x++ {
		for y := -18; y <= 18; y++ {
			start := centre.Add(sight.Scale(.3)).Add(across.Scale(.002 * float64(x))).Add(up.Scale(.002 * float64(y)))
			ray := maths.NewRay(start, sight.Scale(-1))
			nearest, cornea := .5, false
			for _, part := range parts {
				hitter := part.Shape.(shape.Hitter)
				local := part.At(0).RayIn(ray)
				if distance, hit := hitter.Hit(local, 0, nearest); hit {
					nearest, cornea = distance, part.Material == skinEyeMaterial
				}
			}
			if cornea {
				count++
			}
		}
	}
	return count
}

// TestMosasaurEyelidsClearTheCorneaAndGazeStaysIndependent
//
//	tests: skinEyelid, skinSolid.mesh, newSkinMaker, skinMaker.eyes, skinMaker.eyelids, MosasaurSkinPose.check
//	behaviour: closed lids clear the cornea by 0.8 mm, and gaze turns the pupils without moving lids or sockets
//	ft:id=manufacture.mosasaur_skin_eyelids.mosasaur_eyelids_clear_the_cornea_and_gaze_stays_independent
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurEyelidsClearTheCorneaAndGazeStaysIndependent(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		for _, lid := range []float64{-1, 1} {
			for _, blink := range []float64{0, .25, .5, .75, 1} {
				solid := skinEyelid(side, lid, blink, .45)
				shell, err := solid.mesh(func(point maths.Vec) maths.Vec { return point }, true, true)
				if err != nil {
					t.Fatal(err)
				}
				if clearance := shell.Distance(skinEyeCentre(side)) - skinEyeRadius; !shell.Closed() || clearance < .0008 {
					t.Errorf("lid %.0f on side %.0f at blink %.2f: closed %v, clearance %.4f m",
						lid, side, blink, shell.Closed(), clearance)
				}
			}
		}
	}
	options := MosasaurSkinOptions{Part: MosasaurSkinHead, Skeleton: true}
	posed := MosasaurSkinPose{Gape: .58, HeadYaw: -.14, HeadPitch: .13, EyeBlink: .42, EyeSquint: .7,
		Speech: MosasaurSpeechPose{LipRound: 1, TongueLift: 1, Exaggeration: 1}}
	neutral, err := newSkinMaker(posed, options)
	if err != nil {
		t.Fatal(err)
	}
	posed.GazeForward, posed.GazeLift = .31, .14
	aimed, err := newSkinMaker(posed, options)
	if err != nil {
		t.Fatal(err)
	}
	original, directed := neutral.eyes(maths.Local()), aimed.eyes(maths.Local())
	for index, eye := range original {
		a, b := eye.At(0), directed[index].At(0)
		forward := aimed.head(skinEyeCentre(float64(2*index - 1)).Add(maths.XAxis)).Sub(b.Origin)
		if a.Origin != b.Origin || b.Forward().Sub(a.Forward()).Dot(forward) < .17 {
			t.Fatalf("gaze fails to carry the pupil forward in its fixed socket: %v to %v", a, b)
		}
	}
	directedLids := aimed.eyelids()
	for index, lid := range neutral.eyelids() {
		aimedLid := directedLids[index]
		for vertex, rest := range lid.solid.points {
			if lid.bind(rest) != aimedLid.bind(aimedLid.solid.points[vertex]) {
				t.Fatal("gaze dragged a lid away from the socket")
			}
		}
	}
	hinge := maths.V(skinHingeX, skinHingeY, 0)
	if aimed.head(hinge).Sub(aimed.jaw(hinge)).Len() > 1e-9 {
		t.Fatal("combined performance pulled the jaw off its hinge")
	}
	for _, invalid := range []MosasaurSkinPose{{EyeBlink: -1}, {EyeSquint: 1.1}, {EyeBlink: math.NaN()}} {
		if invalid.check() == nil {
			t.Fatalf("accepted invalid eye controls: %+v", invalid)
		}
	}
}
