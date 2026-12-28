// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package weldment_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/weldment"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// The made-up pipes below, in metres. Picked 2026-12-22.
const (
	radius = .2
	weld   = .08
	facet  = .05
)

// pair is two pipes of two metals at right angles, the second so far along z
// from the first: at nought they cross.
func pair(apart float64) weldment.Frame {
	return weldment.Frame{Weld: weld, Cell: facet, Pipes: []weldment.Pipe{
		{From: maths.V(-2, 0, 0), To: maths.V(2, 0, 0), Radius: radius},
		{From: maths.V(0, -2, apart), To: maths.V(0, 2, apart), Radius: radius, Metal: 1}}}
}

func melt(test *testing.T, frame weldment.Frame) weldment.Skin {
	test.Helper()
	skin, err := frame.Melt()
	if err != nil {
		test.Fatal(err)
	}
	return skin
}

// girth is the least and greatest radius of the first pipe, clear of its end
// and of any joint.
func girth(test *testing.T, frame weldment.Frame) (float64, float64) {
	test.Helper()
	least, most := math.Inf(1), 0.0
	for _, p := range melt(test, frame).Points {
		if p.X > 1 && p.X < 1.7 {
			least, most = min(least, math.Hypot(p.Y, p.Z)), max(most, math.Hypot(p.Y, p.Z))
		}
	}
	return least, most
}

// filled is how many points of the skin lie off both pipes by half a facet.
func filled(test *testing.T, apart float64) int {
	test.Helper()
	count := 0
	for _, p := range melt(test, pair(apart)).Points {
		if math.Hypot(p.Y, p.Z) > radius+facet/2 && math.Hypot(p.X, p.Z-apart) > radius+facet/2 &&
			math.Abs(p.X) < 1.7 && math.Abs(p.Y) < 1.7 {
			count++
		}
	}
	return count
}

// open is how many edges have a face on one side only.
func open(faces [][3]int) int {
	edges, count := map[[2]int]bool{}, 0
	for _, face := range faces {
		for k := range face {
			edges[[2]int{face[k], face[(k+1)%3]}] = true
		}
	}
	for edge := range edges {
		if !edges[[2]int{edge[1], edge[0]}] {
			count++
		}
	}
	return count
}

// TestAPlainPipeKeepsItsRadius
//
//	tests: Frame.Melt
//	behaviour: clear of a joint the skin is within a quarter facet of the pipe's radius
//	ft:id=manufacture.weldment.a_plain_pipe_keeps_its_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPlainPipeKeepsItsRadius(test *testing.T) {
	if least, most := girth(test, pair(0)); least < radius-facet/4 || most > radius+facet/4 {
		test.Fatalf("a pipe of %.2f runs from %.4f to %.4f", radius, least, most)
	}
}

// TestAWiderPipeHasAWiderSkin
//
//	tests: Frame.Melt
//	behaviour: a pipe half as wide again has a skin outside the first one's
//	anti-test of: TestAPlainPipeKeepsItsRadius
//	ft:id=manufacture.weldment.a_wider_pipe_has_a_wider_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAWiderPipeHasAWiderSkin(test *testing.T) {
	wide := pair(0)
	wide.Pipes[0].Radius *= 1.5
	if least, _ := girth(test, wide); least < 1.5*radius-facet/4 {
		test.Fatalf("a pipe of %.2f is only %.4f", 1.5*radius, least)
	}
}

// TestAJointIsFilled
//
//	tests: Frame.Melt
//	behaviour: where two pipes cross there is skin that lies on neither pipe
//	ft:id=manufacture.weldment.a_joint_is_filled
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAJointIsFilled(test *testing.T) {
	if filled(test, 0) == 0 {
		test.Fatal("the pipes only cross: nothing flowed between them")
	}
}

// TestPipesThatPassApartAreNotJoined
//
//	tests: Frame.Melt
//	behaviour: two pipes passing a metre apart have no skin between them
//	anti-test of: TestAJointIsFilled
//	ft:id=manufacture.weldment.pipes_that_pass_apart_are_not_joined
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestPipesThatPassApartAreNotJoined(test *testing.T) {
	if count := filled(test, 1); count != 0 {
		test.Fatalf("%d points of skin stand on neither pipe", count)
	}
}

