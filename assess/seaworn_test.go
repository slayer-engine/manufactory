// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/groom"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// drum is a round drum along Z, open at its ends, of so many sides and
// sections, two metres in radius and twelve long, narrowing as a bow does.
func drum(sides, sections int) groom.Skin {
	var skin groom.Skin
	for i := range sections {
		angle := math.Pi / 2 * float64(i) / float64(sections-1)
		z, r := 6*math.Sin(angle), .5+1.5*math.Cos(angle)
		for k := range sides {
			s, c := math.Sincos(2 * math.Pi * float64(k) / float64(sides))
			skin.Points = append(skin.Points, maths.V(r*c, r*s, z))
		}
	}
	for i := range sections - 1 {
		for k := range sides {
			a, b := i*sides+k, i*sides+(k+1)%sides
			skin.Faces = append(skin.Faces, [3]int{a, b, b + sides}, [3]int{a, b + sides, a + sides})
		}
	}
	return skin
}

// seaPart is a sound, worn, round part, for a test to spoil.
func seaPart() assess.SeawornPart {
	return assess.SeawornPart{Skins: []groom.Skin{drum(96, 128)}, Wear: .9, Shape: "body",
		Axis: maths.ZAxis, Room: maths.NewBox(maths.V(-2, -2, 0), maths.V(2, 2, 6))}
}

// asked assesses parts named one, two and so on, and gives back the findings.
func asked(test *testing.T, parts ...assess.SeawornPart) []sassess.Finding {
	test.Helper()
	suite, err := assess.SeawornSuite(assess.DefaultSeawornOptions())
	if err != nil {
		test.Fatal(err)
	}
	var refs []sassess.PartRef
	for i, part := range parts {
		refs = append(refs, sassess.PartRef{Path: []string{"one", "two"}[i], Value: part,
			Bounds: maths.NewBox(maths.V(-2, -2, 0), maths.V(2, 2, 6))})
	}
	subject, err := assess.SubjectFromParts("a ship", refs)
	if err != nil {
		test.Fatal(err)
	}
	report, err := suite.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return report.Findings()
}

// only asks that there is one finding, and gives it back.
func only(test *testing.T, code string, found []sassess.Finding) sassess.Finding {
	test.Helper()
	if len(found) != 1 || found[0].Code != code {
		test.Fatalf("wanted one %s, got %+v", code, found)
	}
	if found[0].Hint == "" {
		test.Fatal("a finding with no hint teaches nothing")
	}
	return found[0]
}

// TestAPartLeftNewIsFound
//
//	tests: SeawornSuite, SeawornOptions.unworn
//	behaviour: the one new part of an old ship is named, with a worn block to paste
//	ft:id=assess.seaworn.a_part_left_new_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPartLeftNewIsFound(test *testing.T) {
	forgotten := seaPart()
	forgotten.Wear = 0
	one := only(test, assess.CodePartUnworn, asked(test, seaPart(), forgotten))
	if one.PartPath != "two" || !strings.Contains(one.Hint, "worn: {wear: 0.9") {
		test.Fatalf("%s: %s", one.PartPath, one.Hint)
	}
}

// TestANewShipHasNothingForgotten
//
//	tests: SeawornSuite, SeawornOptions.unworn
//	behaviour: a ship all new, and new glass on an old one, are left alone
//	anti-test of: TestAPartLeftNewIsFound
//	ft:id=assess.seaworn.a_new_ship_has_nothing_forgotten
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestANewShipHasNothingForgotten(test *testing.T) {
	fresh, glass := seaPart(), seaPart()
	fresh.Wear, glass.Wear, glass.Clear = 0, 0, true
	if found := append(asked(test, fresh, fresh), asked(test, seaPart(), glass)...); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// TestTooFewSidesIsTaughtAsCount
//
//	tests: SeawornSuite, RoundnessCriterion
//	behaviour: a body of 24 sides is told to set count, to more
//	ft:id=assess.seaworn.too_few_sides_is_taught_as_count
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTooFewSidesIsTaughtAsCount(test *testing.T) {
	part := seaPart()
	part.Skins = []groom.Skin{drum(24, 128)}
	one := only(test, assess.CodePartFaceted, asked(test, part))
	if !strings.Contains(one.Hint, "set count: ") || strings.Contains(one.Hint, "sections are") {
		test.Fatal(one.Hint)
	}
}

// TestTooFewSectionsIsNotTaughtAsCount
//
//	tests: SeawornSuite, RoundnessCriterion
//	behaviour: a body of 5 sections is told to add sections, never to set count
//	anti-test of: TestTooFewSidesIsTaughtAsCount
//	ft:id=assess.seaworn.too_few_sections_is_not_taught_as_count
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTooFewSectionsIsNotTaughtAsCount(test *testing.T) {
	part := seaPart()
	part.Skins = []groom.Skin{drum(96, 5)}
	one := only(test, assess.CodePartFaceted, asked(test, part))
	if !strings.Contains(one.Hint, "more sections") || strings.Contains(one.Hint, "count") {
		test.Fatal(one.Hint)
	}
}

// TestDoingWhatTheHintSaysEndsTheFinding
//
//	tests: SeawornSuite, RoundnessCriterion
//	behaviour: a body given the count its hint names has no finding left
//	ft:id=assess.seaworn.doing_what_the_hint_says_ends_the_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestDoingWhatTheHintSaysEndsTheFinding(test *testing.T) {
	part := seaPart()
	part.Skins = []groom.Skin{drum(24, 128)}
	hint := only(test, assess.CodePartFaceted, asked(test, part)).Hint
	count := 0
	for _, digit := range hint[strings.Index(hint, "set count: ")+len("set count: "):] {
		if digit < '0' || digit > '9' {
			break
		}
		count = 10*count + int(digit-'0')
	}
	part.Skins = []groom.Skin{drum(count, 128)}
	if found := asked(test, part); len(found) != 0 {
		test.Fatalf("count %d still leaves %+v", count, found)
	}
}

