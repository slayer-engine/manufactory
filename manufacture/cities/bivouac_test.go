// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"math"
	"testing"
)

// bivouacSeeds is how many seeds the bivouac tests draw, enough that a
// stove is among them and is missing from some.
const bivouacSeeds = 40

// drawnBivouac is a bivouac drawn for a level and a seed, or the test's
// end.
func drawnBivouac(t *testing.T, level Detail, seed Seed) []Rendered {
	t.Helper()
	design, err := BivouacAt(level, seed)
	if err != nil {
		t.Fatal(err)
	}
	drawn, err := design.Rendered(level)
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

// TestADemoBivouacIsDrawnInMorePartsThanAQuickOne
//
//	tests: bivouac
//	behaviour: a demo bivouac is drawn in more parts than a quick one
//	ft:id=manufacture.bivouac.a_demo_bivouac_is_drawn_in_more_parts_than_a_quick_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestADemoBivouacIsDrawnInMorePartsThanAQuickOne(t *testing.T) {
	for seed := range Seed(8) {
		quick := len(drawnBivouac(t, "quick", seed))
		demo := len(drawnBivouac(t, "demo", seed))
		if demo <= quick {
			t.Errorf("seed %d: %d parts at demo and %d at quick", seed, demo,
				quick)
		}
	}
}

// TestEveryPartOfABivouacIsInsideItsEnvelope
//
//	tests: bivouac
//	behaviour: every part of a bivouac is inside its envelope
//	ft:id=manufacture.bivouac.every_part_of_a_bivouac_is_inside_its_envelope
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryPartOfABivouacIsInsideItsEnvelope(t *testing.T) {
	out := mustChoose(t, "bivouac-reach")
	top := mustChoose(t, "bivouac-reach-top")
	sunk := mustChoose(t, "stake-thickness")
	for _, level := range []Detail{"hull", "quick", "demo"} {
		for seed := range Seed(8) {
			for index, one := range drawnBivouac(t, level, seed) {
				low, high := reach(one)
				reached, _ := outermost(one)
				if low.Y < -sunk || high.Y > top+tolerance ||
					reached > out+tolerance {
					t.Fatalf("%s seed %d part %d (%s) spans %v to %v up and "+
						"reaches %v out", level, seed, index, one.Mesh.Name,
						low.Y, high.Y, reached)
				}
			}
		}
	}
}

// TestTheSameSeedMakesTheSameBivouac
//
//	tests: bivouac
//	behaviour: the same seed makes the same bivouac
//	ft:id=manufacture.bivouac.the_same_seed_makes_the_same_bivouac
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheSameSeedMakesTheSameBivouac(t *testing.T) {
	for seed := range Seed(8) {
		first := digest(drawnBivouac(t, "demo", seed))
		if second := digest(drawnBivouac(t, "demo", seed)); first != second {
			t.Errorf("seed %d: two draws differ", seed)
		}
	}
}

// TestEveryPartOfABivouacIsAClosedSolidWoundOutward
//
//	tests: bivouac
//	behaviour: every part of a bivouac is a closed solid wound outward
//	ft:id=manufacture.bivouac.every_part_of_a_bivouac_is_a_closed_solid_wound_outward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryPartOfABivouacIsAClosedSolidWoundOutward(t *testing.T) {
	for _, level := range []Detail{"hull", "quick", "demo"} {
		for index, one := range drawnBivouac(t, level, 1) {
			if !closed(one.Mesh) || volume(one.Mesh) <= 0 {
				t.Fatalf("%s part %d (%s) is not a closed solid wound "+
					"outward", level, index, one.Mesh.Name)
			}
		}
	}
}

// TestABivouacIsASackWithAHoopGuyLinesStakesAPackAndBoots
//
//	tests: bivouac
//	behaviour: a bivouac is a sack with a hoop guy lines stakes a pack and boots
//	ft:id=manufacture.bivouac.a_bivouac_is_a_sack_with_a_hoop_guy_lines_stakes_a_pack_and_boots
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestABivouacIsASackWithAHoopGuyLinesStakesAPackAndBoots(t *testing.T) {
	drawn := drawnBivouac(t, "quick", 1)
	for part, want := range map[string]int{"foot": 1, "shoulder": 1,
		"hood": 1, "hoop": int(mustChoose(t, "bivy-facets")), "guy": 4,
		"stake": 4, "pack": 1, "sole": 2, "upper": 2} {
		if got := len(named(drawn, part)); got != want {
			t.Errorf("%d %s parts, want %d", got, part, want)
		}
	}
}

