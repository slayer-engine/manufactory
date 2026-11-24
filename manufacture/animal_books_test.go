package manufacture

import "testing"

func TestAnimalBookSharesFamilyOptionRules(t *testing.T) {
	name, raw, err := EmbeddedAnimalBook("fish")
	if err != nil {
		t.Fatal(err)
	}
	book, err := ReadAnimalBook("fish", name, raw)
	if err != nil {
		t.Fatal(err)
	}
	glide, standing, bones := "glide", "standing", "bones"
	zero, school := 0, 20
	seconds := 0.
	for _, tc := range []struct {
		options AnimalOptions
		valid   bool
	}{
		{AnimalOptions{Species: "pacific-sardine", Pose: &glide}, true},
		{AnimalOptions{Species: "pacific-sardine", Count: &school}, true},
		{AnimalOptions{Species: "pacific-sardine", Pose: &bones, Count: &zero}, true},
		{AnimalOptions{Species: "pacific-sardine", Pose: &bones, Count: &school}, false},
		{AnimalOptions{Species: "pacific-sardine", Pose: &standing}, false},
		{AnimalOptions{Species: "pacific-sardine", Seconds: &seconds}, false},
	} {
		_, err := book.New(tc.options)
		if (err == nil) != tc.valid {
			t.Errorf("%+v: %v", tc.options, err)
		}
	}
	before := raw[0]
	raw[0] ^= 0xff
	_, again, err := EmbeddedAnimalBook("fish")
	if err != nil || again[0] != before {
		t.Fatalf("embedded book was mutable: %v", err)
	}
}
