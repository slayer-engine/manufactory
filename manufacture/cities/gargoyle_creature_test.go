// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"strings"
	"testing"
)

// TestTheCreatureDataHoldsTheFiveCreaturesInTheOrderItWritesThem
//
//	tests: gargoyle_creature
//	behaviour: the creature data holds the five creatures in the order it writes them
//	ft:id=manufacture.gargoyle_creature.the_creature_data_holds_the_five_creatures_in_the_order_it_writes_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheCreatureDataHoldsTheFiveCreaturesInTheOrderItWritesThem(t *testing.T) {
	names, err := GargoyleCreatures()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"allosaurus", "orca", "pliosaur", "squid", "hatzegopteryx"}
	if strings.Join(names, " ") != strings.Join(want, " ") {
		t.Errorf("the creatures are %v, want %v", names, want)
	}
}

// TestEveryCreatureHasASizeASpoutAndAHeldPointOfItsOwn
//
//	tests: gargoyle_creature
//	behaviour: every creature has a size a spout and a held point of its own
//	ft:id=manufacture.gargoyle_creature.every_creature_has_a_size_a_spout_and_a_held_point_of_its_own
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryCreatureHasASizeASpoutAndAHeldPointOfItsOwn(t *testing.T) {
	rows, err := GargoyleCreatureRows()
	if err != nil {
		t.Fatal(err)
	}
	for _, each := range rows {
		if !(each.Scale > 0) || each.Study == "" || each.By == "" {
			t.Errorf("%s: scale %v, study %q, picked by %q", each.Name,
				each.Scale, each.Study, each.By)
		}
		if each.MouthAt() == each.HeldAt() {
			t.Errorf("%s: its spout is the point it is held at", each.Name)
		}
	}
}

// TestACreatureNamedIsFoundAndOneThatIsNotIsRefusedBySayingWhichThereAre
//
//	tests: gargoyle_creature
//	behaviour: a creature named is found and one that is not is refused by saying which there are
//	ft:id=manufacture.gargoyle_creature.a_creature_named_is_found_and_one_that_is_not_is_refused_by_saying_which_there_are
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestACreatureNamedIsFoundAndOneThatIsNotIsRefusedBySayingWhichThereAre(t *testing.T) {
	found, err := CreatureNamed("hatzegopteryx")
	if err != nil || found.Name != "hatzegopteryx" {
		t.Fatalf("%+v, %v", found, err)
	}
	_, err = CreatureNamed("dodo")
	if err == nil || !strings.Contains(err.Error(), "hatzegopteryx") {
		t.Errorf("a dodo was found, or the refusal names no creature: %v", err)
	}
}

// TestEveryCreatureMakesAKindName
//
//	tests: gargoyle_creature
//	behaviour: every creature makes a kind name
//	ft:id=manufacture.gargoyle_creature.every_creature_makes_a_kind_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryCreatureMakesAKindName(t *testing.T) {
	names, _ := GargoyleCreatures()
	for _, name := range names {
		if got := GargoyleKind(name, "granite"); got !=
			"gargoyle-"+name+"-granite" {
			t.Errorf("%s makes the kind %q", name, got)
		}
	}
}