// TestHalfOfWhatTheHintSaysDoesNot
//
//	tests: SeawornSuite, RoundnessCriterion
//	behaviour: a few more sides than it had is still found
//	anti-test of: TestDoingWhatTheHintSaysEndsTheFinding
//	ft:id=assess.seaworn.half_of_what_the_hint_says_does_not
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestHalfOfWhatTheHintSaysDoesNot(test *testing.T) {
	part := seaPart()
	part.Skins = []groom.Skin{drum(28, 128)}
	only(test, assess.CodePartFaceted, asked(test, part))
}

// TestAPartPastItsBoxIsAViolation
//
//	tests: outside
//	behaviour: a part half a metre past its box is a violation measuring it
//	ft:id=assess.seaworn.a_part_past_its_box_is_a_violation
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPartPastItsBoxIsAViolation(test *testing.T) {
	part := seaPart()
	part.Room.Max.Z = 5.5
	one := only(test, assess.CodePartOutside, asked(test, part))
	if one.Severity != sassess.SeverityViolation || math.Abs(one.Measurement.Measured-.5) > 1e-9 {
		test.Fatalf("%v, %v", one.Severity, one.Measurement)
	}
}

// TestALipPastItsBoxIsLeftAlone
//
//	tests: outside
//	behaviour: a millimetre past a box six metres long is not found
//	anti-test of: TestAPartPastItsBoxIsAViolation
//	ft:id=assess.seaworn.a_lip_past_its_box_is_left_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestALipPastItsBoxIsLeftAlone(test *testing.T) {
	part := seaPart()
	part.Room.Max.Z = 5.999
	if found := asked(test, part); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// grown is a sound part with a coat on it.
func grown(test *testing.T, coat groom.Coat) assess.SeawornPart {
	test.Helper()
	part := seaPart()
	roots, err := coat.Roots(part.Skins[0], maths.YAxis, maths.ZAxis)
	if err != nil {
		test.Fatal(err)
	}
	part.Growth = []assess.Growth{{Coat: coat, Roots: roots}}
	return part
}

// colony is a coat that crowds.
func colony() groom.Coat {
	return groom.Coat{Grow: groom.Barnacle, Per: 90, Least: .06, Most: .2, Patch: 1.6, Cover: .12, Seed: 3}
}

// TestSprinkledGrowthIsFound
//
//	tests: SeawornOptions.sprinkled, nearestMean
//	behaviour: growth over the whole of a part is told to take a lower cover
//	ft:id=assess.seaworn.sprinkled_growth_is_found
//	ft:role=correctness
//	ft:inputs=seeded-rng:3
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestSprinkledGrowthIsFound(test *testing.T) {
	coat := colony()
	coat.Cover, coat.Per = 1, 9
	one := only(test, assess.CodeGrowthSprinkled, asked(test, grown(test, coat)))
	if !strings.Contains(one.Hint, "cover: 0.5") {
		test.Fatal(one.Hint)
	}
}

