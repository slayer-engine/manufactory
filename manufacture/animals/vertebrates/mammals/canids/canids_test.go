// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package canids

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// evenly draws the same number whatever it is asked.
type evenly float64

func (one evenly) Draw(int, int, int) float64  { return float64(one) }
func (one evenly) Swing(int, int, int) float64 { return float64(one) }

// dogs is the embedded book, checked.
func dogs(t *testing.T) *Book {
	t.Helper()
	book, err := Read(Embedded())
	if err != nil {
		t.Fatal(err)
	}
	return book
}

// footOf is how high the sole of a foot is, by the skin straight under its
// middle toes.
func footOf(t *testing.T, flesh *body, bone string, at place, right bool) float64 {
	t.Helper()
	moved, err := flesh.Stood.On(bone, right)
	if err != nil {
		t.Fatal(err)
	}
	from := moved.Frame.Apply(sided(vec(at), right))
	sole, found := flesh.Surface(from, maths.V(0, -1, 0))
	if !found {
		t.Fatalf("no skin under the %s", bone)
	}
	return sole.Y
}

// TestAFootThatBearsWeightIsOnTheGround
//
//	tests: bodyOf, Book.Species
//	behaviour: in every pose the feet that bear weight are on the ground and a lifted one is not
//	ft:id=canids.poses.feet_on_the_ground
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFootThatBearsWeightIsOnTheGround(t *testing.T) {
	fore, hind := place{.150, .040, .1085}, place{-.722, .040, .1085}
	book := dogs(t)
	for _, name := range book.Species() {
		dog := book.dogs[name]
		for pose, lifted := range map[string]string{Standing: "", "watching": "", "sitting": "",
			"stepping": "fore-foot right, hind-foot left"} {
			flesh, err := bodyOf(dog, pose)
			if err != nil {
				t.Fatal(err)
			}
			for bone, at := range map[string]place{"fore-foot": fore, "hind-foot": hind} {
				for _, right := range []bool{true, false} {
					side := map[bool]string{true: " right", false: " left"}[right]
					high := footOf(t, flesh, bone, at, right)
					if up := strings.Contains(lifted, bone+side); up == (math.Abs(high) < .02) {
						t.Errorf("%s %s: the %s%s is %.3f off the ground", name, pose, bone, side, high)
					}
				}
			}
		}
	}
}

// counted is how many triangles a dog has.
func counted(made []thing.Thing) int {
	sum := 0
	for _, part := range made {
		sum += len(part.Shape.(*mesh.Mesh).Faces())
	}
	return sum
}

// TestADogIsAsTallAsItsRowSays
//
//	tests: Specimen.Build, Specimen.Far
//	behaviour: the made dog stands in metres with its ears where its row's height puts them, and is light from afar
//	ft:id=canids.build.height
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestADogIsAsTallAsItsRowSays(t *testing.T) {
	book := dogs(t)
	for _, name := range book.Species() {
		picked, err := book.New(name, Standing)
		if err != nil {
			t.Fatal(err)
		}
		made, box, err := picked.Far().Build(evenly(0))
		if err != nil {
			t.Fatal(err)
		}
		tall := box.Max.Y / book.dogs[name].Shoulder.Least
		if tall < 1.43 || tall > 1.58 || math.Abs(box.Min.Y) > .006 { // the hair under a sole
			t.Errorf("%s is %.2f of its withers' height to the ears, its lowest %.4f m",
				name, tall, box.Min.Y)
		}
		if triangles := counted(made); triangles > 900_000 {
			t.Errorf("%s from afar has %d triangles", name, triangles)
		}
	}
}

// TestTheCoatIsMarkedWhereItsRowSays
//
//	tests: coat.At, hide.At
//	behaviour: the black dog and the red bitch are tan and black where their rows say, with leather at the lips
//	ft:id=canids.coat.marks
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheCoatIsMarkedWhereItsRowSays(t *testing.T) {
	book := dogs(t)
	worn := func(name string) coat {
		dog := book.dogs[name]
		return coatOf(dog, dog.Breed.Fur, 5)
	}
	black, red := worn("miniature-pinscher-black"), worn("miniature-pinscher-red")
	for name, one := range map[string]struct {
		worn coat
		at   maths.Vec
		tan  bool
	}{
		"his muzzle":  {black, maths.V(.62, 1.20, .062), true},
		"his pastern": {black, maths.V(.10, .12, .125), true},
		"his breast":  {black, maths.V(.255, .69, .11), true},
		"his back":    {black, maths.V(-.2, 1, 0), false},
		"his bridge":  {black, maths.V(.60, 1.295, 0), false},
		"her flank":   {red, maths.V(-.2, .8, .13), true},
	} {
		if got := one.worn.At(one.at); (got.R > .1) != one.tan {
			t.Errorf("%s is %v", name, got)
		}
	}
	if lip := (hide{red}).At(maths.V(.6, 1.166, .055)); lip.R > .05 {
		t.Errorf("her lip is %v, not leather", lip)
	}
	if belly := (hide{red}).At(maths.V(-.33, .60, 0)); belly.R < .1 {
		t.Errorf("her belly's bare skin is %v, as dark as leather", belly)
	}
}

