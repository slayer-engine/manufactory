// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package larder

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// holding is what each form that always shows something is tried with: all
// there is that goes in it.
var holding = map[string][]string{
	"open-sack": {"flour", "sugar", "rice", "oats", "beans", "peas", "coffee",
		"biscuit"},
	"crate": {"potatoes", "onions-loose", "apples", "green-apples", "oranges",
		"lemons", "cabbages"},
	"onion-net": {"onions"}, "egg-rack": {"eggs"},
	"hook": {"ham", "bacon", "salami"},
}

// madeOf is a ware with a provision in it.
func madeOf(t *testing.T, form, holds string) (Ware, []thing.Thing) {
	t.Helper()
	ware := wareOf(form)
	ware.Holds = holds
	inside, known := Provision(holds)
	if !known {
		t.Fatalf("there is no %q", holds)
	}
	made, err := ware.Make(inside, 7)
	if err != nil {
		t.Fatalf("%s of %s: %v", form, holds, err)
	}
	return ware, made
}

// TestEveryProvisionGoesInSomething
//
//	tests: Provision, Ware.Make, Ware.Box
//	behaviour: each provision is made in a form that shows it, is all inside
//	the room that form says, and none is left that goes in nothing
//	ft:id=larder.provisions.every_provision_goes_in_something
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestEveryProvisionGoesInSomething(t *testing.T) {
	tried := map[string]bool{}
	for form, all := range holding {
		for _, holds := range all {
			ware, made := madeOf(t, form, holds)
			box, err := ware.Box()
			if err != nil {
				t.Fatal(err)
			}
			within(t, form+" of "+holds, made, box)
			tried[holds] = true
		}
	}
	for _, name := range Provisions() {
		if !tried[name] {
			t.Errorf("%s goes in nothing", name)
		}
	}
}

// TestAnEmptySackIsNotOpen
//
//	tests: Ware.sense
//	behaviour: an open sack with nothing in it, a label on a hook, a lid
//	taken off a crate and a book with no writing are each refused
//	anti-test of: TestEveryProvisionGoesInSomething
//	ft:id=larder.provisions.an_empty_sack_is_not_open
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAnEmptySackIsNotOpen(t *testing.T) {
	word := &Label{Art: "case", Words: []string{"HAM"}, Picture: "bone"}
	for says, ware := range map[string]Ware{
		"it is seen": {Form: "open-sack"},
		"nowhere":    {Form: "hook", Holds: "ham", Side: word},
		"no lid":     {Form: "crate", Holds: "apples", Open: true},
		"on its top": {Form: "ledger"},
	} {
		_, err := ware.Box()
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%+v: %v, which does not say %q", ware, err, says)
		}
	}
	if _, known := Provision("gravel"); known {
		t.Error("gravel is food")
	}
}

// TestABoardIsOneClosedSkin
//
//	tests: Skin.board
//	behaviour: a board is closed, faces out, and is as big as it says less
//	what is off its edges
//	ft:id=larder.provisions.a_board_is_one_closed_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestABoardIsOneClosedSkin(t *testing.T) {
	skin := &Skin{}
	skin.board(maths.V(-.2, 0, 0), maths.V(.2, .1, .02))
	made, err := skin.Mesh(Sawn)
	if err != nil {
		t.Fatal(err)
	}
	if !made.Closed() {
		t.Error("a board has a hole in it")
	}
	const sixths, whole = 6, .4 * .1 * .02
	volume := geometry.SignedVolume6(skin.Corners, skin.Faces) / sixths
	if volume >= whole || volume < .97*whole {
		t.Errorf("a board of %.6f is %.6f", whole, volume)
	}
}

// TestASawnBoardIsNotAPillow
//
//	tests: Skin.board, Skin.Mesh
//	behaviour: shaded round, a board's flat sides lean at their edges; sawn,
//	every one of them is flat to its bevel
//	anti-test of: TestABoardIsOneClosedSkin
//	ft:id=larder.provisions.a_sawn_board_is_not_a_pillow
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestASawnBoardIsNotAPillow(t *testing.T) {
	skin := &Skin{}
	skin.board(maths.V(-.2, 0, 0), maths.V(.2, .1, .02))
	ways := make([]maths.Vec, len(skin.Faces))
	meeting := map[maths.Vec][]int{}
	for i, face := range skin.Faces {
		ways[i] = skin.across(face)
		for _, corner := range face {
			at := skin.Corners[corner]
			meeting[at] = append(meeting[at], i)
		}
	}
	leans := func(crease float64) bool {
		for i, face := range skin.Faces {
			own := ways[i].Unit()
			for _, corner := range face {
				way := blended(ways, meeting[skin.Corners[corner]], i, crease)
				if way.Unit().Dot(own) < 1-1e-9 {
					return true
				}
			}
		}
		return false
	}
	if leans(Sawn) {
		t.Error("a sawn board's side is not flat")
	}
	if !leans(Round) {
		t.Error("a board shaded round is flat")
	}
}

