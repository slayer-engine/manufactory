// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// lived is a weathering at one share throughout.
func lived(share float64) Weathering {
	return Weathering{Seed: 5, Age: share, Lines: share, Sun: share, Veins: share,
		Dry: share, Oil: share}
}

// weathered is the shape and the paint of a face weathered so.
func weathered(t *testing.T, weather Weathering) (*weatherShape, *weatherPaint) {
	t.Helper()
	shape := newFaceShape(AdultMaleHuman().WithLivingEyes(LivingEyes{Lid: lidReference}).
		WithWeathering(weather)).weather
	paint, err := newWeatherPaint(shape)
	if err != nil {
		t.Fatal(err)
	}
	return shape, paint
}

// TestALineOfTheBrowIsAValley
//
//	tests: weatherShape.out
//	behaviour: a line across the brow lies lower than the skin above and below it
//	ft:id=manufacture.primates.weather.a_line_of_the_brow_is_a_valley
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALineOfTheBrowIsAValley(t *testing.T) {
	line := referenceMarks().browLines(lineDraw(5))[1].boxed()
	middle := line.points[len(line.points)/2]
	const beside = .0026 // metres: two of the line's widths
	valley, deep := line.at(middle[0], middle[1])
	above, _ := line.at(middle[0], middle[1]+beside)
	below, _ := line.at(middle[0], middle[1]-beside)
	if valley >= 0 || deep < .8 || valley >= min(above, below) {
		t.Fatalf("the line is at %.5f, %.2f deep, between %.5f and %.5f",
			valley, deep, above, below)
	}
}

// TestWeatherGoesWithItsMarks
//
//	tests: faceMarks.lines, faceMarks.swells, weatherShape.out
//	behaviour: a head with every mark a centimetre higher has the same weather
//	  a centimetre higher, but for the noise the skin wavers by
//	ft:id=manufacture.primates.weather.weather_goes_with_its_marks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWeatherGoesWithItsMarks(t *testing.T) {
	const up = .01 // metres
	marks := referenceMarks()
	raised := marks
	for _, mark := range []*maths.Vec{&raised.eye, &raised.innerCorner, &raised.outerCorner,
		&raised.browHead, &raised.browPeak, &raised.browTail, &raised.glabella,
		&raised.noseRoot, &raised.noseBridge, &raised.noseTip, &raised.noseWing,
		&raised.cheekbone, &raised.cheekHollow, &raised.temple, &raised.jowl, &raised.chin,
		&raised.mouthCorner, &raised.lowerLip, &raised.hairline, &raised.ear} {
		mark.Y += up
	}
	lines, higher := marks.lines(5), raised.lines(5)
	for i, line := range lines {
		for k, at := range line.points {
			if off := higher[i].points[k][1] - at[1] - up; math.Abs(off) > 1e-9 {
				t.Fatalf("line %d is left behind by %.5f m", i, off)
			}
		}
	}
	for i, swell := range marks.swells() {
		if off := raised.swells()[i].at[1] - swell.at[1] - up; math.Abs(off) > 1e-9 {
			t.Fatalf("swell %d is left behind by %.5f m", i, off)
		}
	}
}

// TestNoWeatherMovesNothing
//
//	tests: weatherShape.moved, weatherPaint.over
//	behaviour: a weathering of nought neither moves the skin of a face nor changes its colour
//	anti-test: a weathering of nought neither moves the skin nor colours it, so
//	  that every number is felt from nought
//	ft:id=manufacture.primates.weather.no_weather_moves_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNoWeatherMovesNothing(t *testing.T) {
	shape, paint := weathered(t, lived(0))
	plain := maths.RGB(.4, .3, .2)
	for _, at := range []maths.Vec{{X: .02, Y: 1.60, Z: .09}, {X: .0125, Y: 1.5335, Z: .1},
		{X: -.05, Y: 1.562, Z: .06}, {X: .0245, Y: 1.5225, Z: .09}} {
		if moved := shape.moved(at); moved.Len() > 1e-12 {
			t.Errorf("%v moves %v", at, moved)
		}
		got := paint.over(plain, at, 0)
		if maths.V(got.R-plain.R, got.G-plain.G, got.B-plain.B).Len() > 1e-9 {
			t.Errorf("%v goes from %v to %v", at, plain, got)
		}
	}
}

// TestSunReddensTheNose
//
//	tests: weatherPaint.over, weatherShape.out
//	behaviour: over a patch of the nose, sun leaves less green beside the red
//	  than there was
//	ft:id=manufacture.primates.weather.sun_reddens_the_nose
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestSunReddensTheNose(t *testing.T) {
	_, paint := weathered(t, Weathering{Seed: 5, Sun: 1})
	plain := maths.RGB(.4, .3, .2)
	var red, green float64
	for i := range 20 {
		at := maths.V(-.006+.0006*float64(i), 1.545, .10)
		got := paint.over(plain, at, .0002)
		red, green = red+got.R, green+got.G
	}
	if green/red > .9*plain.G/plain.R {
		t.Fatalf("green over red is %.3f, and was %.3f", green/red, plain.G/plain.R)
	}
}

// TestOilIsALayerOfItsOwn
//
//	tests: HumanPose.livingSurface, fineSkin.oilFilm
//	behaviour: oil adds one clear thing beside the skin, and the skin's own
//	  material is what it is without
//	ft:id=manufacture.primates.weather.oil_is_a_layer_of_its_own
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestOilIsALayerOfItsOwn(t *testing.T) {
	for _, oil := range []float64{0, 1} {
		human, err := NewHuman(AdultMaleHuman().WithLivingEyes(LivingEyes{}).
			WithWeathering(Weathering{Oil: oil}))
		if err != nil {
			t.Fatal(err)
		}
		posed, err := human.Pose(skeleton.Pose{})
		if err != nil {
			t.Fatal(err)
		}
		made, err := posed.livingSurface(nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(made) != 1+int(oil) {
			t.Fatalf("oil %v makes %d things", oil, len(made))
		}
		if skin := made[0].Material; skin.Through != 0 || skin.Gloss == 1 {
			t.Errorf("oil %v changed the skin", oil)
		}
		if oil > 0 && made[1].Material.Through != 1 {
			t.Error("the oil is not clear")
		}
	}
}

// TestAWeatheredFaceNeedsLivingEyes
//
//	tests: HumanSpec.resolved
//	behaviour: weather needs living eyes and shares of no more than one
//	anti-test: weather is refused on an adult with plain globes, and so is a
//	  share past one
//	ft:id=manufacture.primates.weather.a_weathered_face_needs_living_eyes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWeatheredFaceNeedsLivingEyes(t *testing.T) {
	if AdultHuman().WithWeathering(lived(.5)).Validate() == nil {
		t.Error("weather was taken without eyes")
	}
	awake := AdultHuman().WithLivingEyes(LivingEyes{})
	if awake.WithWeathering(lived(1.2)).Validate() == nil {
		t.Error("a share past one was taken")
	}
	if err := awake.WithWeathering(lived(.5)).Validate(); err != nil {
		t.Error(err)
	}
}
