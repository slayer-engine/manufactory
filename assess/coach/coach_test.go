// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package coach

import (
	"slices"
	"strings"
	"testing"
)

// TestEveryTaleIsWhole
//
//	tests: book, Kinds, taleOf
//	behaviour: every tale is complete with a known stage and causes, and every proportion is sourced and in range
//	ft:id=assess.coach.every_tale_is_whole
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryTaleIsWhole(t *testing.T) {
	tales := slices.Clone(book().Tales)
	for _, kind := range Kinds() {
		tales = append(tales, kind.Tales...)
		for _, ratio := range kind.Ratios {
			if ratio.Source == "" || ratio.Good < ratio.Least ||
				ratio.Good > ratio.Most {
				t.Errorf("%s: %+v", kind.Name, ratio)
			}
		}
	}
	for _, tale := range tales {
		if tale.Did == "" || tale.Looked == "" || tale.Why == "" ||
			tale.Mended == "" {
			t.Errorf("a tale is unfinished: %+v", tale)
		}
		if tale.Code != "" {
			if _, rank := taleOf(tale.Code, nil); rank == len(book().Tales) {
				t.Errorf("a kind tells of %s, which is not in the order",
					tale.Code)
			}
		}
		stageNamed(tale.Stage) // panics on a stage there is not
		for _, cause := range tale.After {
			if told, _ := taleOf(cause, nil); told.Did == "" {
				t.Errorf("%s waits on %s, which has no tale", tale.Code, cause)
			}
		}
	}
}

// TestTheKindComesFromTheFacts
//
//	tests: KindOf
//	behaviour: a kind of car is chosen from its measurements, and what does not fit the nearest one is named
//	ft:id=assess.coach.the_kind_comes_from_the_facts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheKindComesFromTheFacts(t *testing.T) {
	for want, facts := range map[string]Facts{
		"boxy": {Year: 1989, Body: "coupe", Length: 4.545, Width: 1.755,
			Height: 1.34, Wheelbase: 2.615},
		"wide-hipped": {Year: 1986, Body: "coupe", Length: 4.26, Width: 1.84,
			Height: 1.28, Wheelbase: 2.272},
		"racing": {Year: 1964, Body: "coupe", Length: 4.15, Width: 1.72,
			Height: 1.18, Wheelbase: 2.286},
		"small-round": {Year: 1964, Body: "coupe", Length: 4.163, Width: 1.61,
			Height: 1.32, Wheelbase: 2.211},
		"open": {Year: 1932, Body: "open", Length: 3.378, Width: 1.33,
			Height: 1.27, Wheelbase: 2.299},
	} {
		if kind, unlike := KindOf(facts); kind.Name != want || unlike != nil {
			t.Errorf("want %s, got %s but for %v", want, kind.Name, unlike)
		}
	}
	van := Facts{Year: 2015, Body: "estate", Length: 5.9, Width: 2.0,
		Height: 2.2, Wheelbase: 3.6}
	if _, unlike := KindOf(van); !slices.Contains(unlike, "its height") {
		t.Errorf("a van fits a kind of car but for %v", unlike)
	}
}

