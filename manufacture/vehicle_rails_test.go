// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// tubRails is a plain body two metres long and one wide: a flat deck at
// 0.8, upright sides, an edge at the sill and a floor at 0.2.
func tubRails() []vehicleRail {
	line := func(name string, out, up float64, edge bool) vehicleRail {
		return vehicleRail{Name: name, Edge: edge,
			Points: [][3]float64{{-1, out, up}, {0, out, up}, {1, out, up}}}
	}
	return []vehicleRail{line("top", 0, .8, false), line("deck", .4, .8, false),
		line("waist", .5, .5, false), line("sill", .45, .2, true),
		line("floor", 0, .2, false)}
}

// tubSkin is that body closed.
func tubSkin() bentSkin { return railSheet(tubRails()).closed() }

// skinArea is how much skin faces starboard, in square metres on the side
// view, port skin left out.
func skinArea(made bentSkin) float64 {
	area := 0.0
	for _, one := range made.surface {
		area += max(0, one[1].Sub(one[0]).Cross(one[2].Sub(one[0])).X/2)
	}
	return area
}

// tubFile is a vehicle of that body, with more parts after it.
func tubFile(parts string) string {
	return `version: 1
name: tub
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - name: tub
    shape: body
    rails:
      - {name: top, points: [[-1,0,0.8],[1,0,0.8]]}
      - {name: deck, points: [[-1,0.4,0.8],[1,0.4,0.8]]}
      - {name: waist, points: [[-1,0.5,0.5],[1,0.5,0.5]]}
      - {name: floor, points: [[-1,0,0.2],[1,0,0.2]]}
` + parts
}

// TestABodyRunsThroughItsRails
//
//	tests: railSheet
//	behaviour: every point of every rail is on the skin, and the skin is the same to port
//	ft:id=manufacture.vehicle_rails.the_skin_meets_every_rail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABodyRunsThroughItsRails(t *testing.T) {
	rails := tubRails()
	rails[2].Points[1] = [3]float64{.1, .56, .52}
	made := railSheet(rails)
	for _, rail := range rails {
		for _, p := range rail.Points {
			for _, hand := range []float64{1, -1} {
				near := math.Inf(1)
				for _, ring := range made.rings {
					for _, at := range ring {
						near = min(near, at.Sub(maths.V(hand*p[1], p[2], p[0])).Len())
					}
				}
				if near > 1e-9 {
					t.Errorf("%s %v is %v off the skin", rail.Name, p, near)
				}
			}
		}
	}
}

// TestOnlyARailThatIsAnEdgeIsSharp
//
//	tests: railHalf
//	behaviour: the skin turns hard at a rail marked edge, and gently at the same rail unmarked
//	anti-test of: TestABodyRunsThroughItsRails
//	ft:id=manufacture.vehicle_rails.only_an_edge_is_sharp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestOnlyARailThatIsAnEdgeIsSharp(t *testing.T) {
	turn := func(edge bool) float64 {
		rails := tubRails()
		rails[3].Edge = edge
		ring, most := railSheet(rails).rings[0], 0.0
		for i, p := range ring {
			next := ring[(i+1)%len(ring)]
			after := ring[(i+2)%len(ring)]
			most = max(most, math.Acos(min(1,
				next.Sub(p).Unit().Dot(after.Sub(next).Unit()))))
		}
		return most * 180 / math.Pi
	}
	if sharp, round := turn(true), turn(false); sharp < 45 || round > 31 {
		t.Fatalf("an edge turns %.0f degrees and a round rail %.0f", sharp, round)
	}
}

