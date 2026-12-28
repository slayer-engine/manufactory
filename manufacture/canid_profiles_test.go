// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/walking"
	sassess "github.com/slayer-engine/scrith/assess"
)

func canidBook(t *testing.T) *CanidProfiles {
	t.Helper()
	file, raw, err := EmbeddedAnimalBook("canid")
	if err != nil {
		t.Fatal(err)
	}
	book, err := ReadCanidProfiles(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	return book
}

// TestADogIsMadeFromItsBook: a far dog builds with a sown seed, a small dog's
// size, and stands when no pose is named.
//
//	tests: CanidProfiles.NewFarCanid, canidKind.made
//	behaviour: a sown dog is made, as tall as a miniature pinscher with its ears up
//	ft:id=manufacture.canid_profiles.dog_made
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestADogIsMadeFromItsBook(t *testing.T) {
	t.Parallel()
	row, err := canidBook(t).NewFarCanid("miniature-pinscher-black", "")
	if err != nil {
		t.Fatal(err)
	}
	if row.Owner() == "" {
		t.Error("no package owns the dog")
	}
	made, err := row.how.made(sow(7))
	if err != nil {
		t.Fatal(err)
	}
	if tall := made.extent.Max.Y - made.extent.Min.Y; tall < .42 || tall > .50 {
		t.Errorf("he is %.2f m to the tips of his ears", tall)
	}
}

// TestACanidRefusesWhatItCannotBe: no book, no seed, no such dog, and the
// options other families take.
//
//	tests: ReadCanidProfiles, CanidProfiles.NewCanid, AnimalBook.New
//	behaviour: a missing book, seed, dog or pose and a foreign option are refused
//	anti-test of: TestADogIsMadeFromItsBook
//	ft:id=manufacture.canid_profiles.refusals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACanidRefusesWhatItCannotBe(t *testing.T) {
	const dog = "miniature-pinscher-red"
	if _, err := (*CanidProfiles)(nil).NewCanid(dog, ""); err == nil {
		t.Error("no book made a dog")
	}
	if _, err := ReadCanidProfiles("empty.yaml", nil); err == nil {
		t.Error("an empty book was read")
	}
	book := canidBook(t)
	if _, err := book.NewCanid("cat", ""); err == nil {
		t.Error("a cat was made")
	}
	row, err := book.NewCanid(dog, "sitting")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := row.how.made(seed{}); !errors.Is(err, errGood) {
		t.Errorf("an unsown dog gave %v", err)
	}
	file, raw, err := EmbeddedAnimalBook("canid")
	if err != nil {
		t.Fatal(err)
	}
	family, err := ReadAnimalBook("canid", file, raw)
	if err != nil {
		t.Fatal(err)
	}
	two, late, thin, flying, study := 2, 1.5, "thin", "flying", "bones"
	for name, options := range map[string]AnimalOptions{
		"count": {Species: dog, Count: &two}, "time": {Species: dog, Seconds: &late},
		"representation": {Species: dog, Representation: &thin},
		"pose":           {Species: dog, Pose: &flying}, "study": {Species: dog, Study: &study}} {
		if _, err := family.New(options); err == nil {
			t.Errorf("a dog took a %s it cannot", name)
		}
	}
}

