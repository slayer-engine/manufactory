// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/manufactory/manufacture/briar"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// lookingUp is the film's nod, as its set has it, without the face.
func lookingUp() []skeleton.PoseKey {
	var keys []skeleton.PoseKey
	for _, one := range []struct{ at, neck, head float64 }{{0, 2, 3}, {1.4, 2, 3}, {2, 1, 2}, {3.2, -7, -9}, {4.5, -9, -10}, {6, -11, -12}} {
		pose := jointTurned(skeleton.Pose{}, "neck", [3]float64{one.neck})
		pose = jointTurned(pose, "head", [3]float64{one.head})
		keys = append(keys, skeleton.PoseKey{At: time.Duration(one.at * float64(time.Second)), Pose: pose})
	}
	return keys
}

// inHisMouth is where the film's set has the pipe from the head of his head's bone.
func inHisMouth() maths.Subspace {
	const down, out = -25, 203 // degrees
	turn := maths.Rotation(maths.YAxis, out*maths.Degree).Then(maths.Rotation(maths.XAxis, down*maths.Degree))
	return maths.NewSubspace(maths.V(.0109, .0530, .0887), turn, 1)
}

// TestCaptainHoldsHisPipe
//
//	tests: pipeHeld, pipeCombed, visage.Held
//	behaviour: his lips are closed on the stem all round it, his head level and
//	  tipped back: no skin more than 0.3 mm in it, no gap over half a
//	  millimetre over or under it, and no hair through it
//	ft:id=manufacture.film.captain.holds_his_pipe
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestCaptainHoldsHisPipe(t *testing.T) {
	t.Parallel()
	rig, clip, err := lookedUp.clip()
	if err != nil {
		t.Fatal(err)
	}
	for _, seconds := range []float64{0, 4.5} {
		at := time.Duration(seconds * float64(time.Second))
		placed, held := pipeHeld(rig.bones, clip, at, inHisMouth(), sow(7).number)
		made, err := lookedUp.at(at)
		if err != nil {
			t.Fatal(err)
		}
		shut, _, err := rig.pose(clip.At(at), nil)
		if err != nil {
			t.Fatal(err)
		}
		// a place beside the stem: millimetres out along it from the button, across
		// it, and over it
		beside := func(place maths.Vec) (out, across, over float64, near visage.HeldSection) {
			best := math.Inf(1)
			for i, one := range held.Sections[1:] {
				along := one.Middle.Sub(held.Sections[i].Middle)
				off := place.Sub(one.Middle)
				if far := math.Abs(off.Dot(along.Unit())); far < best {
					best, near = far, one
					across, over = 1000*off.Dot(one.Side), 1000*off.Dot(one.Side.Cross(along.Unit()))
					out = 1000 * one.Middle.Sub(held.Sections[0].Middle).Len()
				}
			}
			if best > .002 {
				out = -1
			}
			return out, across, over, near
		}
		if up := placed.Orientation.Out(maths.YAxis); up.Y < .5 {
			t.Fatalf("the pipe is over on its side: %v", up)
		}
		for number, one := range made.native {
			name := one.Material.Name
			shape, ok := one.Shape.(*mesh.Mesh)
			if !ok || name != "adult human skin" && name != "white hair" && name != "iron grey hair" {
				continue
			}
			deepest, inside := 0.0, 0
			top, low := map[int]float64{}, map[int]float64{}
			for _, point := range shape.Points() {
				out, across, over, near := beside(point)
				if out < 6 || out > 60 || math.Abs(across) > 1000*near.Wide {
					continue
				}
				thick := 1000 * near.High * math.Pow(1-math.Pow(math.Abs(across)/(1000*near.Wide), 2.4), 1/2.4)
				if deep := thick - math.Abs(over); deep > 0 {
					inside++
					deepest = max(deepest, deep)
				}
				if lane := int(math.Round(across / 2.5)); out > 8 && out < 18 {
					if gap := over - thick; over > 0 {
						if was, found := top[lane]; !found || gap < was {
							top[lane] = gap
						}
					} else if gap := -over - thick; true {
						if was, found := low[lane]; !found || gap < was {
							low[lane] = gap
						}
					}
				}
			}
			t.Logf("%.1f s: %s: %d corners in the stem, %.2f mm at most", seconds, name, inside, deepest)
			if deepest > .3 {
				t.Errorf("at %.1f s %s goes %.2f mm into the stem", seconds, name, deepest)
			}
			if name != "adult human skin" {
				continue
			}
			for lane := -2; lane <= 2; lane++ {
				t.Logf("   %4.1f mm across it: %.2f mm of room over, %.2f under", 2.5*float64(lane), top[lane], low[lane])
				if over, found := top[lane]; !found || over > .5 {
					t.Errorf("at %.1f s his upper lip is not on the stem", seconds)
				}
				if under, found := low[lane]; !found || under > .5 {
					t.Errorf("at %.1f s his lower lip is not on the stem", seconds)
				}
			}
			most := 0.0
			before := shut.native[number].Shape.(*mesh.Mesh).Points()
			bone, _ := rig.bones.Find("head")
			head := rig.bones.Frames(clip.At(at))[bone]
			middle, side := head.Apply(maths.V(0, 0, 0)), head.Direction(maths.XAxis)
			for i, point := range shape.Points() {
				if i >= 20000 || i >= len(before) { // the body's own points, before any is halved
					break
				}
				if point.Sub(middle).Dot(side) < -.004 {
					most = max(most, 1000*point.Sub(before[i]).Len())
				}
			}
			t.Logf("   the right side of the face moves %.2f mm for it", most)
		}
	}
}

