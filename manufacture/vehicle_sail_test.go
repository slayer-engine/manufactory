// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// smallMain is a mainsail four metres on the foot and ten on the luff.
func smallMain() vehicleSail {
	return vehicleSail{Tack: [3]float64{0, 1, 0}, Clew: [3]float64{-.4, 1, 4},
		Head: [3]float64{0, 11, 0}, Lee: "port", Draft: [3]float64{.04, .11, .07},
		TwistDeg: 10, Cut: "cross", Panel: .8, Cloth: [3]float64{.8, .8, .7}}
}

// bent is a sail that must be good, bent on and ready to look at.
func bent(t *testing.T, sail vehicleSail) sailShape {
	t.Helper()
	made, err := sail.shape()
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestASailIsHeldAtItsCorners
//
//	tests: sailShape.at
//	behaviour: the cloth passes within the fullness of one panel, 5 mm, of
//	its tack, clew and head, whatever its draft, for both hands of wind
//	ft:id=manufacture.vehicle_sail.a_sail_is_held_at_its_corners
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASailIsHeldAtItsCorners(t *testing.T) {
	for _, lee := range []string{"port", "starboard"} {
		sail := smallMain()
		sail.Lee = lee
		made := bent(t, sail)
		for _, one := range []struct {
			s, v float64
			want [3]float64
		}{{0, 0, sail.Tack}, {1, 0, sail.Clew}, {0, 1, sail.Head}} {
			if off := made.at(one.s, one.v).Sub(vehicleVec(one.want)).Len(); off > .005 {
				t.Errorf("to %s, the corner at %g, %g is %.4f m off", lee, one.s,
					one.v, off)
			}
		}
	}
}

// TestASailBelliesToLeeward
//
//	tests: sailShape.at, sailShape.belly
//	behaviour: halfway up, the cloth stands off its own chord by the draft
//	it was given, on the lee side and at the place it was given
//	ft:id=manufacture.vehicle_sail.a_sail_bellies_to_leeward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASailBelliesToLeeward(t *testing.T) {
	sail := smallMain()
	sail.Cut = "moulded" // without the unevenness of sewn cloth
	made := bent(t, sail)
	luff, leech := made.at(0, .5), made.at(1, .5)
	chord := leech.Sub(luff)
	deepest, where := 0.0, 0.0
	for i := range 101 {
		s := float64(i) / 100
		from := made.at(s, .5).Sub(luff)
		off := from.Sub(chord.Scale(from.Dot(chord) / chord.Dot(chord)))
		if off.Len() > deepest {
			deepest, where = off.Len(), s
			if off.X > 0 {
				t.Fatalf("at %g it stands to starboard", s)
			}
		}
	}
	if share := deepest / chord.Len(); math.Abs(share-.11) > .002 {
		t.Errorf("it is %.3f of its width deep, want .11", share)
	}
	if math.Abs(where-sailDraftAt) > .02 {
		t.Errorf("it is deepest %.2f aft, want %.2f", where, sailDraftAt)
	}
}

// TestAFlatSailIsFlat
//
//	tests: sailShape.at
//	behaviour: with no draft, twist or sag every place is in one plane
//	anti-test of: TestASailBelliesToLeeward
//	ft:id=manufacture.vehicle_sail.a_flat_sail_is_flat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFlatSailIsFlat(t *testing.T) {
	sail := smallMain()
	sail.Cut, sail.Draft, sail.TwistDeg = "moulded", [3]float64{}, 0
	made := bent(t, sail)
	for i := range 11 {
		for j := range 11 {
			p := made.at(float64(i)/10, float64(j)/10)
			if off := p.Sub(made.tack).Dot(made.lee); math.Abs(off) > 1e-9 {
				t.Fatalf("%.6f m off the flat", off)
			}
		}
	}
}

// TestAPlaceComesBackFromTheFlat
//
//	tests: sailShape.flat, sailShape.unflat
//	behaviour: a place laid flat and found again is the same place, on a
//	sail with roach, a round foot and a square top
//	ft:id=manufacture.vehicle_sail.a_place_comes_back_from_the_flat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPlaceComesBackFromTheFlat(t *testing.T) {
	sail := smallMain()
	sail.Roach, sail.FootRound = .3, .2
	sail.Peak = &[3]float64{-.2, 10.9, 1.2}
	made := bent(t, sail)
	for i := range 9 {
		for j := range 9 {
			s, v := float64(i+1)/10, float64(j+1)/10
			p := made.flat(s, v)
			gotS, gotV := made.unflat(p)
			if math.Abs(gotS-s) > 1e-3 || math.Abs(gotV-v) > 1e-3 {
				t.Errorf("%g, %g came back as %.4f, %.4f", s, v, gotS, gotV)
			}
		}
	}
}

// TestClothsCoverTheSailAndNoMore
//
//	tests: sailShape.panels, sailShape.fields
//	behaviour: the cloths of each cut together have the area of the sail on
//	both sides, so no gap and no overlap
//	ft:id=manufacture.vehicle_sail.cloths_cover_the_sail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestClothsCoverTheSailAndNoMore(t *testing.T) {
	for _, cut := range []string{"cross", "mitre", "moulded"} {
		sail := smallMain()
		sail.Cut, sail.Draft, sail.TwistDeg = cut, [3]float64{}, 0
		made := bent(t, sail)
		tones, _ := made.panels(1)
		area := 0.0
		for _, tone := range tones {
			for _, face := range tone.faces {
				p, q, r := tone.corners[face[0]], tone.corners[face[1]],
					tone.corners[face[2]]
				area += q.Sub(p).Cross(r.Sub(p)).Len() / 2
			}
		}
		want := math.Hypot(4, .4) * 10 // two sides of half that
		if math.Abs(area-want) > .01*want {
			t.Errorf("%s: %.2f square metres, want %.2f", cut, area, want)
		}
	}
}