// TestTheSkinIsClosed
//
//	tests: Frame.Melt
//	behaviour: a joint's skin is a solid mesh with every edge shared
//	ft:id=manufacture.weldment.the_skin_is_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheSkinIsClosed(test *testing.T) {
	skin := melt(test, pair(0))
	if _, err := shape.NewMesh(skin.Points, skin.Faces, skin.Normals, true); err != nil {
		test.Fatal(err)
	}
	if count := open(skin.Faces); count != 0 {
		test.Fatalf("%d edges have a face on one side only", count)
	}
}

// TestAMissingFaceIsAHole
//
//	tests: Frame.Melt
//	behaviour: the same count finds three open edges once a face is taken out
//	anti-test of: TestTheSkinIsClosed
//	ft:id=manufacture.weldment.a_missing_face_is_a_hole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAMissingFaceIsAHole(test *testing.T) {
	if count := open(melt(test, pair(0)).Faces[1:]); count != 3 {
		test.Fatalf("a face is gone and %d edges are open, not 3", count)
	}
}

// TestTheOrderOfPipesDoesNotMatter
//
//	tests: Frame.Melt
//	behaviour: pipes listed backward give the same skin within a nanometre
//	ft:id=manufacture.weldment.the_order_of_pipes_does_not_matter
//	ft:role=property
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheOrderOfPipesDoesNotMatter(test *testing.T) {
	frame := pair(0)
	first := melt(test, frame)
	slices.Reverse(frame.Pipes)
	second := melt(test, frame)
	if len(first.Points) != len(second.Points) {
		test.Fatalf("%d points one way, %d the other", len(first.Points), len(second.Points))
	}
	for i, p := range first.Points {
		if p.Sub(second.Points[i]).Len() > 1e-9 {
			test.Fatalf("point %d moved from %v to %v", i, p, second.Points[i])
		}
	}
}

// TestWhereAPipeLiesDoesMatter
//
//	tests: Frame.Melt
//	behaviour: a pipe moved a centimetre moves the skin
//	anti-test of: TestTheOrderOfPipesDoesNotMatter
//	ft:id=manufacture.weldment.where_a_pipe_lies_does_matter
//	ft:role=property
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestWhereAPipeLiesDoesMatter(test *testing.T) {
	if slices.Equal(melt(test, pair(0)).Points, melt(test, pair(.01)).Points) {
		test.Fatal("the skin did not follow its pipe")
	}
}

// TestTheSkinIsTheSameEachTime
//
//	tests: Frame.Melt
//	behaviour: two melts of one frame are equal to the bit, though many cores share them
//	ft:id=manufacture.weldment.the_skin_is_the_same_each_time
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheSkinIsTheSameEachTime(test *testing.T) {
	first, second := melt(test, worn(3)), melt(test, worn(3))
	if !slices.Equal(first.Points, second.Points) || !slices.Equal(first.Faces, second.Faces) {
		test.Fatal("two melts of one frame differ")
	}
}

// TestAnotherSeedWearsOtherwise
//
//	tests: Frame.Melt
//	behaviour: a worn frame with another seed has another skin
//	anti-test of: TestTheSkinIsTheSameEachTime
//	ft:id=manufacture.weldment.another_seed_wears_otherwise
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnotherSeedWearsOtherwise(test *testing.T) {
	if slices.Equal(melt(test, worn(3)).Points, melt(test, worn(4)).Points) {
		test.Fatal("two seeds wore one way")
	}
}

// TestEachFaceKeepsItsMetal
//
//	tests: Frame.Melt, Skin
//	behaviour: faces far along each pipe carry that pipe's metal
//	ft:id=manufacture.weldment.each_face_keeps_its_metal
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEachFaceKeepsItsMetal(test *testing.T) {
	skin := melt(test, pair(0))
	for i, face := range skin.Faces {
		p := skin.Points[face[0]]
		if math.Abs(p.X) > 1 && skin.Metals[i] != 0 || math.Abs(p.Y) > 1 && skin.Metals[i] != 1 {
			test.Fatalf("the face at %v is metal %d", p, skin.Metals[i])
		}
	}
}