// TestCaptainPipeHangs
//
//	tests: pipeHeld, pipeHangs, authoredBioformClip.prepareDeformation
//	behaviour: the bowl is under his mouth however he tips his head, clear of
//	  his scarf and coat, and no hair of his beard is in it
//	ft:id=manufacture.film.captain.pipe_hangs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestCaptainPipeHangs(t *testing.T) {
	t.Parallel()
	pipes, err := briar.Make(briar.Photograph(7), 7)
	if err != nil {
		t.Fatal(err)
	}
	var parts []string
	for _, one := range pipes {
		parts = append(parts, one.Material.Name)
	}
	for _, at := range []float64{0, 2.6, 3, 4.5, 6} {
		began := time.Now()
		made, err := lookedUp.at(time.Duration(at * float64(time.Second)))
		if err != nil {
			t.Fatal(err)
		}
		took := time.Since(began)
		var pipe *thing.Thing
		for i := range made.native {
			if made.native[i].Material.Name == briar.LookBriar {
				pipe = &made.native[i]
				break
			}
		}
		if pipe == nil {
			t.Fatal("he has no pipe")
		}
		space := pipe.At(0)
		bit := space.Origin
		// the bowl's heel and rim in the pipe's own space, from the layout: 122 mm
		// ahead of the bit, from 42 mm under it to 8 mm over
		heel := bit.Add(space.Orientation.Out(maths.V(0, -.042, -.122)))
		rim := bit.Add(space.Orientation.Out(maths.V(0, .008, -.122)))
		tilt := math.Acos(rim.Sub(heel).Unit().Y) / maths.Degree
		near, hair, what := math.Inf(1), math.Inf(1), ""
		faces := map[string]int{}
		for _, one := range made.native {
			shape, ok := one.Shape.(*mesh.Mesh)
			if !ok {
				continue
			}
			faces[one.Material.Name] += shape.FaceCount()
			if slices.Contains(parts, one.Material.Name) {
				continue
			}
			for _, point := range shape.Points() {
				point = one.At(0).Out(point)
				// how far off the bowl's upright side, and past its ends; under
				// nought is inside it
				up := rim.Sub(heel).Unit()
				run := point.Sub(heel).Dot(up)
				side := point.Sub(heel.Add(up.Scale(run))).Len() - .021
				past := max(-run, run-rim.Sub(heel).Len())
				away := max(side, past)
				if side > 0 && past > 0 {
					away = math.Hypot(side, past)
				}
				if strings.HasSuffix(one.Material.Name, " hair") {
					hair = min(hair, away)
				} else if away < near {
					near, what = away, one.Material.Name
				}
			}
		}
		t.Logf("%.1f s: the nearest hair is %.2f mm off the bowl", at, 1000*hair)
		t.Logf("%.1f s in %v: the rim is %.0f mm under the bit and tipped %.0f degrees; nearest is %s, %.0f mm off",
			at, took.Round(time.Millisecond), 1000*(bit.Y-rim.Y), tilt, what, 1000*near)
		if bit.Y-rim.Y < .02 || near < .004 {
			t.Errorf("at %.1f s the bowl does not hang clear", at)
		}
		if hair < 0 { // his beard may lie against it
			t.Errorf("at %.1f s a hair goes %.2f mm into the bowl", at, -1000*hair)
		}
		if at == 0 {
			for name, count := range faces {
				t.Logf("    %8d faces of %s", count, name)
			}
		}
	}
}