// TestASackIsFullInItsMiddle
//
//	tests: lying.at, lying.fat
//	behaviour: a sack is over four fifths of its height in the middle, under
//	a tenth of it thick at a hem, lies on the floor, and two seeds are two
//	sacks
//	ft:id=larder.provisions.a_sack_is_full_in_its_middle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=the hem is checked to be thin, here
//	added: 2026-12-24
func TestASackIsFullInItsMiddle(t *testing.T) {
	is := lying{maths.V(.36, .085, .21), 3}
	high := 2 * is.half.Y
	thick := func(along float64) float64 {
		return is.at(.25, along).Y - is.at(.75, along).Y
	}
	if got := thick(0); got < .8*high {
		t.Errorf("a full sack is %.3f thick of %.3f", got, high)
	}
	if got := thick(1); got > .1*high {
		t.Errorf("a hem is %.3f thick", got)
	}
	if foot := is.at(.75, 0).Y; foot > .15*high {
		t.Errorf("a sack is %.3f over the floor", foot)
	}
	other := lying{is.half, 4}
	if other.at(.1, .3) == is.at(.1, .3) {
		t.Error("two sacks are one")
	}
}

// TestAStencilIsOnTheFrontOnly
//
//	tests: stencil.on, stencilled.Within
//	behaviour: words on a case are darker than its wood somewhere on its
//	front, are the wood itself where the stencil has no ink, and are nowhere
//	on its back
//	ft:id=larder.provisions.a_stencil_is_on_the_front_only
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=the back is checked to be bare, here
//	added: 2026-12-24
func TestAStencilIsOnTheFrontOnly(t *testing.T) {
	const wide, high, out = .4, .16, .165
	on, wood := &bench{}, sacking(1)
	bare := wood.Texture
	on.stencil(wood, &Label{Art: "case", Words: []string{"TONIJN"},
		Picture: "tuna"}, onFront(high/2, out, wide, high, .01))
	if len(on.faults) > 0 {
		t.Fatal(on.faults)
	}
	inked, plain, steps := 0, 0, 200
	for i := range steps {
		x := wide * ((float64(i)+.5)/float64(steps) - .5)
		at := maths.V(x, .55*high, out)
		cloth, own := wood.Texture.At(at), bare.At(at)
		switch {
		case cloth.G < .5*own.G:
			inked++
		case math.Abs(cloth.G-own.G) < .01*own.G:
			plain++
		}
		at.Z = -out
		if wood.Texture.At(at) != bare.At(at) {
			t.Fatalf("there is ink on the back at %v", at)
		}
	}
	if inked < steps/10 || plain < steps/10 {
		t.Errorf("%d of %d places are inked, and %d are bare", inked, steps,
			plain)
	}
}

// TestANetLiesOnItsOnions
//
//	tests: leaningOn, settled
//	behaviour: where an onion is, a net is outside it, and where there is
//	nothing it is drawn in to under two thirds of the net's width
//	ft:id=larder.provisions.a_net_lies_on_its_onions
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=both are checked, here
//	added: 2026-12-24
func TestANetLiesOnItsOnions(t *testing.T) {
	one, _ := Bit{Kind: "bulb", Size: [3]float64{.07, .07, .07}}.one(1, 0)
	held := []resting{{one: one, at: maths.V(.08, 0, 0)}}
	const wide = .13
	if got := leaningOn(held, maths.V(1, 0, 0), 0, wide); got <
		.08+one.reach() {
		t.Errorf("a net is at %.3f, inside its onion", got)
	}
	if got := leaningOn(held, maths.V(-1, 0, 0), 0, wide); got > .67*wide {
		t.Errorf("a net with nothing behind it is out at %.3f", got)
	}
}

// TestEggsStandApart
//
//	tests: racked
//	behaviour: thirty eggs stand on a rack's board, none nearer to the next
//	than an egg is wide, and thirty more do not make it sixty
//	ft:id=larder.provisions.eggs_stand_apart
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=too many are checked not to fit, here
//	added: 2026-12-24
func TestEggsStandApart(t *testing.T) {
	inside, _ := Provision("eggs")
	bit := inside.Bits[0]
	cell := FlatCell(.008, .15, Plan{.152, .13, .001})
	all := racked(cell, bit, 1)
	if len(all) != 30 {
		t.Fatalf("a rack holds %d eggs", len(all))
	}
	for i, a := range all {
		for _, b := range all[:i] {
			if apart := math.Hypot(a.at.X-b.at.X, a.at.Z-b.at.Z); apart <
				bit.Size[0] {
				t.Errorf("two eggs are %.3f apart", apart)
			}
		}
	}
	bit.Count = 60
	if got := len(racked(cell, bit, 1)); got == 60 {
		t.Error("sixty eggs go in thirty places")
	}
}

// TestAHeapHasGrains
//
//	tests: Heap.high, Heap.skin
//	behaviour: beans stand up from their heap by most of a bean, flour does
//	not, and all of a heap faces up
//	ft:id=larder.provisions.a_heap_has_grains
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=flour is checked to be smooth, here
//	added: 2026-12-24
func TestAHeapHasGrains(t *testing.T) {
	rough := func(name string) float64 {
		inside, _ := Provision(name)
		most, last := 0.0, inside.Heap.high(0, 0, 0, 5)
		for i := range 400 {
			here := inside.Heap.high(.0005*float64(i+1), 0, 0, 5)
			most, last = max(most, math.Abs(here-last)), here
		}
		return most
	}
	if got := rough("beans"); got < .0005 {
		t.Errorf("beans rise %.5f in half a millimetre", got)
	}
	if got := rough("flour"); got > .0003 {
		t.Errorf("flour rises %.5f in half a millimetre", got)
	}
	inside, _ := Provision("beans")
	skin := inside.Heap.skin(Plan{.18, .15, .12}, .4, 5)
	for i, face := range skin.Faces {
		if skin.across(face).Y < 0 {
			t.Fatalf("face %d of a heap looks down", i)
		}
	}
}
