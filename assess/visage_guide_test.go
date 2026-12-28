// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	sassess "github.com/slayer-engine/scrith/assess"
)

// guided is a guide by its name.
func guided(t *testing.T, name string) assess.Guide {
	t.Helper()
	guide, err := assess.GuideTo(name)
	if err != nil {
		t.Fatal(err)
	}
	return guide
}

// spelt is a preset's numbers by name.
func spelt(values sassess.SpecValues) map[string]float64 {
	made := map[string]float64{}
	for name := range values {
		made[name] = values.Float(name, -1)
	}
	return made
}

// somebody is the person a head's values ask for.
func somebody(values map[string]float64) visage.Person {
	who := visage.Person{Man: values["man"], Numbers: map[string]float64{}}
	for name, value := range values {
		if name != "man" {
			who.Numbers[name] = value
		}
	}
	return who
}

// TestEveryHeadTheGuideOffersCanBeMade
//
//	tests: headGuide, visage.New
//	behaviour: each preset is a head, and both ends of each key are too
//	ft:id=assess.visage_guide.every_head_the_guide_offers_can_be_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryHeadTheGuideOffersCanBeMade(t *testing.T) {
	guide := guided(t, assess.GuideHead)
	for _, preset := range guide.Presets {
		if _, err := visage.New(somebody(spelt(preset.Values))); err != nil {
			t.Errorf("%s: %v", preset.Name, err)
		}
	}
	for _, param := range guide.Params {
		for _, end := range []float64{param.Min, param.Max} {
			who := somebody(map[string]float64{param.Name: end})
			if err := who.Check(); err != nil {
				t.Errorf("the guide offers %s %g: %v", param.Name, end, err)
			}
		}
	}
}

// TestEveryFaceTheGuideOffersCanBeDone
//
//	tests: faceGuide, visage.Head.Express
//	behaviour: each preset is an expression a head does
//	ft:id=assess.visage_guide.every_face_the_guide_offers_can_be_done
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryFaceTheGuideOffersCanBeDone(t *testing.T) {
	head, err := visage.New(visage.Person{})
	if err != nil {
		t.Fatal(err)
	}
	for _, preset := range guided(t, assess.GuideFace).Presets {
		face := visage.Expression{Actions: spelt(preset.Values)}
		if _, err := head.Express(face); err != nil {
			t.Errorf("%s: %v", preset.Name, err)
		}
	}
}

// TestPastTheGuideThereIsNobody
//
//	tests: headGuide, faceGuide, visage.Person.Check, visage.Expression.Check
//	behaviour: a hair past either end of a key the guides offer is refused
//	anti-test of: TestEveryHeadTheGuideOffersCanBeMade
//	ft:id=assess.visage_guide.past_the_guide_there_is_nobody
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestPastTheGuideThereIsNobody(t *testing.T) {
	const hair = .01
	for _, param := range guided(t, assess.GuideHead).Params {
		for _, past := range []float64{param.Min - hair, param.Max + hair} {
			who := somebody(map[string]float64{param.Name: past})
			if err := who.Check(); err == nil {
				t.Errorf("somebody was made with %s %g", param.Name, past)
			}
		}
	}
	for _, param := range guided(t, assess.GuideFace).Params {
		face := visage.Expression{Actions: map[string]float64{
			param.Name: param.Max + hair}}
		if err := face.Check(); err == nil {
			t.Errorf("%s was done past its end", param.Name)
		}
	}
}