// TestASailsWordsReadFromBothSides
//
//	tests: sailShape.letters
//	behaviour: an L has its foot to the right of its stem from either side
//	ft:id=manufacture.vehicle_sail.words_read_from_both_sides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASailsWordsReadFromBothSides(t *testing.T) {
	made := bent(t, smallMain())
	for _, side := range []float64{1, -1} {
		var pile sailPile
		mark := sailMark{Words: "L", At: [2]float64{.4, .4}, High: 1}
		if err := made.letters(&pile, mark, side); err != nil {
			t.Fatal(err)
		}
		right := maths.V(0, 1, 0).Cross(made.lee.Scale(side))
		var low, high, lows, highs float64
		middle := 0.0
		for _, p := range pile.corners {
			middle += p.Y / float64(len(pile.corners))
		}
		for _, p := range pile.corners {
			if p.Y < middle {
				low, lows = low+p.Dot(right), lows+1
			} else {
				high, highs = high+p.Dot(right), highs+1
			}
		}
		if low/lows <= high/highs {
			t.Errorf("side %g: the L is back to front", side)
		}
	}
}

// TestASailIsSewnWithinItsBox
//
//	tests: vehiclePartSpec.sail, vehiclePartSpec.checkSail
//	behaviour: a sail with everything on it builds a piece for each thing,
//	and none lies outside the box it was promised
//	ft:id=manufacture.vehicle_sail.a_sail_is_sewn_within_its_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASailIsSewnWithinItsBox(t *testing.T) {
	for _, cut := range []string{"cross", "mitre", "moulded"} {
		sail := smallMain()
		sail.Cut, sail.Roach, sail.FootRound = cut, .3, .1
		sail.Battens = []sailBatten{{Up: .3, Long: 1}, {Up: .7}}
		sail.Marks = []sailMark{{Words: "J", At: [2]float64{.4, .6}, High: .8}}
		sail.Slides, sail.Rope, sail.Board, sail.Patch = .7, .01, .2, .5
		want := 9 // three tones, doubled cloth, pockets, rope, slides, board, J
		if cut == "moulded" {
			sail.Yarns, want = 4, 8 // one tone, and the yarns
		}
		spec := vehiclePartSpec{Name: "main", Shape: "sail", Sail: &sail}
		box, err := spec.checkSail()
		if err != nil {
			t.Fatal(err)
		}
		b := &showcaseBuild{}
		if err := spec.sail(b); err != nil {
			t.Fatal(err)
		}
		if len(b.object.native) != want {
			t.Errorf("%s: %d pieces, want %d", cut, len(b.object.native), want)
		}
		for _, one := range b.object.native {
			skin := one.Shape.(*mesh.Mesh).Bounds()
			if enclosing(box, skin) != box {
				t.Errorf("%s: %s is at %v, outside %v", cut, one.Material.Name,
					skin, box)
			}
		}
	}
}

// TestASailThatCannotBeSetIsRefused
//
//	tests: vehiclePartSpec.checkSail
//	behaviour: corners in a line, a bag, no lee side, a sail edge on to its
//	lee, a peak before its head and an unknown cut are each refused by name
//	anti-test of: TestASailIsSewnWithinItsBox
//	ft:id=manufacture.vehicle_sail.a_sail_that_cannot_be_set_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASailThatCannotBeSetIsRefused(t *testing.T) {
	for want, spoil := range map[string]func(*vehicleSail){
		"in one line":        func(sail *vehicleSail) { sail.Clew = [3]float64{0, 5, 0} },
		"width deep":         func(sail *vehicleSail) { sail.Draft[1] = .5 },
		"port, starboard or": func(sail *vehicleSail) { sail.Lee = "" },
		"edge on":            func(sail *vehicleSail) { sail.Clew[0], sail.Lee = 0, "ahead" },
		"aft of its head":    func(sail *vehicleSail) { sail.Peak = &[3]float64{0, 11, -1} },
		"cross, mitre or":    func(sail *vehicleSail) { sail.Cut = "knitted" },
	} {
		sail := smallMain()
		spoil(&sail)
		spec := vehiclePartSpec{Name: "main", Shape: "sail", Sail: &sail}
		if _, err := spec.checkSail(); err == nil ||
			!strings.Contains(err.Error(), want) {
			t.Errorf("want a refusal saying %q, got %v", want, err)
		}
	}
}

// TestTheSailGuidesExampleHasNothingToAnswerFor
//
//	tests: assess.SailExample, ReadVehicleProfile
//	behaviour: what the guide teaches builds, and assess finds nothing
//	buried, floating or cut into flats in it
//	ft:id=manufacture.vehicle_sail.the_guides_example_passes
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheSailGuidesExampleHasNothingToAnswerFor(t *testing.T) {
	row, err := ReadVehicleProfile("example.yaml", []byte(massess.SailExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found(t, row, massess.CodePartBuried,
		massess.CodePartFloating, massess.CodePartFaceted) {
		t.Error(one.Message)
	}
}