// TestADogThatWalksIsMadeAtATime
//
//	tests: CanidProfiles.NewFarCanid, canidWalker.prepareDeformation, CanidProfiles.CanidWay, walkFindings
//	behaviour: a walking dog is made at any time, moves on, is told its faults and refuses a pose or no seed
//	anti-test of: TestADogIsMadeFromItsBook
//	ft:id=manufacture.canid_profiles.walks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADogThatWalksIsMadeAtATime(t *testing.T) {
	t.Parallel()
	const raw = "profiles:\n  - kind: rover\n    of: miniature-pinscher-black\n" +
		"    walks: {from: {at: [0, 0, 0], speed: 0.9}, legs: [{for: 2, speed: 9}]}\n"
	book, err := ReadCanidProfiles("one.yaml", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	row, err := book.NewFarCanid("rover", "")
	if err != nil {
		t.Fatal(err)
	}
	if !Deforms(row) || row.Owner() == "" {
		t.Error("a dog that walks does not deform, or nobody owns it")
	}
	first, err := row.how.made(sow(7))
	if err != nil {
		t.Fatal(err)
	}
	later, err := MakeAtTime(row, sow(7), "quick", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if gone := later.extent.Min.X - first.extent.Min.X; gone < .9 {
		t.Errorf("in a second it went %.2f m", gone)
	}
	way, err := book.CanidWay("rover")
	if err != nil || len(way.Touches()) < 10 {
		t.Errorf("its way: %v", err)
	}
	found, err := walkFindings(row)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(found, func(one sassess.Finding) bool {
		return one.Code == walking.FaultFast && one.Hint != ""
	}) {
		t.Errorf("a dog at nine metres a second is told %v", found)
	}
	if _, err := row.how.made(seed{}); !errors.Is(err, errGood) {
		t.Errorf("an unsown dog gave %v", err)
	}
	if _, err := book.NewCanid("rover", "sitting"); err == nil {
		t.Error("a dog that walks took a pose")
	}
}

// facesAndHeight is how many triangles a kind has, and how tall it stands.
func facesAndHeight(t *testing.T, row Kind, err error) (triangles int, tall float64) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	made, err := row.how.made(sow(7))
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range made.native {
		triangles += len(part.Shape.(interface{ Faces() [][3]int }).Faces())
	}
	return triangles, made.extent.Max.Y - made.extent.Min.Y
}

// TestAFarAnimalIsLightAndNoSmaller
//
//	tests: BirdProfiles.NewFarBird, CanidProfiles.NewFarCanid, AnimalBook.New
//	behaviour: a far kea and a far dog are under a third of the near one's weight and as tall
//	ft:id=manufacture.canid_profiles.far_is_light
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml,fixture:birds.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFarAnimalIsLightAndNoSmaller(t *testing.T) {
	t.Parallel()
	far := farRepresentation
	for family, species := range map[string]string{"bird": "kea", "canid": "miniature-pinscher-red"} {
		file, raw, err := EmbeddedAnimalBook(family)
		if err != nil {
			t.Fatal(err)
		}
		book, err := ReadAnimalBook(family, file, raw)
		if err != nil {
			t.Fatal(err)
		}
		row, err := book.New(AnimalOptions{Species: species})
		whole, tall := facesAndHeight(t, row, err)
		row, err = book.New(AnimalOptions{Species: species, Representation: &far})
		light, same := facesAndHeight(t, row, err)
		if light*3 > whole || light == 0 {
			t.Errorf("%s: %d triangles far, %d near", species, light, whole)
		}
		if same < .97*tall || same > 1.03*tall {
			t.Errorf("%s: %.3f m tall far, %.3f near", species, same, tall)
		}
		t.Logf("%s: %d near, %d far", species, whole, light)
	}
}

// TestALightBirdHasNoFarOne
//
//	tests: BirdProfiles.NewFarBird, AnimalBook.New
//	behaviour: a bird with no feathers of its own, no bird, no book and a representation birds have not are refused
//	anti-test of: TestAFarAnimalIsLightAndNoSmaller
//	ft:id=manufacture.canid_profiles.light_bird_has_no_far_one
//	ft:role=correctness
//	ft:inputs=fixture:birds.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestALightBirdHasNoFarOne(t *testing.T) {
	file, raw, err := EmbeddedAnimalBook("bird")
	if err != nil {
		t.Fatal(err)
	}
	book, err := ReadAnimalBook("bird", file, raw)
	if err != nil {
		t.Fatal(err)
	}
	far, bones := farRepresentation, "bones"
	for name, options := range map[string]AnimalOptions{
		"a white tern far off": {Species: "white-tern", Representation: &far},
		"no such bird":         {Species: "dodo", Representation: &far},
		"a kea of bones":       {Species: "kea", Representation: &bones}} {
		if _, err := book.New(options); err == nil {
			t.Errorf("%s was made", name)
		}
	}
	if _, err := (*BirdProfiles)(nil).NewFarBird("kea", "standing"); err == nil {
		t.Error("no book made a kea")
	}
}