// TestAPipeOfAnotherMetalSaysSo
//
//	tests: Frame.Melt, Skin
//	behaviour: giving the first pipe a third metal changes its faces and not the other's
//	anti-test of: TestEachFaceKeepsItsMetal
//	ft:id=manufacture.weldment.a_pipe_of_another_metal_says_so
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPipeOfAnotherMetalSaysSo(test *testing.T) {
	frame := pair(0)
	frame.Pipes[0].Metal = 2
	skin := melt(test, frame)
	if slices.Contains(skin.Metals, 0) || !slices.Contains(skin.Metals, 1) || !slices.Contains(skin.Metals, 2) {
		test.Fatal("the metals are not the pipes' own")
	}
}

// worn is a crossing with its dents.
func worn(seed uint64) weldment.Frame {
	frame := pair(0)
	frame.Dent, frame.Seed = .08, seed
	return frame
}

// TestADentGoesInward
//
//	tests: Frame.Melt
//	behaviour: wear hollows a pipe and stands proud by no more than a quarter of the dent
//	ft:id=manufacture.weldment.a_dent_goes_inward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestADentGoesInward(test *testing.T) {
	frame := worn(3)
	least, most := girth(test, frame)
	if most > radius+.25*frame.Dent {
		test.Fatalf("the wear stands %.4f proud", most-radius)
	}
	if least > radius-.1*frame.Dent {
		test.Fatalf("the deepest dent is %.4f", radius-least)
	}
}

// TestAFrameWithNoDentIsRound
//
//	tests: Frame.Melt
//	behaviour: the same pipe with no dent is hollowed less than a tenth of one
//	anti-test of: TestADentGoesInward
//	ft:id=manufacture.weldment.a_frame_with_no_dent_is_round
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFrameWithNoDentIsRound(test *testing.T) {
	if least, _ := girth(test, pair(0)); least < radius-.1*worn(3).Dent {
		test.Fatalf("an unworn pipe is hollowed by %.4f", radius-least)
	}
}

// TestAFrameThatCannotBeWeldedIsRefused
//
//	tests: Frame.Melt
//	behaviour: no pipes, no weld, no cell, a thin pipe, a deep or unreal dent are each ErrFrame
//	ft:id=manufacture.weldment.a_frame_that_cannot_be_welded_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFrameThatCannotBeWeldedIsRefused(test *testing.T) {
	for name, spoil := range map[string]func(*weldment.Frame){
		"no pipes":    func(f *weldment.Frame) { f.Pipes = nil },
		"no weld":     func(f *weldment.Frame) { f.Weld = 0 },
		"no cell":     func(f *weldment.Frame) { f.Cell = 0 },
		"thin pipe":   func(f *weldment.Frame) { f.Pipes[0].Radius = facet / 2 },
		"deep dent":   func(f *weldment.Frame) { f.Dent = radius },
		"unreal dent": func(f *weldment.Frame) { f.Dent = math.NaN() },
	} {
		frame := pair(0)
		spoil(&frame)
		if _, err := frame.Melt(); !errors.Is(err, weldment.ErrFrame) {
			test.Errorf("%s: %v", name, err)
		}
	}
}

// TestAFrameAtItsLimitsIsWelded
//
//	tests: Frame.Melt
//	behaviour: a pipe just over a cell, a dent of half a pipe and a lone ball are taken
//	anti-test of: TestAFrameThatCannotBeWeldedIsRefused
//	ft:id=manufacture.weldment.a_frame_at_its_limits_is_welded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFrameAtItsLimitsIsWelded(test *testing.T) {
	for name, bend := range map[string]func(*weldment.Frame){
		"thin pipe": func(f *weldment.Frame) { f.Pipes[0].Radius = 1.01 * facet },
		"deep dent": func(f *weldment.Frame) { f.Dent = radius / 2 },
		"ball":      func(f *weldment.Frame) { f.Pipes = f.Pipes[:1]; f.Pipes[0].To = f.Pipes[0].From },
	} {
		frame := pair(0)
		bend(&frame)
		if skin, err := frame.Melt(); err != nil || len(skin.Faces) == 0 {
			test.Errorf("%s: %d faces, %v", name, len(skin.Faces), err)
		}
	}
}
