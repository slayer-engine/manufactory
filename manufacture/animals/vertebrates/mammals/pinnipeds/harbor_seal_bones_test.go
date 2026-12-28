// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package pinnipeds

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
)

func sealBonesForTest(t *testing.T) *sealBones {
	t.Helper()
	made, err := harborSealBones()
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// sealRegion is the region a bone's name begins with: its letters
// before any digit or dash.
func sealRegion(name string) string {
	return strings.TrimRight(strings.SplitN(name, "-", 2)[0], "0123456789")
}

// TestSealColumnHasItsRegionsCounts
//
//	tests: sealBones.names
//	behaviour: the seal's skeleton has 7 neck, 15 thoracic and 5 lumbar bones, 30 ribs and 34 teeth
//	ft:id=manufacture.harbor_seal_bones.seal_column_has_its_regions_counts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestSealColumnHasItsRegionsCounts(t *testing.T) {
	counts := map[string]int{}
	for _, name := range sealBonesForTest(t).names() {
		counts[sealRegion(name)]++
	}
	want := map[string]int{"neck": 7,
		"thoracic": 15, "lumbar": 5,
		"caudal": 12, "sacral": 1, "skull": 1,
		"sternebra": 8, "rib": 30,
		"tooth": 2 * (len(sealUpperTeeth) + len(sealLowerTeeth))}
	if want["tooth"] != 34 {
		t.Fatalf("the jaws hold %d teeth, not the formula's 34", want["tooth"])
	}
	for region, count := range want {
		if counts[region] != count {
			t.Fatalf("%s: %d bones, want %d", region, counts[region], count)
		}
	}
}

// TestEachFlipperHasFiveDigitsAndTheThumbTwoPhalanges
//
//	tests: sealBones.ends
//	behaviour: every flipper has five digits, the first with one joint fewer than the rest
//	ft:id=manufacture.harbor_seal_bones.each_flipper_has_five_digits_and_the_thumb_two_phalanges
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEachFlipperHasFiveDigitsAndTheThumbTwoPhalanges(t *testing.T) {
	made := sealBonesForTest(t)
	for _, side := range []string{"left", "right"} {
		for digit := 1; digit <= 5; digit++ {
			last := 3
			if digit == 1 {
				last = 2
			}
			fore := fmt.Sprintf("fore-%s-phalanx%d-", side, digit)
			if _, _, found := made.ends(fmt.Sprint(fore, last)); !found {
				t.Fatalf("%s has no phalanx %d", fore, last)
			}
			if _, _, found := made.ends(fmt.Sprint(fore, last+1)); found {
				t.Fatalf("%s has a phalanx past %d", fore, last)
			}
			hind := fmt.Sprintf("hind-%s-digit%d-", side, digit)
			if _, _, found := made.ends(fmt.Sprint(hind, last+1)); !found {
				t.Fatalf("%s has no bone %d", hind, last+1)
			}
		}
	}
}

// TestSealForelimbBonesAreTheSpecimensLengths
//
//	tests: sealBones.ends
//	behaviour: the seal's scapula, humerus and radius are as long as the specimen's
//	ft:id=manufacture.harbor_seal_bones.seal_forelimb_bones_are_the_specimens_lengths
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestSealForelimbBonesAreTheSpecimensLengths(t *testing.T) {
	made := sealBonesForTest(t)
	want := map[string]float64{"fore-right-scapula": sealScapulaLength,
		"fore-right-humerus": sealHumerusLength,
		"fore-left-radius":   sealRadiusLength}
	for name, length := range want {
		head, tail, found := made.ends(name)
		if !found || math.Abs(tail.Sub(head).Len()-length) > 1e-9 {
			t.Fatalf("%s is %v long, want %v", name, tail.Sub(head).Len(),
				length)
		}
	}
}

// TestSealColumnAndRibsSitInsideTheRestSkin
//
//	tests: sealBones.names, sealBones.ends, sealProfileAt
//	behaviour: every neck, back and rib bone starts inside the skin's cross-section there
//	ft:id=manufacture.harbor_seal_bones.seal_column_and_ribs_sit_inside_the_rest_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestSealColumnAndRibsSitInsideTheRestSkin(t *testing.T) {
	made := sealBonesForTest(t)
	for _, name := range made.names() {
		switch sealRegion(name) {
		case "thoracic", "lumbar", "rib", "neck":
		default:
			continue
		}
		head, _, _ := made.ends(name)
		section := sealProfileAt(head.X)
		up := (head.Y - section.y) / section.height
		across := head.Z / section.width
		if up*up+across*across >= 1 {
			t.Fatalf("%s starts outside the skin at %v", name, head)
		}
	}
}

// sealHindTip is the posed X of the tip of the right hind flipper's
// first digit and of the ankle it hangs from, or the pose's refusal.
func sealHindTip(made *sealBones, flex, bend, twist float64) (float64,
	float64, error,
) {
	pose, err := made.joints.Turned(made.bones, skeleton.Pose{},
		"hind-right-astragalus", flex, bend, twist)
	if err != nil {
		return 0, 0, err
	}
	frames := made.bones.Frames(pose)
	tipAt, _ := made.bones.Find("hind-right-digit1-3")
	ankleAt, _ := made.bones.Find("hind-right-astragalus")
	tip := frames[tipAt].Apply(made.bones.Bone(tipAt).Tail())
	ankle := frames[ankleAt].Apply(made.bones.Bone(ankleAt).Head())
	return tip.X, ankle.X, nil
}

// TestSealHindFlippersCannotTurnForward
//
//	tests: harborSealBones, skeleton.Joints.Turned
//	behaviour: across the ankle's tried turns the hind flipper's tip stays behind the ankle
//	ft:id=manufacture.harbor_seal_bones.seal_hind_flippers_cannot_turn_forward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestSealHindFlippersCannotTurnForward(t *testing.T) {
	made := sealBonesForTest(t)
	for _, flex := range [...]float64{-.35, 0, .35} {
		for _, bend := range [...]float64{-.5, 0, .5} {
			for _, twist := range [...]float64{-.8, 0, .8} {
				tip, ankle, err := sealHindTip(made, flex, bend, twist)
				if err != nil {
					t.Fatal(err)
				}
				if tip >= ankle {
					t.Fatalf("flex %v bend %v twist %v put the flipper "+
						"forward of the ankle", flex, bend, twist)
				}
			}
		}
	}
}

// TestSealAnkleRefusesATurnPastItsBones
//
//	tests: harborSealBones, skeleton.Joints.Turned
//	behaviour: a quarter turn flexing the hind ankle forward is refused
//	ft:id=manufacture.harbor_seal_bones.seal_ankle_refuses_a_turn_past_its_bones
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestSealAnkleRefusesATurnPastItsBones(t *testing.T) {
	made := sealBonesForTest(t)
	if _, _, err := sealHindTip(made, math.Pi/2, 0, 0); err == nil {
		t.Fatal("a hind flipper turned forward under the body")
	}
}