// TestAColonyIsNotSprinkled
//
//	tests: SeawornOptions.sprinkled, nearestMean
//	behaviour: the same growth in colonies is left alone
//	anti-test of: TestSprinkledGrowthIsFound
//	ft:id=assess.seaworn.a_colony_is_not_sprinkled
//	ft:role=correctness
//	ft:inputs=seeded-rng:3
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAColonyIsNotSprinkled(test *testing.T) {
	if found := asked(test, grown(test, colony())); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// TestAGrossBarnacleIsFound
//
//	tests: SeawornOptions.gross
//	behaviour: barnacles up to a metre are told the most they should be
//	ft:id=assess.seaworn.a_gross_barnacle_is_found
//	ft:role=correctness
//	ft:inputs=seeded-rng:3
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAGrossBarnacleIsFound(test *testing.T) {
	coat := colony()
	coat.Most = 1
	one := only(test, assess.CodeGrowthGross, asked(test, grown(test, coat)))
	if !strings.Contains(one.Hint, "set most: 0.35") {
		test.Fatal(one.Hint)
	}
}

// TestLongWeedIsNotGross
//
//	tests: SeawornOptions.gross
//	behaviour: weed a metre long is no fault, since each growth has its own limit
//	anti-test of: TestAGrossBarnacleIsFound
//	ft:id=assess.seaworn.long_weed_is_not_gross
//	ft:role=correctness
//	ft:inputs=seeded-rng:3
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestLongWeedIsNotGross(test *testing.T) {
	coat := colony()
	coat.Grow, coat.Most = groom.Weed, 1
	if found := asked(test, grown(test, coat)); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// screwed is a part with a screw of a pitch.
func screwed(pitch float64) assess.SeawornPart {
	part := seaPart()
	part.Specs = []assess.SeawornSpec{{Family: assess.GuideScrew, Where: "screw",
		Values: map[string]float64{"pitch-ratio": pitch}}}
	return part
}

// TestAnOddPitchIsAdvice
//
//	tests: odd, GuideTo
//	behaviour: a pitch of 2.4 is advice, with what real ones are and one to try
//	ft:id=assess.seaworn.an_odd_pitch_is_advice
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnOddPitchIsAdvice(test *testing.T) {
	one := only(test, assess.CodeOddValue, asked(test, screwed(2.4)))
	if one.Severity != sassess.SeverityAdvisory || !strings.Contains(one.Message, "0.55 to 1.5") ||
		!strings.Contains(one.Hint, "Try 0.8") {
		test.Fatalf("%v: %s: %s", one.Severity, one.Message, one.Hint)
	}
}

// TestAUsualPitchIsNotRemarkedOn
//
//	tests: odd, GuideTo
//	behaviour: a tanker's pitch draws no advice
//	anti-test of: TestAnOddPitchIsAdvice
//	ft:id=assess.seaworn.a_usual_pitch_is_not_remarked_on
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAUsualPitchIsNotRemarkedOn(test *testing.T) {
	if found := asked(test, screwed(.75)); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// TestEveryGuideStandsUp
//
//	tests: Guides, GuideTo
//	behaviour: each guide is valid, each preset resolves, and each good value is usual
//	ft:id=assess.seaworn.every_guide_stands_up
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryGuideStandsUp(test *testing.T) {
	for _, guide := range assess.Guides() {
		if err := guide.Validate(); err != nil {
			test.Errorf("%s: %v", guide.Family, err)
		}
		for _, preset := range guide.Presets {
			if _, err := guide.Resolve(preset.Values); err != nil {
				test.Errorf("%s, %s: %v", guide.Family, preset.Name, err)
			}
			for _, usual := range guide.Usual {
				if v := preset.Values.Float(usual.Key, usual.Good); v < usual.Least || v > usual.Most {
					test.Errorf("%s: preset %s has %s %v, which this guide calls odd", guide.Family, preset.Name, usual.Key, v)
				}
			}
		}
		if text := guide.FormatGuidance(); !strings.Contains(text, guide.Presets[0].Name) {
			test.Errorf("%s does not offer its presets:\n%s", guide.Family, text)
		}
	}
}

// TestAGuideRefusesWhatItDoesNotKnow
//
//	tests: GuideTo
//	behaviour: an unknown family, key and value past its range are each refused
//	anti-test of: TestEveryGuideStandsUp
//	ft:id=assess.seaworn.a_guide_refuses_what_it_does_not_know
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAGuideRefusesWhatItDoesNotKnow(test *testing.T) {
	if _, err := assess.GuideTo("teapot"); err == nil {
		test.Error("there is a guide to teapots")
	}
	guide, err := assess.GuideTo(assess.GuideScrew)
	if err != nil {
		test.Fatal(err)
	}
	for name, values := range map[string]sassess.SpecValues{
		"key": {"blades-of-grass": 3.0}, "range": {"pitch-ratio": 9.0}} {
		if _, err := guide.Resolve(values); err == nil {
			test.Errorf("a wrong %s was taken", name)
		}
	}
}
