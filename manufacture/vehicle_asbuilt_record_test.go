//go:build arm64

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
)

// asBuiltRecord is the print of each vehicle that must not change shape,
// taken from the tree before vehicle lofts were smoothed.
//
//go:embed testdata/as-built-arm64.txt
var asBuiltRecord string

// asBuiltNames are the vehicles held, in order: those under the two
// names whose looks were settled by eye.
func asBuiltNames() []string {
	var names []string
	for name := range vehicleRows() {
		if strings.HasPrefix(name, "architeuthis-") ||
			strings.HasPrefix(name, "porcupine-") {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// asBuiltPrint is a made vehicle's surfaces and placed parts.
func asBuiltPrint(t *testing.T, row Kind, made good) string {
	t.Helper()
	profile, err := vehicleProfileOf(row)
	if err != nil {
		t.Fatal(err)
	}
	var said strings.Builder
	fmt.Fprintln(&said, asBuiltDigest(t, made))
	printProfile(t, &said, profile)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(said.String())))
}

// asBuiltDigest hashes every made surface where it stands. A warp solid
// has no triangles to read, so its kind and box stand for it.
func asBuiltDigest(t *testing.T, made good) string {
	t.Helper()
	things, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	print := sha256.New()
	seen := map[shape.Shape]int{}
	for _, one := range things {
		referenceSpace(print, one.At(referenceEpoch))
		switch one.Shape.(type) {
		case *mesh.Mesh, *shape.Mesh, *shape.MeshGroup:
			referenceGeometry(print, one.Shape, seen)
		default:
			fmt.Fprint(print, fmt.Sprintf("%T", one.Shape), one.Shape.Bounds())
		}
		if one.Material != nil {
			fmt.Fprint(print, one.Material.Name, one.Material.Colour,
				one.Material.Gloss)
		}
	}
	return fmt.Sprintf("%x", print.Sum(nil))
}

// TestWriteAsBuiltRecord writes the record when AS_BUILT_OUT names a
// file, and is skipped otherwise.
//
//	tests: asBuiltPrint
//	behaviour: write the as-built record
//	ft:id=manufacture.vehicle_asbuilt.write_as_built_record
//	ft:role=correctness
//	ft:inputs=seeded-rng;env-gated
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=writes-a-record
//	added: 2026-12-22
func TestWriteAsBuiltRecord(t *testing.T) {
	path := os.Getenv("AS_BUILT_OUT")
	if path == "" {
		t.Skip("set AS_BUILT_OUT to write the record")
	}
	var out strings.Builder
	for _, name := range asBuiltNames() {
		row, err := testKind(name)
		if err != nil {
			t.Fatal(err)
		}
		made, err := Make(row, Sow(5))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, "%s %s\n", name, asBuiltPrint(t, row, made))
	}
	if err := os.WriteFile(path, []byte(out.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// asBuiltPrints are the record's prints by name.
var asBuiltPrints = sync.OnceValue(func() map[string]string {
	record := map[string]string{}
	for line := range strings.Lines(asBuiltRecord) {
		name, print, _ := strings.Cut(strings.TrimSpace(line), " ")
		record[name] = print
	}
	return record
})

// asItWas holds a made vehicle to its print, if it is one of asBuiltNames.
func asItWas(t *testing.T, name string, row Kind, made good) {
	t.Helper()
	if !slices.Contains(asBuiltNames(), name) {
		return
	}
	if got, was := asBuiltPrint(t, row, made), asBuiltPrints()[name]; got != was {
		t.Errorf("%s is now %s, was %s", name, got, was)
	}
}