// TestAMendMendsAndTouchesNothingElse
//
//	tests: checks, Draft.copied
//	behaviour: each fault spoiled into a good draft is found and mended, leaving the original draft unchanged
//	ft:id=assess.coach.a_mend_mends_and_touches_nothing_else
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAMendMendsAndTouchesNothingElse(t *testing.T) {
	facts := Facts{Year: 1999, Doors: 4, Body: "saloon", Length: 4.35,
		Width: 1.77, Height: 1.415, Wheelbase: 2.51, Tyre: .634}
	kind, _ := KindOf(facts)
	for code, spoil := range map[string]func(*Draft){
		"size-off": func(draft *Draft) {
			draft.Parts[0].stretch(between(sizes{4, 1.7, 1.4, 2.5},
				sizes{4.3, 1.8, 1.4, 2.5}))
		},
		"wheels-none": func(draft *Draft) {
			draft.Parts = draft.Parts[:1]
		},
		"wheel-ground": func(draft *Draft) {
			draft.part("wheel/rear").At[1] = .4
		},
		"arch-none": func(draft *Draft) { draft.body().Openings = nil },
		"wheel-place": func(draft *Draft) {
			draft.part("wheel/front").At[0] = .5
		},
		"belly-arched": func(draft *Draft) {
			rails := draft.body().Rails
			rails[len(rails)-1].Points[0][2] = .5
		},
		"roof-short": func(draft *Draft) {
			for _, rail := range draft.body().Rails[:4] {
				for k, p := range rail.Points {
					rail.Points[k][2] -= .3 * abs(p[0])
				}
			}
		},
		"wheel-painted": func(draft *Draft) {
			draft.part("wheel/front").Finish = ""
		},
	} {
		draft := kind.Start(facts)
		spoil(&draft)
		draft = draft.copied()
		before := draft.text()
		mended := draft.copied()
		found := false
		for _, one := range (view{draft: draft, kind: &kind}).all() {
			if one.code == code {
				one.mend(&mended)
				found = true
			}
		}
		if !found {
			t.Errorf("%s is not found", code)
		}
		for _, one := range (view{draft: mended, kind: &kind}).all() {
			if one.code == code {
				t.Errorf("%s is still there: %s", code, one.here)
			}
		}
		if draft.text() != before {
			t.Errorf("%s: the mend changed the author's own file", code)
		}
	}
}

// flatRoofed is a body whose top rail runs through some points, straight
// between them, as its skin would if it were built.
func flatRoofed(points ...[3]float64) Draft {
	facts := Facts{Year: 1964, Doors: 2, Body: "coupe", Length: 4,
		Width: 1.7, Height: 1.2, Wheelbase: 2.3, Tyre: .65}
	side := Rail{Name: "waist", Points: [][3]float64{{-2, .8, .5},
		{0, .8, .5}, {2, .8, .5}}}
	belly := Rail{Name: "belly", Points: [][3]float64{{-2, 0, .2}, {2, 0, .2}}}
	return Draft{Facts: &facts, Parts: []Part{{Name: "body/shell",
		Shape: "body", Rails: []Rail{{Name: "top", Points: points}, side,
			belly}}}}
}

// TestAShapeIsHeldToWhatIsSaidOfIt
//
//	tests: knownShapes
//	behaviour: a claimed roof line passes on a body that has it, and a plain round roof is told what it does
//	ft:id=assess.coach.a_shape_is_held_to_what_is_said_of_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAShapeIsHeldToWhatIsSaidOfIt(t *testing.T) {
	is := flatRoofed([3]float64{-2, 0, .6}, [3]float64{-.6, 0, .7},
		[3]float64{-.1, 0, 1.2}, [3]float64{.4, 0, 1.2},
		[3]float64{1.8, 0, .8}, [3]float64{2, 0, .86})
	wing := Rail{Name: "crest", Points: [][3]float64{{-2, .6, .7},
		{-1, .6, .8}, {2, .6, .7}}}
	is.Parts[0].Rails = slices.Insert(is.Parts[0].Rails, 1, wing)
	round := flatRoofed([3]float64{-2, 0, .3}, [3]float64{-1.5, 0, .72},
		[3]float64{-1, 0, .98}, [3]float64{-.5, 0, 1.14}, [3]float64{0, 0, 1.2},
		[3]float64{.5, 0, 1.14}, [3]float64{1, 0, .98}, [3]float64{1.5, 0, .72},
		[3]float64{2, 0, .3})
	for _, claim := range []KnownFor{
		{Shows: "straight", At: []float64{.62, .94}},
		{Shows: "level", At: []float64{.49, .59}},
		{Shows: "break", At: []float64{.35}},
		{Shows: "chopped", At: []float64{1}},
		{Shows: "lip", At: []float64{1}},
		{Shows: "raised", At: []float64{.05, .3}},
	} {
		claim.Name, claim.Part = "a "+claim.Shows+" line", "body/shell"
		is.KnownBy, round.KnownBy = []KnownFor{claim}, []KnownFor{claim}
		if found := knownShapes(view{draft: is}); len(found) > 0 {
			t.Errorf("%s: %s", claim.Shows, found[0].here)
		}
		found := knownShapes(view{draft: round})
		if claim.Shows == "level" {
			continue // the top of a curve is level for a hand's breadth
		}
		if len(found) != 1 || found[0].code != "known-shape" ||
			found[0].mend != nil {
			t.Errorf("%s: the round body gives %+v", claim.Shows, found)
		}
	}
	round.KnownBy = []KnownFor{{Name: "its roof", Part: "body/shell"}}
	if found := knownShapes(view{draft: round}); len(found) != 1 ||
		found[0].code != "known-unsaid" {
		t.Errorf("a claim with nothing said gives %+v", found)
	}
}

