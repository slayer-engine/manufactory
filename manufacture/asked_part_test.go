// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// paintedPart is the painted Alfa as a part is asked for.
const paintedPart = "alfa variant=painted"

// TestAPartsNameSaysItsPoseAndVariant
//
//	tests: PartKind
//	behaviour: a part's name gives the kind PosedKind gives its choices
//	ft:id=manufacture.asked_part.a_parts_name_says_its_pose_and_variant
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPartsNameSaysItsPoseAndVariant(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]posedName{
		"alfa":                     {alfaKind, "", ""},
		paintedPart:                {alfaKind, "", alfaPainted},
		"b-1 pose=swept variant=r": {"b-1", "swept", "r"},
		"b-1 variant=r pose=swept": {"b-1", "swept", "r"},
		"sampan pose=at-anchor":    {boatSampan, boatAtAnchor, ""},
	} {
		got, err := PartKind(name)
		posed, posedErr := PosedKind(want.name, want.pose, want.variant)
		if err != nil || posedErr != nil {
			t.Fatal(name, err, posedErr)
		}
		made, err := MakeWithComplexity(got, sow(1), "quick")
		same, sameErr := MakeWithComplexity(posed, sow(1), "quick")
		if err != nil || sameErr != nil {
			t.Fatal(name, err, sameErr)
		}
		if made.Bounds() != same.Bounds() || got.name != want.name {
			t.Errorf("%s is %s spanning %v, want %v", name, got.name,
				made.Bounds(), same.Bounds())
		}
	}
}

// TestAPartsNameThatSaysWrongIsRefused
//
//	tests: PartKind
//	behaviour: a wrong kind, word or choice is refused, naming choices
//	anti-test of: TestAPartsNameSaysItsPoseAndVariant
//	ft:id=manufacture.asked_part.a_parts_name_that_says_wrong_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPartsNameThatSaysWrongIsRefused(t *testing.T) {
	for name, says := range map[string]string{
		"":                               "no name",
		"alfa-hero":                      "no kind",
		"alfa variant=gold":              "bare, painted",
		"alfa painted":                   "pose=",
		"alfa variant=":                  "pose=",
		"alfa variant=bare variant=bare": "once",
		"alfa colour=red":                "variant=",
		"yurt variant=painted":           "not a vehicle",
	} {
		_, err := PartKind(name)
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%q: %v, want %q", name, err, says)
		}
	}
}

// TestAClusterAndARoofTakeAPaintedPart
//
//	tests: Clustered, Superblocked
//	behaviour: a part with a variant is taken and drawn as asked
//	ft:id=manufacture.asked_part.a_cluster_and_a_roof_take_a_painted_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAClusterAndARoofTakeAPaintedPart(t *testing.T) {
	parts := map[string]float64{paintedPart: 1}
	row, err := kindNamed(ClusterKind)
	roof, roofErr := kindNamed(SuperblockKind)
	if err != nil || roofErr != nil {
		t.Fatal(err, roofErr)
	}
	if _, err := Clustered(row, ClusterAsk{Parts: parts}); err != nil {
		t.Error(err)
	}
	if _, err := Superblocked(roof, SuperblockAsk{Parts: parts}); err != nil {
		t.Error(err)
	}
	laid, err := laidOut(sow(1), "hull",
		ClusterAsk{Parts: parts, Count: 2})
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range laid.parts {
		if part.kind != paintedPart {
			t.Errorf("a part is %q", part.kind)
		}
	}
}

// TestAClusterAndARoofRefuseAChoiceAKindLacks
//
//	tests: Clustered, Superblocked
//	behaviour: a part with a choice its kind lacks is refused
//	anti-test of: TestAClusterAndARoofTakeAPaintedPart
//	ft:id=manufacture.asked_part.a_cluster_and_a_roof_refuse_a_lacked_choice
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAClusterAndARoofRefuseAChoiceAKindLacks(t *testing.T) {
	parts := map[string]float64{"alfa variant=gold": 1}
	row, err := kindNamed(ClusterKind)
	roof, roofErr := kindNamed(SuperblockKind)
	if err != nil || roofErr != nil {
		t.Fatal(err, roofErr)
	}
	if _, err := Clustered(row, ClusterAsk{Parts: parts}); err == nil {
		t.Error("a cluster took a gold Alfa")
	}
	if _, err := Superblocked(roof, SuperblockAsk{Parts: parts}); err == nil {
		t.Error("a roof took a gold Alfa")
	}
}

// TestAPaintedPartIsDrawnWhereTheOldNameWas
//
//	tests: drawKind
//	behaviour: the new name draws in the same order as the old, by seed
//	ft:id=manufacture.asked_part.a_painted_part_is_drawn_where_the_old_name_was
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=equality-of-two-draws
//	added: 2026-12-22
func TestAPaintedPartIsDrawnWhereTheOldNameWas(t *testing.T) {
	asked := func(painted string) ClusterAsk {
		return ClusterAsk{Parts: map[string]float64{"sls-core-tank": 6,
			painted: 2, "winnebago": 2}}
	}
	old := rand.New(rand.NewPCG(orbitThing, scavengedStream))
	now := rand.New(rand.NewPCG(orbitThing, scavengedStream))
	for range 1000 {
		was, err := drawKind(asked(alfaHeroLabel), old)
		is, isErr := drawKind(asked(paintedPart), now)
		if err != nil || isErr != nil {
			t.Fatal(err, isErr)
		}
		if was == alfaHeroLabel {
			was = paintedPart
		}
		if was != is {
			t.Fatalf("drew %s where the old name drew %s", is, was)
		}
	}
}
