// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"testing"
)

func bovidBook(t *testing.T) *BovidProfiles {
	t.Helper()
	file, raw, err := EmbeddedAnimalBook("bovid")
	if err != nil {
		t.Fatal(err)
	}
	book, err := ReadBovidProfiles(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	return book
}

// TestANilgaiIsMadeStanding: the kind builds with a sown seed, and its
// box is a nilgai's size.
//
//	tests: BovidProfiles.NewNilgai, bovidKind.made
//	behaviour: a sown nilgai is made, as tall as a bull with his horns
//	ft:id=manufacture.bovid_profiles.nilgai_made
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestANilgaiIsMadeStanding(t *testing.T) {
	t.Parallel()
	row, err := bovidBook(t).NewNilgai("")
	if err != nil {
		t.Fatal(err)
	}
	if row.Owner() == "" {
		t.Error("no package owns the nilgai")
	}
	made, err := row.how.made(sow(7))
	if err != nil {
		t.Fatal(err)
	}
	tall := made.extent.Max.Y - made.extent.Min.Y
	if tall < 1.7 || tall > 2.3 {
		t.Errorf("he is %.2f m to the tips of his horns", tall)
	}
}

// TestABovidRefusesWhatItCannotBe: no book, no seed, no such animal, and
// the options other families take.
//
//	tests: ReadBovidProfiles, BovidProfiles.NewBovid, AnimalBook.New
//	behaviour: a missing book, seed or species and a foreign option are refused
//	anti-test of: TestANilgaiIsMadeStanding
//	ft:id=manufacture.bovid_profiles.refusals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestABovidRefusesWhatItCannotBe(t *testing.T) {
	if _, err := (*BovidProfiles)(nil).NewNilgai(""); err == nil {
		t.Error("no book made a nilgai")
	}
	if _, err := ReadBovidProfiles("empty.yaml", nil); err == nil {
		t.Error("an empty book was read")
	}
	book := bovidBook(t)
	if _, err := book.NewBovid("unicorn", ""); err == nil {
		t.Error("a unicorn was made")
	}
	row, err := book.NewNilgai("watching")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := row.how.made(seed{}); !errors.Is(err, errGood) {
		t.Errorf("an unsown nilgai gave %v", err)
	}
	if _, err := (bovidKind{}).made(sow(7)); err == nil {
		t.Error("an animal of no species was made")
	}
	file, raw, err := EmbeddedAnimalBook("bovid")
	if err != nil {
		t.Fatal(err)
	}
	family, err := ReadAnimalBook("bovid", file, raw)
	if err != nil {
		t.Fatal(err)
	}
	two, late := 2, 1.5
	for name, options := range map[string]AnimalOptions{
		"count": {Species: "nilgai", Count: &two}, "time": {Species: "nilgai", Seconds: &late}} {
		if _, err := family.New(options); err == nil {
			t.Errorf("a nilgai took a %s", name)
		}
	}
}