// TestRailsThatMakeNoSkinAreRefused
//
//	tests: vehiclePartSpec.checkRails
//	behaviour: each way rails can be wrong is refused in words that name it
//	anti-test of: TestABodyRunsThroughItsRails
//	ft:id=manufacture.vehicle_rails.bad_rails_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestRailsThatMakeNoSkinAreRefused(t *testing.T) {
	for want, spoil := range map[string]func(*vehiclePartSpec){
		"by themselves": func(s *vehiclePartSpec) { s.Ends = []string{"flat", "flat"} },
		"4 to 32 rails": func(s *vehiclePartSpec) { s.Rails = s.Rails[:3] },
		"2 to 64 points": func(s *vehiclePartSpec) {
			s.Rails[1].Points = s.Rails[1].Points[:1]
		},
		"not under nought": func(s *vehiclePartSpec) { s.Rails[1].Points[0][1] = -1 },
		"is the middle":    func(s *vehiclePartSpec) { s.Rails[0].Points[0][1] = .1 },
		"not aft":          func(s *vehiclePartSpec) { s.Rails[1].Points[1][0] = -1 },
		"end together":     func(s *vehiclePartSpec) { s.Rails[1].Points[2][0] = 2 },
	} {
		spec := vehiclePartSpec{Shape: "body", Rails: tubRails()}
		if err := spec.checkRails(); err != nil {
			t.Fatal(err)
		}
		spoil(&spec)
		if err := spec.checkRails(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}

// TestAnOpeningTakesOutJustItsOutline
//
//	tests: bentSkin.opened
//	behaviour: a hole of known size takes that much off the side view and leaves no edge with three faces
//	ft:id=manufacture.vehicle_trace.an_opening_is_its_outline
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnOpeningTakesOutJustItsOutline(t *testing.T) {
	whole := tubSkin()
	for name, one := range map[string]struct {
		view vehicleView
		area float64
	}{
		"oval": {vehicleView{View: "side", Oval: &[4]float64{0, .5, .3, .2}},
			math.Pi * .3 * .2},
		"notched": {vehicleView{View: "side", Outline: [][2]float64{
			{-.5, .3}, {.5, .3}, {.5, .7}, {0, .4}, {-.5, .7}}}, .25},
		"past the sill": {vehicleView{View: "side", Outline: [][2]float64{
			{-.5, 0}, {.5, 0}, {.5, .4}, {-.5, .4}}}, .2},
	} {
		if err := one.view.check(); err != nil {
			t.Fatal(name, err)
		}
		made := whole.opened(one.view.cutter(), .05)
		bare := whole.opened(one.view.cutter(), 0)
		if gone := skinArea(whole) - skinArea(bare); math.Abs(gone-one.area) >
			.001*one.area {
			t.Errorf("%s: %v is gone, want %v", name, gone, one.area)
		}
		shared := map[[2]maths.Vec]int{}
		for _, f := range made.surface {
			for c := range f {
				a, b := f[c], f[(c+1)%3]
				if a.X > b.X || a.X == b.X && (a.Y > b.Y || a.Y == b.Y && a.Z > b.Z) {
					a, b = b, a
				}
				shared[[2]maths.Vec{a, b}]++
			}
		}
		for edge, faces := range shared {
			if faces > 2 {
				t.Fatalf("%s: %d faces run %v", name, faces, edge)
			}
		}
	}
}

// TestASideOpeningLeavesTheOtherSide
//
//	tests: viewCut.seen
//	behaviour: without mirror the port skin is whole, and beyond leaves the skin inside it
//	anti-test of: TestAnOpeningTakesOutJustItsOutline
//	ft:id=manufacture.vehicle_trace.the_other_side_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASideOpeningLeavesTheOtherSide(t *testing.T) {
	one := vehicleView{View: "side", Oval: &[4]float64{0, .5, .3, .2}}
	whole := tubSkin()
	port := skinArea(whole.mirrored())
	if left := skinArea(whole.opened(one.cutter(), 0).mirrored()); math.Abs(
		left-port) > 1e-9 {
		t.Errorf("port had %v and has %v", port, left)
	}
	one.Beyond = 1
	if made := whole.opened(one.cutter(), 0); len(made.surface) != len(whole.surface) {
		t.Error("cut skin that is not beyond a metre out")
	}
}

