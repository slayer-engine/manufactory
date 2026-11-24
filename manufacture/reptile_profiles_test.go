package manufacture

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

func TestReptileProfilesSelectDistinctStudies(t *testing.T) {
	file, raw := EmbeddedReptileBook()
	book, err := ReadReptileProfiles(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		species, study string
		valid          bool
	}{
		{"pliosaur", "", true}, {"pliosaur", "baseline", true}, {"pliosaur", "continuous", true},
		{"purussaurus", "", true}, {"purussaurus", "study", true},
		{"hatzegopteryx", "", true}, {"hatzegopteryx", "cage", true}, {"hatzegopteryx", "density", true},
		{"pliosaur", "cage", false}, {"purussaurus", "baseline", false}, {"hatzegopteryx", "continuous", false}, {"unknown", "", false},
	} {
		row, err := book.NewReptile(tc.species, tc.study)
		if (err == nil) != tc.valid {
			t.Errorf("%s %s: %v", tc.species, tc.study, err)
		}
		if err == nil && Deforms(row) {
			t.Errorf("%s %s is a fixed profile pose", tc.species, tc.study)
		}
	}
	var missing *ReptileProfiles
	if _, err := missing.NewPliosaur(""); err == nil {
		t.Fatal("nil profile book accepted")
	}
	if _, err := book.NewPliosaur("continuous"); err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewPurussaurus(); err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewHatzegopteryx("cage"); err != nil {
		t.Fatal(err)
	}
}

func TestReptileProfileControlsAreFrozenAndChangeGeometry(t *testing.T) {
	file, raw := EmbeddedReptileBook()
	changed := bytes.Replace(raw, []byte("yaw: 0.15"), []byte("yaw: 0.4"), 1)
	if bytes.Equal(changed, raw) {
		t.Fatal("missing yaw fixture")
	}
	first, err := ReadReptileProfiles(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	second, err := ReadReptileProfiles(file, changed)
	if err != nil {
		t.Fatal(err)
	}
	for i := range changed {
		changed[i] = 0
	}
	points := func(book *ReptileProfiles) []maths.Vec {
		row, err := book.NewPurussaurus()
		if err != nil {
			t.Fatal(err)
		}
		made, err := Make(row, Sow(1))
		if err != nil {
			t.Fatal(err)
		}
		parts, err := made.Things(maths.Local())
		if err != nil {
			t.Fatal(err)
		}
		return parts[0].Shape.(*shape.Mesh).Vertices
	}
	before, after := points(first), points(second)
	if reflect.DeepEqual(before, after) {
		t.Fatal("changing the profile did not change the posed geometry")
	}
	if !reflect.DeepEqual(after, points(second)) {
		t.Fatal("a later source mutation changed the frozen profile")
	}
}

func TestReptileProfilePlacesNativeParts(t *testing.T) {
	file, raw := EmbeddedReptileBook()
	book, err := ReadReptileProfiles(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	row, err := book.NewPliosaur("baseline")
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	parent := maths.NewSubspace(maths.V(4, 5, 6), maths.About(maths.YAxis, .4), 1.3)
	parts, err := made.Things(parent)
	if err != nil || len(parts) != len(made.native) {
		t.Fatalf("parts: %d, %v", len(parts), err)
	}
	for i := range parts {
		if parts[i].Shape != made.native[i].Shape || parts[i].Material != made.native[i].Material {
			t.Fatalf("part %d was rebuilt", i)
		}
		for _, p := range []maths.Vec{maths.Vec{}, maths.XAxis, maths.YAxis, maths.ZAxis} {
			want := parent.Out(made.native[i].At(0).Out(p))
			if got := parts[i].At(0).Out(p); got.Sub(want).Len() > 1e-12 {
				t.Fatalf("part %d lost placement: %v != %v", i, got, want)
			}
		}
	}
}
