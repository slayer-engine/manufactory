// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"context"
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// flatPiece is a piece of skin lying flat, from places on the top view.
func flatPiece(points ...[2]float64) []cutCorner {
	var made []cutCorner
	for _, p := range points {
		made = append(made, cutCorner{at: maths.V(p[0], 0, p[1]), normal: maths.Up})
	}
	return made
}

// splitArea is how much of a piece a cut leaves, in how many parts.
func splitArea(cut viewCut, piece []cutCorner) (area float64, parts int) {
	cut.split(piece, 0, func(one []cutCorner, _ bool) {
		parts++
		for i := 2; i < len(one); i++ {
			area += one[i-1].at.Sub(one[0].at).Cross(one[i].at.Sub(one[0].at)).Len() / 2
		}
	})
	return area, parts
}

// TestALineFarFromACrumbDoesNotStopTheTrace
//
//	tests: viewCut.split
//	behaviour: a piece smaller than the nearness is kept, not cut to nothing
//	ft:id=manufacture.vehicle_trace.a_line_far_from_a_crumb_does_not_stop_the_trace
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALineFarFromACrumbDoesNotStopTheTrace(t *testing.T) {
	const crumb = viewNear / 2
	cut := viewCut{viewAxes: vehicleViews["top"], sides: [][2][2]float64{
		{{.4, -1}, {.4, 2}}, {{-.4, 2}, {-.4, -1}}}}
	_, parts := splitArea(cut, flatPiece([2]float64{0, 0},
		[2]float64{crumb, 0}, [2]float64{0, crumb}))
	if parts != 1 {
		t.Errorf("the crumb came out in %d parts", parts)
	}
}

// TestACurvedWindowWithRoundCornersIsBuilt
//
//	tests: ReadVehicleProfile, AssessVehicle
//	behaviour: a curved windscreen with round corners and its base bent in is read and assessed with no error
//	ft:id=manufacture.vehicle_trace.a_curved_window_with_round_corners_is_built
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACurvedWindowWithRoundCornersIsBuilt(t *testing.T) {
	const screen = `  - {name: glass/screen, shape: trace, finish: window-glass, trace: {part: body/shell, view: front, curve: true, round: 0.05, out: 0.002, deep: 0.01, outline: [[-0.385,1.067],[-0.29,1.095],[-0.19,1.111],[-0.095,1.119],[0,1.122],[0.095,1.119],[0.19,1.111],[0.29,1.095],[0.385,1.067],[0.432,1.022],[0.472,0.975],[0.515,0.925],[0.46,0.8806],[0.35,0.8816],[0.23,0.8843],[0.115,0.8861],[0,0.8867],[-0.115,0.8861],[-0.23,0.8843],[-0.35,0.8816],[-0.46,0.8806],[-0.515,0.925],[-0.472,0.975],[-0.432,1.022]]}}`
	row, err := ReadVehicleProfile("screen.yaml", []byte(assess.CoachworkExample+screen+"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = AssessVehicle(context.Background(), row, assess.VehicleOptions{}); err != nil {
		t.Error(err)
	}
}

// TestALineAcrossAPiecePartsIt
//
//	tests: viewCut.split
//	behaviour: a line across a square leaves two parts, and all of its area
//	ft:id=manufacture.vehicle_trace.a_line_across_a_piece_parts_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALineAcrossAPiecePartsIt(t *testing.T) {
	cut := viewCut{viewAxes: vehicleViews["top"],
		sides: [][2][2]float64{{{.4, -1}, {.4, 2}}}}
	area, parts := splitArea(cut, flatPiece([2]float64{0, 0}, [2]float64{1, 0},
		[2]float64{1, 1}, [2]float64{0, 1}))
	if parts != 2 || math.Abs(area-1) > 1e-9 {
		t.Errorf("%d parts of area %g, want 2 of 1", parts, area)
	}
}

// throughCut is a slanted outline with a lip, for a hole right through.
func throughCut(view string) viewCut {
	return vehicleView{View: view, Outline: [][2]float64{{-.13, .33},
		{.17, .37}, {.11, .61}, {-.16, .57}}}.cutter()
}

// lipArea is how much of a skin is edge on from the front, inside the body:
// the walls an opening from the front or the rear turned in.
func lipArea(made bentSkin) float64 {
	area := 0.0
	for _, one := range made.surface {
		across := one[1].Sub(one[0]).Cross(one[2].Sub(one[0]))
		out := one[0].Add(one[1]).Add(one[2]).Scale(1. / 3)
		if math.Abs(across.Unit().Z) < 1e-6 && math.Abs(out.X) < .2 &&
			out.Y > .3 && out.Y < .65 {
			area += across.Len() / 2
		}
	}
	return area
}

// TestASecondCutLeavesTheFirstOnesLip
//
//	tests: bentSkin.opened
//	behaviour: the same outline cut from the rear leaves the lip that was turned in from the front whole
//	ft:id=manufacture.vehicle_trace.a_second_cut_leaves_the_first_ones_lip
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASecondCutLeavesTheFirstOnesLip(t *testing.T) {
	const lip = .1
	front, rear := throughCut("front"), throughCut("rear")
	front.reach, rear.reach = 10, 10 // the lips are to be looked at from both
	once := tubSkin().opened(front, lip)
	twice := once.opened(rear, lip)
	first, both := lipArea(once), lipArea(twice)
	if first < .05 {
		t.Fatalf("the first lip is only %.4f square metres", first)
	}
	if math.Abs(both-2*first) > 1e-6 {
		t.Errorf("one lip is %.5f square metres and two are %.5f", first, both)
	}
}
