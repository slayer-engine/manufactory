package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// shipOre is a lump of ore a tall man could not lift, in a finish.
func shipOre(finish string, seed uint64) mechanismSolid {
	return mechanismSolid{Kind: mechanismOre, Finish: finish,
		Size: [3]float64{.8, .7, .6}, Seed: seed}
}

// flatness is how far the middles of a skin's edges round z lie inside its
// radius, at most.
func flatness(solid mechanismSolid) float64 {
	worst := 0.
	for _, f := range solid.skin(cut{around: 24}) {
		for i := range f {
			a, b := f[i], f[(i+1)%3]
			if math.Hypot(a.X, a.Y) < .999*solid.Radius || math.Hypot(b.X, b.Y) < .999*solid.Radius {
				continue
			}
			middle := a.Add(b).Scale(.5)
			worst = max(worst, solid.Radius-math.Hypot(middle.X, middle.Y))
		}
	}
	return worst
}

// TestAnOresBoxHoldsIt
//
//	tests: mechanismPart.swept
//	behaviour: every corner of a lump lies in the box it is said to fill
//	ft:id=manufacture.gadget_assembly.an_ores_box_holds_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnOresBoxHoldsIt(t *testing.T) {
	for seed := range uint64(3) {
		solid := shipOre("live-ore", seed)
		box := mechanismPart{solid: solid}.swept()
		for _, f := range solid.skin(cut{around: 24}) {
			for _, p := range f {
				if p.X < box.Min.X || p.Y < box.Min.Y || p.Z < box.Min.Z ||
					p.X > box.Max.X || p.Y > box.Max.Y || p.Z > box.Max.Z {
					t.Fatalf("seed %d: %v lies outside %v", seed, p, box)
				}
			}
		}
	}
}

// TestAnOreIsNotABall
//
//	tests: mechanismSolid.skin
//	behaviour: a lump is broken, so its sides lie at many distances from its middle
//	anti-test of: TestAnOresBoxHoldsIt
//	ft:id=manufacture.gadget_assembly.an_ore_is_not_a_ball
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnOreIsNotABall(t *testing.T) {
	solid := shipOre("live-ore", 3)
	near, far := math.Inf(1), 0.
	for _, f := range solid.skin(cut{around: 24}) {
		p := maths.V(2*f[0].X/.8, 2*f[0].Y/.7, 2*f[0].Z/.6).Len()
		near, far = min(near, p), max(far, p)
	}
	if far < 1.15*near {
		t.Fatalf("it reaches from %g to %g", near, far)
	}
}

// TestLiveOreGlows
//
//	tests: mechanismSolid.mined
//	behaviour: ore in the live-ore finish gives light of its own
//	ft:id=manufacture.gadget_assembly.live_ore_glows
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestLiveOreGlows(t *testing.T) {
	if shipOre("live-ore", 3).mined().Shine == nil {
		t.Fatal("it is dark")
	}
}

// TestDeadOreIsDark
//
//	tests: mechanismSolid.mined
//	behaviour: ore in any other finish is only rock
//	anti-test of: TestLiveOreGlows
//	ft:id=manufacture.gadget_assembly.dead_ore_is_dark
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestDeadOreIsDark(t *testing.T) {
	if shipOre("dark", 3).mined().Shine != nil {
		t.Fatal("it glows")
	}
}

// TestOnlyOreIsAlive
//
//	tests: mechanismSolid.validate
//	behaviour: ore may be live and any other solid may not
//	ft:id=manufacture.gadget_assembly.only_ore_is_alive
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestOnlyOreIsAlive(t *testing.T) {
	if err := shipOre("live-ore", 3).validate(); err != nil {
		t.Fatal(err)
	}
	box := mechanismSolid{Kind: "box", Finish: "live-ore", Size: [3]float64{1, 1, 1}}
	if box.validate() == nil {
		t.Fatal("a box took the live-ore finish")
	}
}

// TestABoxOfBrassIsFine
//
//	tests: mechanismSolid.validate
//	behaviour: the same box in a metal is taken, so its shape was not why it was refused
//	anti-test of: TestOnlyOreIsAlive
//	ft:id=manufacture.gadget_assembly.a_box_of_brass_is_fine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABoxOfBrassIsFine(t *testing.T) {
	for _, finish := range []string{"polished-brass", "old-brass", "old-copper", "ship-iron",
		"cut-brass", "cut-copper", "cut-steel"} {
		box := mechanismSolid{Kind: "box", Finish: finish, Size: [3]float64{1, 1, 1}}
		if err := box.validate(); err != nil {
			t.Errorf("%s: %v", finish, err)
		}
	}
}

// TestATintedLampIsTakenWithWatts
//
//	tests: mechanismLamp.validate, mechanismLamp.light
//	behaviour: a colour and watts make a light as strong as a white one
//	ft:id=manufacture.gadget_assembly.a_tinted_lamp_is_taken_with_watts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATintedLampIsTakenWithWatts(t *testing.T) {
	blue := mechanismLamp{Tint: [3]float64{.01, .2, 1}, Watts: 40}
	if err := blue.validate(); err != nil {
		t.Fatal(err)
	}
	made, err := blue.light()
	if err != nil {
		t.Fatal(err)
	}
	if white := (mechanismLamp{Kelvin: 2700, Watts: 40}); made.luminance != white.luminance() {
		t.Fatalf("it gives %g and a white one %g", made.luminance, white.luminance())
	}
}

// TestATintedLampIsRefusedAHeat
//
//	tests: mechanismLamp.validate
//	behaviour: a colour beside a heat, a flame, no watts or too much of a colour is refused
//	anti-test of: TestATintedLampIsTakenWithWatts
//	ft:id=manufacture.gadget_assembly.a_tinted_lamp_is_refused_a_heat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATintedLampIsRefusedAHeat(t *testing.T) {
	blue := [3]float64{.01, .2, 1}
	for name, lamp := range map[string]mechanismLamp{
		"a heat":     {Tint: blue, Watts: 40, Kelvin: 2700},
		"a flame":    {Tint: blue, Candela: 1},
		"no watts":   {Tint: blue},
		"over one":   {Tint: [3]float64{0, 0, 2}, Watts: 40},
		"under none": {Tint: [3]float64{1, -.1, 0}, Watts: 40},
	} {
		if lamp.validate() == nil {
			t.Errorf("%s was taken", name)
		}
	}
}

// TestABigWheelIsRound
//
//	tests: mechanismSolid.rounded
//	behaviour: a wheel 8.5 m across lies within a millimetre or two of its true round
//	ft:id=manufacture.gadget_assembly.a_big_wheel_is_round
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABigWheelIsRound(t *testing.T) {
	wheel := mechanismSolid{Kind: "ring", Finish: "old-brass", Radius: 4.25, Bore: 4, Length: .5}
	if flat := flatness(wheel); flat <= 0 || flat > 1.01*roundSlack {
		t.Fatalf("its sides lie %g m inside it", flat)
	}
}

// TestASmallWheelIsCutAsAsked
//
//	tests: mechanismSolid.rounded
//	behaviour: a wheel under a metre keeps the sides the picture's detail gives it
//	anti-test of: TestABigWheelIsRound
//	ft:id=manufacture.gadget_assembly.a_small_wheel_is_cut_as_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASmallWheelIsCutAsAsked(t *testing.T) {
	small := mechanismSolid{Kind: "ring", Radius: .9, Bore: .8, Length: .1}
	if made := small.rounded(cut{around: 24}); made.around != 24 {
		t.Fatalf("it is cut into %d", made.around)
	}
}