// TestATraceLiesOnTheSkinInsideItsOutline
//
//	tests: bentSkin.traced
//	behaviour: a trace has the area of its outline, stands off by out and is closed
//	ft:id=manufacture.vehicle_trace.a_trace_lies_on_the_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATraceLiesOnTheSkinInsideItsOutline(t *testing.T) {
	one := vehicleTrace{Part: "tub", vehicleView: vehicleView{View: "top",
		Outline: [][2]float64{{-.2, -.3}, {.2, -.3}, {.2, .3}, {-.2, .3}}},
		Out: .01, Deep: .03}
	made := tubSkin().traced(one)
	over, volume := 0.0, 0.0
	for _, f := range made.skin {
		over += max(0, f[1].Sub(f[0]).Cross(f[2].Sub(f[0])).Y/2)
		volume += f[0].Dot(f[1].Cross(f[2])) / 6
		for _, p := range f {
			if p.Y < .775 || p.Y > .84 { // the deck is crowned by 2 cm
				t.Fatalf("%v is not on the deck", p)
			}
		}
	}
	// a crown spreads a little as it is lifted
	if math.Abs(over-.24) > .02*.24 || math.Abs(volume-.24*.03) > .02*.24*.03 {
		t.Errorf("area %v, want 0.24, and volume %v, want 0.0072", over, volume)
	}
}

// TestAnOutlineIsRoundedCurvedOrALine
//
//	tests: vehicleView.loops
//	behaviour: round keeps to its radius, curve goes through its points, a line has its width and a loop two sides
//	ft:id=manufacture.vehicle_trace.outlines_are_drawn_as_said
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnOutlineIsRoundedCurvedOrALine(t *testing.T) {
	square := [][2]float64{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	area := func(loop [][2]float64) float64 {
		sum := 0.0
		for i, p := range loop {
			q := loop[(i+1)%len(loop)]
			sum += (p[0]*q[1] - p[1]*q[0]) / 2
		}
		return math.Abs(sum)
	}
	round := vehicleView{Outline: square, Round: .2}.loops()
	if want := 1 - (4-math.Pi)*.04; math.Abs(area(round[0])-want) > 1e-4 {
		t.Errorf("rounded area %v, want %v", area(round[0]), want)
	}
	curved := vehicleView{Outline: square, Curve: true}.loops()[0]
	for i, p := range square {
		if curved[i*viewCurve] != p {
			t.Errorf("the curve misses %v", p)
		}
	}
	line := vehicleView{Line: [][2]float64{{0, 0}, {1, 0}, {1, 1}}, Wide: .1}.loops()
	if len(line) != 1 || math.Abs(area(line[0])-.2) > 1e-9 {
		t.Errorf("%d loops, area %v, want one of 0.2", len(line), area(line[0]))
	}
	bent := vehicleView{Line: [][2]float64{{0, 0}, {1, 0}, {1, 1}}, Curve: true}.loops()
	if len(bent) != 1 || len(bent[0]) != 2*(2*viewCurve+1) {
		t.Errorf("an open curve has %d places", len(bent[0]))
	}
	loop := vehicleView{Line: square, Loop: true, Wide: .1, Round: .2}.loops()
	if len(loop) != 2 || math.Abs(math.Abs(area(loop[0])-area(loop[1]))-
		.1*(4-(8-2*math.Pi)*.2)) > 1e-3 {
		t.Errorf("a loop has %d sides, %v apart", len(loop),
			area(loop[0])-area(loop[1]))
	}
	straight := roundedLine([][2]float64{{0, 0}, {1, 0}, {2, 0}}, .1, false)
	if len(straight) != 3 {
		t.Errorf("a straight line got corners: %v", straight)
	}
}

// TestAnOutlineThatCannotBeDrawnIsRefused
//
//	tests: vehicleView.check
//	behaviour: each way an outline can be wrong is refused in words that name it
//	anti-test of: TestAnOutlineIsRoundedCurvedOrALine
//	ft:id=manufacture.vehicle_trace.bad_outlines_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnOutlineThatCannotBeDrawnIsRefused(t *testing.T) {
	for part, want := range map[string]string{
		`{name: a, shape: trace, trace: {part: tub, view: inside, oval: [0,0.5,0.1,0.1], deep: 0.01}}`:            "one of side",
		`{name: a, shape: trace, trace: {part: tub, view: side, deep: 0.01}}`:                                     "give one of",
		`{name: a, shape: trace, trace: {part: tub, view: side, outline: [[0,.nan],[1,0],[1,1]], deep: 0.01}}`:    "in metres",
		`{name: a, shape: trace, trace: {part: tub, view: side, oval: [0,0.5,0,0.1], deep: 0.01}}`:                "oval is",
		`{name: a, shape: trace, trace: {part: tub, view: side, outline: [[0,0],[1,0]], deep: 0.01}}`:             "3 to 128",
		`{name: a, shape: trace, trace: {part: tub, view: side, oval: [0,0.5,0.1,0.1], round: -1, deep: 0.01}}`:   "not under nought",
		`{name: a, shape: trace, trace: {part: tub, view: side, oval: [0,0.5,0.1,0.1], loop: true, deep: 0.01}}`:  "for a line",
		`{name: a, shape: trace, finish: jam, trace: {part: tub, view: side, oval: [0,0.5,0.1,0.1], deep: 0.01}}`: "unknown finish",
		`{name: a, shape: trace}`: "say which",
		`{name: a, shape: trace, at: [1,0,0], trace: {part: tub, view: side, oval: [0,0.5,0.1,0.1], deep: 0.01}}`:                  "says where",
		`{name: a, shape: trace, trace: {part: tub, view: side, oval: [0,0.5,0.1,0.1]}}`:                                           "how thick",
		`{name: a, shape: trace, trace: {part: hull, view: side, oval: [0,0.5,0.1,0.1], deep: 0.01}}`:                              "name a body",
		`{name: a, shape: trace, trace: {part: tub, view: side, oval: [9,0.5,0.1,0.1], deep: 0.01}}`:                               "no skin",
		`{name: a, shape: body, sections: [[-1,1,0,1],[1,1,0,1]], faceted: true, openings: [{view: side, oval: [0,0.5,0.1,0.1]}]}`: "curved body",
		`{name: a, shape: body, sections: [[-1,1,0,1],[1,1,0,1]], openings: [{view: side}]}`:                                       "opening 1: give",
		`{name: a, shape: body, sections: [[-1,1,0,1],[1,1,0,1]], openings: [{view: side, oval: [0,0.5,0.1,0.1], lip: -1}]}`:       "lip",
		`{name: a, shape: body, rails: [{name: top, points: [[0,0,1],[1,0,1]]}]}`:                                                  "4 to 32 rails",
	} {
		_, err := ReadVehicleProfile("tub.yaml", []byte(tubFile("  - "+part+"\n")))
		if err == nil || !strings.Contains(strings.ReplaceAll(err.Error(), "\n", " "), want) {
			t.Errorf("%s: want %q, got %v", part, want, err)
		}
	}
}

