// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// twoRooms are a hall and a cabin side by side with a wall between them at
// x nought and a doorway a metre wide in it, and the door that shuts it.
func twoRooms() (spaces []assess.Space, way assess.Way, hall assess.Placed) {
	spaces = []assess.Space{
		{Name: "hall", Inside: maths.NewBox(maths.V(-3, 0, -3), maths.V(0, 2.2, 3))},
		{Name: "cabin", Built: true,
			Inside: maths.NewBox(maths.V(0, 0, -3), maths.V(3, 2.2, 3))}}
	way = assess.Way{Name: "the cabin's door", Through: maths.XAxis, Wide: 1,
		Tall: 2, Between: [2]string{"hall", "cabin"}, Leaf: []string{"hall door/"}}
	hall = assess.Placed{Name: "hall", Parts: []sassess.PartRef{
		boxed("wall/fore", block(0, 1.1, -1.75, .1, 2.2, 2.5)),
		boxed("wall/aft", block(0, 1.1, 1.75, .1, 2.2, 2.5)),
		boxed("door/leaf", block(0, 1, 0, .05, 2, 1))}}
	return spaces, way, hall
}

// codesOf are the findings' codes, in order.
func codesOf(found []sassess.Finding) []string {
	var codes []string
	for _, one := range found {
		codes = append(codes, one.Code)
	}
	return codes
}

// TestADoorHasARoomBehindIt
//
//	tests: WaysThrough
//	behaviour: a door is faulted if it leads nowhere, is walled up, has a step or high sill or an unowned leaf
//	ft:id=assess.ways.a_door_has_a_room_behind_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADoorHasARoomBehindIt(test *testing.T) {
	panel := boxed("panelling#3", block(.12, 1.1, 0, .05, 2.2, 6))
	for _, one := range []struct {
		name   string
		change func(spaces []assess.Space, way *assess.Way, hall *assess.Placed) []assess.Space
		want   []string
		says   string
	}{
		{name: "as it should be"},
		{name: "the sea behind it", want: []string{assess.CodeWayNowhere},
			says: "should lead to cabin",
			change: func(spaces []assess.Space, _ *assess.Way, _ *assess.Placed) []assess.Space {
				return spaces[:1]
			}},
		{name: "a wall behind the leaf", want: []string{assess.CodeWayWalled},
			says: "hall panelling",
			change: func(spaces []assess.Space, _ *assess.Way, hall *assess.Placed) []assess.Space {
				hall.Parts = append(hall.Parts, panel)
				return spaces
			}},
		{name: "a step", want: []string{assess.CodeWayStep}, says: "0.60 m",
			change: func(spaces []assess.Space, _ *assess.Way, _ *assess.Placed) []assess.Space {
				spaces[1].Inside.Min.Y = -.6
				return spaces
			}},
		{name: "a sill as high as a table", want: []string{assess.CodeWayStep},
			says: "0.80 m",
			change: func(spaces []assess.Space, way *assess.Way, _ *assess.Placed) []assess.Space {
				way.Sill, way.Tall = .8, 1.2
				return spaces
			}},
		{name: "a hull round them both",
			change: func(spaces []assess.Space, _ *assess.Way, hall *assess.Placed) []assess.Space {
				round := block(0, 1, 0, 12, 12, 12)
				round.Curved = true
				hall.Parts = append(hall.Parts, boxed("hull", round))
				return spaces
			}},
		{name: "a leaf nobody owned", want: []string{assess.CodeWayWalled},
			says: "door/leaf",
			change: func(spaces []assess.Space, way *assess.Way, _ *assess.Placed) []assess.Space {
				way.Leaf = nil
				return spaces
			}},
	} {
		spaces, way, hall := twoRooms()
		if one.change != nil {
			spaces = one.change(spaces, &way, &hall)
		}
		found, err := assess.WaysThrough(spaces, []assess.Way{way},
			[]assess.Placed{hall})
		if err != nil {
			test.Fatal(err)
		}
		if !slices.Equal(codesOf(found), one.want) {
			test.Errorf("%s: %+v", one.name, found)
		} else if len(found) > 0 && !strings.Contains(found[0].Message, one.says) {
			test.Errorf("%s says %q, not %q", one.name, found[0].Message, one.says)
		}
	}
}

// TestARoomCanBeGotTo
//
//	tests: WaysThrough
//	behaviour: built rooms with no way in are reported, but not one up a stair or one that is only planned
//	ft:id=assess.ways.a_room_can_be_got_to
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARoomCanBeGotTo(test *testing.T) {
	spaces, _, _ := twoRooms()
	loft := assess.Space{Name: "loft", Built: true,
		Inside: maths.NewBox(maths.V(-3, 3, -3), maths.V(0, 5, 3))}
	top := maths.V(-1, 3, 0)
	stair := assess.Way{Name: "the stair", At: maths.V(-2, 0, 0), Top: &top,
		Between: [2]string{"hall", "loft"}}
	among := assess.Way{Name: "between them", Through: maths.XAxis, Wide: 1,
		Tall: 2, Between: [2]string{"cabin", "store"}, At: maths.V(3, 0, 0)}
	store := assess.Space{Name: "store", Built: true,
		Inside: maths.NewBox(maths.V(3, 0, -3), maths.V(6, 2.2, 3))}
	planned := assess.Space{Name: "attic",
		Inside: maths.NewBox(maths.V(0, 6, 0), maths.V(1, 8, 1))}
	for _, one := range []struct {
		name   string
		spaces []assess.Space
		ways   []assess.Way
		want   []string
	}{
		{"no door", spaces, nil, []string{"cabin"}},
		{"two that open on one another", append(spaces, store),
			[]assess.Way{among}, []string{"cabin", "store"}},
		{"up a stair", []assess.Space{spaces[0], loft, planned},
			[]assess.Way{stair}, nil},
	} {
		found, err := assess.WaysThrough(one.spaces, one.ways, nil)
		if err != nil {
			test.Fatal(err)
		}
		var named []string
		for _, finding := range found {
			if finding.Code != assess.CodeRoomShutIn {
				test.Errorf("%s: %+v", one.name, finding)
			}
			named = append(named, finding.PartPath)
		}
		if !slices.Equal(named, one.want) {
			test.Errorf("%s: %v, want %v", one.name, named, one.want)
		}
	}
}
