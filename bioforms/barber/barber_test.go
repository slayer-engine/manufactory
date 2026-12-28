// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package barber_test

import (
	"math"
	"sync"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/barber"
	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/scrith/maths"
)

// woman is a usual woman's head, made once.
var woman = sync.OnceValues(func() (*barber.Head, error) {
	body, err := primates.NewHuman(primates.AdultHuman().
		WithLivingEyes(primates.LivingEyes{}).WithVisage(visage.Person{}))
	if err != nil {
		return nil, err
	}
	return body.BarbersHead(primates.Hairline{}, 1)
})

// read is a reading of a cut on that head.
func read(t *testing.T, wear barber.Wear) barber.Reading {
	t.Helper()
	head, err := woman()
	if err != nil {
		t.Fatal(err)
	}
	made, err := wear.Read(head)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// near says whether two numbers are within a share of the second.
func near(got, want, share float64) bool {
	return math.Abs(got-want) <= share*want
}

// TestSectionsAreAsLongAsTheCutSays
//
//	tests: Wear.Read
//	behaviour: a ruler laid on each section reads what the row says, less what
//	  a layered cut takes off its hairs unevenly
//	ft:id=bioforms.barber.sections_are_as_long_as_the_cut_says
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestSectionsAreAsLongAsTheCutSays(t *testing.T) {
	for cut, sections := range map[string]map[string]float64{
		"crew":    {"top": 25, "crown": 17, "nape": 3},
		"chelsea": {"top": 3, "back": 3, "nape": 130},
		"pixie":   {"crown": 48, "back": 28},
		"wolf":    {"crown": 75, "nape": 285},
	} {
		long := read(t, barber.Wear{Cut: cut}).Long
		for section, want := range sections {
			if !near(long[section], .9*want, .3) {
				t.Errorf("%s: %s is %.0f mm, and the row says %.0f", cut,
					section, long[section], want)
			}
		}
	}
}

// TestABobHasOneEdge
//
//	tests: Wear.Read
//	behaviour: a bob's ends hang along its line, within a finger's breadth, and
//	  a longer one hangs lower
//	ft:id=bioforms.barber.a_bob_has_one_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABobHasOneEdge(t *testing.T) {
	bob := read(t, barber.Wear{Cut: "bob"})
	for i, want := range [3]float64{2, -8, -18} {
		if math.Abs(bob.Ends[i]-want) > 14 || bob.Ragged[i] > 12 {
			t.Errorf("part %d ends %.0f mm under the chin, %.0f ragged, not %.0f",
				i, bob.Ends[i], bob.Ragged[i], want)
		}
	}
	grown := read(t, barber.Wear{Cut: "bob", Grown: 3})
	if more := grown.Ends[1] - bob.Ends[1]; more < 25 || more > 50 {
		t.Errorf("in three months it grew %.0f mm", more)
	}
}

// TestEveryCutIsWornEveryWay
//
//	tests: Wear.Read, Wear.Faults
//	behaviour: every cut, each worn another way until all the ways are used, has
//	  no fault that the barber can find
//	ft:id=bioforms.barber.every_cut_is_worn_every_way
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryCutIsWornEveryWay(t *testing.T) {
	all, err := barber.AllWords()
	if err != nil {
		t.Fatal(err)
	}
	for i, cut := range all.Cuts {
		wear := barber.Wear{Cut: cut.Name, Worn: all.Worn[i%len(all.Worn)].Name}
		made := read(t, wear)
		faults, err := wear.Faults(made)
		if err != nil {
			t.Fatal(err)
		}
		for _, fault := range faults {
			t.Errorf("%s, %s: %s: %+v", cut.Name, wear.Worn, fault.Name, made)
		}
	}
}

// TestLongHairWithNoPartingIsOverTheFace
//
//	tests: Wear.Read, Wear.Faults
//	behaviour: a bob is parted off the face, and one that is not parted falls
//	  over the eyes and is told so
//	anti-test of: TestEveryCutIsWornEveryWay
//	ft:id=bioforms.barber.long_hair_with_no_parting_is_over_the_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestLongHairWithNoPartingIsOverTheFace(t *testing.T) {
	wear := barber.Wear{Cut: "bob", Parting: "none"}
	faults, err := wear.Faults(read(t, wear))
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range faults {
		if fault.Name == barber.OverFace {
			return
		}
	}
	t.Errorf("a bob with no parting is told only %v", faults)
}

// TestASquareHairlineIsSeen
//
//	tests: Wear.Read, Wear.Faults
//	behaviour: a crew cut on a head whose hairline runs level to the temple and
//	  falls there is told so
//	anti-test of: TestEveryCutIsWornEveryWay
//	ft:id=bioforms.barber.a_square_hairline_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestASquareHairlineIsSeen(t *testing.T) {
	const temple, high, low = 1.05, 1.617, 1.55 // radians round, and metres
	head, err := woman()
	if err != nil {
		t.Fatal(err)
	}
	square := &barber.Head{Surface: head.Surface, Ear: head.Ear,
		Eyes: head.Eyes, Brow: head.Brow, Chin: head.Chin,
		Edge: func(chart maths.Vec) float64 {
			if math.Atan2(math.Abs(chart.X), chart.Z) < temple {
				return chart.Y - high
			}
			return chart.Y - low
		}}
	wear := barber.Wear{Cut: "crew"}
	made, err := wear.Read(square)
	if err != nil {
		t.Fatal(err)
	}
	faults, err := wear.Faults(made)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("it stands out %.0f mm", made.Corner)
	for _, fault := range faults {
		if fault.Name == barber.SquareTemple {
			return
		}
	}
	t.Errorf("it stands out %.0f mm, and is told only %v", made.Corner, faults)
}