// TestATraceIsMirroredWithItsPart
//
//	tests: vehicleProfile.addTrace
//	behaviour: mirror makes a pair, each the other in a mirror, and without it there is one
//	ft:id=manufacture.vehicle_trace.a_trace_is_mirrored
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATraceIsMirroredWithItsPart(t *testing.T) {
	for mirror, want := range map[string]int{"true": 3, "false": 2} {
		row, err := ReadVehicleProfile("tub.yaml", []byte(tubFile(
			`  - {name: lamp, shape: trace, mirror: `+mirror+
				`, trace: {part: tub, view: side, oval: [0,0.5,0.1,0.1], out: 0.01, deep: 0.02}}
`)))
		if err != nil {
			t.Fatal(err)
		}
		parts := row.how.(vehicleProfile).parts
		if len(parts) != want {
			t.Fatalf("mirror %s: %d parts, want %d", mirror, len(parts), want)
		}
		last := parts[len(parts)-1].patchBounds
		if first := parts[1].patchBounds; mirror == "true" &&
			(first.Min.X != -last.Max.X || first.Max.Y != last.Max.Y) {
			t.Errorf("%v and %v are not a pair", first, last)
		}
	}
}

// TestAPaneHasCurvedSidesAndRoundedCorners
//
//	tests: panedLine
//	behaviour: with curve and round the line meets its bends, cuts its
//	corners by the radius, and turns nowhere sharply
//	anti-test of: TestAnOutlineIsRoundedCurvedOrALine
//	ft:id=manufacture.vehicle_trace.a_pane_is_curved_and_rounded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPaneHasCurvedSidesAndRoundedCorners(t *testing.T) {
	const radius = .1
	points := [][2]float64{{0, 0}, {1, 0}, {1, 1}, {.5, 1.1}, {0, 1}}
	near := func(line [][2]float64, p [2]float64) float64 {
		least := math.Inf(1)
		for _, q := range line {
			least = min(least, math.Hypot(p[0]-q[0], p[1]-q[1]))
		}
		return least
	}
	for _, closed := range []bool{true, false} {
		line := panedLine(points, radius, closed)
		if far := near(line, points[3]); far > 1e-9 {
			t.Errorf("closed %v: the side misses its bend by %v", closed, far)
		}
		for i, p := range points {
			corner := i != 3 && (closed || i == 1 || i == 2)
			if far := near(line, p); corner && (far < .02 || far > radius) {
				t.Errorf("closed %v: corner %v is cut by %v", closed, p, far)
			}
		}
		for i := range line {
			if turn := turnAt(line, i, closed) * 180 / math.Pi; turn > 12 {
				t.Errorf("closed %v: turns %.0f degrees at %v", closed, turn, line[i])
			}
		}
	}
	view := vehicleView{View: "side", Outline: points, Curve: true, Round: radius}
	if err := view.check(); err != nil || len(view.loops()[0]) < 60 {
		t.Errorf("a pane is refused or not curved: %v", err)
	}
}

