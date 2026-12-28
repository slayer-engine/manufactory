// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture_test

import (
	"fmt"
	"math"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/elements/earth/strew"
	"github.com/slayer-engine/scrith/elements/earth/strew/mocks"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
)

// the numbers the strewn stones are made and laid with
const (
	// stoneMiddle and stoneShort are the test stones' shares, stoneWorn
	// their wear and stoneAround how finely each is cut: as strew's tests
	// made them before strew went below the manufactory. Picked.
	stoneMiddle, stoneShort, stoneWorn, stoneAround = 0.8, 0.7, 0.2, 6
	// stoneKinds is how many stones are made. Picked: few, so quick.
	stoneKinds = 3
	// stoneRise is how far the test's ground rises a metre east: past
	// the test strew's steep until, so stones gather. Picked.
	stoneRise = 1.2
	// stoneEye is how high over the ground the eye stands, metres.
	stoneEye = 1.6 // picked: a person's eye
	// stoneSlack is how far a foot may lie off nought, or a stone past
	// its stated depth under the ground, metres: a rounding.
	stoneSlack = 1e-9
)

// stoneStrew is strew's own test strew, every number picked.
func stoneStrew() strew.Strew {
	return strew.Strew{Density: 40, Smallest: 0.05, Largest: 0.8,
		Power: 2.5, Flat: 0.1, SteepFrom: 0.4, SteepUntil: 0.8, Uphill: 2,
		Reach: 20, SinkLeast: 0.1, SinkMost: 0.4, Colours: 2, Seed: 7}
}

// madeStones is stoneKinds stones, made as a set makes them.
func madeStones(t *testing.T) []*mesh.Mesh {
	t.Helper()
	made := make([]*mesh.Mesh, 0, stoneKinds)
	for number := range stoneKinds {
		stone, err := manufacture.Stone(stoneMiddle, stoneShort, stoneWorn,
			uint64(number), stoneAround)
		if err != nil {
			t.Fatalf("stone %d: %v", number, err)
		}
		made = append(made, stone)
	}
	return made
}

// stoneGround is ground rising so far a metre east, everywhere seen.
func stoneGround(t *testing.T, rise float64) *mocks.MockGround {
	t.Helper()
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Seen(gomock.Any(), gomock.Any()).Return(true).AnyTimes()
	normal := maths.V(-rise, 1, 0).Unit()
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).DoAndReturn(
		func(x, z float64) (maths.Vec, maths.Vec, bool) {
			return maths.V(x, rise*x, z), normal, true
		}).AnyTimes()
	return ground
}

// heightOf is how high a laid stone stands, as made times as laid.
func heightOf(member shape.MeshMember) float64 {
	box := member.Mesh.Bounds()
	return (box.Max.Y - box.Min.Y) * member.Space.Scale
}

// restsOn is why a laid stone does not rest on ground rising so far a
// metre east, or nothing: its foot under the ground by no more than the
// most sink's share of its height, measured straight down, above it by
// nothing, and the stone not sunk whole along the ground's normal.
func restsOn(member shape.MeshMember, rise, sinkMost float64) error {
	foot, tall := member.Space.Origin, heightOf(member)
	normal := maths.V(-rise, 1, 0).Unit()
	under := rise*foot.X - foot.Y
	most := sinkMost * tall / normal.Y
	if under <= 0 || under > most+stoneSlack || under*normal.Y >= tall {
		return fmt.Errorf("a stone %g m tall lies %g m under the ground, "+
			"at most %g m", tall, under, most)
	}
	return nil
}

// laidStones is every stone a strew laid, from its groups.
func laidStones(laid strew.Laid) []shape.MeshMember {
	var members []shape.MeshMember
	for _, group := range laid.Groups {
		if group != nil {
			members = append(members, group.Members()...)
		}
	}
	return members
}

// TestStonesStrewnRestOnTheGround makes stones as a set does, each with
// its foot at y nought, has strew lay them on steep ground, and finds
// every one resting on it. Its anti-test is a laid stone lifted its own
// height, which does not rest.
//
//	tests: manufacture.Stone, strew.Lay
//	behaviour: strewn stones rest on the slope within their sink limit, and a lifted one would not pass
//	ft:id=manufacture.strewn_stone.stones_strewn_rest_on_the_ground
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestStonesStrewnRestOnTheGround(t *testing.T) {
	stones := madeStones(t)
	for number, stone := range stones {
		if foot := stone.Bounds().Min.Y; math.Abs(foot) > stoneSlack {
			t.Errorf("stone %d stands with its foot at %g m", number, foot)
		}
	}
	made := stoneStrew()
	laid, err := strew.Lay(made, stones, stoneGround(t, stoneRise),
		maths.V(0, stoneEye, 0))
	if err != nil {
		t.Fatalf("lay: %v", err)
	}
	members := laidStones(laid)
	if laid.Count() == 0 || len(members) != laid.Count() {
		t.Fatalf("the strew laid %d stones, %d in its groups",
			laid.Count(), len(members))
	}
	for _, member := range members {
		if err := restsOn(member, stoneRise, made.SinkMost); err != nil {
			t.Fatal(err)
		}
	}
	lifted := members[0]
	lifted.Space.Origin = lifted.Space.Origin.Add(
		maths.V(0, heightOf(lifted), 0))
	if restsOn(lifted, stoneRise, made.SinkMost) == nil {
		t.Error("a stone lifted its own height was taken as resting")
	}
}