// TestTheSackIsTheLengthAndWidthDataGivesAndTheHoodIsTheHighest
//
//	tests: bivouac
//	behaviour: the sack is the length and width data gives and the hood is the highest
//	ft:id=manufacture.bivouac.the_sack_is_the_length_and_width_data_gives_and_the_hood_is_the_highest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheSackIsTheLengthAndWidthDataGivesAndTheHoodIsTheHighest(
	t *testing.T) {
	drawn := drawnBivouac(t, "quick", 1)
	var low, high [3]float64
	low, high = [3]float64{math.Inf(1), math.Inf(1), math.Inf(1)},
		[3]float64{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, part := range []string{"foot", "shoulder", "hood"} {
		for _, one := range named(drawn, part) {
			from, to := reach(one)
			low[0], high[0] = math.Min(low[0], from.X), math.Max(high[0], to.X)
			low[1], high[1] = math.Min(low[1], from.Y), math.Max(high[1], to.Y)
			low[2], high[2] = math.Min(low[2], from.Z), math.Max(high[2], to.Z)
		}
	}
	if math.Abs(high[2]-low[2]-mustChoose(t, "bivy-length")) > tolerance ||
		math.Abs(high[0]-low[0]-mustChoose(t, "bivy-width")) > tolerance ||
		math.Abs(high[1]-mustChoose(t, "bivy-hood-height")) > tolerance {
		t.Errorf("the sack spans %v to %v", low, high)
	}
}

// TestSomeBivouacsHaveAStoveAndItsFlameIsALamp
//
//	tests: bivouac
//	behaviour: some bivouacs have a stove and its flame is a lamp
//	ft:id=manufacture.bivouac.some_bivouacs_have_a_stove_and_its_flame_is_a_lamp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestSomeBivouacsHaveAStoveAndItsFlameIsALamp(t *testing.T) {
	with := 0
	for seed := range Seed(bivouacSeeds) {
		drawn := drawnBivouac(t, "quick", seed)
		if len(named(drawn, "pot")) == 0 {
			continue
		}
		with++
		burners := named(drawn, "burner")
		if len(burners) != 1 || burners[0].Lamp == nil ||
			burners[0].Lamp.Heat != mustChoose(t, "flame-heat") {
			t.Fatalf("seed %d: the stove's burner is %+v", seed, burners)
		}
	}
	if with < 3 || with > bivouacSeeds-3 {
		t.Errorf("%d of %d bivouacs have a stove, at a share of %v", with,
			bivouacSeeds, mustChoose(t, "stove-share"))
	}
}

// TestTheDemoBivouacHasTapedSeamsAndAPackLidAndRipstop
//
//	tests: bivouac
//	behaviour: the demo bivouac has taped seams and a pack lid and ripstop
//	ft:id=manufacture.bivouac.the_demo_bivouac_has_taped_seams_and_a_pack_lid_and_ripstop
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheDemoBivouacHasTapedSeamsAndAPackLidAndRipstop(t *testing.T) {
	demo, quick := drawnBivouac(t, "demo", 1), drawnBivouac(t, "quick", 1)
	if len(named(demo, "seam")) == 0 || len(named(demo, "lid")) != 1 ||
		len(named(demo, "strap")) != 2 {
		t.Error("the demo bivouac lacks its seams, lid or straps")
	}
	if len(named(quick, "seam"))+len(named(quick, "lid")) != 0 {
		t.Error("the quick bivouac has demo detail")
	}
	if named(demo, "hood")[0].Material.Texture == nil ||
		named(quick, "hood")[0].Material.Texture != nil {
		t.Error("the nylon is textured at quick, or plain at demo")
	}
	if gloss := named(quick, "hood")[0].Material.Gloss; gloss <= 0 ||
		gloss >= 0.5 {
		t.Errorf("the nylon shines %v, want a slight sheen", gloss)
	}
}

// TestABivouacSleepsOneAndAPitchHoldsItWithRoomAround
//
//	tests: bivouac
//	behaviour: a bivouac sleeps one and a pitch holds it with room around
//	ft:id=manufacture.bivouac.a_bivouac_sleeps_one_and_a_pitch_holds_it_with_room_around
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestABivouacSleepsOneAndAPitchHoldsItWithRoomAround(t *testing.T) {
	facts, err := BivouacFacts()
	if err != nil {
		t.Fatal(err)
	}
	footprint := mustChoose(t, "bivy-length") * mustChoose(t, "bivy-width")
	if facts.Sleeps != 1 || facts.FloorArea != 1.6 ||
		facts.FloorArea > footprint || facts.PitchArea <= footprint {
		t.Errorf("facts %+v against a footprint of %v", facts, footprint)
	}
	item := anItem(t, "bivouac")
	if !item.Pitched || !item.Faced ||
		item.Pitch.Width*item.Pitch.Depth != facts.PitchArea {
		t.Errorf("the bivouac's item is %+v", item)
	}
}