// TestAHoopIsOpenAtItsEnds
//
//	tests: shell.end
//	behaviour: the end of a hoop is the hoop's own section, with nothing
//	across the air inside it
//	ft:id=manufacture.vehicle_rails.a_hoop_is_open_at_its_ends
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAHoopIsOpenAtItsEnds(t *testing.T) {
	var rails []vehicleRail
	for _, p := range [][2]float64{{0, 1}, {.6, 1}, {.8, .9}, {.8, .5},
		{.7, .5}, {.7, .85}, {.55, .9}, {0, .9}} {
		rails = append(rails, vehicleRail{Edge: true, Points: [][3]float64{
			{0, p[0], p[1]}, {1, p[0], p[1]}}})
	}
	front := 0.0
	for _, one := range railSheet(rails).closed().surface {
		if one[0].Z != 0 || one[1].Z != 0 || one[2].Z != 0 {
			continue
		}
		area := -one[1].Sub(one[0]).Cross(one[2].Sub(one[0])).Z / 2
		if area < 0 {
			t.Fatalf("%v faces into the hoop", one)
		}
		front += area
		middle := one[0].Add(one[1]).Add(one[2]).Scale(1. / 3)
		if math.Abs(middle.X) < .5 && middle.Y < .89 {
			t.Fatalf("%v lies across the air", one)
		}
	}
	if want := .2275; math.Abs(front-want) > .001 {
		t.Errorf("the end is %v square metres, want %v", front, want)
	}
}

// TestAnEndIsAFanWhereItsMiddleSeesAll
//
//	tests: seesAll, shell.end
//	behaviour: a plain body, and a ring that crosses itself and has no
//	outline, are closed by a fan of a face to a side
//	anti-test of: TestAHoopIsOpenAtItsEnds
//	ft:id=manufacture.vehicle_rails.a_plain_end_is_a_fan
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnEndIsAFanWhereItsMiddleSeesAll(t *testing.T) {
	square := []maths.Vec{{X: 1}, {Y: 1}, {X: -1}, {Y: -1}}
	bow := []maths.Vec{{X: 1, Y: 1}, {X: -1, Y: -.5}, {X: -1, Y: .5}, {X: 1, Y: -1}}
	if !seesAll(maths.Vec{}, square) || seesAll(maths.Vec{}, bow) {
		t.Fatal("a square is seen whole from its middle, and a bow is not")
	}
	for _, ring := range [][]maths.Vec{square, bow} {
		var made shell
		made.end(ring, 1)
		if len(made.skin) != 4 {
			t.Errorf("%v has %d faces, want 4", ring, len(made.skin))
		}
	}
}