// TestCaptainBareBetweenHisBrows
//
//	tests: primates.Study.Rig, primates.Hairline
//	behaviour: no hair grows on the root of his nose, or over it, between the
//	  brows
//	ft:id=manufacture.film.captain.bare_between_his_brows
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestCaptainBareBetweenHisBrows(t *testing.T) {
	t.Parallel()
	made, err := captainCoated()
	if err != nil {
		t.Fatal(err)
	}
	study := theCaptain().study.study
	human, err := primates.NewHuman(study.Reference())
	if err != nil {
		t.Fatal(err)
	}
	barber, err := human.BarbersHead(primates.Hairline{}, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("eyes %.4f, brows %.4f m up", barber.Eyes, barber.Brow)
	const wide, low, high, step = .009, -.004, .022, .002 // metres, off the brows' height
	for _, one := range made.native {
		shape, ok := one.Shape.(*mesh.Mesh)
		if !ok {
			continue
		}
		found := map[[2]int]int{}
		count := 0
		for _, point := range shape.Points() {
			up := point.Y - barber.Eyes
			if math.Abs(point.X) < wide && up > low && up < high && point.Z > 0 {
				count++
				found[[2]int{int(math.Floor(point.X / step)), int(math.Floor(up / step))}]++
			}
		}
		if count == 0 {
			continue
		}
		t.Logf("%7d corners of %s, colour %v", count, one.Material.Name, one.Material.Colour)
		if one.Material.Name != "adult human skin" {
			t.Errorf("%s between his brows: %v", one.Material.Name, found)
		}
	}
}

// TestCaptainIsDressedWhole
//
//	tests: shodStudy.made, shodStudy.legs, dressable
//	behaviour: he has more on than his coat, and what he has on goes down to
//	  his soles, which are 25 mm under his feet
//	ft:id=manufacture.film.captain.is_dressed_whole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestCaptainIsDressedWhole(t *testing.T) {
	t.Parallel()
	kind, err := KindNamed("adult-human-male-captain")
	if err != nil {
		t.Fatal(err)
	}
	row := kind.how.(shodStudy)
	bare, err := captainCoated()
	if err != nil {
		t.Fatal(err)
	}
	whole, err := row.made(sow(7))
	if err != nil {
		t.Fatal(err)
	}
	if len(whole.native) <= len(bare.native) {
		t.Fatalf("%d things dressed, %d in the coat alone", len(whole.native), len(bare.native))
	}
	soles := math.Inf(1)
	for _, one := range whole.native[len(bare.native):] {
		box := one.Shape.Bounds()
		t.Logf("%s from %.3f to %.3f m up", one.Material.Name, box.Min.Y, box.Max.Y)
		soles = min(soles, box.Min.Y)
	}
	const under, slack = -.025, .002
	if math.Abs(soles-under) > slack {
		t.Errorf("his soles are %.4f m up, for %.4f", soles, under)
	}
}