// kept is the share of the hairs that grow, of those tried so many millimetres
// inside the hairline between two angles round from the front, in radians.
func kept(t *testing.T, layer hair.Layer, head *barber.Head, from, to float64) float64 {
	t.Helper()
	const least, most, enough = .004, .008, 60
	tried, grew := 0, 0
	for i, face := range head.Surface.Faces {
		at := func(points []maths.Vec) maths.Vec {
			return points[face[0]].Add(points[face[1]]).Add(points[face[2]]).Scale(1. / 3)
		}
		site := hair.Site{Face: i, Weights: [3]float64{1. / 3, 1. / 3, 1. / 3},
			Point: at(head.Surface.Points), Chart: at(head.Surface.Chart)}
		site.Normal = head.Surface.Points[face[1]].Sub(head.Surface.Points[face[0]]).
			Cross(head.Surface.Points[face[2]].Sub(head.Surface.Points[face[0]])).Unit()
		round := math.Atan2(math.Abs(site.Point.X), site.Point.Z)
		inside := head.Edge(site.Chart)
		if site.Point.Y < head.Eyes || round < from || round > to ||
			inside < least || inside > most {
			continue
		}
		if tried++; layer.Profile(site).Length > 0 {
			grew++
		}
	}
	if tried < enough {
		t.Fatalf("only %d places between %g and %g", tried, from, to)
	}
	return float64(grew) / float64(tried)
}

// TestAHairlineThinsAtTheTemple
//
//	tests: Wear.Layers, marks.temple
//	behaviour: half a finger's breadth inside the hairline most of the hairs
//	  over the forehead are there, and at the temples fewer than half
//	ft:id=bioforms.barber.a_hairline_thins_at_the_temple
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAHairlineThinsAtTheTemple(t *testing.T) {
	head, err := woman()
	if err != nil {
		t.Fatal(err)
	}
	layers, err := (barber.Wear{Cut: "crew"}).Layers(head)
	if err != nil {
		t.Fatal(err)
	}
	if len(layers) != 1 {
		t.Fatalf("a crew cut has %d layers", len(layers))
	}
	front, temple := kept(t, layers[0], head, 0, .4), kept(t, layers[0], head, .8, 1.1)
	if front < .6 || temple > .5 {
		t.Errorf("%.2f of the hairs grow in front, and %.2f at the temples",
			front, temple)
	}
}

// TestAPartingIsSownThicker
//
//	tests: Wear.Layers
//	behaviour: a bob that is parted has a layer more, sown thicker than its own
//	  hair, and one that is not parted has none
//	ft:id=bioforms.barber.a_parting_is_sown_thicker
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPartingIsSownThicker(t *testing.T) {
	head, err := woman()
	if err != nil {
		t.Fatal(err)
	}
	parted, err := (barber.Wear{Cut: "bob"}).Layers(head)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := (barber.Wear{Cut: "bob", Parting: "none"}).Layers(head)
	if err != nil {
		t.Fatal(err)
	}
	if len(plain) != 1 || len(parted) != 2 || parted[1].Density <= parted[0].Density {
		t.Errorf("unparted it has %d layers, and parted %d", len(plain), len(parted))
	}
}

// TestTwoSeedsAreTwoHeadsOfHair
//
//	tests: Wear.Read
//	behaviour: the same words and seed grow the same hairs, and another seed
//	  other hairs in the same cut
//	ft:id=bioforms.barber.two_seeds_are_two_heads_of_hair
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTwoSeedsAreTwoHeadsOfHair(t *testing.T) {
	first := read(t, barber.Wear{Cut: "pixie", Seed: 4})
	again := read(t, barber.Wear{Cut: "pixie", Seed: 4})
	other := read(t, barber.Wear{Cut: "pixie", Seed: 5})
	if first.Hairs != again.Hairs || first.Ends != again.Ends || first.Rough != again.Rough {
		t.Errorf("one seed made %+v and %+v", first, again)
	}
	if first.Rough == other.Rough {
		t.Error("two seeds made the same hairs")
	}
	if !near(other.Long["crown"], first.Long["crown"], .1) {
		t.Errorf("two seeds are two cuts: %v and %v", first.Long, other.Long)
	}
}

// TestAHeadUpsideDownIsSentAway
//
//	tests: Wear.Layers
//	behaviour: a head that is not a head is refused, and not cut anyhow
//	anti-test of: TestEveryCutIsWornEveryWay
//	ft:id=bioforms.barber.a_head_upside_down_is_sent_away
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHeadUpsideDownIsSentAway(t *testing.T) {
	head, err := woman()
	if err != nil {
		t.Fatal(err)
	}
	spoilt := func(spoil func(*barber.Head)) *barber.Head {
		made := &barber.Head{Surface: head.Surface, Ear: head.Ear, Edge: head.Edge,
			Eyes: head.Eyes, Brow: head.Brow, Chin: head.Chin}
		spoil(made)
		return made
	}
	for name, wrong := range map[string]*barber.Head{
		"upside down":              spoilt(func(one *barber.Head) { one.Eyes, one.Chin = one.Chin, one.Eyes }),
		"without a hairline":       spoilt(func(one *barber.Head) { one.Edge = nil }),
		"with ears nobody told of": spoilt(func(one *barber.Head) { one.Ear = nil }),
		"with no hair": spoilt(func(one *barber.Head) {
			one.Edge = func(maths.Vec) float64 { return -1 }
		}),
		"empty": spoilt(func(one *barber.Head) { one.Surface = hair.Surface{} })} {
		if _, err := (barber.Wear{Cut: "bob"}).Layers(wrong); err == nil {
			t.Errorf("a head %s was taken", name)
		}
	}
}