// TestAThinLineIsClosedWhereverItLies
//
//	tests: viewCut.rim, bentSkin.traced
//	behaviour: a shut line round a flap, moved over the skin by millimetres,
//	always has each edge run once each way, so that it is a mesh
//	ft:id=manufacture.vehicle_trace.a_thin_line_is_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAThinLineIsClosedWhereverItLies(t *testing.T) {
	skin := tubSkin()
	for step := range 60 {
		along, up := -.6+.013*float64(step), .4+.0017*float64(step)
		made := skin.traced(vehicleTrace{vehicleView: vehicleView{View: "side",
			Line: [][2]float64{{along, up}, {along + .11, up},
				{along + .11, up + .08}, {along, up + .08}},
			Loop: true, Round: .03}, Out: .001, Deep: .004})
		runs := map[[2]maths.Vec]int{}
		for _, f := range made.skin {
			for c := range f {
				runs[[2]maths.Vec{f[c], f[(c+1)%3]}]++
			}
		}
		for edge, times := range runs {
			if times != 1 || runs[[2]maths.Vec{edge[1], edge[0]}] > 1 {
				t.Errorf("at %.3f, %.4f an edge is run %d times: %v",
					along, up, times, edge)
				break
			}
		}
	}
}

// TestOnlyAFoldedOutlineIsMoved
//
//	tests: viewCut.unfolded, folds
//	behaviour: an outline that makes a mesh stays where it was drawn, one
//	that folds is moved until it does not, and one that always folds is
//	given up after a few tries, folded
//	anti-test of: TestAThinLineIsClosedWhereverItLies
//	ft:id=manufacture.vehicle_trace.only_a_folded_outline_is_moved
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestOnlyAFoldedOutlineIsMoved(t *testing.T) {
	cut := vehicleView{View: "side", Oval: &[4]float64{0, .5, .1, .1}}.cutter()
	one := face{{}, {X: 1}, {Y: 1}}
	for good, want := range map[int]int{1: 1, 3: 3, 100: viewTries} {
		tries, last := 0, cut
		made := cut.unfolded(func(now viewCut) shell {
			tries++
			last = now
			if tries < good {
				return shell{skin: surface{one, one}}
			}
			return shell{skin: surface{one}}
		})
		if tries != want || folds(made.skin) != (good > viewTries) {
			t.Errorf("good at %d: %d tries, want %d", good, tries, want)
		}
		if by := last.low[0] - cut.low[0]; math.Abs(by-
			viewShift*float64(want-1)) > 1e-12 {
			t.Errorf("good at %d: moved by %v", good, by)
		}
	}
}

// TestALineOnTheTailIsNotOnTheBonnet
//
//	tests: viewCut.over
//	behaviour: skin that also faces the view, over a metre behind the
//	nearest, is left out, and is taken when reach is said to go so far
//	ft:id=manufacture.vehicle_trace.a_trace_keeps_to_the_nearest_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALineOnTheTailIsNotOnTheBonnet(t *testing.T) {
	rails := tubRails()
	for i := range rails[:2] { // a step down at z -0.4, facing the rear
		for k, up := range []float64{.8, .8, .45} {
			rails[i].Points[k] = [3]float64{[]float64{-1, -.4, 0}[k],
				rails[i].Points[k][1], up}
		}
		rails[i].Points = append(rails[i].Points,
			[3]float64{.9, rails[i].Points[0][1], .8},
			[3]float64{1, rails[i].Points[0][1], .5})
	}
	skin := railSheet(rails).closed()
	one := vehicleTrace{vehicleView: vehicleView{View: "rear",
		Outline: [][2]float64{{-.1, .6}, {.1, .6}, {.1, .7}, {-.1, .7}}}, Deep: .01}
	for reach, want := range map[float64]bool{0: false, 3: true} {
		one.Reach = reach
		far := false
		for _, f := range skin.traced(one).skin {
			far = far || f[0].Z < 0
		}
		if far != want {
			t.Errorf("reach %v: on the far step %v, want %v", reach, far, want)
		}
	}
}