// TestAPartIsHeldToBeingSeen
//
//	tests: knownParts
//	behaviour: a known part that is missing, hidden or too small is reported, and one in plain view is not
//	ft:id=assess.coach.a_part_is_held_to_being_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPartIsHeldToBeingSeen(t *testing.T) {
	draft := flatRoofed([3]float64{-2, 0, .6}, [3]float64{2, 0, .6})
	draft.Parts = append(draft.Parts, Part{Name: "lamp/fog-bowl",
		Shape: "trace"}, Part{Name: "wing/blade", Shape: "foil"},
		Part{Name: "vent/roof", Shape: "patch"})
	draft.KnownBy = []KnownFor{{"fog lamps", "lamp/fog", "front", "", nil},
		{"a tall wing", "wing/blade", "rear", "", nil},
		{"a roof vent", "vent/roof", "side", "", nil},
		{"a deep mouth", "bumper/mouth", "front", "", nil}}
	seen := view{draft: draft, made: Measured{
		Seen: map[string]map[string]float64{
			"front": {"lamp/fog-bowl": .02}, "rear": {"wing/blade": .001},
			"top": {"vent/roof": .03}}}}
	want := map[string]string{"known-missing": "a deep mouth",
		"known-hidden": "though it is from the top",
		"known-small":  "a tall wing"}
	found := knownParts(seen)
	if len(found) != len(want) {
		t.Errorf("got %+v", found)
	}
	for _, one := range found {
		if !strings.Contains(one.here, want[one.code]) ||
			strings.Contains(one.here, "fog lamps") {
			t.Errorf("%s: %s", one.code, one.here)
		}
	}
}

// TestATracedOutlineIsCompared
//
//	tests: outlineChecks
//	behaviour: places where a body leaves the traced outline are reported worst first, and none if it keeps to it
//	ft:id=assess.coach.a_traced_outline_is_compared
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATracedOutlineIsCompared(t *testing.T) {
	draft := flatRoofed([3]float64{-2, 0, .6}, [3]float64{0, 0, 1.2},
		[3]float64{2, 0, .6})
	draft.Outline = [][2]float64{{0, .5}, {.25, .85}, {.5, 1}, {.75, .5}}
	kind, _ := KindOf(*draft.Facts)
	found := outlineChecks(view{draft: draft, kind: &kind})
	if len(found) != 1 || !strings.Contains(found[0].here,
		"2 of its 4 places. The worst: at 0.75 of the length, along 1, it is "+
			"30 cm too high; at 0.25") {
		t.Errorf("got %+v", found)
	}
	draft.Outline = [][2]float64{{0, .5}, {.5, 1}, {1, .5}}
	if found := outlineChecks(view{draft: draft, kind: &kind}); found != nil {
		t.Errorf("a body that keeps to it: %+v", found)
	}
}

// all is everything the coach's own checks find.
func (seen view) all() []thing {
	var found []thing
	for _, check := range checks {
		found = append(found, check(seen)...)
	}
	return found
}

// abs is how far a number is from nought.
func abs(value float64) float64 { return max(value, -value) }

// TestAGoodBodyIsNotFaulted
//
//	tests: checks, Kind.Start
//	behaviour: the starting body of every kind, at that kind's own size, draws no fault from the coach
//	ft:id=assess.coach.a_good_body_is_not_faulted
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAGoodBodyIsNotFaulted(t *testing.T) {
	for _, kind := range Kinds() {
		facts := Facts{Year: int(kind.Told.Years[0]) + 5, Doors: 2,
			Body: kind.Told.Bodies[0], Length: kind.Size.Length,
			Width: kind.Size.Width, Height: kind.Size.Height,
			Wheelbase: kind.Size.Wheelbase, Tyre: .65}
		draft := kind.Start(facts)
		for _, one := range (view{draft: draft, kind: &kind}).all() {
			t.Errorf("%s: %s: %s", kind.Name, one.code, one.here)
		}
	}
}