// TestAColourIsAsUnevenAsItsRowSays
//
//	tests: mottle, coat.At
//	behaviour: a coat with no mottle is one colour all along the back, and one with tufts or uneven hairs is not
//	ft:id=canids.coat.mottle
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAColourIsAsUnevenAsItsRowSays(t *testing.T) {
	dog := dogs(t).dogs["miniature-pinscher-black"]
	dog.Patches = nil
	spread := func(how mottle) float64 {
		dog.Mottle = how
		worn, least, most := coatOf(dog, dog.Breed.Fur, 5), math.Inf(1), 0.
		for step := range 200 {
			got := worn.At(maths.V(-.4+float64(step)*.002, .99, .01)).R
			least, most = math.Min(least, got), math.Max(most, got)
		}
		return (most - least) / dog.Base[0]
	}
	if even := spread(mottle{}); even > 1e-9 {
		t.Errorf("a plain coat varies by %v", even)
	}
	for name, how := range map[string]mottle{"clouds": {Clouds: .5},
		"tufts": {Tufts: .5}, "hairs": {Hairs: .5}} {
		if got := spread(how); got < .05 {
			t.Errorf("%s vary the coat by %v", name, got)
		}
	}
}

// TestABookThatCannotMakeADogIsRefused
//
//	tests: Read, Dog.checked, Breed.checked, Book.New
//	behaviour: dog books with missing or impossible numbers, and dogs or poses not in them, are refused
//	anti-test of: TestADogIsAsTallAsItsRowSays
//	ft:id=canids.book.refusals
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABookThatCannotMakeADogIsRefused(t *testing.T) {
	_, raw := Embedded()
	for name, swap := range map[string][2]string{
		"no stoutness":       {"    stout: 1.0\n", ""},
		"too stout":          {"stout: 1.0\n", "stout: 9.0\n"},
		"no such basis":      {"basis: read", "basis: known"},
		"a flat patch":       {"size: [0.105, 0.064, 0.052]", "size: [0.105, 0, 0.052]"},
		"a drawing of none":  {"drawn: 1\n", "drawn: 0\n"},
		"an ear of nought":   {"width: 0.063", "width: 0"},
		"an eye all round":   {"wide: 60", "wide: 170"},
		"a bone of nothing":  {"{on: loin, paired", "{on: antler, paired"},
		"a coat of nought":   {"density: 235000", "density: 0"},
		"no standing":        {"standing: []", "lounging: []"},
		"two of one name":    {"kind: miniature-pinscher-red", "kind: miniature-pinscher-black"},
		"an eye on no bone":  {"      eye:\n        on: head", "      eye:\n        on: stalk"},
		"claws on no bone":   {"claws:\n        - {on: fore-foot", "claws:\n        - {on: hoof"},
		"no mottle":          {"    mottle: {clouds: 0.14, tufts: 0.55, hairs: 0.16}\n", ""},
		"mottled past all":   {"tufts: 0.55", "tufts: 5.5"},
		"a dog with no name": {"scientific: Canis familiaris", "scientific: \"\""},
	} {
		if !strings.Contains(string(raw), swap[0]) {
			t.Fatalf("%s: the book has no %q", name, swap[0])
		}
		bad := strings.Replace(string(raw), swap[0], swap[1], 1)
		if _, err := Read("bad.yaml", []byte(bad)); err == nil {
			t.Errorf("%s: read", name)
		}
	}
	book := dogs(t)
	if _, err := book.New("wolf", Standing); err == nil {
		t.Error("made a dog that is not in the book")
	}
	if _, err := book.New(book.Species()[0], "flying"); err == nil {
		t.Error("made a dog fly")
	}
}

// TestAnEyeIsWiderThanItIsTall
//
//	tests: socket.open, socket.past, looking.At
//	behaviour: a dog's lids open to an almond, and the eye is painted darker at the pupil than iris or white
//	ft:id=canids.eye.almond
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnEyeIsWiderThanItIsTall(t *testing.T) {
	row := dogs(t).dogs["miniature-pinscher-red"].Breed.Eye
	eye := socketOf(row, true)
	if along, over := eye.open(0), eye.open(math.Pi/2); math.Abs(along-eye.wide) > 1e-9 ||
		math.Abs(over-eye.tall) > 1e-9 || along <= over {
		t.Errorf("it opens %.2f along and %.2f across", along, over)
	}
	if past := eye.past(eye.at(eye.open(1)+.1, 1, 1)); math.Abs(past-.1) > 1e-9 {
		t.Errorf("a tenth past the lids is %.3f", past)
	}
	paint := looking{light(row.Iris)}
	around := func(away float64) float64 {
		return paint.At(maths.V(math.Cos(away), math.Sin(away), 0)).G
	}
	if pupil, iris, white := around(0), around(.6), around(1.3); !(pupil < iris && iris < white) {
		t.Errorf("pupil %.4f, iris %.4f, white %.4f", pupil, iris, white)
	}
}
